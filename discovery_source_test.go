package zabbix

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sourceStep struct {
	method, params, result string
}

// The inherited rule, its prototype and the template live in distinct ID
// spaces. Keep their values different to catch accidentally swapped filters.
func inheritedSourceSteps() []sourceStep {
	return []sourceStep{
		{"item.get", `{"hostids":["10"],"itemids":["20"],"limit":2,"output":["itemid","hostid","flags"],
			"templated":false,"selectDiscoveryData":["parent_itemid","status"],
			"selectDiscoveryRule":["itemid","hostid","templateid","status","state"]}`,
			`[{"itemid":"20","hostid":"10","flags":"4","discoveryData":{"parent_itemid":"30","status":"1"},
			"discoveryRule":{"itemid":"40","hostid":"10","templateid":"50","status":"0","state":"1"}}]`},
		{"itemprototype.get", `{"hostids":["10"],"itemids":["30"],"discoveryids":["40"],"limit":2,
			"output":["itemid","hostid","templateid"],"selectDiscoveryRule":["itemid","hostid","templateid"]}`,
			`[{"itemid":"30","hostid":"10","templateid":"60","discoveryRule":{"itemid":"40","hostid":"10","templateid":"50"}}]`},
		{"discoveryrule.get", `{"itemids":["50"],"templated":true,"limit":2,"output":["itemid","hostid"]}`,
			`[{"itemid":"50","hostid":"70"}]`},
		{"itemprototype.get", `{"templateids":["70"],"itemids":["60"],"discoveryids":["50"],"limit":2,
			"output":["itemid","hostid"],"selectDiscoveryRule":["itemid","hostid"]}`,
			`[{"itemid":"60","hostid":"70","discoveryRule":{"itemid":"50","hostid":"70"}}]`},
		{"template.get", `{"templateids":["70"],"hostids":["10"],"limit":2,"output":["templateid","host"]}`,
			`[{"templateid":"70","host":"Port discovery"}]`},
	}
}

func sourceClient(t *testing.T, version Version, steps []sourceStep, changeCredentials bool) *Client {
	t.Helper()
	var c *Client
	var calls int
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		var req struct {
			ID     int64          `json:"id"`
			Method string         `json:"method"`
			Params jsontext.Value `json:"params"`
		}
		if err := json.UnmarshalRead(r.Body, &req); err != nil {
			t.Fatal(err)
		}
		if calls >= len(steps) || req.Method != steps[calls].method || r.Header.Get("Authorization") != "Bearer fixture" {
			t.Fatalf("unexpected request %d for %s", calls, req.Method)
		}
		step := steps[calls]
		assertQueryJSON(t, req.Params, []byte(step.params))
		calls++
		if changeCredentials && calls == len(steps) {
			// Even reinstalling identical token text advances the generation.
			if err := c.SetAPIToken("fixture"); err != nil {
				t.Fatal(err)
			}
		}
		w := httptest.NewRecorder()
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":%s}`, req.ID, step.result)
		return w.Result(), nil
	})
	c, err := New("https://monitor.invalid/api_jsonrpc.php", version, WithAPIToken("fixture"), WithHTTPClient(&http.Client{Transport: tr}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c.CloseIdleConnections()
		if calls != len(steps) {
			t.Errorf("discovery reads = %d, want %d", calls, len(steps))
		}
	})
	return c
}

const ordinaryItem = `[{"itemid":"20","hostid":"10","flags":"0","discoveryData":[],"discoveryRule":[]}]`

func TestMetrics_DiscoverySource(t *testing.T) {
	t.Parallel()
	for _, version := range []Version{Version74, Version80} {
		t.Run(string(version), func(t *testing.T) {
			t.Parallel()
			steps := inheritedSourceSteps()
			want := DiscoverySource{
				HostID: "10", ItemID: "20", PrototypeID: "30", RuleID: "40", DiscoveryStatus: "1", RuleStatus: "0", RuleState: "1",
				ParentRuleID: "50", ParentPrototypeID: "60", TemplateID: "70", TemplateHost: "Port discovery",
			}
			c := sourceClient(t, version, steps, false)
			got, err := c.Metrics().DiscoverySource(t.Context(), "10", "20")
			if err != nil || got != want || !got.Discovered() || !got.Inherited() {
				t.Fatalf("inherited = %+v, %v", got, err)
			}
			local := inheritedSourceSteps()[:2]
			for i := range local {
				local[i].result = strings.NewReplacer(`"50"`, `"0"`, `"60"`, `"0"`).Replace(local[i].result)
			}
			c = sourceClient(t, version, local, false)
			want.TemplateID, want.TemplateHost, want.ParentRuleID, want.ParentPrototypeID = "", "", "", ""
			got, err = c.Metrics().DiscoverySource(t.Context(), "10", "20")
			if err != nil || got != want || !got.Discovered() || got.Inherited() {
				t.Fatalf("local = %+v, %v", got, err)
			}
			manual := inheritedSourceSteps()[:1]
			manual[0].result = ordinaryItem
			c = sourceClient(t, version, manual, false)
			got, err = c.Metrics().DiscoverySource(t.Context(), "10", "20")
			if err != nil || got != (DiscoverySource{HostID: "10", ItemID: "20"}) || got.Discovered() || got.Inherited() {
				t.Fatalf("ordinary item = %+v, %v", got, err)
			}
		})
	}
}

