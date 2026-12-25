//go:build integration

package zabbix

import (
	"errors"
	"slices"
	"testing"
)

func TestIntegrationReplaceVerified(t *testing.T) {
	c, ctx := loginClient(t)
	hostID, _, _ := integrationHost(t, c, ctx)
	api := c.HostInterface()
	agent := func(ip string, main int) HostInterfaceUpdateInput {
		return HostInterfaceUpdateInput{
			Type: new(InterfaceTypeAgent), Main: new(main), UseIP: new(1),
			IP: new(ip), DNS: new(""), Port: new("10050"),
		}
	}
	initial := HostInterfaceReplaceParams{
		HostID: hostID, Interfaces: []HostInterfaceUpdateInput{agent("127.0.0.1", 1), agent("127.0.0.2", 0)},
	}
	created, err := api.ReplaceVerified(ctx, initial, []string{})
	integrationCheck(t, err)
	if c.Version() == Version80 {
		if created.HostReceipt.Len() != 1 || created.InterfaceReceipt.IDs() != nil {
			t.Fatal("expected only a host receipt")
		}
	} else if created.HostReceipt.IDs() != nil || created.InterfaceReceipt.Len() != 2 {
		t.Fatal("expected only an interface receipt")
	}
	oldIDs := created.ObservedIDs()
	if len(oldIDs) != 2 || oldIDs[0] == oldIDs[1] {
		t.Fatal("expected two distinct agent interfaces")
	}

	clearAll := HostInterfaceReplaceParams{HostID: hostID, Interfaces: []HostInterfaceUpdateInput{}}
	denied, err := api.ReplaceVerified(ctx, clearAll, oldIDs[:1])
	if !errors.Is(err, InterfaceErrorMismatch) || denied.ObservedIDs() != nil {
		t.Fatalf("stale expectation did not block the write: %v", err)
	}

	// Retain the first interface as secondary, remove the second and add a
	// new primary. The old set must still match after the rejected clear.
	change := HostInterfaceReplaceParams{HostID: hostID, Interfaces: []HostInterfaceUpdateInput{
		{InterfaceID: new(oldIDs[0]), Type: new(InterfaceTypeAgent), Main: new(0), IP: new("127.0.0.3"), Port: new("10051")},
		agent("127.0.0.4", 1),
	}}
	updated, err := api.ReplaceVerified(ctx, change, oldIDs)
	integrationCheck(t, err)
	ids := updated.ObservedIDs()
	if len(ids) == 2 && ids[1] == oldIDs[0] {
		ids[0], ids[1] = ids[1], ids[0]
	}
	if len(ids) != 2 || ids[0] != oldIDs[0] || slices.Contains(oldIDs, ids[1]) {
		t.Fatal("unexpected retained or added interface identity")
	}
	query := HostInterfaceGetParams{
		HostIDs: []string{hostID}, Output: []string{"hostid", "interfaceid", "main", "ip", "port"},
	}
	rows, err := api.GetMap(ctx, query)
	integrationCheck(t, err)
	retained, added := rows[ids[0]], rows[ids[1]]
	if len(rows) != 2 || retained.HostID != hostID || retained.Main != "0" || retained.IP != "127.0.0.3" ||
		retained.Port != "10051" || added.HostID != hostID || added.Main != "1" || added.IP != "127.0.0.4" {
		t.Fatal("independent hostinterface.get disagreed with the replacement")
	}

	cleared, err := api.ReplaceVerified(ctx, clearAll, ids)
	integrationCheck(t, err)
	remaining, err := api.Get(ctx, query)
	integrationCheck(t, err)
	if cleared.ObservedIDs() == nil || len(cleared.ObservedIDs()) != 0 || len(remaining) != 0 {
		t.Fatal("explicit empty replacement did not remove all interfaces")
	}
}

