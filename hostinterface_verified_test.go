package zabbix_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gatework/go-zabbix"
)

const (
	verifiedQuery = `{"hostids":["7"],"editable":true,"output":["hostid"],
		"selectInterfaces":["interfaceid","hostid","main","type","useip","ip","dns","port","details"]}`
	primary     = `{"interfaceid":"41","hostid":"7","main":"1","type":"1","useip":"1","ip":"192.0.2.1","dns":"","port":"10050"}`
	secondary   = `{"interfaceid":"42","hostid":"7","main":"0","type":"1","useip":"1","ip":"192.0.2.2","dns":"","port":"10050"}`
	keptReceipt = `{"interfaceids":["41"]}`
)

func observed(rows ...string) string {
	return `[{"hostid":"7","interfaces":[` + strings.Join(rows, ",") + `]}]`
}

// Running the handler synchronously makes credential changes reproducible
// between the request's own authentication check and its response.
type replacementRPC struct {
	t       *testing.T
	client  *zabbix.Client
	results []string
	calls   int
	onCall  func(int)
	write   json.RawMessage
}

func replacementFixture(t *testing.T, results ...string) *replacementRPC {
	t.Helper()
	return replacementFixtureFor(t, zabbix.Version74, results...)
}

func replacementFixtureFor(t *testing.T, version zabbix.Version, results ...string) *replacementRPC {
	t.Helper()
	rpc := &replacementRPC{t: t, results: results}
	client, err := zabbix.New("https://zabbix.invalid/api_jsonrpc.php", version,
		zabbix.WithHTTPClient(&http.Client{Transport: rpc}), zabbix.WithAPIToken("fixture-secret"))
	if err != nil {
		t.Fatal(err)
	}
	rpc.client = client
	t.Cleanup(func() {
		client.CloseIdleConnections()
		if rpc.calls != len(results) {
			t.Errorf("received %d calls, want %d", rpc.calls, len(results))
		}
	})
	return rpc
}

func (r *replacementRPC) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	r.calls++
	if r.calls > len(r.results) || req.Header.Get("Authorization") != "Bearer fixture-secret" {
		r.t.Fatal("unexpected RPC or changed identity")
	}
	var call struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
		ID     int64           `json:"id"`
	}
	if err := json.NewDecoder(req.Body).Decode(&call); err != nil {
		r.t.Fatal(err)
	}
	if r.calls == 2 {
		want := "hostinterface.replacehostinterfaces"
		if r.client.Version() == zabbix.Version80 {
			want = "host.update"
		}
		if call.Method != want {
			r.t.Fatalf("write method = %s", call.Method)
		}
		r.write = call.Params
	} else {
		if call.Method != "host.get" {
			r.t.Fatalf("read method = %s", call.Method)
		}
		checkReplacementParams(r.t, call.Params, verifiedQuery)
	}
	if r.onCall != nil {
		r.onCall(r.calls)
	}
	response := httptest.NewRecorder()
	if result := r.results[r.calls-1]; result != "" {
		fmt.Fprintf(response, `{"jsonrpc":"2.0","id":%d,"result":%s}`, call.ID, result)
	} else {
		fmt.Fprintf(response, `{"jsonrpc":"2.0","id":%d,"error":{"code":-32500,"message":"private response","data":"private details"}}`, call.ID)
	}
	return response.Result(), nil
}

func checkReplacementParams(t *testing.T, raw json.RawMessage, expected string) {
	t.Helper()
	var got, want map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected request parameters for interface replacement")
	}
}

func checkReplacementError(t *testing.T, err error, stage zabbix.InterfaceReplaceStage, cause error) {
	t.Helper()
	failure, ok := errors.AsType[*zabbix.InterfaceReplaceError](err)
	if !ok || failure.Stage != stage || !stage.Valid() || !strings.Contains(err.Error(), stage.String()) {
		t.Fatalf("error = %v, want stage %s", err, stage)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
	for _, secret := range []string{"private", "fixture-secret", "192.0.2.1"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatal("error disclosed payload or credentials")
		}
	}
}

