package zabbix

import (
	"context"
	"strconv"
)

// History reads up to 12001 observations, retaining the truncation probe.
// Partial is true above 12000; callers must not present the range as complete.
func (m Metrics) History(ctx context.Context, id ItemID, valueType string, from, till int64) ([]MetricSample, bool, error) {
	if !validMetricWindow(from, till) {
		return nil, false, MetricErrorInvalidQuery
	}
	if !metricIdentifier.MatchString(string(id)) || (valueType != "0" && valueType != "3") {
		return nil, false, MetricErrorUnavailable
	}
	history := ItemValueTypeFloat
	if valueType == "3" {
		history = ItemValueTypeUnsigned
	}
	rows, err := queryMetrics(ctx, m, func(ctx context.Context) ([]metricReading, error) {
		return getListWithDecoder(ctx, m.client, "history.get", HistoryGetParams{
			Output: Fields("itemid", "clock", "value"), ItemIDs: []ItemID{id}, History: &history,
			TimeFrom: &from, TimeTill: &till,
			SortField: []string{"clock"}, SortOrder: []string{"DESC"}, Limit: 12001,
		}, decodeMetricReadings)
	})
	if err != nil {
		return nil, false, err
	}
	partial := len(rows) > 12000
	// Keep the probe for peaks, but validate every returned row even if
	// the server ignored the requested limit.
	result := make([]MetricSample, 0, min(len(rows), 12001))
	for _, r := range rows {
		if !r.Clock.set || r.Clock.seconds < 0 || ItemID(r.ItemID.text) != id {
			return nil, partial, MetricErrorInvalidData
		}
		if r.Clock.seconds >= from && r.Clock.seconds <= till && len(result) < cap(result) {
			result = append(result, MetricSample{Clock: r.Clock.seconds, Value: r.Value.text})
		}
	}
	return result, partial, nil
}

// Trends reads up to 201 hourly aggregates, retaining the truncation probe.
// Results are not ordered by Zabbix; Partial is true above 200.
func (m Metrics) Trends(ctx context.Context, id ItemID, from, till int64) ([]MetricTrend, bool, error) {
	if !validMetricWindow(from, till) {
		return nil, false, MetricErrorInvalidQuery
	}
	if !metricIdentifier.MatchString(string(id)) {
		return nil, false, MetricErrorUnavailable
	}
	// Zabbix 7.4 does not sort trend.get. The circuit view queries one item over
	// seven days; the extra row detects an incomplete response if that bound is
	// exceeded. The service orders the observed points before presentation.
	rows, err := queryMetrics(ctx, m, func(ctx context.Context) ([]Trend, error) {
		return m.client.Trend().Get(ctx, TrendGetParams{
			Output: Fields("itemid", "clock", "num", "value_avg", "value_max"), ItemIDs: []ItemID{id},
			TimeFrom: &from, TimeTill: &till, Limit: 201,
		})
	})
	if err != nil {
		return nil, false, err
	}
	partial := len(rows) > 200
	// Apply the same full-response validation and probe policy as History.
	result := make([]MetricTrend, 0, min(len(rows), 201))
	for _, r := range rows {
		clock, err := strconv.ParseInt(r.Clock, 10, 64)
		count, e := strconv.ParseInt(r.Num, 10, 64)
		if err != nil || e != nil || clock < 0 || count < 0 || r.ItemID != id {
			return nil, partial, MetricErrorInvalidData
		}
		if clock >= from && clock <= till && len(result) < cap(result) {
			result = append(result, MetricTrend{Clock: clock, Avg: r.ValueAvg, Max: r.ValueMax, Count: count})
		}
	}
	return result, partial, nil
}
