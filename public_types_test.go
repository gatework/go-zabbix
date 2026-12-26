package zabbix

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

func TestPublicTypeBoundaries(t *testing.T) {
	t.Parallel()
	const path = "testdata/compilefail/contract.go"
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "build", "./testdata/compilefail")
	out, err := cmd.CombinedOutput()
	if _, ok := errors.AsType[*exec.ExitError](err); !ok {
		t.Fatalf("expected compiler diagnostics, got %v", err)
	}
	for i, line := range bytes.Split(source, []byte("\n")) {
		if bytes.Contains(line, []byte("// reject")) && !bytes.Contains(out, fmt.Appendf(nil, "contract.go:%d:", i+1)) {
			t.Errorf("no type error on line %d:\n%s", i+1, out)
		}
	}
}

func TestSelectionAndFilterOwnership(t *testing.T) {
	t.Parallel()
	names := []string{"hostid", "name"}
	ids := []HostID{"1", "9007199254740993"}
	p := HostGetParams{
		Output: Fields(names...), SelectItems: Fields(), SelectInterfaces: Count(),
		Search: Search{"name": Texts(names...)},
		Filter: Filter{"hostid": Values(ids...), "status": Values[uint8](0, 1), "flags": Scalar(0)},
	}
	names[0] = "changed"
	ids[0] = "2"
	assertQueryJSON(t, mustWriteJSON(t, p), []byte(`{"output":["hostid","name"],"selectItems":[],"selectInterfaces":"count","filter":{"hostid":["1","9007199254740993"],"status":[0,1],"flags":0},"search":{"name":["hostid","name"]}}`))
	assertQueryJSON(t, mustWriteJSON(t, HostGetParams{}), []byte(`{}`))
	assertQueryJSON(t, mustWriteJSON(t, HostGetParams{HostIDs: []HostID{}, Output: Fields(), Filter: Filter{}, Search: Search{}}), []byte(`{"hostids":[],"output":[],"filter":{},"search":{}}`))
	for _, params := range []any{UserGetParams{GetAccess: new(false)}, UserCountParams{GetAccess: new(false)}} {
		assertQueryJSON(t, mustWriteJSON(t, params), []byte(`{"getAccess":false}`))
	}
}

func TestLosslessProjections(t *testing.T) {
	t.Parallel()
	const row = `{"relatedObject":{"extra":9007199254740993},"tags":[]}`
	var event Event
	if err := json.Unmarshal([]byte(row), &event); err != nil {
		t.Fatal(err)
	}
	if !event.RelatedObject.Present || event.RelatedObject.Value == nil || string((*event.RelatedObject.Value)["extra"]) != "9007199254740993" {
		t.Fatal("dynamic number lost precision")
	}
	var host Host
	const selected = `{"tags":[],"macros":[],"interfaces":[]}`
	if err := json.Unmarshal([]byte(selected), &host); err != nil {
		t.Fatal(err)
	}
	assertQueryJSON(t, mustWriteJSON(t, host), []byte(selected))
}

func TestInvalidQueriesAndSettingsStayLocal(t *testing.T) {
	t.Parallel()
	c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if _, ok := errors.AsType[ValidationError](err); !ok {
			t.Errorf("expected local validation error, got %v", err)
		}
	}
	_, err := c.Host().Get(ctx, HostGetParams{HostIDs: []HostID{"1", "x"}})
	check(err)
	_, err = c.Host().Get(ctx, HostGetParams{SelectItems: (*Selection)(nil)})
	check(err)
	_, err = c.Host().GetMap(ctx, HostGetParams{SelectInterfaces: (*CountSelection)(nil)})
	check(err)
	_, err = c.Event().GetMap(ctx, EventGetParams{EventIDs: []EventID{"0"}})
	check(err)
	_, err = c.Item().Count(ctx, ItemCountParams{ItemIDs: []ItemID{""}})
	check(err)
	_, err = c.Event().Count(ctx, EventCountParams{Source: new(EventSource(99))})
	check(err)
	_, err = c.History().Get(ctx, HistoryGetParams{TimeFrom: new(int64(20)), TimeTill: new(int64(10))})
	check(err)
	_, err = c.Settings().Update(ctx, SettingsUpdateParams{SearchLimit: new(-1)})
	check(err)
	_, err = c.Authentication().Update(ctx, AuthenticationUpdateParams{PasswdMinLength: new(71)})
	check(err)
	_, err = c.Housekeeping().Update(ctx, HousekeepingUpdateParams{HKTrendsGlobal: new(2)})
	check(err)
	check(c.Autoregistration().Update(ctx, AutoregistrationUpdateParams{TLSAccept: new(4)}))
	check(c.Autoregistration().Update(ctx, AutoregistrationUpdateParams{TLSPSK: new("invalid")}))
	_, err = c.Module().Update(ctx, ModuleUpdateParams{ModuleID: "1", Status: new(4)})
	check(err)
	_, err = c.Event().TriggerItems(ctx, "0")
	check(err)
	_, err = c.ItemPrototype().GetByHostGroups(ctx, []HostGroupID{"0"})
	check(err)
	if len(*requests) != 0 {
		t.Fatalf("invalid input made %d requests", len(*requests))
	}
}

func TestHistoryTarget(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage("9007199254740993")
	p := HistoryPushParams{Target: ByHostKey("host", "key"), Value: raw, Clock: new(int64(0)), NS: new(0)}
	got := mustWriteJSON(t, p)
	if !bytes.Contains(got, raw) {
		t.Fatal("lost sample precision")
	}
	assertQueryJSON(t, got, []byte(`{"host":"host","key":"key","value":9007199254740993,"clock":0,"ns":0}`))
	c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	for _, bad := range []HistoryPushParams{
		{Value: raw}, {Target: ByItemID("0"), Value: raw}, {Target: ByHostKey("host", ""), Value: raw},
		{Target: ByItemID("1"), Value: json.RawMessage("{")}, {Target: ByItemID("1"), Value: raw, NS: new(0)},
	} {
		_, err := c.History().Push(t.Context(), p, bad)
		assertQueryError(t, err, "history.push", ErrorKindInvalidParams)
	}
	if len(*requests) != 0 {
		t.Error("invalid sample reached server")
	}
}

func TestGlobalMacroMapIdentity(t *testing.T) {
	t.Parallel()
	for _, v := range []Version{Version74, Version80} {
		c := versionedQueryFixture(t, v, "usermacro.get", `{"globalmacro":true,"preservekeys":true}`, `{"4":{},"4":{}}`)
		rows, err := c.UserMacro().GetGlobalMap(t.Context(), GlobalMacroGetParams{})
		if rows != nil {
			t.Fatal("ambiguous global macros returned")
		}
		checkRemoteFailure(t, err, "usermacro.get")
	}
}
