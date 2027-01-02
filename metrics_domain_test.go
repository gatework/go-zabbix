package zabbix_test

import (
	"errors"
	"testing"
	"time"

	"github.com/gatework/go-zabbix"
)

func TestItemLatestSampleTime(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, clock, ns string
		want            time.Time
		invalid         bool
	}{
		{name: "not requested"},
		{name: "unsampled", clock: "0", ns: "0"},
		{name: "seconds only", clock: "21", want: time.Unix(21, 0).UTC()},
		{name: "nanoseconds", clock: "21", ns: "999999999", want: time.Unix(21, 999999999).UTC()},
		{name: "missing clock", ns: "1", invalid: true},
		{name: "zero clock", clock: "0", ns: "1", invalid: true},
		{name: "invalid precision", clock: "1", ns: "1000000000", invalid: true},
		{name: "last millisecond", clock: "9223372036854775", ns: "807999999", want: time.Unix(9223372036854775, 807999999).UTC()},
		{name: "millisecond overflow within second", clock: "9223372036854775", ns: "808000000", invalid: true},
		{name: "milliseconds overflow", clock: "9223372036854776", invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			item := zabbix.Item{LastClock: tc.clock, LastNS: tc.ns}
			got, ok, err := item.LatestSampleTime()
			if got != tc.want || ok != !tc.want.IsZero() || (err != nil) != tc.invalid || tc.invalid && !errors.Is(err, zabbix.MetricErrorInvalidData) {
				t.Fatalf("latest sample = %v, %v, %v", got, ok, err)
			}
		})
	}
}

func TestRateUnitParseBPS(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		unit  zabbix.RateUnit
		value string
		want  float64
		ok    bool
	}{
		{"bits", "bps", "12.5", 12.5, true},
		{"bytes", "Bps", "1.25", 10, true},
		{"zero", "Bps", "0", 0, true},
		{"counter", "B", "2", 0, false},
		{"missing", "", "1", 0, false},
		{"underflow", "bps", "1e-500", 0, false},
		{"overflow", "Bps", "1e308", 0, false},
		{"negative", "bps", "-1", 0, false},
		{"hex", "bps", "0x1p3", 0, false},
		{"NaN", "bps", "NaN", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got, ok := tc.unit.ParseBPS(tc.value); got != tc.want || ok != tc.ok {
				t.Fatalf("ParseBPS = %v, %v", got, ok)
			}
		})
	}
}

func TestHistoryQueryRequiresNumericType(t *testing.T) {
	t.Parallel()
	for _, v := range []zabbix.MetricValueType{"", "1", "03"} {
		t.Run("type="+string(v), func(t *testing.T) {
			t.Parallel()
			m, requests := metricsFixture(t, map[string]any{"result": []any{}})
			_, err := m.History(t.Context(), zabbix.HistoryQuery{ItemID: "1", ValueType: v})
			if !errors.Is(err, zabbix.MetricErrorUnavailable) || len(requests) != 0 {
				t.Fatalf("non-numeric query reached server or unexpected error: %v", err)
			}
		})
	}
}

func TestReadTrafficTimestampOverflow(t *testing.T) {
	t.Parallel()
	source := &trafficFixture{item: zabbix.MonitoredItem{
		ID: "10", HostID: "1", Status: "0", State: "0", ValueType: zabbix.MetricValueUnsigned, Units: "bps",
		LastClock: 9223372036854775, LastNS: 808000000,
	}}
	_, err := zabbix.ReadTraffic(t.Context(), source, zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 1})
	if !errors.Is(err, zabbix.MetricErrorInvalidData) {
		t.Fatalf("overflow error = %v", err)
	}
}

func TestMonitoredItemRateRequiresIdentity(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		host zabbix.HostID
		item zabbix.ItemID
	}{
		{"missing owner", "", "10"},
		{"zero owner", "0", "10"},
		{"missing item", "1", ""},
		{"ambiguous item", "1", "010"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			item := zabbix.MonitoredItem{ID: tc.item, HostID: tc.host, Status: "0", Units: "bps", ValueType: zabbix.MetricValueUnsigned}
			if item.IsRateFor(tc.host) {
				t.Fatalf("accepted host %q with item %q", tc.host, tc.item)
			}
		})
	}
}
