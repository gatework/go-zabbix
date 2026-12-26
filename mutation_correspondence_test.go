package zabbix

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestMutationResponseCorrespondsToRequest(t *testing.T) {
	for _, operation := range []string{"create", "update", "delete"} {
		for _, tc := range []struct {
			name, result string
			valid        bool
		}{
			{"missing", `["1"]`, false},
			{"extra", `["1","2","3"]`, false},
			{"duplicate", `["1","01"]`, false},
			{"unrelated", `["8","9"]`, operation == "create"},
			{"reordered canonical ids", `["2","001"]`, true},
		} {
			t.Run(operation+"/"+tc.name, func(t *testing.T) {
				c := responseServer(t, func(req rpcRequest) string {
					return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"groupids":%s}}`, req.ID, tc.result)
				})
				var ids IDReceipt[HostGroupID]
				var err error
				switch operation {
				case "create":
					ids, err = c.HostGroup().Create(t.Context(), HostGroupCreateParams{Name: "a"}, HostGroupCreateParams{Name: "b"})
				case "update":
					ids, err = c.HostGroup().Update(t.Context(), HostGroupUpdateParams{GroupID: "1"}, HostGroupUpdateParams{GroupID: "2"})
				case "delete":
					ids, err = c.HostGroup().Delete(t.Context(), "1", "2")
				}
				if tc.valid {
					if err != nil || ids.Len() != 2 {
						t.Fatalf("valid response rejected: ids=%v err=%v", ids, err)
					}
					return
				}
				var requestErr *RequestError
				if ids.IDs() != nil || !errors.As(err, &requestErr) || requestErr.Kind != ErrorKindProtocol {
					t.Fatalf("mismatched response accepted: ids=%v err=%v", ids, err)
				}
			})
		}
	}
}

func TestMutationPreservesLegitimateRepeatedIDs(t *testing.T) {
	for _, method := range []string{"task.create", "hostinterface.update", "hostinterface.delete", "event.acknowledge"} {
		t.Run(method, func(t *testing.T) {
			key := "interfaceids"
			if method == "task.create" {
				key = "taskids"
			}
			if method == "event.acknowledge" {
				key = "eventids"
			}
			c := responseServer(t, func(req rpcRequest) string {
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"%s":["001","1"]}}`, req.ID, key)
			})
			var ids IDReceipt[string]
			var err error
			switch method {
			case "task.create":
				p := TaskCreateParams{Request: CheckNowRequest{ItemID: "42"}}
				ids, err = untypedReceipt(c.Task().Create(t.Context(), p, p))
			case "hostinterface.update":
				p := HostInterfaceUpdateParams{InterfaceID: "1"}
				ids, err = untypedReceipt(c.HostInterface().Update(t.Context(), p, p))
			case "hostinterface.delete":
				ids, err = untypedReceipt(c.HostInterface().Delete(t.Context(), "1", "1"))
			case "event.acknowledge":
				ids, err = untypedReceipt(c.Event().Acknowledge(t.Context(), EventAcknowledgeParams{EventIDs: []EventID{"001", "1", "1"}}))
			}
			if err != nil || !slices.Equal(ids.IDs(), []string{"001", "1"}) {
				t.Fatalf("legitimate repeated IDs = %v, error = %v", ids, err)
			}
		})
	}
}

