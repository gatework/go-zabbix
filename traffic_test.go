package zabbix_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/gatework/go-zabbix"
)

type trafficFixture struct {
	samples   []zabbix.MetricSample
	trends    []zabbix.MetricTrend
	item      zabbix.MonitoredItem
	partial   bool
	itemCalls int
}

func (s *trafficFixture) Host(context.Context, zabbix.HostID) (zabbix.MonitoredHost, error) {
	return zabbix.MonitoredHost{ID: "1", Name: "router", Host: "router", Status: "0", MaintenanceStatus: "0"}, nil
}

func (s *trafficFixture) Item(context.Context, zabbix.ItemID) (zabbix.MonitoredItem, error) {
	s.itemCalls++
	return s.item, nil
}

func (s *trafficFixture) History(context.Context, zabbix.HistoryQuery) (zabbix.HistoryResult, error) {
	return zabbix.HistoryResult{Samples: s.samples, Truncated: s.partial}, nil
}

func (s *trafficFixture) Trends(context.Context, zabbix.TrendQuery) (zabbix.TrendResult, error) {
	return zabbix.TrendResult{Trends: s.trends, Truncated: s.partial}, nil
}

func TestReadTraffic_GoAdminGolden(t *testing.T) {
	t.Parallel()
	// Captured from go-admin 2d919862 before moving its implementation. The
	// legacy millisecond tuples deliberately differ from the SDK's typed points.
	data, err := os.ReadFile("testdata/traffic_go_admin.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name       string
		From, Till int64
		Units      string
		Trends     bool
		Samples    []zabbix.MetricSample
		Aggregates []zabbix.MetricTrend
		Points     [][2]*float64
		Peak       *float64
		Count      int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 16 {
		t.Fatalf("golden case count = %d", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			source := &trafficFixture{samples: tc.Samples, trends: tc.Aggregates, item: zabbix.MonitoredItem{
				ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "0", Units: zabbix.RateUnit(tc.Units),
			}}
			// The legacy trend vectors are keyed by hour starts. Include the
			// full last hour to test identical aggregates under inclusive bounds.
			till := tc.Till
			if tc.Trends {
				till += 3599
			}
			got, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{
				HostID: "1", ItemID: "10", From: tc.From, Till: till, UseTrends: tc.Trends,
			})
			if err != nil {
				t.Fatal(err)
			}
			want := make([]zabbix.TrafficPoint, 0, len(tc.Points))
			for _, point := range tc.Points {
				want = append(want, zabbix.TrafficPoint{Clock: int64(*point[0] / 1000), BPS: point[1]})
			}
			if !reflect.DeepEqual(got.Points, want) || !reflect.DeepEqual(got.PeakBPS, tc.Peak) || got.SampleCount != tc.Count {
				t.Fatalf("traffic changed: points=%d/%d count=%d/%d peak=%v/%v", len(got.Points), len(want), got.SampleCount, tc.Count, got.PeakBPS, tc.Peak)
			}
		})
	}
}

func TestReadTraffic_NilSource(t *testing.T) {
	t.Parallel()
	q := zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 1, Till: 2}
	for _, source := range []zabbix.TrafficSource{nil, (*trafficFixture)(nil), (*zabbix.Metrics)(nil)} {
		if _, err := zabbix.ReadTraffic(t.Context(), source, q); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
			t.Fatalf("nil %T source = %v", source, err)
		}
	}
}

func TestReadTraffic_CurrentOwnershipAndPartial(t *testing.T) {
	t.Parallel()
	source := &trafficFixture{partial: true,
		item:    zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "0", Units: "Bps", LastValue: "2", LastClock: 3900},
		samples: []zabbix.MetricSample{{Clock: 3900, Value: "100"}},
	}
	query := zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 400, Till: 4000}
	got, err := zabbix.ReadTraffic(t.Context(), source, query)
	if err != nil || !got.Partial || got.CurrentBPS == nil || *got.CurrentBPS != 16 || got.PeakBPS == nil || *got.PeakBPS != 800 || got.Stale {
		t.Fatalf("rate result = %+v, %v", got, err)
	}
	source.item.LastClock = 3000
	got, err = zabbix.ReadTraffic(t.Context(), source, query)
	if err != nil || !got.Stale || got.CurrentBPS != nil || got.LastSampleAt == nil || *got.LastSampleAt != 3000 {
		t.Fatalf("stale result = %+v, %v", got, err)
	}
	source.item.HostID = "2"
	if _, err := zabbix.ReadTraffic(t.Context(), source, query); !errors.Is(err, zabbix.MetricErrorUnavailable) {
		t.Fatalf("wrong host error = %v", err)
	}
	query.HostID = "2"
	source.itemCalls = 0
	if _, err := zabbix.ReadTraffic(t.Context(), source, query); !errors.Is(err, zabbix.MetricErrorUnavailable) || source.itemCalls != 0 {
		t.Fatalf("wrong host lookup continued to item query: calls=%d, err=%v", source.itemCalls, err)
	}
}

