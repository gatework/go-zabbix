package zabbix_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestParseInterfaceItemKey(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		key   string
		index int64
		role  zabbix.InterfaceItemRole
		hc    bool
	}{
		{"net.if.in[ifInOctets.1]", 1, zabbix.InterfaceItemInbound, false},
		{"net.if.in[ifHCInOctets.12]", 12, zabbix.InterfaceItemInbound, true},
		{"net.if.out[ifOutOctets.34]", 34, zabbix.InterfaceItemOutbound, false},
		{"net.if.out[ifHCOutOctets.567]", 567, zabbix.InterfaceItemOutbound, true},
		{"net.if.status[ifOperStatus.2147483647]", math.MaxInt32, zabbix.InterfaceItemOperStatus, false},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Parallel()
			got, ok := zabbix.ParseInterfaceItemKey(tc.key)
			if !ok || got.IfIndex != tc.index || got.Role != tc.role || !got.Role.Valid() || got.HighCapacity != tc.hc {
				t.Fatalf("parsed %+v, ok = %t", got, ok)
			}
		})
	}
	for _, key := range []string{
		"net.if.out[ifHCInOctets.1]", "net.if.status[ifAdminStatus.1]", "net.if.in[ifInErrors.1]",
		"net.if.in[ifInOctets.]", "net.if.in[ifInOctets.0]", "net.if.in[ifInOctets.01]",
		"net.if.in[ifInOctets.-1]", "net.if.in[ifInOctets.+1]", "net.if.in[ifInOctets.2147483648]",
		"net.if.in[ifInOctets.{#SNMPINDEX}]", "net.if.in[ifInOctets.1,bytes]",
		" net.if.in[ifInOctets.1]", "net.if.in[ifInOctets.1]extra", "net.if.in[ifInOctets.1.2]",
	} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			if got, ok := zabbix.ParseInterfaceItemKey(key); ok || got != (zabbix.InterfaceItemKey{}) || got.Role.Valid() {
				t.Fatalf("accepted %+v, ok = %t", got, ok)
			}
		})
	}
}

func TestMetrics_InterfaceItems(t *testing.T) {
	t.Parallel()
	const host = "9007199254740993"
	rows := []zabbix.Item{
		{HostID: host, ItemID: "21", Key: "net.if.out[ifHCOutOctets.8]", ValueType: "3", Units: "bps", Status: "0", State: "1"},
		{HostID: host, ItemID: "10", Key: "net.if.in[ifInOctets.8]", ValueType: "0", Units: "Bps", Status: "1", State: "0"},
		{HostID: host, ItemID: "30", Key: "net.if.status[ifOperStatus.8]", ValueType: "3", Status: "0", State: "0", LastClock: "789", LastNS: "12", LastValue: "2"},
		{HostID: host, ItemID: "20", Key: "net.if.out[ifOutOctets.8]", ValueType: "3", Units: "bps", Status: "0", State: "0"},
		{HostID: host, ItemID: "11", Key: "net.if.in[ifHCInOctets.8]", ValueType: "3", Units: "bps", Status: "0", State: "0"},
	}
	m, requests := metricsFixture(t, map[string]any{"result": rows})
	got, err := m.InterfaceItems(t.Context(), host, 8)
	if err != nil {
		t.Fatal(err)
	}
	assertMetricsRequest(t, requests, "item.get", `{
		"output":["itemid","hostid","name","key_","units","value_type","status","state","lastvalue","lastclock","lastns"],
		"hostids":["9007199254740993"],"filter":{"key_":["net.if.in[ifInOctets.8]","net.if.in[ifHCInOctets.8]",
			"net.if.out[ifOutOctets.8]","net.if.out[ifHCOutOctets.8]","net.if.status[ifOperStatus.8]"]},"limit":6
	}`)
	if len(requests) != 0 || len(got.Inbound) != 2 || len(got.Outbound) != 2 || len(got.OperStatus) != 1 ||
		got.Inbound[0].ID != "10" || got.Inbound[0].Status != "1" || got.Inbound[1].ID != "11" ||
		got.Outbound[0].ID != "20" || got.Outbound[1].ID != "21" || got.Outbound[1].State != "1" ||
		got.OperStatus[0].ID != "30" || got.OperStatus[0].LastValue != "2" || got.OperStatus[0].LastNS != 12 {
		t.Fatalf("unexpected candidates %+v", got)
	}
}

