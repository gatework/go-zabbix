package zabbix_test

import (
	"math"
	"strings"
	"testing"

	"github.com/gatework/go-zabbix"
)

func readPeakFixture(t *testing.T, kind zabbix.MetricValueType, rows ...zabbix.MetricTrend) zabbix.TrafficSeries {
	t.Helper()
	source := &trafficFixture{trends: rows, item: zabbix.MonitoredItem{
		ID: "10", HostID: "1", Status: "0", State: "0", ValueType: kind, Units: zabbix.RateUnitBytesPerSecond,
	}}
	series, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{
		HostID: "1", ItemID: "10", Till: int64(len(rows))*3600 - 1, UseTrends: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return series
}

func TestTrafficTrendPeakStorageType(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		kind zabbix.MetricValueType
		max  string
		want float64
	}{
		{"floating point", zabbix.MetricValueFloat, "1.75", 1.75},
		{"decimal", zabbix.MetricValueUnsigned, "0002.000", 2},
		{"positive exponent", zabbix.MetricValueUnsigned, "1.5e+1", 15},
		{"negative exponent", zabbix.MetricValueUnsigned, "2000e-3", 2},
		{"fraction leading zeros", zabbix.MetricValueUnsigned, "0.00200E3", 2},
		{"large scale", zabbix.MetricValueUnsigned, "2" + strings.Repeat("0", 1024) + "e-1024", 2},
		{"max", zabbix.MetricValueUnsigned, "18446744073709551615", math.MaxUint64},
		{"max exponent", zabbix.MetricValueUnsigned, "1.8446744073709551615E+19", math.MaxUint64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := readPeakFixture(t, tc.kind, zabbix.MetricTrend{Count: 2, Avg: "1.5", Max: tc.max})
			if got.Partial || got.SampleCount != 1 || got.PeakBPS == nil || *got.PeakBPS != tc.want*8 ||
				len(got.Points) != 1 || got.Points[0].BPS == nil || *got.Points[0].BPS != 12 {
				t.Fatalf("unexpected trend peak or weighted average: %+v", got)
			}
		})
	}
}

func TestTrafficTrendPeakInvalidUnsigned(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, max string }{
		{"fraction", "1.75"},
		{"below one", "0.1"},
		{"fraction hidden by rounding", "9007199254740992.0000000001"},
		{"fractional exponent", "2001e-3"},
		{"overflow", "18446744073709551616"},
		{"overflow exponent", "1.8446744073709551616e19"},
		{"huge exponent", "1e1000000000"},
		{"negative exponent", "1e-1000000000"},
		{"out of range exponent", "1e+" + strings.Repeat("9", 1024)},
		{"negative", "-2"},
		{"repeated dot", "2.0.0"},
		{"missing exponent", "2e"},
		{"Go literal", "0x2p0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := readPeakFixture(t, zabbix.MetricValueUnsigned, zabbix.MetricTrend{Count: 2, Avg: "0", Max: tc.max})
			if !got.Partial || !got.Invalid || !got.Missing || got.SampleCount != 0 || got.PeakBPS != nil || len(got.Points) != 0 {
				t.Fatalf("invalid unsigned maximum contributed to series: %+v", got)
			}
		})
	}
}

func TestTrafficTrendPeakRetainsValidHours(t *testing.T) {
	t.Parallel()
	got := readPeakFixture(t, zabbix.MetricValueUnsigned,
		zabbix.MetricTrend{Count: 1, Avg: "0", Max: "0.0e3"},
		zabbix.MetricTrend{Clock: 3600, Count: 2, Avg: "1.5", Max: "2.5"},
		zabbix.MetricTrend{Clock: 7200, Count: 2, Avg: "1.5", Max: "2.0"},
	)
	if !got.Partial || !got.Invalid || !got.Missing || got.SampleCount != 2 || got.PeakBPS == nil ||
		*got.PeakBPS != 16 || len(got.Points) != 3 || got.Points[0].BPS == nil || *got.Points[0].BPS != 0 ||
		got.Points[1].BPS != nil || got.Points[2].BPS == nil || *got.Points[2].BPS != 12 {
		t.Fatalf("unexpected handling of valid and invalid hours: %+v", got)
	}
}
