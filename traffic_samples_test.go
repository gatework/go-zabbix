package zabbix_test

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetrics_TrafficBatchUsesIndependentProbes(t *testing.T) {
	t.Parallel()
	m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		switch rpc.Method {
		case "host.get":
			return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
		case "item.get":
			return []zabbix.Item{rateItem("1", "10"), rateItem("1", "11")}
		case "history.get":
			rows := make([]zabbix.HistoryValue, 12001)
			for i := range rows {
				rows[i] = zabbix.HistoryValue{ItemID: "10", Clock: strconv.Itoa(12000 - i), Value: "1"}
			}
			rows[12000].Value = "100"
			return rows
		case "trend.get":
			rows := make([]zabbix.Trend, 201)
			for i := range rows {
				rows[i] = zabbix.Trend{
					ItemID: "11", Clock: strconv.Itoa(i * 3600), Num: "1", ValueAvg: "2", ValueMax: "3",
				}
			}
			rows[200].ValueMax = "200"
			return rows
		}
		return errors.New("unexpected RPC")
	}).Metrics()
	got, err := m.TrafficBatch(t.Context(), []zabbix.TrafficQuery{
		{HostID: "1", ItemID: "10", Till: 12000},
		{HostID: "1", ItemID: "11", Till: 201*3600 - 1, UseTrends: true},
	})
	if err != nil || len(got) != 2 {
		t.Fatalf("series=%d err=%v", len(got), err)
	}
	for i, count := range []int{12001, 201} {
		s := got[i].Series
		if got[i].Err != nil || s.SampleCount != count || !s.Partial || len(s.Points) > 720 ||
			s.PeakBPS == nil || *s.PeakBPS != float64(800*(i+1)) {
			t.Fatalf("series %d: count=%d partial=%t points=%d peak=%v err=%v", i, s.SampleCount, s.Partial, len(s.Points), s.PeakBPS, got[i].Err)
		}
	}
}

func TestReadTraffic_InvalidRatesAndWeightedTrends(t *testing.T) {
	t.Parallel()
	source := &trafficFixture{
		item: zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "0", Units: "Bps"},
		samples: []zabbix.MetricSample{
			{Clock: 2, Value: "NaN"}, {Clock: 1, Value: "0"}, {Clock: 3, Value: "Inf"},
			{Clock: 4, Value: "-1"}, {Clock: 5, Value: "1e308"}, {Clock: 7, Value: "50"},
		},
		trends: []zabbix.MetricTrend{
			{Clock: 3600, Avg: "30", Max: "200", Count: 3},
			{Clock: 0, Avg: "10", Max: "100", Count: 1},
			{Clock: 7200, Avg: "20", Max: "50", Count: 0},
			{Clock: 14400, Avg: "NaN", Max: "25", Count: 1},
			{Clock: 18000, Avg: "20", Max: "80", Count: 3},
		},
	}
	query := zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 5}
	samples := slices.Clone(source.samples)
	series, err := zabbix.ReadTraffic(t.Context(), source, query)
	if err != nil || !slices.Equal(samples, source.samples) || len(series.Points) != 5 || series.SampleCount != 1 ||
		series.PeakBPS == nil || *series.PeakBPS != 0 || series.Points[0].BPS == nil || *series.Points[0].BPS != 0 {
		t.Fatalf("unexpected history: %+v, err=%v", series, err)
	}
	for _, point := range series.Points[1:] {
		if point.BPS != nil {
			t.Errorf("invalid rate at %d treated as an observation", point.Clock)
		}
	}
	query.Till = 1000 * 3600
	query.UseTrends = true
	trends := slices.Clone(source.trends)
	series, err = zabbix.ReadTraffic(t.Context(), source, query)
	if err != nil || !slices.Equal(trends, source.trends) || series.SampleCount != 3 ||
		series.PeakBPS == nil || *series.PeakBPS != 1600 || len(series.Points) != 501 ||
		series.Points[0].BPS == nil || *series.Points[0].BPS != 200 ||
		series.Points[1].BPS != nil || series.Points[2].BPS != nil {
		t.Fatalf("weighted trends = count=%d points=%d peak=%v err=%v", series.SampleCount, len(series.Points), series.PeakBPS, err)
	}
}

func TestReadTraffic_TiedSecondsKeepMean(t *testing.T) {
	t.Parallel()
	// Thirteen rows exercise the sort's partitioning path. Reversing
	// the tied samples changes the rounded mean.
	source := &trafficFixture{
		item: zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "0", Units: "bps"},
	}
	for clock := int64(12); clock > 1; clock-- {
		source.samples = append(source.samples, zabbix.MetricSample{Clock: clock, Value: "0"})
	}
	source.samples = append(source.samples, zabbix.MetricSample{Clock: 1, Value: "5.2"}, zabbix.MetricSample{Clock: 1, Value: "25.1"})
	got, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 12})
	if err != nil || len(got.Points) != 12 || got.Points[0].BPS == nil || *got.Points[0].BPS != 15.150000000000002 {
		t.Fatalf("changed tied sample mean: %+v, %v", got, err)
	}
}