func keepPrimary() zabbix.HostInterfaceReplaceParams {
	return zabbix.HostInterfaceReplaceParams{
		HostID: "7", Interfaces: []zabbix.HostInterfaceUpdateInput{{InterfaceID: new(zabbix.HostInterfaceID("41"))}},
	}
}

func TestReplaceVerifiedMembershipAndSettings(t *testing.T) {
	t.Parallel()
	const newID = "18446744073709551619"
	changed := `{"interfaceid":"41","hostid":"7","main":"0","type":"1","useip":"0","ip":"","dns":"router.example","port":"10050"}`
	added := `{"interfaceid":"` + newID + `","hostid":"7","main":"1","type":"1","useip":"1","ip":"192.0.2.3","dns":"","port":"10051"}`
	rpc := replacementFixture(t, observed(secondary, primary), `{"interfaceids":["41","`+newID+`"]}`, observed(added, changed))
	params := zabbix.HostInterfaceReplaceParams{
		HostID: "007", Interfaces: []zabbix.HostInterfaceUpdateInput{
			{InterfaceID: new(zabbix.HostInterfaceID("0041")), Type: new(zabbix.InterfaceTypeAgent), Main: new(0), UseIP: new(0), IP: new(""), DNS: new("router.example")},
			{Type: new(zabbix.InterfaceTypeAgent), Main: new(1), UseIP: new(1), IP: new("192.0.2.3"), DNS: new(""), Port: new("10051")},
		},
	}
	expected := []zabbix.HostInterfaceID{"041", "42"}
	receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), params, expected)
	if err != nil || !slices.Equal(receipt.InterfaceReceipt.IDs(), []zabbix.HostInterfaceID{"41", newID}) {
		t.Fatalf("unexpected receipt or error = %v, %v", receipt, err)
	}
	if *params.Interfaces[0].InterfaceID != "0041" || !slices.Equal(expected, []zabbix.HostInterfaceID{"041", "42"}) {
		t.Fatal("caller-owned IDs changed")
	}
	checkReplacementParams(t, rpc.write, `{"hostid":"7","interfaces":[
		{"interfaceid":"41","type":1,"main":0,"useip":0,"ip":"","dns":"router.example"},
		{"type":1,"main":1,"useip":1,"ip":"192.0.2.3","dns":"","port":"10051"}]}`)
}

func TestReplaceVerifiedEmptySet(t *testing.T) {
	t.Parallel()
	for _, expected := range [][]zabbix.HostInterfaceID{{}, {"41"}} {
		t.Run(fmt.Sprint(len(expected)), func(t *testing.T) {
			t.Parallel()
			before := observed()
			if len(expected) > 0 {
				before = observed(primary)
			}
			rpc := replacementFixture(t, before, `{"interfaceids":[]}`, observed())
			params := zabbix.HostInterfaceReplaceParams{HostID: "7", Interfaces: []zabbix.HostInterfaceUpdateInput{}}
			receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), params, expected)
			if err != nil || receipt.InterfaceReceipt.IDs() == nil || receipt.InterfaceReceipt.Len() != 0 {
				t.Fatalf("expected non-nil empty receipt, got %v, %v", receipt, err)
			}
			checkReplacementParams(t, rpc.write, `{"hostid":"7","interfaces":[]}`)
		})
	}
}

func TestReplaceVerifiedInvalidInput(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		expected []zabbix.HostInterfaceID
		inputs   []zabbix.HostInterfaceUpdateInput
	}{
		{"missing expected set", nil, keepPrimary().Interfaces},
		{"missing replacement", []zabbix.HostInterfaceID{"41"}, nil},
		{"zero id", []zabbix.HostInterfaceID{"00"}, keepPrimary().Interfaces},
		{"malformed id", []zabbix.HostInterfaceID{"private"}, keepPrimary().Interfaces},
		{"duplicate expectation", []zabbix.HostInterfaceID{"41", "041"}, keepPrimary().Interfaces},
		{"duplicate retained", []zabbix.HostInterfaceID{"41"}, []zabbix.HostInterfaceUpdateInput{{InterfaceID: new(zabbix.HostInterfaceID("41"))}, {InterfaceID: new(zabbix.HostInterfaceID("041"))}}},
		{"incomplete new interface", []zabbix.HostInterfaceID{}, []zabbix.HostInterfaceUpdateInput{{}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			rpc := replacementFixture(t)
			params := zabbix.HostInterfaceReplaceParams{HostID: "7", Interfaces: test.inputs}
			receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), params, test.expected)
			checkReplacementError(t, err, zabbix.InterfaceReplaceStagePreflight, nil)
			if _, ok := errors.AsType[zabbix.ValidationError](err); !ok || receipt.InterfaceReceipt.IDs() != nil {
				t.Fatalf("expected validation failure without receipt, got %v, %v", receipt, err)
			}
		})
	}
}

