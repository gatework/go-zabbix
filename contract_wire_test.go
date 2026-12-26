package zabbix

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Exercise the public method, not just its Go tags. Alternate result shapes
// must select the right RPC, set exactly the corresponding switches and make
// one request. Populated response fixtures check field values separately.
func TestQueryWireMatrix(t *testing.T) {
	t.Parallel()
	queries := readMatrix(t, "queries")
	for method, contract := range readMatrix(t, "methods") {
		namespace, action, _ := strings.Cut(contract[1], ".")
		if action != "Get" {
			continue
		}
		arguments := strings.Split(contract[2], ",")
		for _, version := range []Version{Version74, Version80} {
			if !version.Supports(method) {
				continue
			}
			for op, flag := range map[string]string{"Get": "", "Count": "countOutput", "GetMap": "preservekeys"} {
				if flag != "" && !slices.Contains(arguments, flag) {
					continue
				}
				t.Run(string(version)+"/"+method+"/"+op, func(t *testing.T) {
					t.Parallel()
					testQueryShape(t, version, namespace, method, op, queries[method][0])
				})
			}
		}
	}
}

func testQueryShape(t *testing.T, version Version, namespace, method, op, keyField string) {
	t.Helper()
	var calls int
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		calls++
		var req rpcRequest
		if err := jsonDecodeRequest(r, &req); err != nil {
			t.Fatal(err)
		}
		params, ok := req.Params.(map[string]any)
		if req.Method != method || !ok {
			t.Fatalf("expected %s query", method)
		}
		for key, want := range map[string]bool{"preservekeys": op == "GetMap", "countOutput": op == "Count"} {
			value, present := params[key]
			if present != want || present && value != true {
				t.Errorf("unexpected %s switch", key)
			}
		}
		result := `[{}]`
		switch {
		case op == "GetMap" && calls == 2:
			result = `{"11":{},"11":{}}`
		case op == "GetMap" && calls == 3:
			result = `{"11":{"` + keyField + `":"12"}}`
		case op == "GetMap":
			result = `{"11":{}}`
		case op == "Count":
			result = `"0"`
		case method == "serverinfo.get":
			result = `{"serverid":"example"}`
		case method == "autoregistration.get" || method == "authentication.get" || method == "settings.get" || method == "housekeeping.get":
			result = `{}`
		}
		w := httptest.NewRecorder()
		writeRPCResult(w, req.ID, json.RawMessage(result))
		return w.Result(), nil
	})
	client, err := New("https://example.invalid", version, WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatal(err)
	}
	service := reflect.ValueOf(client).MethodByName(namespace).Call(nil)[0]
	fn := service.MethodByName(op)
	if !fn.IsValid() {
		t.Fatalf("missing %s.%s", namespace, op)
	}
	args := []reflect.Value{reflect.ValueOf(t.Context())}
	if fn.Type().NumIn() == 2 {
		p := reflect.New(fn.Type().In(1)).Elem()
		switch {
		case strings.HasPrefix(method, "apm"):
			p.FieldByName("TimeFrom").Set(reflect.ValueOf(new(int64(10))))
			p.FieldByName("TimeTill").Set(reflect.ValueOf(new(int64(20))))
		case method == "serverinfo.get":
			p.FieldByName("ServerID").SetString("example")
		case method == "hostdashboard.get":
			p.FieldByName("HostIDs").Set(reflect.ValueOf([]HostID{"1"}))
		}
		args = append(args, p)
	}
	res := fn.Call(args)
	if !res[1].IsNil() || calls != 1 {
		t.Fatalf("%d calls, error %v", calls, res[1].Interface())
	}
	switch op {
	case "GetMap":
		if res[0].Len() != 1 || !res[0].MapIndex(reflect.ValueOf("11").Convert(res[0].Type().Key())).IsValid() {
			t.Fatal("missing keyed row")
		}
		for i, problem := range []string{"duplicate result key", "key and row mismatch"} {
			bad := fn.Call(args)
			e, ok := reflect.TypeAssert[error](bad[1])
			if !ok || !bad[0].IsNil() || calls != i+2 {
				t.Fatalf("invalid response accepted for %s", problem)
			}
			assertQueryError(t, e, method, ErrorKindProtocol)
		}
	case "Count":
		if res[0].Uint() != 0 {
			t.Error("expected zero count")
		}
	case "Get":
		if res[0].IsNil() || res[0].Kind() == reflect.Slice && res[0].Len() != 1 {
			t.Error("missing object")
		}
	}
}

func TestIncidentFields(t *testing.T) {
	t.Parallel()
	const row = `{"eventid":"7","flags":"1","cep_ruleid":"9007199254740993","acknowledges":[{"details":"resolved","cep_ruleid":"11"}],"suppression_data":[{"cep_ruleid":"17"}]}`
	const params = `{"output":["eventid","flags","cep_ruleid"],"selectAcknowledges":["details","cep_ruleid"],"selectSuppressionData":["cep_ruleid"]}`
	fields := []string{"eventid", "flags", "cep_ruleid"}
	acks, suppress := []string{"details", "cep_ruleid"}, []string{"cep_ruleid"}
	check := func(id CEPRuleID, flags string, updates []EventUpdate, suppression []SuppressionData) {
		t.Helper()
		if id != "9007199254740993" || flags != "1" || len(updates) != 1 || updates[0].Details != "resolved" || updates[0].CEPRuleID != "11" || len(suppression) != 1 || suppression[0].CEPRuleID != "17" {
			t.Error("missing CEP provenance")
		}
	}
	c := versionedQueryFixture(t, Version80, "event.get", params, "["+row+"]")
	events, err := c.Event().Get(t.Context(), EventGetParams{Output: Fields(fields...), SelectAcknowledges: Fields(acks...), SelectSuppressionData: Fields(suppress...)})
	if err != nil || len(events) != 1 {
		t.Fatalf("event lookup: %v", err)
	}
	e := events[0]
	check(e.CEPRuleID, e.Flags, e.Acknowledges.Items, e.SuppressionData)
	c = versionedQueryFixture(t, Version80, "problem.get", params, "["+row+"]")
	problems, err := c.Problem().Get(t.Context(), ProblemGetParams{Output: Fields(fields...), SelectAcknowledges: Fields(acks...), SelectSuppressionData: Fields(suppress...)})
	if err != nil || len(problems) != 1 {
		t.Fatalf("problem lookup: %v", err)
	}
	p := problems[0]
	check(p.CEPRuleID, p.Flags, p.Acknowledges.Items, p.SuppressionData)
}