func TestReadTraffic_TrendHours(t *testing.T) {
	t.Parallel()
	source := &trafficFixture{
		item: zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "0", Units: "bps"},
		trends: []zabbix.MetricTrend{
			{Clock: 1, Avg: "999", Max: "999", Count: 1},
			{Clock: 3600, Avg: "10", Max: "20", Count: 1},
			{Clock: 3600, Avg: "30", Max: "40", Count: 3},
			{Clock: 3601, Avg: "999", Max: "999", Count: 1},
		},
	}
	query := zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 1, Till: 2, UseTrends: true}
	got, err := zabbix.ReadTraffic(t.Context(), source, query)
	if err != nil || got.SampleCount != 0 || got.PeakBPS != nil || len(got.Points) != 0 {
		t.Errorf("off-hour sample counted: %+v, err=%v", got, err)
	}
	query.From = 3600
	for _, till := range []int64{7199, 1000 * 3600} {
		query.Till = till
		got, err = zabbix.ReadTraffic(t.Context(), source, query)
		if err != nil || len(got.Points) == 0 || got.Points[0].BPS == nil || *got.Points[0].BPS != 25 ||
			got.SampleCount != 2 || got.PeakBPS == nil || *got.PeakBPS != 40 {
			t.Errorf("unexpected hourly statistics before %d: count=%d peak=%v err=%v", till, got.SampleCount, got.PeakBPS, err)
		}
		slices.Reverse(source.trends)
	}
}

func TestReadTraffic_RequiresRepresentableDecimalRates(t *testing.T) {
	t.Parallel()
	source := &trafficFixture{
		item: zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "0", Units: "bps", LastClock: 4, LastValue: "0x1p3"},
		samples: []zabbix.MetricSample{
			{Clock: 1, Value: "1_000"}, {Clock: 2, Value: "0x1p3"}, {Clock: 3, Value: "-1e-999"},
			{Clock: 4, Value: "1e-999"}, {Clock: 5, Value: "0.0e-99"}, {Clock: 6, Value: "1.5E+2"},
		},
	}
	got, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 6})
	if err != nil || len(got.Points) != 6 || got.SampleCount != 2 || got.PeakBPS == nil || *got.PeakBPS != 150 ||
		got.CurrentBPS != nil || got.Points[4].BPS == nil || *got.Points[4].BPS != 0 {
		t.Fatalf("decimal rates = %+v, err=%v", got, err)
	}
	for _, point := range got.Points[:4] {
		if point.BPS != nil {
			t.Errorf("invalid sample at %d counted as %g", point.Clock, *point.BPS)
		}
	}
}

func FuzzTrafficPoints(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5}, int64(3600), false)
	f.Add([]byte{255, 255, 0, 0, 27, 20, 234, 250}, int64(9223372036854775), true)
	f.Add([]byte{4, 0, 3, 0, 2, 0}, int64(0), false)
	f.Fuzz(func(t *testing.T, data []byte, seconds int64, trends bool) {
		if len(data) > 2048 {
			return
		}
		until := seconds % 9223372036854776
		if until < 0 {
			until = -until
		}
		source := &trafficFixture{item: zabbix.MonitoredItem{
			ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "0", Units: "Bps",
		}}
		var count, peak int
		for i := 1; i < len(data); i += 2 {
			clock := int64(data[i-1]) * until / 255
			value := int(data[i])
			raw := strconv.Itoa(value)
			if value == 255 {
				raw = "NaN"
			} else {
				count++
				peak = max(peak, value*8)
			}
			if trends && clock/3600*3600+3599 <= until {
				source.trends = append(source.trends, zabbix.MetricTrend{Clock: clock / 3600 * 3600, Avg: raw, Max: raw, Count: 1})
			} else {
				source.samples = append(source.samples, zabbix.MetricSample{Clock: clock, Value: raw})
			}
		}
		samples := slices.Clone(source.samples)
		series, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{
			HostID: "1", ItemID: "10", Till: until, UseTrends: trends,
		})
		if err != nil || series.SampleCount != count || len(series.Points) > 720 || !slices.Equal(samples, source.samples) {
			t.Fatalf("count=%d/%d points=%d err=%v", series.SampleCount, count, len(series.Points), err)
		}
		if (series.PeakBPS == nil) != (count == 0) || (count != 0 && *series.PeakBPS != float64(peak)) {
			t.Fatalf("peak=%v want=%d", series.PeakBPS, peak)
		}
		previous := int64(-1)
		for _, point := range series.Points {
			if point.Clock <= previous || point.Clock > until {
				t.Fatalf("unexpected clock %d after %d, till %d", point.Clock, previous, until)
			}
			if point.BPS != nil && (math.IsNaN(*point.BPS) || *point.BPS < 0 || *point.BPS > float64(peak)) {
				t.Fatalf("unexpected rate %g", *point.BPS)
			}
			previous = point.Clock
		}
	})
}
