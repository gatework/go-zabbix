package zabbix_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetricsHistoryStableNewestFirst(t *testing.T) {
	t.Parallel()
	m := newMetricClient(t, func(_ context.Context, _ metricRPC) any {
		return []zabbix.HistoryValue{
			{ItemID: "10", Clock: "1", Value: "1"},
			{ItemID: "10", Clock: "3", Value: "8"},
			{ItemID: "10", Clock: "4", Value: "9"},
			{ItemID: "10", Clock: "2", Value: "3"},
			{ItemID: "10", Clock: "3", Value: "7"},
		}
	}).Metrics()
	got, err := m.History(t.Context(), zabbix.HistoryQuery{
		ItemID: "10", ValueType: zabbix.MetricValueUnsigned, Window: zabbix.MetricWindow{From: 1, Till: 3},
	})
	want := []zabbix.MetricSample{{Clock: 3, Value: "8"}, {Clock: 3, Value: "7"}, {Clock: 2, Value: "3"}, {Clock: 1, Value: "1"}}
	if err != nil || got.Truncated || !slices.Equal(got.Samples, want) {
		t.Fatalf("history = %+v, %v", got, err)
	}
}

func TestMetricsHistoryOrdersBeforeProbe(t *testing.T) {
	t.Parallel()
	rows := make([]zabbix.HistoryValue, 12002)
	for i := range rows {
		rows[i] = zabbix.HistoryValue{ItemID: "10", Clock: strconv.Itoa(i), Value: "1"}
	}
	rows[1].Value = "900"
	m := newMetricClient(t, func(_ context.Context, _ metricRPC) any { return rows }).Metrics()
	q := zabbix.HistoryQuery{ItemID: "10", ValueType: zabbix.MetricValueUnsigned, Window: zabbix.MetricWindow{Till: 12001}}
	result, err := m.History(t.Context(), q)
	if err != nil || !result.Truncated || len(result.Samples) != 12001 {
		t.Fatalf("samples = %d, truncated = %v, err = %v", len(result.Samples), result.Truncated, err)
	}
	if first, last := result.Samples[0], result.Samples[12000]; first.Clock != 12001 || last.Clock != 1 || last.Value != "900" {
		t.Fatalf("newest = %+v, probe = %+v", first, last)
	}
	// The oldest row would be discarded after sorting. Its identity still matters.
	rows[0].ItemID = "11"
	result, err = m.History(t.Context(), q)
	if !errors.Is(err, zabbix.MetricErrorInvalidData) || !result.Truncated || result.Samples != nil {
		t.Fatalf("foreign row discarded without validation, samples = %d, err = %v", len(result.Samples), err)
	}
}