func TestNumericMutationIDContracts(t *testing.T) {
	for _, method := range []string{"mfa.delete", "hostinterface.massremove"} {
		for _, result := range []string{`[9007199254740993]`, `["9007199254740993"]`, `[null]`, `[1.5]`, `[1e2]`, `[0]`} {
			t.Run(method+"/"+result, func(t *testing.T) {
				key := "mfaids"
				if method == "hostinterface.massremove" {
					key = "interfaceids"
				}
				c := responseServer(t, func(req rpcRequest) string {
					return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"%s":%s}}`, req.ID, key, result)
				})
				var ids IDReceipt[string]
				var err error
				if method == "mfa.delete" {
					ids, err = untypedReceipt(c.MFA().Delete(t.Context(), "9007199254740993"))
				} else {
					ids, err = untypedReceipt(c.HostInterface().MassRemove(t.Context(), HostInterfaceMassRemoveParams{
						HostIDs: []HostID{"1"}, Interfaces: []HostInterfaceMatchInput{{IP: "192.0.2.1", Port: "10050"}},
					}))
				}
				valid := result == `[9007199254740993]` || result == `["9007199254740993"]`
				if valid && (err != nil || !slices.Equal(ids.IDs(), []string{"9007199254740993"})) {
					t.Fatalf("valid numeric ID lost: ids=%v err=%v", ids, err)
				}
				if !valid && (err == nil || ids.IDs() != nil) {
					t.Fatalf("invalid numeric ID accepted: ids=%v err=%v", ids, err)
				}
			})
		}
	}
}

func TestSingletonResponseCorrespondsToSubmittedFields(t *testing.T) {
	for _, result := range []string{`["http_auth_enabled","ldap_auth_enabled"]`, `["ldap_auth_enabled"]`, `["http_auth_enabled","http_auth_enabled"]`} {
		t.Run(result, func(t *testing.T) {
			c := responseServer(t, func(req rpcRequest) string {
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":%s}`, req.ID, result)
			})
			fields, err := c.Authentication().Update(t.Context(), AuthenticationUpdateParams{HTTPAuthEnabled: new(0)})
			if err == nil || fields.Fields() != nil {
				t.Fatalf("incorrect updated fields accepted: %v, %v", fields, err)
			}
		})
	}
	for _, provider := range []string{"", "OpenStreetMap.Mapnik"} {
		t.Run("geomaps/"+provider, func(t *testing.T) {
			c := responseServer(t, func(req rpcRequest) string {
				fields := `["geomaps_tile_provider"]`
				if provider != "" {
					fields = `["geomaps_tile_provider","geomaps_tile_url","geomaps_max_zoom","geomaps_attribution"]`
				}
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":%s}`, req.ID, fields)
			})
			if _, err := c.Settings().Update(t.Context(), SettingsUpdateParams{GeomapsTileProvider: &provider}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAutoregistrationUpdateAcceptsBooleanSuccess(t *testing.T) {
	c := responseServer(t, func(req rpcRequest) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":true}`, req.ID)
	})
	err := c.Autoregistration().Update(context.Background(), AutoregistrationUpdateParams{TLSAccept: new(1)})
	if err != nil {
		t.Fatalf("valid boolean response rejected: %v", err)
	}
}

func TestAutoregistrationUpdateRejectsInvalidReceipt(t *testing.T) {
	for _, result := range []string{`false`, `null`, `[]`, `["tls_accept"]`, `{}`, `"true"`} {
		t.Run(result, func(t *testing.T) {
			c := responseServer(t, func(req rpcRequest) string {
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":%s}`, req.ID, result)
			})
			if err := c.Autoregistration().Update(t.Context(), AutoregistrationUpdateParams{TLSAccept: new(1)}); err == nil {
				t.Fatal("invalid registration receipt accepted")
			}
		})
	}
}

func TestSpecialMutationResponseCorrespondence(t *testing.T) {
	for _, tc := range []struct {
		name, key, result string
		call              func(*Client) (IDReceipt[string], error)
		valid             bool
	}{
		{"massadd product", "interfaceids", `["10","11","12","13"]`, addFixtureInterfaces, true},
		{"massadd missing", "interfaceids", `["10","11","12"]`, addFixtureInterfaces, false},
		{"massadd duplicate", "interfaceids", `["10","11","12","010"]`, addFixtureInterfaces, false},
		{"massremove multiple matches", "interfaceids", `[10,11,12]`, removeFixtureInterfaces, true},
		{"massremove duplicate", "interfaceids", `[10,"010"]`, removeFixtureInterfaces, false},
		{"replace ordered identities", "interfaceids", `["041","50","41","51"]`, replaceFixtureInterfaces, true},
		{"replace wrong position", "interfaceids", `["50","41","41","51"]`, replaceFixtureInterfaces, false},
		{"replace reuses existing", "interfaceids", `["41","041","41","51"]`, replaceFixtureInterfaces, false},
		{"replace repeats new", "interfaceids", `["41","50","41","050"]`, replaceFixtureInterfaces, false},
		{"replace missing", "interfaceids", `["41","50","41"]`, replaceFixtureInterfaces, false},
		{"task missing", "taskids", `["42"]`, createFixtureTasks, false},
		{"event missing", "eventids", `[42]`, acknowledgeFixtureEvents, false},
		{"event extra", "eventids", `[42,43,44]`, acknowledgeFixtureEvents, false},
		{"event raw deduplication", "eventids", `[43,42]`, acknowledgeFixtureEvents, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := responseServer(t, func(req rpcRequest) string {
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"%s":%s}}`, req.ID, tc.key, tc.result)
			})
			ids, err := tc.call(c)
			if tc.valid {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var requestErr *RequestError
			if ids.IDs() != nil || !errors.As(err, &requestErr) || requestErr.Kind != ErrorKindProtocol {
				t.Fatalf("incorrect receipt accepted: ids=%v err=%v", ids, err)
			}
		})
	}
}

func addFixtureInterfaces(c *Client) (IDReceipt[string], error) {
	item := HostInterfaceInput{Type: 1, Main: 0, UseIP: 1, IP: "192.0.2.1", Port: "10050"}
	return untypedReceipt(c.HostInterface().MassAdd(context.Background(), HostInterfaceMassAddParams{
		Hosts: []HostRef{{HostID: "1"}, {HostID: "2"}}, Interfaces: []HostInterfaceInput{item, item},
	}))
}

func removeFixtureInterfaces(c *Client) (IDReceipt[string], error) {
	return untypedReceipt(c.HostInterface().MassRemove(context.Background(), HostInterfaceMassRemoveParams{
		HostIDs: []HostID{"1"}, Interfaces: []HostInterfaceMatchInput{{IP: "192.0.2.1", Port: "10050"}},
	}))
}

func replaceFixtureInterfaces(c *Client) (IDReceipt[string], error) {
	return untypedReceipt(c.HostInterface().ReplaceHostInterfaces(context.Background(), HostInterfaceReplaceParams{
		HostID: "1", Interfaces: []HostInterfaceUpdateInput{
			{InterfaceID: new(HostInterfaceID("41"))},
			{Type: new(InterfaceTypeAgent), Main: new(0), UseIP: new(1), IP: new("192.0.2.1"), DNS: new(""), Port: new("10050")},
			{InterfaceID: new(HostInterfaceID("41"))},
			{Type: new(InterfaceTypeAgent), Main: new(0), UseIP: new(1), IP: new("192.0.2.2"), DNS: new(""), Port: new("10050")},
		},
	}))
}

func createFixtureTasks(c *Client) (IDReceipt[string], error) {
	p := TaskCreateParams{Request: CheckNowRequest{ItemID: "42"}}
	return untypedReceipt(c.Task().Create(context.Background(), p, p))
}

func acknowledgeFixtureEvents(c *Client) (IDReceipt[string], error) {
	return untypedReceipt(c.Event().Acknowledge(context.Background(), EventAcknowledgeParams{EventIDs: []EventID{"42", "43", "42"}}))
}

// Adapt heterogeneous methods for the shared wire correspondence table.
func untypedReceipt[I ~string](r IDReceipt[I], err error) (IDReceipt[string], error) {
	return IDReceipt[string](r), err
}