func TestReplaceVerifiedPreflight(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		expected []zabbix.HostInterfaceID
		before   string
	}{
		{"no editable host", []zabbix.HostInterfaceID{}, `[]`},
		{"other host", []zabbix.HostInterfaceID{"41"}, strings.Replace(observed(primary), `"hostid":"7"`, `"hostid":"8"`, 1)},
		{"missing selection", []zabbix.HostInterfaceID{}, `[{"hostid":"7"}]`},
		{"count selection", []zabbix.HostInterfaceID{}, `[{"hostid":"7","interfaces":"0"}]`},
		{"unexpected interface", []zabbix.HostInterfaceID{}, observed(primary)},
		{"stale expected id", []zabbix.HostInterfaceID{"42"}, observed(primary)},
		{"foreign reference", []zabbix.HostInterfaceID{"42"}, observed(secondary)},
		{"wrong owner", []zabbix.HostInterfaceID{"41"}, observed(strings.Replace(primary, `"hostid":"7"`, `"hostid":"8"`, 1))},
		{"malformed identity", []zabbix.HostInterfaceID{"41"}, observed(strings.Replace(primary, `"41"`, `"private"`, 1))},
		{"duplicate observed", []zabbix.HostInterfaceID{"41"}, observed(primary, strings.Replace(primary, `"41"`, `"041"`, 1))},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			rpc := replacementFixture(t, test.before)
			p := keepPrimary()
			if len(test.expected) == 0 {
				p.Interfaces = []zabbix.HostInterfaceUpdateInput{}
			}
			receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), p, test.expected)
			checkReplacementError(t, err, zabbix.InterfaceReplaceStagePreflight, zabbix.InterfaceErrorMismatch)
			if receipt.InterfaceReceipt.IDs() != nil {
				t.Fatal("preflight failure returned a receipt")
			}
		})
	}
}

func TestReplaceVerifiedReadback(t *testing.T) {
	t.Parallel()
	for name, after := range map[string]string{
		"missing": observed(), "unexpected": observed(primary, secondary), "wrong identity": observed(secondary),
		"incomplete address": observed(strings.Replace(primary, `"dns":"",`, "", 1)),
		"null address":       observed(strings.Replace(primary, `"dns":""`, `"dns":null`, 1)),
		"ip":                 observed(strings.Replace(primary, "192.0.2.1", "192.0.2.9", 1)),
		"dns":                observed(strings.Replace(primary, `"dns":""`, `"dns":"private"`, 1)),
		"port":               observed(strings.Replace(primary, "10050", "10051", 1)),
		"main":               observed(strings.Replace(primary, `"main":"1"`, `"main":"0"`, 1)),
		"type":               observed(strings.Replace(primary, `"type":"1"`, `"type":"2"`, 1)),
		"useip":              observed(strings.Replace(primary, `"useip":"1"`, `"useip":"0"`, 1)),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rpc := replacementFixture(t, observed(primary), keptReceipt, after)
			receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), keepPrimary(), []zabbix.HostInterfaceID{"41"})
			checkReplacementError(t, err, zabbix.InterfaceReplaceStageReadback, zabbix.InterfaceErrorMismatch)
			if id, ok := receipt.InterfaceReceipt.SingleID(); !ok || id != "41" {
				t.Fatal("readback failure lost the acknowledged IDs")
			}
		})
	}
}

