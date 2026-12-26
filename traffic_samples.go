package zabbix

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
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
	// ParseFloat accepts Go's hexadecimal literals and digit separators.
	// Neither is a decimal Zabbix observation.
	if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) || strings.ContainsAny(text, "xX_") {
		return 0, false
	}
	// A nonzero mantissa rounded down to zero is not an observed zero.
	if v == 0 {
		if i := strings.IndexAny(text, "eE"); i >= 0 {
			text = text[:i]
		}
		if strings.ContainsAny(text, "123456789") {
			return 0, false
		}
	}
	return v, true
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
	slices.SortStableFunc(ordered, func(a, b MetricSample) int { return cmp.Compare(a.Clock, b.Clock) })
	return ordered, false
}

// Buckets average actual samples. A gap larger than max(5 minutes, 3 x median
// cadence) gets a null marker in an empty bucket, keeping the plot bounded.
// The 12,001-row query needs O(n) scratch space and O(n log n) comparisons.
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
// plotting linear in received rows plus plotted points. Combine all rows
// sharing a bucket by observation count, including repeated hours.
func trendPoints(rows []MetricTrend, from, till int64, multiplier float64) ([]TrafficPoint, *float64, int) {
	first := (from + trendHour - 1) / trendHour * trendHour
	step := max(int64(1), ((till-first)/trendHour+maxTrafficPoints)/maxTrafficPoints) * trendHour
	var buckets [maxTrafficPoints]trendBucket
	var peak *float64
	valid := 0
	observed := false
	for _, row := range rows {
		if row.Clock < first || row.Clock > till || row.Clock%trendHour != 0 || row.Count <= 0 {
			continue
		}
		observed = true
		if maximum, ok := parseRate(row.Max, multiplier); ok {
			peak = recordPeak(peak, maximum)
		}
		b := &buckets[(row.Clock-first)/step]
		avg, ok := parseRate(row.Avg, multiplier)
		if !ok {
			b.invalid = true
			continue
		}
		valid++
		weight := float64(row.Count)
		b.weight += weight
		b.mean += (avg - b.mean) * (weight / b.weight)
	}
	if !observed {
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
