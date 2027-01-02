package zabbix_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetricsTrafficExpectedInterface(t *testing.T) {
	t.Parallel()
	expected := zabbix.InterfaceItemKey{IfIndex: 7, Role: zabbix.InterfaceItemInbound, HighCapacity: true}
	for _, tc := range []struct {
		name, key        string
		useTrends, match bool
	}{
		{"bound history", "net.if.in[ifHCInOctets.7]", false, true},
		{"bound trend", "net.if.in[ifHCInOctets.7]", true, true},
		{"interface moved", "net.if.in[ifHCInOctets.8]", false, false},
		{"direction changed", "net.if.out[ifHCOutOctets.7]", true, false},
		{"counter width changed", "net.if.in[ifInOctets.7]", false, false},
		{"unexpected key", "net.if.in", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			samples := 0
			m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				switch rpc.Method {
				case "host.get":
					return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
				case "item.get":
					item := rateItem("1", "10")
					item.Key = tc.key
					return []zabbix.Item{item}
				case "history.get":
					samples++
					return []zabbix.HistoryValue{{ItemID: "10", Clock: "3600", Value: "3"}}
				case "trend.get":
					samples++
					return []zabbix.Trend{{ItemID: "10", Clock: "3600", Num: "2", ValueAvg: "1", ValueMax: "3"}}
				}
				return errors.New("unexpected operation")
			}).Metrics()
			got, err := m.Traffic(t.Context(), zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 3600, Till: 7199, UseTrends: tc.useTrends, ExpectedInterface: expected})
			if tc.match {
				if err != nil || samples != 1 || got.PeakBPS == nil || *got.PeakBPS != 24 {
					t.Fatalf("bound series = %+v, samples = %d, err = %v", got, samples, err)
				}
			} else if !errors.Is(err, zabbix.MetricErrorUnavailable) || samples != 0 || got.Item.ID != "" || got.Host.ID != "" || got.CurrentBPS != nil {
				t.Fatalf("sampled drifted binding, samples = %d, err = %v", samples, err)
			}
		})
	}
}

func TestMetricsTrafficInvalidInterfaceNoIO(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	m := newMetricClient(t, func(context.Context, metricRPC) any {
		calls.Add(1)
		return errors.New("unexpected request")
	}).Metrics()
	keys := []zabbix.InterfaceItemKey{
		{Role: zabbix.InterfaceItemInbound},
		{Role: zabbix.InterfaceItemOutbound, IfIndex: 2147483648},
		{Role: zabbix.InterfaceItemOperStatus, IfIndex: 7},
		{IfIndex: 7},
		{HighCapacity: true},
	}
	queries := make([]zabbix.TrafficQuery, len(keys))
	for i, key := range keys {
		queries[i] = zabbix.TrafficQuery{HostID: "1", ItemID: "10", ExpectedInterface: key}
		if _, err := m.Traffic(t.Context(), queries[i]); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
			t.Errorf("invalid expected key %+v, err = %v", key, err)
		}
	}
	results, err := m.TrafficBatch(t.Context(), queries)
	if err != nil || len(results) != len(keys) || calls.Load() != 0 {
		t.Fatalf("results = %d, calls = %d, err = %v", len(results), calls.Load(), err)
	}
	for i, result := range results {
		if !errors.Is(result.Err, zabbix.MetricErrorInvalidQuery) {
			t.Errorf("slot %d err = %v", i, result.Err)
		}
	}
}

func TestMetricsTrafficBatchExpectedInterface(t *testing.T) {
	t.Parallel()
	var samples atomic.Int32
	m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		switch rpc.Method {
		case "host.get":
			return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
		case "item.get":
			out := rateItem("1", "10")
			out.Key = "net.if.out[ifOutOctets.7]"
			return []zabbix.Item{out, rateItem("1", "11")}
		case "history.get":
			samples.Add(1)
			return []zabbix.HistoryValue{{ItemID: zabbix.ItemID(rpc.Params.ItemIDs[0]), Clock: "3600", Value: "3"}}
		}
		return errors.New("unexpected operation")
	}).Metrics()
	q := zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 3600, Till: 3600,
		ExpectedInterface: zabbix.InterfaceItemKey{IfIndex: 7, Role: zabbix.InterfaceItemOutbound}}
	mismatch, invalid := q, q
	mismatch.ExpectedInterface.Role = zabbix.InterfaceItemInbound
	invalid.ExpectedInterface.IfIndex = 0
	generic := zabbix.TrafficQuery{HostID: "1", ItemID: "11", From: 3600, Till: 3600}
	results, err := m.TrafficBatch(t.Context(), []zabbix.TrafficQuery{mismatch, q, invalid, q, generic})
	if err != nil || len(results) != 5 || samples.Load() != 2 {
		t.Fatalf("results = %d, samples = %d, err = %v", len(results), samples.Load(), err)
	}
	for i, want := range []error{zabbix.MetricErrorUnavailable, nil, zabbix.MetricErrorInvalidQuery, nil, nil} {
		r := results[i]
		if !errors.Is(r.Err, want) || (want == nil) != (r.Series.CurrentBPS != nil && r.Series.PeakBPS != nil) {
			t.Errorf("slot %d = %+v, want %v", i, r, want)
		}
	}
	if results[1].Series.PeakBPS == results[3].Series.PeakBPS {
		t.Fatal("duplicate results share a peak")
	}
}