func TestMetrics_InterfaceItemsRejectsInvalidRowsAtomically(t *testing.T) {
	t.Parallel()
	first := rateItem("1", "10")
	first.Key = "net.if.in[ifInOctets.8]"
	for _, tc := range []struct {
		name string
		row  zabbix.Item
	}{
		{"other host", zabbix.Item{HostID: "2", ItemID: "20", Key: "net.if.out[ifOutOctets.8]", ValueType: "0", Units: "bps"}},
		{"other interface", zabbix.Item{HostID: "1", ItemID: "20", Key: "net.if.out[ifOutOctets.18]", ValueType: "0", Units: "bps"}},
		{"duplicate id", zabbix.Item{HostID: "1", ItemID: "10", Key: "net.if.out[ifOutOctets.8]", ValueType: "3", Units: "bps"}},
		{"duplicate key", zabbix.Item{HostID: "1", ItemID: "20", Key: first.Key, ValueType: "3", Units: "bps"}},
		{"invalid id", zabbix.Item{HostID: "1", ItemID: "0", Key: "net.if.out[ifOutOctets.8]", ValueType: "3", Units: "bps"}},
		{"raw bytes", zabbix.Item{HostID: "1", ItemID: "20", Key: "net.if.out[ifOutOctets.8]", ValueType: "3", Units: "B"}},
		{"text rate", zabbix.Item{HostID: "1", ItemID: "20", Key: "net.if.out[ifOutOctets.8]", ValueType: "1", Units: "bps"}},
		{"status rate", zabbix.Item{HostID: "1", ItemID: "20", Key: "net.if.status[ifOperStatus.8]", ValueType: "3", Units: "bps"}},
		{"float status", zabbix.Item{HostID: "1", ItemID: "20", Key: "net.if.status[ifOperStatus.8]", ValueType: "0"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newMetricClient(t, func(context.Context, metricRPC) any { return []zabbix.Item{first, tc.row} }).Metrics()
			got, err := m.InterfaceItems(t.Context(), "1", 8)
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.Inbound != nil || got.Outbound != nil || got.OperStatus != nil {
				t.Fatalf("returned %+v, error = %v", got, err)
			}
		})
	}
}

func TestMetrics_InterfaceItemsBounds(t *testing.T) {
	// These cases share a request counter to prove invalid inputs perform no I/O.
	calls := 0
	m := newMetricClient(t, func(context.Context, metricRPC) any {
		calls++
		return []zabbix.Item{}
	}).Metrics()
	for _, tc := range []struct {
		name  string
		host  zabbix.HostID
		index int64
	}{
		{"invalid host", "01", 1},
		{"negative index", "1", -1},
		{"zero index", "1", 0},
		{"index too large", "1", math.MaxInt32 + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := m.InterfaceItems(t.Context(), tc.host, tc.index); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
				t.Fatalf("invalid request returned %v", err)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := m.InterfaceItems(ctx, "1", 1); !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("canceled request returned %v after %d calls", err, calls)
	}
	got, err := m.InterfaceItems(t.Context(), "1", math.MaxInt32)
	if err != nil || calls != 1 || got.Inbound == nil || got.Outbound == nil || got.OperStatus == nil ||
		len(got.Inbound)+len(got.Outbound)+len(got.OperStatus) != 0 {
		t.Fatalf("no matches returned %+v, error = %v, calls = %d", got, err, calls)
	}
}

func TestMetrics_InterfaceItemsCredentialChange(t *testing.T) {
	t.Parallel()
	var c *zabbix.Client
	c = newMetricClient(t, func(context.Context, metricRPC) any {
		c.ClearCredentials()
		return []zabbix.Item{}
	})
	if _, err := c.Metrics().InterfaceItems(t.Context(), "1", 8); !errors.Is(err, zabbix.AuthenticationErrorStateChanged) {
		t.Fatalf("credential change returned %v", err)
	}
}

func ExampleParseInterfaceItemKey() {
	key, ok := zabbix.ParseInterfaceItemKey("net.if.in[ifHCInOctets.101]")
	fmt.Println(ok, key.IfIndex, key.Role, key.HighCapacity)
	// Output: true 101 inbound true
}

func ExampleMetrics_InterfaceItems() {
	c, err := zabbix.New("https://monitor.example/api_jsonrpc.php", zabbix.Version80, zabbix.WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer c.CloseIdleConnections()
	const host = "10084"
	items, err := c.Metrics().InterfaceItems(context.Background(), host, 101)
	if err != nil {
		panic(err)
	}
	for _, item := range items.Inbound {
		if item.IsRateFor(host) && item.State == "0" {
			fmt.Println(item.ID, item.Key, item.Units)
		}
	}
}
