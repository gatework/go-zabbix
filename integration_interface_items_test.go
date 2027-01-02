//go:build integration

package zabbix

import (
	"errors"
	"testing"
)

func TestIntegrationInterfaceItems(t *testing.T) {
	c, ctx := loginClient(t)
	host, _, _ := integrationHost(ctx, t, c)
	other, _, _ := integrationHost(ctx, t, c)
	// Use trapper items to verify exact template keys without polling a device.
	receipt, err := c.Item().Create(ctx,
		ItemCreateParams{HostID: host, Name: "HC inbound", Key: "net.if.in[ifHCInOctets.101]", Type: 2, ValueType: ItemValueTypeFloat, Units: new("Bps")},
		ItemCreateParams{HostID: host, Name: "Inbound", Key: "net.if.in[ifInOctets.101]", Type: 2, ValueType: ItemValueTypeUnsigned, Units: new("bps"), Status: new(1)},
		ItemCreateParams{HostID: host, Name: "Outbound", Key: "net.if.out[ifOutOctets.101]", Type: 2, ValueType: ItemValueTypeUnsigned, Units: new("bps")},
		ItemCreateParams{HostID: host, Name: "HC outbound", Key: "net.if.out[ifHCOutOctets.101]", Type: 2, ValueType: ItemValueTypeUnsigned, Units: new("bps")},
		ItemCreateParams{HostID: host, Name: "Status", Key: "net.if.status[ifOperStatus.101]", Type: 2, ValueType: ItemValueTypeUnsigned},
		ItemCreateParams{HostID: host, Name: "Raw bytes", Key: "net.if.in[ifInOctets.1010]", Type: 2, ValueType: ItemValueTypeUnsigned, Units: new("B")},
		ItemCreateParams{HostID: other, Name: "Other switch", Key: "net.if.in[ifInOctets.101]", Type: 2, ValueType: ItemValueTypeUnsigned, Units: new("bps")},
	)
	integrationCheck(t, err)
	ids := receipt.IDs()
	if len(ids) != 7 {
		t.Fatalf("created %d items, want 7", len(ids))
	}
	before := c.id.Load()
	items, err := c.Metrics().InterfaceItems(ctx, host, 101)
	integrationCheck(t, err)
	if n := c.id.Load() - before; n != 1 {
		t.Fatalf("interface lookup made %d requests, want 1", n)
	}
	if len(items.Inbound) != 2 || len(items.Outbound) != 2 || len(items.OperStatus) != 1 ||
		items.Inbound[0].ID != ids[1] || items.Inbound[0].Status != "1" || items.Inbound[1].ID != ids[0] ||
		items.Inbound[1].Units != RateUnitBytesPerSecond || items.Inbound[1].ValueType != MetricValueFloat ||
		items.Outbound[0].ID != ids[2] || items.Outbound[1].ID != ids[3] || items.OperStatus[0].ID != ids[4] {
		t.Fatalf("unexpected interface items %+v", items)
	}
	if _, err := c.Metrics().InterfaceItems(ctx, host, 1010); !errors.Is(err, MetricErrorInvalidData) {
		t.Fatalf("raw byte counter returned %v", err)
	}
}
