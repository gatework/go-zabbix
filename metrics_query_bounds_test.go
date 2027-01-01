package zabbix_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetrics_HostSearchIdentities(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		count int
		last  zabbix.HostID
	}{
		{"duplicate", 2, "1"},
		{"duplicate in probe", 51, "1"},
		{"invalid probe", 51, "0"},
		{"beyond limit", 52, "52"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newMetricClient(t, func(context.Context, metricRPC) any {
				hosts := make([]zabbix.Host, tc.count)
				for i := range hosts {
					hosts[i].HostID = zabbix.HostID(strconv.Itoa(i + 1))
				}
				hosts[len(hosts)-1].HostID = tc.last
				return hosts
			}).Metrics()
			got, err := m.Hosts(t.Context(), "router")
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.Items == nil || len(got.Items) != 0 || got.HasMore {
				t.Fatalf("returned %d hosts, hasMore = %t, error = %v", len(got.Items), got.HasMore, err)
			}
		})
	}
}

func TestMetrics_ItemSearchIdentities(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		count int
		last  zabbix.Item
	}{
		{"duplicate in response", 2, rateItem("1", "1")},
		{"conflicting owner after probe", 202, rateItem("2", "1")},
		{"beyond limit", 202, rateItem("1", "202")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				if rpc.Params.Search["name"] != "" {
					return []zabbix.Item{rateItem("1", "1")}
				}
				rows := make([]zabbix.Item, tc.count)
				for i := range rows {
					rows[i] = rateItem("1", strconv.Itoa(i+1))
				}
				rows[len(rows)-1] = tc.last
				return rows
			}).Metrics()
			got, err := m.Items(t.Context(), "1", "uplink")
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.Items == nil || len(got.Items) != 0 || got.HasMore {
				t.Fatalf("returned %d items, hasMore = %t, error = %v", len(got.Items), got.HasMore, err)
			}
		})
	}
}