func TestMetrics_DiscoverySourceRejectsConflicts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                  string
		step                  int
		original, replacement string
	}{
		{"wrong item", 0, `"20"`, `"25"`},
		{"wrong item host", 0, `"10"`, `"16"`},
		{"missing data", 0, `{"parent_itemid":"30","status":"1"}`, `[]`},
		{"missing flags", 0, `"flags":"4",`, ""},
		{"inconsistent flags", 0, `"flags":"4"`, `"flags":"0"`},
		{"wrong rule host", 0, `"40","hostid":"10"`, `"40","hostid":"16"`},
		{"rule state", 0, `"state":"1"`, `"state":"2"`},
		{"invalid prototype", 0, `"30"`, `"030"`},
		{"wrong prototype", 1, `"30"`, `"31"`},
		{"wrong prototype host", 1, `"10"`, `"11"`},
		{"wrong prototype rule", 1, `"40"`, `"41"`},
		{"changed parent", 1, `"50"`, `"51"`},
		{"missing parent prototype", 1, `"60"`, `"0"`},
		{"wrong parent rule", 2, `"50"`, `"51"`},
		{"invalid template id", 2, `"70"`, `"0"`},
		{"wrong parent prototype", 3, `"60"`, `"61"`},
		{"wrong parent owner", 3, `"70"`, `"71"`},
		{"wrong parent prototype rule", 3, `"50"`, `"51"`},
		{"wrong template", 4, `"70"`, `"71"`},
		{"empty technical name", 4, `"Port discovery"`, `" "`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			steps := inheritedSourceSteps()[:tc.step+1]
			s := &steps[tc.step]
			s.result = strings.Replace(s.result, tc.original, tc.replacement, 1)
			m := sourceClient(t, Version80, steps, false).Metrics()
			got, err := m.DiscoverySource(t.Context(), "10", "20")
			if !errors.Is(err, MetricErrorInvalidData) || got != (DiscoverySource{}) {
				t.Fatalf("conflicting source = %+v, %v", got, err)
			}
		})
	}
}

func TestMetrics_DiscoverySourceRequiresEvidence(t *testing.T) {
	t.Parallel()
	m := sourceClient(t, Version80, nil, false).Metrics()
	for _, pair := range [][2]string{{"", "20"}, {"10", ""}, {"01", "20"}, {"10", "0"}} {
		if _, err := m.DiscoverySource(t.Context(), HostID(pair[0]), ItemID(pair[1])); !errors.Is(err, MetricErrorInvalidQuery) {
			t.Fatalf("invalid scope %q = %v", pair, err)
		}
	}
	for _, result := range []string{
		`[{"itemid":"20","hostid":"10","flags":"0"}]`,
		`[{"itemid":"20","hostid":"10","flags":"4","discoveryData":[],"discoveryRule":[]}]`,
		strings.Replace(ordinaryItem, `"flags"`, `"Flags"`, 1),
		strings.Replace(ordinaryItem, `"flags":"0"`, `"flags":"4","flags":"0"`, 1),
	} {
		steps := inheritedSourceSteps()[:1]
		steps[0].result = result
		m := sourceClient(t, Version74, steps, false).Metrics()
		if got, err := m.DiscoverySource(t.Context(), "10", "20"); err == nil || got != (DiscoverySource{}) {
			t.Fatalf("ambiguous source = %+v, %v", got, err)
		}
	}
}

func TestMetrics_DiscoverySourceAtomicity(t *testing.T) {
	t.Parallel()
	for i := range inheritedSourceSteps() {
		for _, tc := range []struct {
			name string
			want error
		}{
			{"missing", MetricErrorUnavailable},
			{"duplicate", MetricErrorInvalidData},
			{"replaced credentials", AuthenticationErrorStateChanged},
		} {
			t.Run(fmt.Sprintf("%d %s", i, tc.name), func(t *testing.T) {
				t.Parallel()
				steps := inheritedSourceSteps()[:i+1]
				step := &steps[i]
				switch tc.name {
				case "missing":
					step.result = "[]"
				case "duplicate":
					step.result = strings.TrimSuffix(step.result, "]") + "," + strings.TrimPrefix(step.result, "[")
				}
				m := sourceClient(t, Version74, steps, tc.name == "replaced credentials").Metrics()
				got, err := m.DiscoverySource(t.Context(), "10", "20")
				if !errors.Is(err, tc.want) || got != (DiscoverySource{}) {
					t.Fatalf("unexpected source = %+v, %v", got, err)
				}
			})
		}
	}
}

func ExampleMetrics_DiscoverySource() {
	c, err := New("https://monitor.example/api_jsonrpc.php", Version80, WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer c.CloseIdleConnections()
	source, err := c.Metrics().DiscoverySource(context.Background(), "10", "20")
	if err != nil {
		panic(err)
	}
	if source.Inherited() {
		fmt.Println(source.RuleID, source.ParentRuleID, source.TemplateID, source.TemplateHost)
	}
}
