package zabbix

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestVersionSelection(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		release string
		want    Version
	}{{"7.4.16", Version74}, {"8.0.1", Version80}, {"7.40.1", ""}, {"8.0", ""}, {"8.0.1-rc1", ""}, {"9.0.1 secret", ""}} {
		t.Run(tt.release, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req rpcRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					return
				}
				if req.Method != "apiinfo.version" || r.Header.Get("Authorization") != "" {
					t.Error("expected an anonymous probe")
				}
				calls.Add(1)
				fmt.Fprintf(w, `{"jsonrpc":"2.0","result":%q,"id":%d}`, tt.release, req.ID)
			}))
			defer server.Close()
			c, err := New(server.URL, tt.want)
			if tt.want == "" && !errors.Is(err, ErrUnsupportedVersion) || tt.want != "" && (err != nil || c.Version() != tt.want) {
				t.Fatalf("New: %v", err)
			}
			c.CloseIdleConnections()
			if calls.Load() != 0 {
				t.Fatal("New made an RPC")
			}
			c, err = Dial(t.Context(), server.URL, WithAPIToken("private"))
			defer c.CloseIdleConnections()
			if calls.Load() != 1 || c.Version() != tt.want {
				t.Fatal("expected one version probe")
			}
			if tt.want == "" {
				if !errors.Is(err, ErrUnsupportedVersion) || strings.Contains(err.Error(), "secret") || c != nil {
					t.Fatal("unknown version must fail closed")
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCompatibilityBeforeRPC(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":[]}`)
	}))
	defer server.Close()
	c74, err := New(server.URL, Version74)
	if err != nil {
		t.Fatal(err)
	}
	defer c74.CloseIdleConnections()
	c80, err := New(server.URL, Version80)
	if err != nil {
		t.Fatal(err)
	}
	defer c80.CloseIdleConnections()
	ctx := t.Context()
	check := func(err, kind error, field string) {
		t.Helper()
		cause, ok := errors.AsType[*CompatibilityError](err)
		if !ok || !errors.Is(err, kind) || cause.Parameter != field || strings.Contains(err.Error(), "secret") {
			t.Fatalf("wrong compatibility result: %v", err)
		}
	}
	_, err = c74.APMLog().Get(ctx, APMLogGetParams{})
	check(err, ErrUnsupportedMethod, "")
	_, err = c80.HostInterface().Delete(ctx, "1")
	check(err, ErrUnsupportedMethod, "")
	_, err = c80.Host().MassUpdate(ctx, HostMassUpdateParams{Hosts: []HostRef{{HostID: "1"}}})
	check(err, ErrUnsupportedMethod, "")
	_, err = c74.Item().Get(ctx, ItemGetParams{SelectInheritedTags: Fields()})
	check(err, ErrUnsupportedParameter, "selectInheritedTags")
	_, err = c74.Item().Get(ctx, ItemGetParams{InheritedTags: new(false)})
	check(err, ErrUnsupportedParameter, "inheritedTags")
	_, err = c74.Item().Get(ctx, ItemGetParams{Output: Fields("query")})
	check(err, ErrUnsupportedParameter, "output.query")
	_, err = c74.Host().Get(ctx, HostGetParams{SelectItems: Fields("query")})
	check(err, ErrUnsupportedParameter, "selectItems.query")
	_, err = c74.Item().Get(ctx, ItemGetParams{Filter: Filter{"value_type": Values("3", "6")}})
	check(err, ErrUnsupportedParameter, "filter.value_type")
	_, err = c74.Item().Count(ctx, ItemCountParams{Filter: Filter{"type": Scalar(ItemTypeTelemetryQuery)}})
	check(err, ErrUnsupportedParameter, "filter.type")
	_, err = c74.History().Get(ctx, HistoryGetParams{History: new(ItemValueTypeJSON)})
	check(err, ErrUnsupportedParameter, "history")
	_, err = c74.History().Get(ctx, HistoryGetParams{History: new(ItemValueTypeBinary), MaxValueSize: new(FullHistoryValue)})
	check(err, ErrUnsupportedParameter, "maxValueSize")
	_, err = c74.HostInterface().ReplaceHostInterfaces(ctx, HostInterfaceReplaceParams{
		HostID: "1", Interfaces: []HostInterfaceUpdateInput{{InterfaceID: new(HostInterfaceID("2")), Details: &SNMPInterfaceUpdateInput{Retries: new("3")}}},
	})
	check(err, ErrUnsupportedParameter, "details.retries")
	_, err = c74.Configuration().ImportWithReport(ctx, ConfigurationImportParams{Format: "json", Source: "secret"})
	check(err, ErrUnsupportedParameter, "returnMissingObjects")
	_, err = c74.Role().Update(ctx, RoleUpdateParams{RoleID: "1", Rules: &RoleRulesInput{DevicesActions: []RoleActionInput{}}})
	check(err, ErrUnsupportedParameter, "rules.devices.actions")
	_, err = c74.Settings().Update(ctx, SettingsUpdateParams{APMGlobalDB: &APMDatabaseInput{Password: new("secret")}})
	check(err, ErrUnsupportedParameter, "apm_global_db")
	if calls.Load() != 0 {
		t.Fatal("incompatible call reached server")
	}
	if err := c74.Call(ctx, "apmlog.get", nil, nil); err != nil || calls.Load() != 1 {
		t.Fatalf("raw call: %v", err)
	}
}