func TestReplaceVerifiedRejectsReusedID(t *testing.T) {
	t.Parallel()
	rpc := replacementFixture(t, observed(primary), keptReceipt, observed(primary))
	params := zabbix.HostInterfaceReplaceParams{HostID: "7", Interfaces: []zabbix.HostInterfaceUpdateInput{{
		Type: new(zabbix.InterfaceTypeAgent), Main: new(1), UseIP: new(1), IP: new("192.0.2.1"), DNS: new(""), Port: new("10050"),
	}}}
	receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), params, []zabbix.HostInterfaceID{"41"})
	checkReplacementError(t, err, zabbix.InterfaceReplaceStageReadback, zabbix.InterfaceErrorMismatch)
	if receipt.InterfaceReceipt.Len() != 1 {
		t.Fatal("readback failure lost receipt")
	}
}

func TestReplaceVerifiedRPCFailure(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		stage   zabbix.InterfaceReplaceStage
		results []string
	}{
		{zabbix.InterfaceReplaceStagePreflight, []string{""}},
		{zabbix.InterfaceReplaceStageWrite, []string{observed(primary), ""}},
		{zabbix.InterfaceReplaceStageReadback, []string{observed(primary), keptReceipt, ""}},
	} {
		t.Run(test.stage.String(), func(t *testing.T) {
			t.Parallel()
			rpc := replacementFixture(t, test.results...)
			receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), keepPrimary(), []zabbix.HostInterfaceID{"41"})
			checkReplacementError(t, err, test.stage, nil)
			if api, ok := errors.AsType[*zabbix.APIError](err); !ok || api.Code != -32500 {
				t.Fatalf("lost API cause: %v", err)
			}
			if (receipt.InterfaceReceipt.IDs() != nil) != (test.stage == zabbix.InterfaceReplaceStageReadback) {
				t.Fatalf("unexpected receipt on %s failure", test.stage)
			}
		})
	}
}

func TestReplaceVerifiedCredentialChange(t *testing.T) {
	t.Parallel()
	for call := 1; call <= 3; call++ {
		t.Run(fmt.Sprint(call), func(t *testing.T) {
			t.Parallel()
			results := []string{observed(primary), keptReceipt, observed(primary)}
			rpc := replacementFixture(t, results[:call]...)
			rpc.onCall = func(n int) {
				if n == call {
					rpc.client.ClearCredentials()
				}
			}
			receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), keepPrimary(), []zabbix.HostInterfaceID{"41"})
			stage := zabbix.InterfaceReplaceStageReadback
			if call == 1 {
				stage = zabbix.InterfaceReplaceStagePreflight
			}
			checkReplacementError(t, err, stage, zabbix.AuthenticationErrorStateChanged)
			if (receipt.InterfaceReceipt.IDs() != nil) != (call >= 2) {
				t.Fatal("credential change misreported the write outcome")
			}
		})
	}
}

func TestReplaceVerifiedCanceledAfterWrite(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	rpc := replacementFixture(t, observed(primary), keptReceipt)
	rpc.onCall = func(n int) {
		if n == 2 {
			cancel()
		}
	}
	receipt, err := rpc.client.HostInterface().ReplaceVerified(ctx, keepPrimary(), []zabbix.HostInterfaceID{"41"})
	checkReplacementError(t, err, zabbix.InterfaceReplaceStageReadback, context.Canceled)
	if id, ok := receipt.InterfaceReceipt.SingleID(); !ok || id != "41" {
		t.Fatal("cancellation lost the successful write receipt")
	}
}

