package zabbix

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestTypedDomainInputs(t *testing.T) {
	t.Parallel()
	if !ItemValueTypeFloat.Valid() || !SeverityNotClassified.Valid() || !MonitoredByServer.Valid() || !InterfaceTypeSNMP.Valid() || !SNMPVersion2c.Valid() || !(AckActionAcknowledge | AckActionAddMessage).Valid() {
		t.Fatal("valid domain value rejected")
	}
	if ItemValueType(7).Valid() || Severity(-1).Valid() || MonitoredBy(3).Valid() || InterfaceTypeUnset.Valid() || SNMPVersionUnset.Valid() || (AckActionSuppress | AckActionUnsuppress).Valid() {
		t.Fatal("invalid domain value accepted")
	}
	for _, p := range []writeParams{
		HostCreateParams{Host: "a", Groups: []HostGroupRef{{GroupID: "1"}}, Monitoring: MonitorByProxy("0")},
		HostCreateParams{Host: "a", Groups: []HostGroupRef{{GroupID: "1"}}, Monitoring: MonitorByProxyGroup("-2")},
		HostUpdateParams{HostID: "1", Monitoring: RetargetProxy("invalid")}, HostUpdateParams{HostID: "1", Monitoring: KeepCollector(MonitoredBy(9))},
		ItemCreateParams{HostID: "1", Name: "a", Key: "demo", Type: 2, ValueType: 7},
		ItemPrototypeUpdateParams{ItemID: "1", ValueType: new(ItemValueType(-1))}, TriggerUpdateParams{TriggerID: "1", Priority: new(Severity(6))},
		HostInterfaceUpdateParams{InterfaceID: "1", UseIP: new(3)}, HostInterfaceUpdateInput{InterfaceID: new(HostInterfaceID("7")), Main: new(7)},
		ModuleUpdateParams{ModuleID: "1", Config: json.RawMessage("null")},
	} {
		if _, ok := errors.AsType[ValidationError](p.validate()); !ok {
			t.Errorf("%T: missing validation error", p)
		}
	}
	c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	_, err := c.Event().Count(t.Context(), EventCountParams{Severities: []Severity{6}})
	assertQueryError(t, err, "event.get", ErrorKindInvalidParams)
	_, err = c.Problem().Get(t.Context(), ProblemGetParams{Severities: []Severity{-1}})
	assertQueryError(t, err, "problem.get", ErrorKindInvalidParams)
	_, err = c.History().Get(t.Context(), HistoryGetParams{History: new(ItemValueType(6))})
	assertQueryError(t, err, "history.get", ErrorKindInvalidParams)
	if len(*requests) != 0 {
		t.Fatal("invalid domain values reached transport")
	}
}

func TestMediaRecipients(t *testing.T) {
	t.Parallel()
	for _, input := range []string{`""`, `"on-call"`, `[]`, `["one"]`, `["one","two"]`} {
		var media Media
		if err := json.Unmarshal([]byte(`{"sendto":`+input+"}"), &media); err != nil {
			t.Fatal(err)
		}
		if media.SendTo.IsList() != strings.HasPrefix(input, "[") {
			t.Fatal("lost recipient form")
		}
		p := UserMediaInput{MediaTypeID: "1", SendTo: media.SendTo}
		if err := p.validate(); err != nil {
			t.Fatal(err)
		}
		if got := string(writeJSON(t, p)["sendto"]); got != input {
			t.Errorf("got %s, want %s", got, input)
		}
	}
	original := []string{"a"}
	r := RecipientList(original)
	original[0] = "replacement"
	r.Values()[0] = "other"
	for _, bad := range []string{`null`, `42`, `["x",null]`, `[1]`, `{}`} {
		if err := json.Unmarshal([]byte(bad), &r); err == nil || !slices.Equal(r.Values(), []string{"a"}) {
			t.Errorf("non-atomic decode of %s", bad)
		}
	}
	if got := string(mustWriteJSON(t, Media{})); got != "{}" {
		t.Fatal("unselected recipients were emitted", got)
	}
}

func TestTaskRequests(t *testing.T) {
	t.Parallel()
	c := queryFixtureClient(t, "task.create", `[{"type":1,"proxyid":"17","request":{"valuecache":{"stats":[],"top":{"request.values":0}}}},{"type":2,"request":{"proxyids":["12"]}},{"type":6,"request":{"itemid":"9007199254740993"}}]`, `{"taskids":["8","9","9"]}`)
	receipt, err := c.Task().Create(t.Context(),
		TaskCreateParams{ProxyID: new(ProxyID("17")), Request: DiagnosticRequest{ValueCache: &DiagnosticSection{Stats: []string{}, Top: map[string]int32{"request.values": 0}}}},
		TaskCreateParams{Request: &RefreshProxyRequest{ProxyIDs: []ProxyID{"12"}}},
		TaskCreateParams{Request: CheckNowRequest{ItemID: "9007199254740993"}},
	)
	if err != nil || !slices.Equal(receipt.IDs(), []TaskID{"8", "9", "9"}) {
		t.Fatal(receipt, err)
	}
	for _, p := range []TaskCreateParams{
		{}, {Request: (*DiagnosticRequest)(nil)}, {Request: (*CheckNowRequest)(nil)}, {Request: (*RefreshProxyRequest)(nil)},
		{Request: CheckNowRequest{}}, {Request: &CheckNowRequest{ItemID: "42"}, ProxyID: new(ProxyID("1"))},
		{Request: RefreshProxyRequest{ProxyIDs: []ProxyID{"1", "01"}}}, {Request: RefreshProxyRequest{}},
		{Request: DiagnosticRequest{Alerting: &DiagnosticSection{Stats: []string{"items"}}}},
		{Request: DiagnosticRequest{Preprocessing: &DiagnosticSection{Top: map[string]int32{"unknown": 1}}}},
	} {
		if _, err := json.Marshal(p); err == nil {
			t.Errorf("invalid task request accepted: %T", p.Request)
		}
	}
}
