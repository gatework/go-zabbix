package zabbix

import (
	"cmp"
	"context"
	"slices"
	"strconv"
)

// MetricWindow covers both endpoints, in Unix seconds. Zero is a valid bound.
type MetricWindow struct {
	From int64
	Till int64
}

// Valid reports whether the interval is ordered and representable in milliseconds.
func (w MetricWindow) Valid() bool { return validMetricWindow(w.From, w.Till) }

// HistoryQuery selects one numeric item's history in a fixed window.
type HistoryQuery struct {
	ItemID    ItemID
	ValueType MetricValueType
	Window    MetricWindow
}

// HistoryResult retains up to 12001 samples, including the truncation probe.
// Truncated reflects the raw response before filtering to the requested window.
type HistoryResult struct {
	Samples   []MetricSample
	Truncated bool
}

// TrendQuery selects one item's hourly aggregates in a fixed window.
type TrendQuery struct {
	ItemID ItemID
	Window MetricWindow
}

// TrendResult retains up to 201 unordered aggregates, including the truncation
// probe. Truncated reflects the raw response before window filtering.
type TrendResult struct {
	Trends    []MetricTrend
	Truncated bool
}

// History reads numeric samples, newest first. Samples from the same second
// keep their original order. Check Truncated before presenting the range as
// complete. An error discards every sample.
func (m Metrics) History(ctx context.Context, q HistoryQuery) (HistoryResult, error) {
	if !q.Window.Valid() {
		return HistoryResult{}, MetricErrorInvalidQuery
	}
	if !metricIdentifier.MatchString(string(q.ItemID)) || !q.ValueType.Numeric() {
		return HistoryResult{}, MetricErrorUnavailable
	}
	history := ItemValueTypeFloat
	if q.ValueType == MetricValueUnsigned {
		history = ItemValueTypeUnsigned
	}
	rows, err := m.query(ctx, func(ctx context.Context) ([]metricReading, error) {
		return getListWithDecoder(ctx, m.client, "history.get", HistoryGetParams{
			Output: Fields("itemid", "clock", "value"), ItemIDs: []ItemID{q.ItemID}, History: &history,
			TimeFrom: &q.Window.From, TimeTill: &q.Window.Till,
			SortField: []string{"clock"}, SortOrder: []string{"DESC"}, Limit: 12001,
		}, decodeMetricReadings)
	})
	if err != nil {
		return HistoryResult{}, err
	}
	partial := len(rows) > 12000
	// The server may ignore either order or limit. Validate every row and
	// compact the private response before choosing the newest 12,001.
	window := rows[:0]
	for _, r := range rows {
		if !r.Clock.set || r.Clock.seconds < 0 || r.Clock.seconds > maxMetricClock || ItemID(r.ItemID.text) != q.ItemID {
			return HistoryResult{Truncated: partial}, MetricErrorInvalidData
		}
		if r.Clock.seconds >= q.Window.From && r.Clock.seconds <= q.Window.Till {
			window = append(window, r)
		}
	}
	newestFirst := func(a, b metricReading) int { return cmp.Compare(b.Clock.seconds, a.Clock.seconds) }
	if !slices.IsSortedFunc(window, newestFirst) {
		slices.SortStableFunc(window, newestFirst)
	}
	result := make([]MetricSample, min(len(window), 12001))
	for i := range result {
		result[i] = MetricSample{Clock: window[i].Clock.seconds, Value: window[i].Value.text}
	}
	return HistoryResult{Samples: result, Truncated: partial}, nil
}

// Trends reads unordered hourly aggregates. An error discards every row.
func (m Metrics) Trends(ctx context.Context, q TrendQuery) (TrendResult, error) {
	if !q.Window.Valid() {
		return TrendResult{}, MetricErrorInvalidQuery
	}
	if !metricIdentifier.MatchString(string(q.ItemID)) {
		return TrendResult{}, MetricErrorUnavailable
	}
	// Zabbix 7.4 does not sort trend.get. The circuit view queries one item over
	// seven days; the extra row detects an incomplete response if that bound is
	// exceeded. The service orders the observed points before presentation.
	rows, err := m.query(ctx, func(ctx context.Context) ([]Trend, error) {
		return m.client.Trend().Get(ctx, TrendGetParams{
			Output: Fields("itemid", "clock", "num", "value_avg", "value_max"), ItemIDs: []ItemID{q.ItemID},
			TimeFrom: &q.Window.From, TimeTill: &q.Window.Till, Limit: 201,
		})
	})
	if err != nil {
		return TrendResult{}, err
	}
	partial := len(rows) > 200
	// Apply the same full-response validation and probe policy as History.
	result := make([]MetricTrend, 0, min(len(rows), 201))
	for _, r := range rows {
		clock, err := strconv.ParseInt(r.Clock, 10, 64)
		count, e := strconv.ParseInt(r.Num, 10, 64)
		if err != nil || e != nil || clock < 0 || clock > maxMetricClock || count < 0 || r.ItemID != q.ItemID {
			return TrendResult{Truncated: partial}, MetricErrorInvalidData
		}
		if clock >= q.Window.From && clock <= q.Window.Till && len(result) < cap(result) {
			result = append(result, MetricTrend{Clock: clock, Avg: r.ValueAvg, Max: r.ValueMax, Count: count})
		}
	}
	return TrendResult{Trends: result, Truncated: partial}, nil
}