func TestReplaceVerifiedHostUpdate(t *testing.T) {
	t.Parallel()
	const hostReceipt = `{"hostids":["7"]}`
	newInterface := strings.Replace(secondary, `"42"`, `"43"`, 1)
	p := keepPrimary()
	p.Interfaces = append(p.Interfaces, zabbix.HostInterfaceUpdateInput{
		Type: new(zabbix.InterfaceTypeAgent), Main: new(0), UseIP: new(1),
		IP: new("192.0.2.2"), DNS: new(""), Port: new("10050"),
	})
	for _, tc := range []struct {
		name, readback string
		success        bool
	}{
		{"reordered", observed(newInterface, primary), true},
		{"old ID was not removed", observed(secondary, primary), false},
		{"wrong IP", observed(primary, strings.Replace(newInterface, ".2.2", ".2.3", 1)), false},
		{"unavailable", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rpc := replacementFixtureFor(t, zabbix.Version80, observed(secondary, primary), hostReceipt, tc.readback)
			receipt, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), p, []zabbix.HostInterfaceID{"41", "42"})
			if !slices.Equal(receipt.HostReceipt.IDs(), []zabbix.HostID{"7"}) || receipt.InterfaceReceipt.Len() != 0 {
				t.Fatalf("lost host acknowledgement: %v", err)
			}
			if !tc.success {
				checkReplacementError(t, err, zabbix.InterfaceReplaceStageReadback, nil)
				if receipt.ObservedIDs() != nil {
					t.Fatal("unverified IDs escaped")
				}
				return
			}
			ids := receipt.ObservedIDs()
			if err != nil || !slices.Equal(ids, []zabbix.HostInterfaceID{"41", "43"}) {
				t.Fatalf("verified IDs %v: %v", ids, err)
			}
			ids[0] = "changed"
			if receipt.ObservedIDs()[0] != "41" {
				t.Fatal("shared readback slice")
			}
		})
	}
}

func TestVerifiedRejectsUnsupportedSNMPBeforeIO(t *testing.T) {
	rpc := replacementFixture(t)
	p := keepPrimary()
	p.Interfaces[0].Details = &zabbix.SNMPInterfaceUpdateInput{Retries: new("3")}
	_, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), p, []zabbix.HostInterfaceID{"41"})
	checkReplacementError(t, err, zabbix.InterfaceReplaceStagePreflight, zabbix.ErrUnsupportedParameter)
}

func TestVerifiedSNMPReadback(t *testing.T) {
	const base = `{"interfaceid":"41","hostid":"7","main":"1","type":"2","useip":"1","ip":"192.0.2.1","dns":"","port":"161","details":{"version":"2","bulk":"1","community":"secret-test","max_repetitions":"10"`
	for _, v := range []zabbix.Version{zabbix.Version74, zabbix.Version80} {
		p := keepPrimary()
		d := &zabbix.SNMPInterfaceUpdateInput{Bulk: new(0), Community: new("new-secret")}
		row, ack := base, keptReceipt
		if v == zabbix.Version80 {
			row += `,"retries":"5"`
			ack = `{"hostids":["7"]}`
			d.Retries = new("3")
		}
		p.Interfaces[0].Details = d
		before := observed(row + "}}")
		after := strings.Replace(before, `"bulk":"1"`, `"bulk":"0"`, 1)
		expected := strings.Replace(after, `"retries":"5"`, `"retries":"3"`, 1)
		for _, result := range []string{before, after, expected, strings.Replace(expected, `"max_repetitions":"10"`, `"max_repetitions":"20"`, 1)} {
			rpc := replacementFixtureFor(t, v, before, ack, result)
			r, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), p, []zabbix.HostInterfaceID{"41"})
			fields := r.UnverifiedFields()
			if !slices.Equal(fields, []string{"community"}) {
				t.Fatal("missing unverified community field")
			}
			fields[0] = "other"
			if r.UnverifiedFields()[0] != "community" {
				t.Fatal("unverified field names aliased")
			}
			if result != expected {
				checkReplacementError(t, err, zabbix.InterfaceReplaceStageReadback, zabbix.InterfaceErrorMismatch)
				if r.HostReceipt.Len()+r.InterfaceReceipt.Len() != 1 || r.ObservedIDs() != nil || strings.Contains(err.Error(), "secret") {
					t.Error("invalid readback receipt")
				}
			} else if err != nil || !slices.Equal(r.ObservedIDs(), []zabbix.HostInterfaceID{"41"}) {
				t.Fatalf("expected verified readback: %v", err)
			}
		}
	}
}

