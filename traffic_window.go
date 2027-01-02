package zabbix

import "context"

// Zabbix timestamps a trend at the start of the UTC hour it summarizes.
// A query ending at 11:05 must not include a peak at 11:50. Use half-open
// boundaries to give every second to exactly one reader.
func (s *TrafficSeries) readTrendWindow(ctx context.Context, source MetricReader, q TrafficQuery, first, end int64) error {
	grid := newHourGrid(q.From, q.Till)
	result, err := source.Trends(ctx, TrendQuery{
		ItemID: s.Item.ID, Window: MetricWindow{From: first, Till: end - 1},
	})
	if err != nil {
		return err
	}
	truncated := result.Truncated
	grid.addTrends(result.Trends, first, end-1, s.Item.ValueType, s.Item.Units)
	for _, edge := range [][2]int64{{q.From, first - 1}, {end, q.Till}} {
		if edge[0] > edge[1] {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		history, err := source.History(ctx, HistoryQuery{
			ItemID: s.Item.ID, ValueType: s.Item.ValueType,
			Window: MetricWindow{From: edge[0], Till: edge[1]},
		})
		if err != nil {
			return err
		}
		truncated = truncated || history.Truncated
		grid.addHistory(history.Samples, edge[0], edge[1], s.Item.ValueType, s.Item.Units)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.Points, s.PeakBPS, s.SampleCount = grid.points(), grid.peak, grid.valid
	s.Invalid, s.Truncated = grid.invalid, truncated
	s.Missing = grid.gap || int64(len(grid.covered)) != grid.hours
	return nil
}

type trendBucket struct {
	mean, weight float64
	invalid      bool
}

// The grid keeps one weighted mean per plot bucket. A coverage count for
// distinct hours detects gaps even when the plot needs downsampling.
type hourGrid struct {
	from, first, hours, step int64
	buckets                  []trendBucket
	covered                  map[int64]bool
	peak                     *float64
	valid                    int
	invalid, gap             bool
}

func newHourGrid(from, till int64) *hourGrid {
	first := from / trendHour * trendHour
	hours := (till-first)/trendHour + 1
	step := (hours + maxTrafficPoints - 1) / maxTrafficPoints
	return &hourGrid{
		from: from, first: first, hours: hours, step: step * trendHour,
		buckets: make([]trendBucket, (hours+step-1)/step), covered: make(map[int64]bool),
	}
}

func (g *hourGrid) addTrends(rows []MetricTrend, from, till int64, kind MetricValueType, unit RateUnit) {
	if !unit.Valid() || !kind.Numeric() {
		g.invalid = true
		return
	}
	multiplier := unit.multiplier()
	for _, row := range rows {
		if row.Clock < from || row.Clock > till {
			continue
		}
		avg, avgOK := parseRate(row.Avg, multiplier)
		var peak float64
		var peakOK bool
		if kind == MetricValueUnsigned {
			peak, peakOK = unsignedTrendPeakBPS(unit, row.Max)
		} else {
			peak, peakOK = parseRate(row.Max, multiplier)
		}
		if row.Clock%trendHour != 0 || row.Count <= 0 {
			g.invalid = true
			continue
		}
		if !avgOK || !peakOK || avg > peak {
			g.invalid = true
			g.buckets[(row.Clock-g.first)/g.step].invalid = true
			continue
		}
		g.add(row.Clock, avg, peak, row.Count)
	}
}

func (g *hourGrid) addHistory(rows []MetricSample, from, till int64, kind MetricValueType, unit RateUnit) {
	h := inspectHistory(rows, from, till)
	g.gap = g.gap || h.missing
	for i := range h.rows {
		row := h.at(i)
		value, ok := kind.sampleBPS(unit, row.Value)
		if !ok {
			g.invalid = true
			g.buckets[(row.Clock-g.first)/g.step].invalid = true
			continue
		}
		g.add(row.Clock, value, value, 1)
	}
}

func (g *hourGrid) add(clock int64, avg, maximum float64, count int64) {
	g.covered[clock/trendHour] = true
	g.valid++
	g.peak = recordPeak(g.peak, maximum)
	b := &g.buckets[(clock-g.first)/g.step]
	weight := float64(count)
	b.weight += weight
	b.mean += (avg - b.mean) * (weight / b.weight)
}

func (g *hourGrid) points() []TrafficPoint {
	if g.valid == 0 {
		return []TrafficPoint{}
	}
	points := make([]TrafficPoint, len(g.buckets))
	for i, bucket := range g.buckets {
		points[i].Clock = max(g.from, g.first+int64(i)*g.step)
		if bucket.weight > 0 && !bucket.invalid {
			points[i].BPS = new(bucket.mean)
		}
	}
	return points
}
