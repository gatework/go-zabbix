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

// Latest values and history samples retain the item's storage type. An average over unsigned
// observations can still be fractional and uses the aggregate parser.
func (v MetricValueType) sampleBPS(unit RateUnit, text string) (float64, bool) {
	if v == MetricValueUnsigned && unit.Valid() {
		n, err := strconv.ParseUint(text, 10, 64)
		if err == nil {
			return float64(n) * unit.multiplier(), true
		}
	}
	if v == MetricValueFloat {
		return unit.ParseBPS(text)
	}
	return 0, false
}

// An unsigned maximum represents an actual observation. Some backends encode
// it as a decimal or exponent. Check integrality before float64 rounding can
// hide a fractional part or a value just beyond the uint64 range.
func unsignedTrendPeakBPS(unit RateUnit, text string) (float64, bool) {
	if !strings.ContainsAny(text, ".eE+") {
		return MetricValueUnsigned.sampleBPS(unit, text)
	}
	text, _ = strings.CutPrefix(text, "+")
	var shift int64
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		exponent, err := strconv.ParseInt(text[i+1:], 10, 32)
		if err != nil {
			return 0, false
		}
		text, shift = text[:i], exponent
	}
	whole, fraction, _ := strings.Cut(text, ".")
	if whole == "" && fraction == "" {
		return 0, false
	}
	whole = strings.TrimLeft(whole, "0")
	fraction = strings.TrimRight(fraction, "0")
	shift -= int64(len(fraction))
	if fraction == "" {
		// Only trailing zeros can cancel a negative exponent.
		significant := strings.TrimRight(whole, "0")
		shift += int64(len(whole) - len(significant))
		whole = significant
	} else if whole == "" {
		fraction = strings.TrimLeft(fraction, "0")
	}
	if whole == "" && fraction == "" {
		return MetricValueUnsigned.sampleBPS(unit, "0")
	}
	// Bound the normalized decimal before appending any exponent zeros.
	const zeros = "00000000000000000000"
	if shift < 0 || shift > int64(len(zeros)) || len(whole)+len(fraction) > len(zeros)-int(shift) {
		return 0, false
	}
	return MetricValueUnsigned.sampleBPS(unit, whole+fraction+zeros[:shift])
}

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

type historyRange struct {
	rows             []MetricSample
	reverse, missing bool
	gap              int64
}

func (h historyRange) at(i int) MetricSample {
	if h.reverse {
		i = len(h.rows) - 1 - i
	}
	return h.rows[i]
}

// A gap larger than max(5 minutes, 3 x median cadence) is incomplete
// coverage even when downsampling leaves no room for a null marker.
func inspectHistory(rows []MetricSample, from, till int64) historyRange {
	ordered, reverse := chronologicalHistory(rows, from, till)
	h := historyRange{rows: ordered, reverse: reverse, gap: 300}
	if len(ordered) == 0 {
		h.missing = true
		return h
	}
	intervals := make([]int64, 0, len(ordered)-1)
	previous := h.at(0).Clock
	longest := previous - from
	for i := 1; i < len(ordered); i++ {
		clock := h.at(i).Clock
		if clock > previous {
			intervals = append(intervals, clock-previous)
			longest = max(longest, clock-previous)
		}
		previous = clock
	}
	if len(intervals) != 0 {
		slices.Sort(intervals)
		// Keep a half-second median until after scaling. The validated
		// window bounds keep the sum and product within int64.
		left, right := intervals[(len(intervals)-1)/2], intervals[len(intervals)/2]
		h.gap = max(h.gap, 3*(left+right)/2)
	}
	h.missing = max(longest, till-previous) > h.gap
	return h
}

type historyPlot struct {
	points           []TrafficPoint
	peak             *float64
	count            int
	missing, invalid bool
}

// Bucket actual samples, keeping both value and coverage information.
// The 12,001-row query needs O(n) scratch space and O(n log n) comparisons.
func historyPoints(rows []MetricSample, from, till int64, kind MetricValueType, unit RateUnit) historyPlot {
	width := max(int64(1), (till-from+maxTrafficPoints-1)/maxTrafficPoints)
	var buckets [maxTrafficPoints]historyBucket
	h := inspectHistory(rows, from, till)
	plot := historyPlot{points: make([]TrafficPoint, 0, min(maxTrafficPoints, 2*len(h.rows)+1)), missing: h.missing}
	if len(h.rows) == 0 {
		return plot
	}
	for i := range h.rows {
		row := h.at(i)
		index := min((row.Clock-from)/width, maxTrafficPoints-1)
		b := &buckets[index]
		if !b.seen {
			b.first, b.seen = row.Clock, true
		}
		b.last = row.Clock
		value, ok := kind.sampleBPS(unit, row.Value)
		if !ok {
			b.invalid = true
			plot.invalid = true
			continue
		}
		b.count++
		b.mean += (value - b.mean) / float64(b.count)
		plot.count++
		plot.peak = recordPeak(plot.peak, value)
	}
	lastClock, lastIndex := from, -1
	for index, b := range buckets {
		if !b.seen {
			continue
		}
		if b.first-lastClock > h.gap && index > lastIndex+1 {
			plot.points = append(plot.points, TrafficPoint{Clock: from + int64(lastIndex+1)*width})
		}
		point := TrafficPoint{Clock: b.first}
		if b.count > 0 && !b.invalid {
			point.BPS = new(b.mean)
		}
		plot.points = append(plot.points, point)
		lastClock, lastIndex = b.last, index
	}
	if till-lastClock > h.gap && lastIndex < maxTrafficPoints-1 {
		plot.points = append(plot.points, TrafficPoint{Clock: till})
	}
	return plot
}