func TestVerifiedSNMPNewInterfaces(t *testing.T) {
	t.Parallel()
	// Distinguish new secondary interfaces with the same endpoint by their
	// readable SNMP settings, independent of the order used by host.get.
	input := func(details *zabbix.SNMPInterfaceUpdateInput) zabbix.HostInterfaceUpdateInput {
		return zabbix.HostInterfaceUpdateInput{Main: new(0), Type: new(zabbix.InterfaceTypeSNMP), UseIP: new(1),
			IP: new("192.0.2.8"), DNS: new(""), Port: new("161"), Details: details}
	}
	v1 := input(zabbix.SNMPv1("secret-v1").Update())
	v3 := input(zabbix.SNMPv3("router", zabbix.SNMPAuthPriv(zabbix.SNMPAuthProtocolSHA256, "secret-auth", zabbix.SNMPPrivProtocolAES128, "secret-priv")).Update())
	const head = `{"hostid":"7","main":"0","type":"2","useip":"1","ip":"192.0.2.8","dns":"","port":"161","interfaceid":`
	const first = head + `"41","details":{"version":"1","bulk":"1","retries":"5","community":"redacted"}}`
	const last = head + `"42","details":{"version":"3","bulk":"1","retries":"5","max_repetitions":"10","securitylevel":"2","contextname":"","securityname":"router","authprotocol":"3","privprotocol":"1","authpassphrase":"secret-response"}}`
	const main = head + `"43","details":{"version":"1","bulk":"1","retries":"5"}}`
	mainSNMP := strings.Replace(main, `"main":"0"`, `"main":"1"`, 1)
	p := zabbix.HostInterfaceReplaceParams{HostID: "7", Interfaces: []zabbix.HostInterfaceUpdateInput{{InterfaceID: new(zabbix.HostInterfaceID("43"))}, v1, v3}}
	for name, row := range map[string]string{
		"reordered":          last,
		"duplicate settings": strings.Replace(first, `"41"`, `"42"`, 1),
		"missing context":    strings.Replace(last, `"contextname":"",`, "", 1),
		"security name":      strings.Replace(last, "router", "switch", 1),
		"security level":     strings.Replace(last, `"securitylevel":"2"`, `"securitylevel":"1"`, 1),
		"auth protocol":      strings.Replace(last, `"authprotocol":"3"`, `"authprotocol":"2"`, 1),
		"privacy protocol":   strings.Replace(last, `"privprotocol":"1"`, `"privprotocol":"0"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rpc := replacementFixtureFor(t, zabbix.Version80, observed(mainSNMP), `{"hostids":["7"]}`, observed(row, first, mainSNMP))
			got, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), p, []zabbix.HostInterfaceID{"43"})
			if !slices.Equal(got.UnverifiedFields(), []string{"authpassphrase", "community", "privpassphrase"}) || strings.Contains(fmt.Sprint(got, err), "secret") {
				t.Fatal("invalid secret handling in receipt or error")
			}
			if name != "reordered" {
				checkReplacementError(t, err, zabbix.InterfaceReplaceStageReadback, zabbix.InterfaceErrorMismatch)
			} else if err != nil || !slices.Equal(got.ObservedIDs(), []zabbix.HostInterfaceID{"41", "42", "43"}) {
				t.Fatalf("unexpected verification failure: %v", err)
			}
		})
	}
}

func TestReplaceVerifiedAmbiguousSnapshot(t *testing.T) {
	t.Parallel()
	const snmp = `{"interfaceid":"41","hostid":"7","main":"1","type":"2","useip":"1","ip":"192.0.2.1","dns":"","port":"161","details":{"version":"1","bulk":"1","retries":"5"}}`
	for _, tc := range []struct {
		name, valid, ambiguous string
	}{
		{"host IDs", primary, strings.Replace(observed(primary), `"hostid":"7"`, `"hostid":"8","hostid":"7"`, 1)},
		{"interface sets", primary, `[{"hostid":"7","interfaces":[` + primary + `,` + secondary + `],"interfaces":[` + primary + `]}]`},
		{"interface IDs", primary, observed(strings.Replace(primary, `"interfaceid":"41"`, `"interfaceid":"42","interfaceid":"41"`, 1))},
		{"settings", primary, observed(strings.Replace(primary, `"port":"10050"`, `"port":"private","PORT":"10050"`, 1))},
		{"SNMP details", snmp, observed(strings.Replace(snmp, `"bulk":"1"`, `"bulk":"0","bulk":"1"`, 1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pre := replacementFixture(t, tc.ambiguous)
			_, err := pre.client.HostInterface().ReplaceVerified(t.Context(), keepPrimary(), []zabbix.HostInterfaceID{"41"})
			checkReplacementProtocolError(t, err, zabbix.InterfaceReplaceStagePreflight, "host.get")
			post := replacementFixtureFor(t, zabbix.Version80, observed(tc.valid), `{"hostids":["7"]}`, tc.ambiguous)
			receipt, err := post.client.HostInterface().ReplaceVerified(t.Context(), keepPrimary(), []zabbix.HostInterfaceID{"41"})
			checkReplacementProtocolError(t, err, zabbix.InterfaceReplaceStageReadback, "host.get")
			if id, ok := receipt.HostReceipt.SingleID(); !ok || id != "7" || receipt.ObservedIDs() != nil {
				t.Fatal("ambiguous readback lost the acknowledgement or published unverified IDs")
			}
		})
	}
}

func TestReplaceVerifiedAmbiguousReceipt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name            string
		version         zabbix.Version
		method, receipt string
	}{
		{"duplicate interface list", zabbix.Version74, "hostinterface.replacehostinterfaces", `{"interfaceids":["42"],"interfaceids":["41"]}`},
		{"wrong interface", zabbix.Version74, "hostinterface.replacehostinterfaces", `{"interfaceids":["42"]}`},
		{"duplicate host list", zabbix.Version80, "host.update", `{"hostids":["8"],"HOSTIDS":["7"]}`},
		{"wrong host", zabbix.Version80, "host.update", `{"hostids":["8"]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rpc := replacementFixtureFor(t, tc.version, observed(primary), tc.receipt)
			r, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), keepPrimary(), []zabbix.HostInterfaceID{"41"})
			checkReplacementProtocolError(t, err, zabbix.InterfaceReplaceStageWrite, tc.method)
			if r.HostReceipt.IDs() != nil || r.InterfaceReceipt.IDs() != nil || r.ObservedIDs() != nil {
				t.Fatal("untrusted receipt was published")
			}
		})
	}
}

