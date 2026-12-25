package zabbix

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"regexp"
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
	for _, r := range []IDReceipt{{}, {ids: []string{}}, {ids: []string{"1", "2"}}} {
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

// Keep the versioned mutation matrix independent of the Go implementations.
// Check every documented operation, including non-variadic object methods.
func TestMutationMatrixSignatures(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("docs/api-7.4-mutations.md")
	if err != nil {
		t.Fatal(err)
	}
	row := regexp.MustCompile("(?m)^\\| \\[`([a-z.]+)`[^|]+\\| \\[`(\\w+)\\.(\\w+)`[^|]+\\| `([^`]+)` \\| ([^|]+) \\|$")
	seen := make(map[string]bool)
	for _, parts := range row.FindAllStringSubmatch(string(data), -1) {
		name := parts[1]
		if seen[name] {
			t.Fatalf("duplicate matrix entry %s", name)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			namespace, ok := reflect.TypeFor[*Client]().MethodByName(parts[2])
			if !ok || namespace.Type.NumIn() != 1 || namespace.Type.NumOut() != 1 || namespace.Type.Out(0).Name() != parts[2]+"API" {
				t.Fatalf("invalid namespace %s", parts[2])
			}
			method, ok := namespace.Type.Out(0).MethodByName(parts[3])
			if !ok || method.Type.NumIn() != 3 || method.Type.In(1) != reflect.TypeFor[context.Context]() {
				t.Fatalf("invalid method %s", name)
			}
			typ := method.Type
			input := typ.In(2).Name()
			if typ.IsVariadic() {
				input = "..." + typ.In(2).Elem().Name()
			}
			if input != parts[4] {
				t.Fatalf("input %s, want %s", input, parts[4])
			}
			if typ.NumOut() == 0 || typ.Out(typ.NumOut()-1) != reflect.TypeFor[error]() {
				t.Fatal("missing error return")
			}
			if name == "autoregistration.update" {
				if typ.NumOut() != 1 {
					t.Fatal("boolean success must only return error")
				}
				return
			}
			want := reflect.TypeFor[IDReceipt]()
			if strings.Contains(parts[5], "field names") {
				want = reflect.TypeFor[FieldReceipt]()
			}
			if typ.NumOut() != 2 || typ.Out(0) != want {
				t.Fatalf("unexpected return signature: %v", typ)
			}
		})
	}
	if len(seen) != 132 {
		t.Fatalf("matched %d matrix entries, want 132", len(seen))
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
		r := IDReceipt{ids}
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
