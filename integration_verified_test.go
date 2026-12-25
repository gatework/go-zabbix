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
	oldIDs := created.IDs()
	if len(oldIDs) != 2 || oldIDs[0] == oldIDs[1] {
		t.Fatal("expected two distinct agent interfaces")
	}

	clearAll := HostInterfaceReplaceParams{HostID: hostID, Interfaces: []HostInterfaceUpdateInput{}}
	denied, err := api.ReplaceVerified(ctx, clearAll, oldIDs[:1])
	if !errors.Is(err, InterfaceErrorMismatch) || denied.IDs() != nil {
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
	ids := updated.IDs()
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
	if cleared.IDs() == nil || cleared.Len() != 0 || len(remaining) != 0 {
		t.Fatal("explicit empty replacement did not remove all interfaces")
	}
}