func checkReplacementProtocolError(t *testing.T, err error, stage zabbix.InterfaceReplaceStage, method string) {
	t.Helper()
	checkReplacementError(t, err, stage, nil)
	req, ok := errors.AsType[*zabbix.RequestError](err)
	if !ok || req.Kind != zabbix.ErrorKindProtocol || req.Method != method || strings.Contains(req.Error(), "private") ||
		errors.Is(err, zabbix.ErrWriteUnconfirmed) != (stage == zabbix.InterfaceReplaceStageWrite) {
		t.Fatalf("expected protocol error for %s during %s", method, stage)
	}
}

func TestReplaceVerifiedRejectsInvalidEffectiveInterfaces(t *testing.T) {
	t.Parallel()
	for _, version := range []zabbix.Version{zabbix.Version74, zabbix.Version80} {
		for _, tc := range []struct {
			name               string
			primary, secondary zabbix.HostInterfaceUpdateInput
		}{
			{name: "empty inherited DNS", primary: zabbix.HostInterfaceUpdateInput{UseIP: new(0)}},
			{name: "empty active IP", primary: zabbix.HostInterfaceUpdateInput{IP: new(" ")}},
			{name: "no default", primary: zabbix.HostInterfaceUpdateInput{Main: new(0)}},
			{name: "duplicate default", secondary: zabbix.HostInterfaceUpdateInput{Main: new(1)}},
		} {
			t.Run(string(version)+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				rpc := replacementFixtureFor(t, version, observed(primary, secondary))
				a, b := tc.primary, tc.secondary
				a.InterfaceID, b.InterfaceID = new(zabbix.HostInterfaceID("41")), new(zabbix.HostInterfaceID("42"))
				p := zabbix.HostInterfaceReplaceParams{HostID: "7", Interfaces: []zabbix.HostInterfaceUpdateInput{a, b}}
				_, err := rpc.client.HostInterface().ReplaceVerified(t.Context(), p, []zabbix.HostInterfaceID{"41", "42"})
				checkReplacementError(t, err, zabbix.InterfaceReplaceStagePreflight, nil)
			})
		}
	}
}
