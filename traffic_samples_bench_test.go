package zabbix

import (
	"strconv"
	"testing"
)

func BenchmarkHistoryPoints(b *testing.B) {
	for _, n := range []int{60, 12001} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			// history.get returns newest first. Keep the samples reusable so the
			// benchmark also exercises the caller-owned input contract.
			rows := make([]MetricSample, n)
			for i := range rows {
				rows[i] = MetricSample{Clock: int64(n-i) * 60, Value: strconv.Itoa((n - i) % 101)}
			}
			b.ReportAllocs()
			for b.Loop() {
				historyPoints(rows, 0, int64(n)*60, MetricValueFloat, RateUnitBytesPerSecond)
			}
		})
	}
}

func BenchmarkTrendPoints(b *testing.B) {
	for _, tc := range []struct {
		name  string
		rows  int
		hours int64
	}{
		{"week", 168, 168},
		{"probe", 201, 201},
		{"weighted", 201, 1440},
	} {
		b.Run(tc.name, func(b *testing.B) {
			rows := make([]MetricTrend, tc.rows)
			for i := range rows {
				rows[i] = MetricTrend{
					Clock: int64(i) * 3600, Count: int64(1 + i%60),
					Avg: strconv.Itoa(i % 100), Max: "123",
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				g := newHourGrid(0, tc.hours*3600-1)
				g.addTrends(rows, 0, tc.hours*3600-1, 8)
				g.points()
			}
		})
	}
}
