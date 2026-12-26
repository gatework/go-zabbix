package zabbix_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetrics_TrafficWindow(t *testing.T) {
	t.Parallel()
	for _, missing := range []bool{false, true} {
		name := "covered"
		if missing {
			name = "expired edge"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var windows [][2]int64
			client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				p := rpc.Params
				switch rpc.Method {
				case "host.get":
					return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "1", MaintenanceType: "0"}}
				case "item.get":
					r := rateItem("1", "10")
					r.LastClock, r.LastValue = "7299", "0"
					return []zabbix.Item{r}
				case "trend.get":
					windows = append(windows, [2]int64{p.TimeFrom, p.TimeTill})
					return []zabbix.Trend{
						{ItemID: "10", Clock: "0", Num: "8", ValueAvg: "3", ValueMax: "999"},
						{ItemID: "10", Clock: "3600", Num: "8", ValueAvg: "3", ValueMax: "5"},
						{ItemID: "10", Clock: "7200", Num: "8", ValueAvg: "3", ValueMax: "999"},
					}
				case "history.get":
					windows = append(windows, [2]int64{p.TimeFrom, p.TimeTill})
					if p.TimeFrom == 3500 {
						if missing {
							return []zabbix.HistoryValue{}
						}
						return []zabbix.HistoryValue{{ItemID: "10", Clock: "3499", Value: "999"}, {ItemID: "10", Clock: "3500", Value: "2"}, {ItemID: "10", Clock: "3599", Value: "4"}}
					}
					return []zabbix.HistoryValue{{ItemID: "10", Clock: "7300", Value: "0"}, {ItemID: "10", Clock: "7301", Value: "999"}}
				}
				return errors.New("unexpected RPC")
			})
			series, err := client.Metrics().Traffic(t.Context(), zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 3500, Till: 7300, UseTrends: true})
			if err != nil || !slices.Equal(windows, [][2]int64{{3600, 7199}, {3500, 3599}, {7200, 7300}}) {
				t.Fatalf("windows = %v, error = %v", windows, err)
			}
			if series.Partial != missing || series.Missing != missing || series.Invalid || series.Stale || series.Truncated ||
				series.CurrentBPS == nil || *series.CurrentBPS != 0 || series.PeakBPS == nil || *series.PeakBPS != 40 ||
				len(series.Points) != 3 || series.Points[0].Clock != 3500 || series.Points[1].BPS == nil || *series.Points[1].BPS != 24 ||
				series.Points[2].BPS == nil || *series.Points[2].BPS != 0 {
				t.Fatalf("wrong coverage, peak or edge: %+v", series)
			}
			first := series.Points[0].BPS
			if missing && (first != nil || series.SampleCount != 2) || !missing && (first == nil || *first != 24 || series.SampleCount != 4) {
				t.Fatalf("wrong leading history: %+v", series)
			}
		})
	}
}

func TestReadTraffic_InvalidTrendsAndStaleCurrent(t *testing.T) {
	t.Parallel()
	for _, bad := range []zabbix.MetricTrend{
		{Clock: 0, Avg: "999", Max: "1", Count: 1},
		{Clock: 0, Avg: "NaN", Max: "10", Count: 1},
		{Clock: 0, Avg: "1", Max: "+Inf", Count: 1},
		{Clock: 0, Avg: "2", Max: "9", Count: 0},
	} {
		source := &trafficFixture{
			item:   zabbix.MonitoredItem{ID: "10", HostID: "1", ValueType: "3", Units: "bps", Status: "0", State: "0", LastClock: 1, LastValue: "12"},
			trends: []zabbix.MetricTrend{bad}, partial: true,
		}
		got, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 0, Till: 3599, UseTrends: true})
		if err != nil || !got.Partial || !got.Stale || !got.Truncated || !got.Invalid || !got.Missing || got.CurrentBPS != nil ||
			got.LastSampleAt == nil || *got.LastSampleAt != 1 || got.PeakBPS != nil || got.SampleCount != 0 {
			t.Fatalf("bad aggregate=%+v, got=%+v, err=%v", bad, got, err)
		}
	}
}

func TestMetrics_IneligibleHostsDoNotSample(t *testing.T) {
	t.Parallel()
	for _, host := range []zabbix.Host{
		{HostID: "1", Status: "1", MaintenanceStatus: "0"},
		{HostID: "1", Status: "0", MaintenanceStatus: "1", MaintenanceType: "1"},
		{HostID: "1", Status: "0", MaintenanceStatus: "1"},
		{HostID: "1", Status: "0"},
		{HostID: "1", MaintenanceStatus: "0"},
	} {
		client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
			switch rpc.Method {
			case "host.get":
				return []zabbix.Host{host}
			case "item.get":
				return []zabbix.Item{rateItem("1", "10")}
			}
			t.Errorf("unexpected sampling %s", rpc.Method)
			return errors.New("ineligible host")
		})
		m := client.Metrics()
		rows, err := m.ResolveRateBindings(t.Context(), []zabbix.RateBinding{{HostID: "1", ItemID: "10"}})
		if err != nil || len(rows) != 1 || rows[0].Err != nil || rows[0].Sampleable {
			t.Fatalf("binding result=%v, error=%v", rows, err)
		}
		_, err = m.Traffic(t.Context(), zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 3600})
		if !errors.Is(err, zabbix.MetricErrorUnavailable) {
			t.Fatalf("sampling error=%v", err)
		}
	}
}
