package zabbix

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestReceiptOwnership(t *testing.T) {
	t.Parallel()
	c := queryFixtureClient(t, "hostgroup.create", `[{"name":"a"}]`, `{"groupids":["09007199254740993"]}`)
	ids, err := c.HostGroup().Create(t.Context(), HostGroupCreateParams{Name: "a"})
	if err != nil {
		t.Fatal(err)
	}
	ids.IDs()[0] = "overwritten"
	if got, ok := ids.SingleID(); !ok || got != "09007199254740993" || ids.Len() != 1 {
		t.Fatalf("unexpected receipt: %v", ids)
	}
	for _, r := range []IDReceipt[HostGroupID]{{}, {ids: []string{}}, {ids: []string{"1", "2"}}} {
		if id, ok := r.SingleID(); ok || id != "" {
			t.Error("non-single receipt yielded an ID")
		}
	}
	settings := queryFixtureClient(t, "authentication.update", `{"http_auth_enabled":0}`, `["http_auth_enabled"]`)
	fields, err := settings.Authentication().Update(t.Context(), AuthenticationUpdateParams{HTTPAuthEnabled: new(0)})
	if err != nil {
		t.Fatal(err)
	}
	fields.Fields()[0] = "overwritten"
	if fields.Len() != 1 || fields.Fields()[0] != "http_auth_enabled" {
		t.Fatalf("field receipt was mutated: %v", fields)
	}
}

func TestReceiptRejectsAmbiguousKey(t *testing.T) {
	t.Parallel()
	for _, result := range []string{`{"groupids":["1"],"groupids":["2"]}`, `{"Groupids":["1"],"groupids":["2"]}`} {
		c := queryFixtureClient(t, "hostgroup.create", `[{"name":"a"}]`, result)
		receipt, err := c.HostGroup().Create(t.Context(), HostGroupCreateParams{Name: "a"})
		if receipt.IDs() != nil {
			t.Fatal("ambiguous receipt published")
		}
		assertQueryError(t, err, "hostgroup.create", ErrorKindProtocol)
	}
}

func FuzzIDReceipt(f *testing.F) {
	for _, input := range []string{`{"eventids":[9007199254740993,"0002"]}`, `{"eventids":[null]}`, `{"eventids":[1e2]}`, `{"eventids":["1"],"eventids":[]}`} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input string) {
		raw, err := receiptField(json.RawMessage(input), "eventids")
		if err != nil {
			return
		}
		ids, err := decimalMutationIDs(raw)
		if err != nil || checkIDs(ids) != nil {
			return
		}
		r := IDReceipt[string]{ids}
		got := r.IDs()
		if !slices.Equal(got, ids) {
			t.Fatal("ID order changed")
		}
		got[0] = ""
		if r.IDs()[0] == "" {
			t.Fatal("mutated receipt")
		}
		for _, id := range ids {
			if canonicalID(id) == "" || strings.Trim(id, "0123456789") != "" {
				t.Fatal("nondecimal result")
			}
		}
	})
}