func TestMetrics_ZeroValueAndTimeBounds(t *testing.T) {
	t.Parallel()
	var client zabbix.Client
	if _, err := client.Metrics().Host(t.Context(), "1"); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
		t.Fatalf("zero client = %v", err)
	}
	for _, bounds := range [][2]int64{{-1, 1}, {2, 1}, {0, 9223372036854776}} {
		t.Run(fmt.Sprint(bounds), func(t *testing.T) {
			t.Parallel()
			if _, err := client.Metrics().History(t.Context(), zabbix.HistoryQuery{ItemID: "1", ValueType: zabbix.MetricValueFloat, Window: zabbix.MetricWindow{From: bounds[0], Till: bounds[1]}}); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
				t.Fatalf("invalid bounds = %v", err)
			}
		})
	}
}

func TestReadTraffic_LongTrendsAreBounded(t *testing.T) {
	t.Parallel()
	source := &trafficFixture{item: zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "0", Units: "bps"},
		trends: []zabbix.MetricTrend{{Clock: 0, Avg: "10", Max: "100", Count: 1}, {Clock: 3600, Avg: "30", Max: "200", Count: 3}},
	}
	got, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 0, Till: 9223372036854775, UseTrends: true})
	if err != nil || len(got.Points) > 720 || len(got.Points) == 0 || got.Points[0].BPS == nil || *got.Points[0].BPS != 25 || *got.PeakBPS != 200 {
		t.Fatalf("long trends: points=%d result=%+v err=%v", len(got.Points), got, err)
	}
}

func ExampleReadTraffic() {
	source := &trafficFixture{item: zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", ValueType: "3", Units: "Bps"},
		samples: []zabbix.MetricSample{{Clock: 3600, Value: "125"}},
	}
	series, err := zabbix.ReadTraffic(context.Background(), source, zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 3500, Till: 3700})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(*series.PeakBPS, series.Partial)
	// Output: 1000 false
}

func TestReadTraffic_RequiresNormalItemState(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"", "1", "unknown"} {
		item := zabbix.MonitoredItem{
			ID: "10", HostID: "1", Status: "0", State: state,
			ValueType: "3", Units: zabbix.RateUnitBitsPerSecond,
		}
		source := &trafficFixture{item: item, samples: []zabbix.MetricSample{{Clock: 3600, Value: "42"}}}
		q := zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 3600, Till: 3660}
		series, err := zabbix.ReadTraffic(t.Context(), source, q)
		if !item.IsRateFor("1") || !errors.Is(err, zabbix.MetricErrorUnavailable) || series.SampleCount != 0 {
			t.Errorf("state %q, err=%v, samples=%d", state, err, series.SampleCount)
		}
	}
}

type canceledLookup struct {
	*trafficFixture
	onHost bool
	cancel context.CancelFunc
}

func (s canceledLookup) Host(ctx context.Context, id zabbix.HostID) (zabbix.MonitoredHost, error) {
	if s.onHost {
		s.cancel()
		return zabbix.MonitoredHost{}, nil
	}
	return s.trafficFixture.Host(ctx, id)
}

func (s canceledLookup) Item(context.Context, zabbix.ItemID) (zabbix.MonitoredItem, error) {
	s.cancel()
	return zabbix.MonitoredItem{}, nil
}

func TestReadTraffic_CanceledLookup(t *testing.T) {
	t.Parallel()
	for _, onHost := range []bool{true, false} {
		ctx, cancel := context.WithCancel(t.Context())
		source := canceledLookup{trafficFixture: &trafficFixture{}, onHost: onHost, cancel: cancel}
		_, err := zabbix.ReadTraffic(ctx, source, zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 3600})
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Errorf("cancel during lookup (host=%v) returned %v", onHost, err)
		}
	}
}
