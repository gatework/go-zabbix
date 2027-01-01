package zabbix_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetricsItemsConflictingIdentity(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*zabbix.Item){
		"host":       func(i *zabbix.Item) { i.HostID = "2" },
		"key":        func(i *zabbix.Item) { i.Key = "net.if.out" },
		"unit":       func(i *zabbix.Item) { i.Units = "bps" },
		"value type": func(i *zabbix.Item) { i.ValueType = "0" },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				item := rateItem("1", "9007199254740993")
				if rpc.Params.Search["key_"] != "" {
					change(&item)
				}
				return []zabbix.Item{item}
			}).Metrics()
			got, err := m.Items(t.Context(), "1", "net")
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || len(got.Items) != 0 || got.HasMore {
				t.Fatalf("ambiguous result = %+v, err=%v", got, err)
			}
		})
	}
}

func TestMetricsItemsLatestSampleIndependentOfState(t *testing.T) {
	t.Parallel()
	m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		a, b, c := rateItem("1", "10"), rateItem("1", "11"), rateItem("1", "12")
		a.LastNS = "12"
		if rpc.Params.Search["key_"] != "" {
			a.LastNS, a.LastValue, a.State = "11", "100", "1"
			b.LastClock, b.LastValue = "3601", "0"
			c.Status = "1"
		}
		return []zabbix.Item{a, b, c}
	}).Metrics()
	got, err := m.Items(t.Context(), "1", "net")
	if err != nil || len(got.Items) != 2 || got.Items[0].LastNS != 12 || got.Items[0].LastValue != "2" ||
		got.Items[0].State != "1" || got.Items[1].LastClock != 3601 || got.Items[1].LastValue != "0" {
		t.Fatalf("latest sample or state lost: %+v, err=%v", got, err)
	}
}

func TestMetricsSharedSampleTimeValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ clock, ns string }{
		{"malformed", ""}, {"-1", ""}, {"9223372036854776", "0"},
		{"", "0"}, {"0", "1"}, {"1", "-1"}, {"1", "1000000000"}, {"1", "1.5"},
	} {
		t.Run(tc.clock+"_"+tc.ns, func(t *testing.T) {
			t.Parallel()
			m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				if rpc.Method == "host.get" {
					return []zabbix.Host{{HostID: "1"}}
				}
				if rpc.Method != "item.get" {
					t.Fatalf("continued to %s after malformed sample", rpc.Method)
				}
				item := rateItem("1", "10")
				item.LastClock, item.LastNS = tc.clock, tc.ns
				return []zabbix.Item{item}
			}).Metrics()
			if _, err := m.Item(t.Context(), "10"); !errors.Is(err, zabbix.MetricErrorInvalidData) {
				t.Errorf("item error = %v", err)
			}
			if _, err := m.Observe(t.Context(), zabbix.ObservationQuery{HostID: "1", ItemIDs: []zabbix.ItemID{"10"}}); !errors.Is(err, zabbix.MetricErrorInvalidData) {
				t.Errorf("observation error = %v", err)
			}
		})
	}
}

func TestMetricsDirectReadWindowPreservesProbe(t *testing.T) {
	t.Parallel()
	for _, foreign := range []bool{false, true} {
		m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
			rows := make([]map[string]string, rpc.Params.Limit+2)
			for i := range rows {
				rows[i] = map[string]string{"itemid": "10", "clock": "0", "num": "1", "value": "999", "value_avg": "999", "value_max": "999"}
			}
			rows[len(rows)-2]["clock"] = "3600"
			rows[len(rows)-1]["clock"] = "7200"
			if foreign {
				rows[len(rows)-1]["itemid"] = "11"
			}
			return rows
		}).Metrics()
		hr, hErr := m.History(t.Context(), zabbix.HistoryQuery{ItemID: "10", ValueType: zabbix.MetricValueUnsigned, Window: zabbix.MetricWindow{From: 3600, Till: 7199}})
		tr, tErr := m.Trends(t.Context(), zabbix.TrendQuery{ItemID: "10", Window: zabbix.MetricWindow{From: 3600, Till: 7199}})
		history, trends := hr.Samples, tr.Trends
		if !hr.Truncated || !tr.Truncated {
			t.Fatal("truncation lost after filtering")
		}
		if foreign {
			if !errors.Is(hErr, zabbix.MetricErrorInvalidData) || !errors.Is(tErr, zabbix.MetricErrorInvalidData) || history != nil || trends != nil {
				t.Fatalf("foreign tail ignored: %v, %v", hErr, tErr)
			}
		} else if hErr != nil || tErr != nil || len(history) != 1 || len(trends) != 1 || history[0].Clock != 3600 || trends[0].Clock != 3600 {
			t.Fatalf("window failed: history=%d, trends=%d, errors=%v/%v", len(history), len(trends), hErr, tErr)
		}
	}
}

func TestReadTrafficLatestStates(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                            string
		clock                           int64
		current, stale, future, invalid bool
	}{
		{"unsampled", 0, false, false, false, false},
		{"current", 700, true, false, false, false},
		{"stale", 699, false, true, false, false},
		{"future", 1001, false, false, true, false},
		{"invalid", -1, false, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			item := zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", Units: "bps", ValueType: "3", LastClock: tc.clock, LastValue: "0"}
			s := &trafficFixture{item: item, samples: []zabbix.MetricSample{{Clock: 1000, Value: "0"}}}
			got, err := zabbix.ReadTraffic(t.Context(), s, zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 999, Till: 1000})
			if tc.invalid {
				if !errors.Is(err, zabbix.MetricErrorInvalidData) {
					t.Fatalf("invalid clock error=%v", err)
				}
				return
			}
			if err != nil || got.Partial || (got.CurrentBPS != nil) != tc.current || got.Future != tc.future || got.Stale != tc.stale ||
				(got.LastSampleAt != nil) != (tc.current || tc.stale) {
				t.Fatalf("latest state=%+v, err=%v", got, err)
			}
		})
	}
}
