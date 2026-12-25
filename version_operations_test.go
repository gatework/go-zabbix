package zabbix

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestAnonymousIdentityQueries(t *testing.T) {
	t.Parallel()
	const uuid = "019fb1f9-22bd-74ea-bc03-51efb8b76aba"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		if r.Header.Get("Authorization") != "" {
			t.Error("anonymous operation sent existing credentials")
		}
		switch req.Method {
		case "serverinfo.get":
			writeRPCResult(w, req.ID, map[string]any{"serverid": uuid, "lastaccess": 100})
		case "user.checkauthentication":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"userid":"42","mfaid":9007199254740993}}`, req.ID)
		default:
			t.Errorf("unexpected call %s", req.Method)
		}
	}))
	defer server.Close()
	c, err := New(server.URL, Version80, WithAPIToken("existing"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseIdleConnections()
	info, err := c.ServerInfo().Get(t.Context(), ServerInfoGetParams{ServerID: uuid})
	if err != nil || info.ServerID != uuid || info.LastAccess != 100 {
		t.Fatalf("server identity: %v", err)
	}
	user, err := c.User().CheckAuthentication(t.Context(), UserCheckAuthenticationParams{Token: "different"})
	if err != nil || user.UserID != "42" || user.MFAID != "9007199254740993" || c.credentials.token != "existing" {
		t.Fatalf("user identity: %v", err)
	}
	if err = json.Unmarshal([]byte(`{"userid":"10","mfaid":1.5}`), user); err == nil || user.UserID != "42" {
		t.Fatal("session decode must be atomic")
	}
}

func TestDeviceOffboardReceipt(t *testing.T) {
	t.Parallel()
	const id = "019d0106-5eef-7154-a159-bb29e35d38e5"
	const params = `{"uuid":"` + id + `","force":false}`
	const method = "device.offboard"
	p := DeviceOffboardParams{UUID: id, Force: new(false)}
	c := versionedQueryFixture(t, Version80, method, params, `{"uuid":"`+id+`"}`)
	if err := c.Device().Offboard(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	c = versionedQueryFixture(t, Version80, method, params, `{"uuid":"other"}`)
	assertQueryError(t, c.Device().Offboard(t.Context(), p), method, ErrorKindProtocol)
}

func TestUserActionReceipts(t *testing.T) {
	t.Parallel()
	const ids = `["1","2"]`
	for _, method := range []string{"user.unblock", "user.resettotp"} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			c := queryFixtureClient(t, method, ids, `{"userids":["2","1"]}`)
			fn := c.User().Unblock
			if method == "user.resettotp" {
				fn = c.User().ResetTOTP
			}
			got, err := fn(t.Context(), "1", "2")
			if err != nil || !slices.Equal(got.IDs(), []string{"2", "1"}) {
				t.Fatalf("action receipt: %v", err)
			}
		})
	}
	for _, output := range []string{`[]`, `["1"]`, `["1","2"]`} {
		c := queryFixtureClient(t, "user.provision", ids, `{"userids":`+output+`}`)
		got, err := c.User().Provision(t.Context(), "1", "2")
		encoded, marshalErr := json.Marshal(got.IDs())
		if err != nil || marshalErr != nil || string(encoded) != output {
			t.Errorf("provisioned subset %s: %v", output, err)
		}
	}
	for _, output := range []string{`["1","1"]`, `["3"]`} {
		c := queryFixtureClient(t, "user.provision", ids, `{"userids":`+output+`}`)
		_, err := c.User().Provision(t.Context(), "1", "2")
		assertQueryError(t, err, "user.provision", ErrorKindProtocol)
	}
}

func TestAPMQueries(t *testing.T) {
	t.Parallel()
	c := versionedQueryFixture(t, Version80, "apmtrace.get", `{"time_from":0,"time_till":1,"output":["timestamp","resource_attributes","span_count"]}`,
		`[{"timestamp":9007199254740993,"resource_attributes":[],"span_count":"4"}]`)
	traces, err := c.APMTrace().Get(t.Context(), APMTraceGetParams{
		TimeFrom: new(int64(0)), TimeTill: new(int64(1)), Output: []string{"timestamp", "resource_attributes", "span_count"},
	})
	if err != nil || len(traces) != 1 || traces[0].Timestamp.String() != "9007199254740993" || traces[0].ResourceAttributes == nil || traces[0].SpanCount.String() != "4" {
		t.Fatalf("unexpected APM values: %v", err)
	}
	_, err = c.APMLog().Count(t.Context(), APMLogCountParams{})
	if _, ok := errors.AsType[ValidationError](err); !ok {
		t.Fatalf("missing APM time range: %v", err)
	}
	c = versionedQueryFixture(t, Version80, "apmmetric.get", `{"time_from":1,"time_till":2,"types":[0],"countOutput":true}`, `"2"`)
	count, err := c.APMMetric().Count(t.Context(), APMMetricCountParams{TimeFrom: new(int64(1)), TimeTill: new(int64(2)), Types: []int{0}})
	if err != nil || count != 2 {
		t.Fatalf("metric count: %v", err)
	}
}