func TestHistorySizeAndPartialPush(t *testing.T) {
	t.Parallel()
	var index atomic.Int32
	want := []string{"", "null", "1", "134217728"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string          `json:"method"`
			ID     int             `json:"id"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		response := `[{"itemid":"42","clock":"1","ns":"0","value":"{\"n\":9007199254740993}"}]`
		switch req.Method {
		case "history.get":
			var args map[string]json.RawMessage
			if err := json.Unmarshal(req.Params, &args); err != nil {
				t.Error(err)
				return
			}
			i := int(index.Add(1) - 1)
			if i >= len(want) || string(args["maxValueSize"]) != want[i] || string(args["history"]) != "6" {
				t.Errorf("history request %d", i)
			}
		case "history.push":
			response = `{"response":"success","data":[{"itemid":9007199254740993},{"error":"unavailable"}]}`
		default:
			t.Error("unexpected RPC")
		}
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":%s}`, req.ID, response)
	}))
	defer server.Close()
	c, err := New(server.URL, Version80)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseIdleConnections()
	for _, size := range []*HistoryValueSize{nil, new(FullHistoryValue), new(HistoryValueSize(1)), new(HistoryValueSize(128 << 20))} {
		rows, err := c.History().Get(t.Context(), HistoryGetParams{History: new(ItemValueTypeJSON), MaxValueSize: size})
		if err != nil || len(rows) != 1 || rows[0].Value != `{"n":9007199254740993}` {
			t.Fatalf("history: %v", err)
		}
	}
	for _, size := range []HistoryValueSize{0, -2, 128<<20 + 1} {
		_, err := c.History().Get(t.Context(), HistoryGetParams{History: new(ItemValueTypeBinary), MaxValueSize: &size})
		assertQueryError(t, err, "history.get", ErrorKindInvalidParams)
	}
	_, err = c.History().Get(t.Context(), HistoryGetParams{History: new(ItemValueTypeFloat), MaxValueSize: new(FullHistoryValue)})
	assertQueryError(t, err, "history.get", ErrorKindInvalidParams)
	pushed, err := c.History().Push(t.Context(), HistoryPushParams{Target: ByItemID("9007199254740993"), Value: json.RawMessage("0")}, HistoryPushParams{Target: ByHostKey("router", "in"), Value: json.RawMessage("1")})
	if err != nil || !slices.Equal(pushed, []HistoryPushResult{{ItemID: "9007199254740993"}, {Error: "unavailable"}}) {
		t.Fatalf("partial result: %v", err)
	}
}
