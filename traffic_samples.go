package zabbix

import (
	"cmp"
	"math"
	"slices"
	"strconv"
)

const (
	maxTrafficPoints = 720
	trendHour        = 3600
)

// Parse hot-path samples by value. Only rates retained in the final series
// need pointers to distinguish missing evidence from an observed zero.
func parseRate(text string, multiplier float64) (float64, bool) {
	v, err := strconv.ParseFloat(text, 64)
	v *= multiplier
	return v, err == nil && v >= 0 && !math.IsInf(v, 0)
}

func recordPeak(peak *float64, value float64) *float64 {
	if peak == nil {
		return new(value)
	}
	if value > *peak {
		*peak = value
	}
	return peak
}

type historyBucket struct {
	first, last int64
	mean        float64
	count       int
	invalid     bool
	seen        bool
}

// Zabbix normally returns distinct seconds newest first. A strictly ordered
// in-window sequence needs no copy. Otherwise filter before sorting as before:
// same-second samples must keep the original floating-point addition order.
func chronologicalHistory(rows []MetricSample, from, till int64) ([]MetricSample, bool) {
	ascending, descending := true, true
	for i, row := range rows {
		if row.Clock < from || row.Clock > till {
			ascending, descending = false, false
			break
		}
		if i > 0 {
			ascending = ascending && row.Clock > rows[i-1].Clock
			descending = descending && row.Clock < rows[i-1].Clock
		}
		if !ascending && !descending {
			break
		}
	}
	if ascending || descending {
		return rows, descending
	}
	ordered := make([]MetricSample, 0, len(rows))
	for _, row := range rows {
		if row.Clock >= from && row.Clock <= till {
			ordered = append(ordered, row)
		}
	}
	slices.SortFunc(ordered, func(a, b MetricSample) int { return cmp.Compare(a.Clock, b.Clock) })
	return ordered, false
}

// Buckets average actual samples. A gap larger than max(5 minutes, 3 x median
// cadence) gets a null marker in an empty bucket, keeping the plot bounded.
// The 12,001-row query needs O(n) scratch space and at most O(n log n) time.
func historyPoints(rows []MetricSample, from, till int64, multiplier float64) ([]TrafficPoint, *float64, int) {
	width := max(int64(1), (till-from+maxTrafficPoints-1)/maxTrafficPoints)
	var buckets [maxTrafficPoints]historyBucket
	var peak *float64
	valid := 0
	previous := int64(-1)
	ordered, reverse := chronologicalHistory(rows, from, till)
	if len(ordered) == 0 {
		return []TrafficPoint{}, nil, 0
	}
	intervals := make([]int64, 0, len(ordered)-1)
	for i := range ordered {
		if reverse {
			i = len(ordered) - 1 - i
		}
		row := ordered[i]
		if previous >= 0 && row.Clock > previous {
			intervals = append(intervals, row.Clock-previous)
		}
		previous = row.Clock
		index := min((row.Clock-from)/width, maxTrafficPoints-1)
		b := &buckets[index]
		if !b.seen {
			b.first, b.seen = row.Clock, true
		}
		b.last = row.Clock
		value, ok := parseRate(row.Value, multiplier)
		if !ok {
			b.invalid = true
			continue
		}
		b.count++
		b.mean += (value - b.mean) / float64(b.count)
		valid++
		peak = recordPeak(peak, value)
	}
	gap := int64(300)
	if len(intervals) != 0 {
		slices.Sort(intervals)
		gap = max(gap, 3*intervals[len(intervals)/2])
	}
	points := make([]TrafficPoint, 0, min(maxTrafficPoints, 2*len(ordered)+1))
	lastClock, lastIndex := from, -1
	for index, b := range buckets {
		if !b.seen {
			continue
		}
		if b.first-lastClock > gap && index > lastIndex+1 {
			points = append(points, TrafficPoint{Clock: from + int64(lastIndex+1)*width})
		}
		point := TrafficPoint{Clock: b.first}
		if b.count > 0 && !b.invalid {
			point.BPS = new(b.mean)
		}
		points = append(points, point)
		lastClock, lastIndex = b.last, index
	}
	if till-lastClock > gap && lastIndex < maxTrafficPoints-1 {
		points = append(points, TrafficPoint{Clock: till})
	}
	return points, peak, valid
}

type trendBucket struct {
	mean, weight float64
	invalid      bool
}

// Zabbix provides no ordering guarantee. Indexing the bounded time grid makes
// plotting linear in received rows plus plotted points. For windows spanning
// more than 720 hours, combine hourly means by observation count.
func trendPoints(rows []MetricTrend, from, till int64, multiplier float64) ([]TrafficPoint, *float64, int) {
	first := (from + trendHour - 1) / trendHour * trendHour
	step := max(int64(1), ((till-first)/trendHour+maxTrafficPoints)/maxTrafficPoints) * trendHour
	var buckets [maxTrafficPoints]trendBucket
	var peak *float64
	valid := 0
	observed := false
	for _, row := range rows {
		if row.Clock < from || row.Clock > till || row.Count <= 0 {
			continue
		}
		observed = true
		if maximum, ok := parseRate(row.Max, multiplier); ok {
			peak = recordPeak(peak, maximum)
		}
		avg, ok := parseRate(row.Avg, multiplier)
		if ok {
			valid++
		}
		if row.Clock < first || (step == trendHour && row.Clock%trendHour != 0) {
			continue
		}
		b := &buckets[(row.Clock-first)/step]
		if step == trendHour {
			*b = trendBucket{mean: avg, weight: 1, invalid: !ok}
		} else if !ok {
			b.invalid = true
		} else {
			weight := float64(row.Count)
			b.weight += weight
			b.mean += (avg - b.mean) * (weight / b.weight)
		}
	}
	if !observed || first > till {
		return []TrafficPoint{}, peak, valid
	}
	points := make([]TrafficPoint, (till-first)/step+1)
	for i := range points {
		b := buckets[i]
		points[i].Clock = first + int64(i)*step
		if b.weight > 0 && !b.invalid {
			points[i].BPS = new(b.mean)
		}
	}
	return points, peak, valid
}