func TestIntegrationVerifiedSNMP(t *testing.T) {
	c, ctx := loginClient(t)
	hostID, _, _ := integrationHost(t, c, ctx)
	api := c.HostInterface()
	d := &SNMPInterfaceUpdateInput{Version: new(SNMPVersion2c), Community: new("fixture-only")}
	p := HostInterfaceReplaceParams{HostID: hostID, Interfaces: []HostInterfaceUpdateInput{{
		Main: new(1), Type: new(InterfaceTypeSNMP), UseIP: new(1), IP: new("192.0.2.48"), DNS: new(""), Port: new("161"), Details: d,
	}}}
	created, err := api.ReplaceVerified(ctx, p, []string{})
	integrationCheck(t, err)
	if !slices.Equal(created.UnverifiedFields(), []string{"community"}) || len(created.ObservedIDs()) != 1 {
		t.Fatal("unexpected SNMP receipt")
	}
	id := created.ObservedIDs()[0]
	change := &SNMPInterfaceUpdateInput{Bulk: new(0), MaxRepetitions: new("11")}
	if c.Version() == Version80 {
		change.Retries = new("3")
	}
	p.Interfaces = []HostInterfaceUpdateInput{{InterfaceID: &id, Details: change}}
	updated, err := api.ReplaceVerified(ctx, p, []string{id})
	integrationCheck(t, err)
	if len(updated.UnverifiedFields()) != 0 || !slices.Equal(updated.ObservedIDs(), []string{id}) {
		t.Fatal("SNMP update changed identity")
	}
	rows, err := api.GetMap(ctx, HostInterfaceGetParams{HostIDs: []string{hostID}, Output: []string{"interfaceid", "details"}})
	integrationCheck(t, err)
	got := rows[id].Details
	if got == nil || got.Version != "2" || got.Bulk != "0" || got.MaxRepetitions != "11" || (c.Version() == Version80 && got.Retries != "3") {
		t.Fatal("independent SNMP readback mismatch")
	}

	// Exercise version-dependent defaults and the fields that are readable
	// only for SNMPv3. All credentials are specific to the disposable fixture.
	newSNMP := func(ip string, details *SNMPInterfaceUpdateInput) HostInterfaceUpdateInput {
		return HostInterfaceUpdateInput{
			Main: new(0), Type: new(InterfaceTypeSNMP), UseIP: new(1), IP: &ip, DNS: new(""), Port: new("161"), Details: details,
		}
	}
	p.Interfaces = []HostInterfaceUpdateInput{
		{InterfaceID: &id},
		newSNMP("192.0.2.49", &SNMPInterfaceUpdateInput{Version: new(SNMPVersion1), Community: new("fixture-only")}),
		newSNMP("192.0.2.50", &SNMPInterfaceUpdateInput{
			Version: new(SNMPVersion3), SecurityLevel: new(2), SecurityName: new("fixture"), ContextName: new("test"),
			AuthProtocol: new(3), PrivProtocol: new(1), AuthPassphrase: new("fixture-auth"), PrivPassphrase: new("fixture-priv"),
		}),
	}
	mixed, err := api.ReplaceVerified(ctx, p, []string{id})
	integrationCheck(t, err)
	if len(mixed.ObservedIDs()) != 3 || !slices.Equal(mixed.UnverifiedFields(), []string{"authpassphrase", "community", "privpassphrase"}) {
		t.Fatal("unexpected mixed SNMP receipt")
	}
}

func TestIntegrationEmptySingletonFields(t *testing.T) {
	c, ctx := loginClient(t)
	fields := []string{}
	_, err := c.Settings().GetFields(ctx, fields)
	integrationCheck(t, err)
	_, err = c.Autoregistration().GetFields(ctx, fields)
	integrationCheck(t, err)
	_, err = c.Authentication().GetFields(ctx, fields)
	integrationCheck(t, err)
	_, err = c.Housekeeping().GetFields(ctx, fields)
	integrationCheck(t, err)
}
