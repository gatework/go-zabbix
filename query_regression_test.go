package zabbix

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestLLDOverridesOnWire(t *testing.T) {
	t.Parallel()
	const row = `{"itemid":"101","overrides":[{"name":"routers","step":"1","stop":"0","filter":{"evaltype":"0","conditions":[{"macro":"{#ROLE}","value":"router"}]},"operations":[{"operationobject":"0","opstatus":{"status":"0"},"optag":[{"tag":"role","value":"core"}]}]}]}`
	const query = `{"selectOverrides":"extend"}`
	const keyed = `{"selectOverrides":"extend","preservekeys":true}`
	check := func(t *testing.T, overrides []LLDOverride) {
		t.Helper()
		if len(overrides) != 1 || overrides[0].Name != "routers" || overrides[0].Filter == nil || len(overrides[0].Filter.Conditions) != 1 || len(overrides[0].Operations) != 1 {
			t.Fatal("missing override or filter")
		}
		op := overrides[0].Operations[0]
		if op.Opstatus == nil || op.Opstatus.Status != "0" || len(op.Optag) != 1 || op.Optag[0].Value != "core" {
			t.Fatal("missing override operation")
		}
	}
	for _, v := range []Version{Version74, Version80} {
		t.Run(string(v), func(t *testing.T) {
			t.Parallel()
			q := DiscoveryRuleGetParams{SelectOverrides: "extend"}
			p := DiscoveryRulePrototypeGetParams{SelectOverrides: "extend"}
			c := versionedQueryFixture(t, v, "discoveryrule.get", query, "["+row+`,{"itemid":"102","overrides":[]},{"itemid":"103"}]`)
			rows, err := c.DiscoveryRule().Get(t.Context(), q)
			if err != nil || len(rows) != 3 || rows[1].LLDRuleOverrides == nil || rows[2].LLDRuleOverrides != nil {
				t.Fatalf("empty/omitted overrides: %v", err)
			}
			check(t, rows[0].LLDRuleOverrides)
			c = versionedQueryFixture(t, v, "discoveryrule.get", keyed, `{"101":`+row+"}")
			keyedRules, err := c.DiscoveryRule().GetMap(t.Context(), q)
			if err != nil {
				t.Fatal(err)
			}
			check(t, keyedRules["101"].LLDRuleOverrides)
			c = versionedQueryFixture(t, v, "discoveryruleprototype.get", query, "["+row+"]")
			prototypes, err := c.DiscoveryRulePrototype().Get(t.Context(), p)
			if err != nil || len(prototypes) != 1 {
				t.Fatalf("prototypes: %v", err)
			}
			check(t, prototypes[0].LLDRuleOverrides)
			c = versionedQueryFixture(t, v, "discoveryruleprototype.get", keyed, `{"101":`+row+"}")
			keyedPrototypes, err := c.DiscoveryRulePrototype().GetMap(t.Context(), p)
			if err != nil {
				t.Fatal(err)
			}
			check(t, keyedPrototypes["101"].LLDRuleOverrides)
		})
	}
}

func TestEmptyAPMProjection(t *testing.T) {
	t.Parallel()
	from, till := new(int64(10)), new(int64(20))
	ctx := t.Context()
	output := []string{}
	queries := map[string]func(*Client) (int, error){
		"apmlog.get": func(c *Client) (int, error) {
			r, e := c.APMLog().Get(ctx, APMLogGetParams{TimeFrom: from, TimeTill: till, Output: output})
			return len(r), e
		},
		"apmtrace.get": func(c *Client) (int, error) {
			r, e := c.APMTrace().Get(ctx, APMTraceGetParams{TimeFrom: from, TimeTill: till, Output: output})
			return len(r), e
		},
		"apmspan.get": func(c *Client) (int, error) {
			r, e := c.APMSpan().Get(ctx, APMSpanGetParams{TimeFrom: from, TimeTill: till, Output: output})
			return len(r), e
		},
		"apmmetric.get": func(c *Client) (int, error) {
			r, e := c.APMMetric().Get(ctx, APMMetricGetParams{TimeFrom: from, TimeTill: till, Output: output})
			return len(r), e
		},
	}
	for method, get := range queries {
		for _, s := range []struct {
			raw string
			n   int
		}{{"[[], []]", 2}, {"[]", 0}, {"[[],null]", -1}, {"[[1]]", -1}, {"{}", -1}} {
			c := versionedQueryFixture(t, Version80, method, `{"time_from":10,"time_till":20,"output":[]}`, s.raw)
			n, err := get(c)
			if s.n < 0 {
				assertQueryError(t, err, method, ErrorKindDecode)
			} else if err != nil || n != s.n {
				t.Errorf("%s %s: n=%d err=%v", method, s.raw, n, err)
			}
		}
	}
	c := versionedQueryFixture(t, Version80, "apmlog.get", `{"time_from":10,"time_till":20}`, "[[]]")
	_, err := c.APMLog().Get(ctx, APMLogGetParams{TimeFrom: from, TimeTill: till})
	assertQueryError(t, err, "apmlog.get", ErrorKindDecode)
}

