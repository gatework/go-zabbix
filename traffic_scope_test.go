package zabbix_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestTrafficSeriesLatestInvalidJSON(t *testing.T) {
	t.Parallel()
	for _, invalid := range []bool{false, true} {
		raw, err := json.Marshal(zabbix.TrafficSeries{LatestInvalid: invalid})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		value, found := fields["latest_invalid"]
		if found != invalid || found && value != true || fields["invalid"] != false || fields["partial"] != false {
			t.Fatalf("LatestInvalid = %t encoded as %s", invalid, raw)
		}
	}
}

func TestMetricsBatchRejectsUnrequestedMetadata(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		foreignHost bool
		itemID      string
	}{
		{"foreign host", true, ""},
		{"foreign item", false, "20"},
		{"item of missing host", false, "11"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var samples atomic.Int32
			m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				switch rpc.Method {
				case "host.get":
					hosts := []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
					if tc.foreignHost {
						return append(hosts, zabbix.Host{HostID: "3"})
					}
					return hosts
				case "item.get":
					if tc.foreignHost || len(rpc.Params.ItemIDs) != 1 || rpc.Params.ItemIDs[0] != "10" {
						t.Errorf("unexpected lookup after host resolution, items = %v", rpc.Params.ItemIDs)
					}
					return []zabbix.Item{rateItem("1", "10"), rateItem("2", tc.itemID)}
				}
				samples.Add(1)
				return errors.New("unexpected sampling")
			}).Metrics()
			resolved, err := m.ResolveRateBindings(t.Context(), []zabbix.RateBinding{{HostID: "1", ItemID: "10"}, {HostID: "2", ItemID: "11"}})
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || resolved != nil {
				t.Errorf("bindings = %d, err = %v", len(resolved), err)
			}
			results, err := m.TrafficBatch(t.Context(), []zabbix.TrafficQuery{{HostID: "1", ItemID: "10"}, {HostID: "2", ItemID: "11"}})
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || results != nil || samples.Load() != 0 {
				t.Errorf("results = %d, samples = %d, err = %v", len(results), samples.Load(), err)
			}
		})
	}
}

func TestReadTrafficLatestDoesNotAffectPeriod(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                 string
		lastClock            int64
		useTrends, badSample bool
	}{
		{"latest before window", 700, false, false},
		{"latest in window", 1000, false, false},
		{"latest in trend hour", 3599, true, false},
		{"invalid history remains partial", 700, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			source := &trafficFixture{
				item:    zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", Units: "bps", ValueType: "3", LastClock: tc.lastClock, LastValue: "bad"},
				samples: []zabbix.MetricSample{{Clock: 1000, Value: "0"}},
				trends:  []zabbix.MetricTrend{{Clock: 0, Count: 2, Avg: "0", Max: "0"}},
			}
			q := zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 999, Till: 1000}
			if tc.useTrends {
				q.From, q.Till, q.UseTrends = 0, 3599, true
			}
			if tc.badSample {
				source.samples[0].Value = "bad"
			}
			got, err := zabbix.ReadTraffic(t.Context(), source, q)
			if err != nil || !got.LatestInvalid || got.CurrentBPS != nil || got.LastSampleAt == nil || *got.LastSampleAt != tc.lastClock ||
				got.Invalid != tc.badSample || got.Partial != tc.badSample {
				t.Fatalf("series = %+v, err = %v", got, err)
			}
			if !tc.badSample && (got.PeakBPS == nil || *got.PeakBPS != 0 || got.SampleCount != 1) {
				t.Fatalf("lost valid zero rate, series = %+v", got)
			}
		})
	}
}

func TestReadTrafficLatestStorageType(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		storage zabbix.MetricValueType
		value   string
		want    float64
		invalid bool
	}{
		{"unsigned fractional", zabbix.MetricValueUnsigned, "1.5", 0, true},
		{"unsigned exponent", zabbix.MetricValueUnsigned, "2e3", 0, true},
		{"unsigned overflow", zabbix.MetricValueUnsigned, "18446744073709551616", 0, true},
		{"unsigned max", zabbix.MetricValueUnsigned, "18446744073709551615", float64(18446744073709551615) * 8, false},
		{"unsigned zero", zabbix.MetricValueUnsigned, "0", 0, false},
		{"float fractional", zabbix.MetricValueFloat, "1.5", 12, false},
		{"float exponent", zabbix.MetricValueFloat, "2e3", 16000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			source := &trafficFixture{
				item:   zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", Units: "Bps", ValueType: tc.storage, LastClock: 3599, LastValue: tc.value},
				trends: []zabbix.MetricTrend{{Clock: 0, Count: 2, Avg: "1.5", Max: "2"}},
			}
			got, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 3599, UseTrends: true})
			if err != nil || got.Partial || got.Invalid || len(got.Points) != 1 || got.Points[0].BPS == nil || *got.Points[0].BPS != 12 {
				t.Fatalf("fractional average lost, series = %+v, err = %v", got, err)
			}
			if got.LatestInvalid != tc.invalid || (got.CurrentBPS == nil) != tc.invalid || got.CurrentBPS != nil && *got.CurrentBPS != tc.want {
				t.Fatalf("latest %q, storage %q, invalid = %t, current = %v", tc.value, tc.storage, got.LatestInvalid, got.CurrentBPS)
			}
		})
	}
}

func TestReadTrafficHistoryStorageType(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		kind    zabbix.MetricValueType
		input   string
		invalid bool
	}{
		{zabbix.MetricValueUnsigned, "1.5", true},
		{zabbix.MetricValueUnsigned, "18446744073709551616", true},
		{zabbix.MetricValueUnsigned, "0", false},
		{zabbix.MetricValueFloat, "1.5", false},
	} {
		for _, trends := range []bool{false, true} {
			source := &trafficFixture{
				item:    zabbix.MonitoredItem{ID: "10", HostID: "1", Status: "0", State: "0", ValueType: test.kind, Units: "Bps", LastClock: 3600, LastValue: "1"},
				trends:  []zabbix.MetricTrend{{Clock: 0, Avg: "0.5", Max: "1", Count: 2}},
				samples: []zabbix.MetricSample{{Clock: 3600, Value: test.input}},
			}
			q := zabbix.TrafficQuery{HostID: "1", ItemID: "10", From: 3600, Till: 3600, UseTrends: trends}
			want := 1
			if trends {
				q.From = 0
				want++
			}
			if test.invalid {
				want--
			}
			got, err := zabbix.ReadTraffic(t.Context(), source, q)
			if err != nil || got.LatestInvalid || got.Invalid != test.invalid || got.Partial != test.invalid || got.SampleCount != want || got.CurrentBPS == nil || *got.CurrentBPS != 8 {
				t.Errorf("storage=%s sample=%s trends=%t count=%d invalid=%t partial=%t err=%v", test.kind, test.input, trends, got.SampleCount, got.Invalid, got.Partial, err)
			}
		}
	}
}