func TestEmptySingletonProjection(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	for _, v := range []Version{Version74, Version80} {
		for method, get := range map[string]func(*Client, any) (any, error){
			"settings.get":         func(c *Client, o any) (any, error) { return c.Settings().GetFields(ctx, o) },
			"authentication.get":   func(c *Client, o any) (any, error) { return c.Authentication().GetFields(ctx, o) },
			"autoregistration.get": func(c *Client, o any) (any, error) { return c.Autoregistration().GetFields(ctx, o) },
			"housekeeping.get":     func(c *Client, o any) (any, error) { return c.Housekeeping().GetFields(ctx, o) },
		} {
			c := versionedQueryFixture(t, v, method, `{"output":[]}`, "[]")
			got, err := get(c, []string{})
			if err != nil || got == nil {
				t.Errorf("%s empty projection: %v", method, err)
			}
			c = versionedQueryFixture(t, v, method, `{"output":"extend"}`, "[]")
			_, err = get(c, "extend")
			assertQueryError(t, err, method, ErrorKindDecode)
		}
	}
	c := versionedQueryFixture(t, Version80, "serverinfo.get", `{"serverid":"demo","output":[]}`, "[]")
	info, err := c.ServerInfo().Get(ctx, ServerInfoGetParams{ServerID: "demo", Output: []string{}})
	if err != nil || info == nil {
		t.Errorf("empty heartbeat: %v", err)
	}
}

func TestServerInfoProjectionIdentity(t *testing.T) {
	t.Parallel()
	const method = "serverinfo.get"
	params := ServerInfoGetParams{ServerID: "demo"}
	for _, body := range []string{`{"lastaccess":1}`, `{"serverid":"wrong"}`, `{"serverid":null}`} {
		c := versionedQueryFixture(t, Version80, method, `{"serverid":"demo"}`, body)
		got, err := c.ServerInfo().Get(t.Context(), params)
		assertQueryError(t, err, method, ErrorKindProtocol)
		if got != nil {
			t.Error("unverified server identity returned")
		}
	}
	params.Output = []string{"lastaccess"}
	c := versionedQueryFixture(t, Version80, method, `{"serverid":"demo","output":["lastaccess"]}`, `{"lastaccess":1}`)
	if got, err := c.ServerInfo().Get(t.Context(), params); err != nil || got.LastAccess != 1 {
		t.Fatalf("heartbeat without projected ID: %v", err)
	}
}

func TestHistoryPushVerifiesFailedRows(t *testing.T) {
	t.Parallel()
	for _, r := range []struct {
		body  string
		valid bool
	}{
		{`{"error":"denied"}`, true}, {`{"itemid":"8","error":"disabled"}`, true},
		{`{"itemid":null,"error":"disabled"}`, false}, {`{"itemid":"","error":"disabled"}`, false},
		{`{"itemid":"008","error":"denied"}`, true}, {`{"itemid":1e2,"error":"denied"}`, false},
		{`{"itemid":9,"error":"disabled"}`, false}, {`{"itemid":"0","error":"bad"}`, false}, {`{}`, false},
	} {
		c := queryFixtureClient(t, "history.push", `[{"itemid":"8","value":1}]`, `{"response":"success","data":[`+r.body+"]}")
		rows, err := c.History().Push(t.Context(), HistoryPushParams{ItemID: "8", Value: json.RawMessage("1")})
		if r.valid {
			if err != nil || len(rows) != 1 || rows[0].Error == "" {
				t.Errorf("lost sample failure: %v", err)
			}
		} else {
			assertQueryError(t, err, "history.push", ErrorKindProtocol)
			if rows != nil {
				t.Error("partial result")
			}
		}
	}
}

func TestGuardedQueryForms(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(http.StatusBadRequest) }))
	defer s.Close()
	ctx := t.Context()
	for _, v := range []Version{Version74, Version80} {
		c, err := New(s.URL, v)
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.Event().GetMap(ctx, EventGetParams{GroupBy: []string{"objectid"}})
		assertQueryError(t, err, "event.get", ErrorKindInvalidParams)
		_, err = c.UserGroup().Get(ctx, UserGroupGetParams{LimitSelects: 1})
		assertQueryError(t, err, "usergroup.get", ErrorKindInvalidParams)
		if v == Version74 {
			guard := func(err error) {
				t.Helper()
				if !errors.Is(err, ErrUnsupportedParameter) {
					t.Errorf("missing guard: %v", err)
				}
			}
			for _, val := range []any{64, "65", []any{"1", 66}, []string{"63", "64"}} {
				_, err = c.Connector().Count(ctx, ConnectorCountParams{Filter: map[string]any{"item_value_type": val}})
				guard(err)
			}
			for _, theme := range []string{"blue-classic-theme", "dark-classic-theme", "dark-blue-theme"} {
				_, err = c.Settings().Update(ctx, SettingsUpdateParams{DefaultTheme: &theme})
				guard(err)
				_, err = c.User().Update(ctx, UserUpdateParams{UserID: "9", Theme: &theme})
				guard(err)
			}
			_, err = c.Event().Get(ctx, EventGetParams{Output: []string{"cep_ruleid"}})
			guard(err)
			_, err = c.Problem().Get(ctx, ProblemGetParams{SelectAcknowledges: []string{"details"}})
			guard(err)
			_, err = c.Event().Get(ctx, EventGetParams{SelectSuppressionData: []string{"cep_ruleid"}})
			guard(err)
			_, err = c.Settings().GetFields(ctx, []string{"serverid"})
			guard(err)
		}
		c.CloseIdleConnections()
	}
	if calls.Load() != 0 {
		t.Fatalf("sent %d invalid RPCs", calls.Load())
	}
}

func TestGraphNamePresence(t *testing.T) {
	for _, v := range []Version{Version74, Version80} {
		c := versionedQueryFixture(t, v, "graph.get", "{}", "[]")
		if _, err := c.Graph().Get(t.Context(), GraphGetParams{ExpandName: new(false)}); err != nil {
			t.Fatal(err)
		}
		c = versionedQueryFixture(t, v, "graph.get", `{"expandName":true,"preservekeys":true}`, "[]")
		if _, err := c.Graph().GetMap(t.Context(), GraphGetParams{ExpandName: new(true)}); err != nil {
			t.Fatal(err)
		}
	}
}
