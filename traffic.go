package zabbix

import "context"

// MetricLookup resolves host and item identities before reading traffic.
// Item must include the supported state ("0") before sampling.
type MetricLookup interface {
	Host(ctx context.Context, id HostID) (MonitoredHost, error)
	Item(ctx context.Context, id ItemID) (MonitoredItem, error)
}

// MetricReader reads bounded history and trend observations, including truncation.
type MetricReader interface {
	History(ctx context.Context, q HistoryQuery) (HistoryResult, error)
	Trends(ctx context.Context, q TrendQuery) (TrendResult, error)
}

// TrafficSource supplies the read-only capabilities needed to resolve a rate series.
type TrafficSource interface {
	MetricLookup
	MetricReader
}

var _ TrafficSource = Metrics{}

// TrafficQuery selects one item's rate on a particular host over Unix seconds.
// UseTrends requests full UTC hours from trends and any edges from history.
// All bounds are explicit so retries and alert attachments use the same period.
// A nonzero ExpectedInterface requires the live key to match the specified
// ifIndex, traffic direction and counter width before any sample is read.
type TrafficQuery struct {
	HostID            HostID
	ItemID            ItemID
	From              int64
	Till              int64
	UseTrends         bool
	ExpectedInterface InterfaceItemKey `json:",omitzero"`
}

func (q TrafficQuery) valid() bool {
	if k := q.ExpectedInterface; k != (InterfaceItemKey{}) &&
		(!k.Valid() || k.Role != InterfaceItemInbound && k.Role != InterfaceItemOutbound) {
		return false
	}
	return validMetricWindow(q.From, q.Till) && (RateBinding{HostID: q.HostID, ItemID: q.ItemID}).valid()
}

// TrafficPoint contains a Unix-second timestamp and a nullable bits/second rate.
// A nil rate is missing or invalid evidence, never an observed zero.
type TrafficPoint struct {
	Clock int64    `json:"clock"`
	BPS   *float64 `json:"bps"`
}

// TrafficSeries retains the identities, observed peak and completeness of a query.
// PeakBPS is a peak among received observations, not proof of the full-period peak
// when Partial is true. LastSampleAt is in Unix seconds and independent of trends.
// Future indicates an item sample later than Till. In that case LastSampleAt
// and CurrentBPS are nil and Item.LastClock holds the original sample time.
// LatestInvalid reports an unparseable fresh item value. Only period samples
// contribute to Invalid and Partial.
type TrafficSeries struct {
	Host          MonitoredHost  `json:"host"`
	Item          MonitoredItem  `json:"item"`
	Points        []TrafficPoint `json:"points"`
	CurrentBPS    *float64       `json:"current_bps"`
	PeakBPS       *float64       `json:"peak_bps"`
	LastSampleAt  *int64         `json:"last_sample_at"`
	SampleCount   int            `json:"sample_count"`
	Partial       bool           `json:"partial"`
	Truncated     bool           `json:"truncated"`
	Invalid       bool           `json:"invalid"`
	LatestInvalid bool           `json:"latest_invalid,omitzero"`
	Missing       bool           `json:"missing"`
	Stale         bool           `json:"stale"`
	Future        bool           `json:"future"`
}

// Traffic revalidates ownership, then reads one rate series. All requests use
// one credential generation. A credential change discards the whole series.
func (m Metrics) Traffic(ctx context.Context, query TrafficQuery) (TrafficSeries, error) {
	if err := m.check(ctx); err != nil {
		return emptySeries(), err
	}
	ctx = m.client.bindCredentials(ctx)
	series, err := readTraffic(ctx, m, query)
	if stateErr := m.client.checkCredentials(ctx); stateErr != nil {
		return emptySeries(), stateErr
	}
	return series, err
}

// ReadTraffic composes identity lookup and metric reading without application
// database or authorization dependencies. It preserves source error chains.
// Callers enforce their own circuit/device permissions before invoking it.
func ReadTraffic(ctx context.Context, source TrafficSource, query TrafficQuery) (TrafficSeries, error) {
	switch m := source.(type) {
	case Metrics:
		return m.Traffic(ctx, query)
	case *Metrics:
		if m == nil {
			return emptySeries(), MetricErrorInvalidQuery
		}
		return m.Traffic(ctx, query)
	default:
		return readTraffic(ctx, source, query)
	}
}

func readTraffic(ctx context.Context, source TrafficSource, query TrafficQuery) (TrafficSeries, error) {
	if ctx == nil || source == nil || isTypedNil(source) || !query.valid() {
		return emptySeries(), MetricErrorInvalidQuery
	}
	if err := ctx.Err(); err != nil {
		return emptySeries(), err
	}
	host, err := source.Host(ctx, query.HostID)
	if err != nil {
		return emptySeries(), err
	}
	if err := ctx.Err(); err != nil {
		return emptySeries(), err
	}
	if host.ID != query.HostID {
		return emptySeries(), MetricErrorUnavailable
	}
	item, err := source.Item(ctx, query.ItemID)
	if err != nil {
		return emptySeries(), err
	}
	if err := ctx.Err(); err != nil {
		return emptySeries(), err
	}
	series, err := bindSeries(query, host, item)
	if err != nil {
		return series, err
	}
	err = series.readSamples(ctx, source, query)
	return series, err
}

func emptySeries() TrafficSeries {
	return TrafficSeries{Points: []TrafficPoint{}}
}

func bindSeries(q TrafficQuery, host MonitoredHost, item MonitoredItem) (TrafficSeries, error) {
	if !host.Collecting() || host.ID != q.HostID || item.ID != q.ItemID || !item.IsRateFor(q.HostID) || item.State != "0" {
		return emptySeries(), MetricErrorUnavailable
	}
	if q.ExpectedInterface != (InterfaceItemKey{}) {
		if key, ok := ParseInterfaceItemKey(item.Key); !ok || key != q.ExpectedInterface {
			return emptySeries(), MetricErrorUnavailable
		}
	}
	if !validLastSample(item.LastClock, item.LastNS) {
		return emptySeries(), MetricErrorInvalidData
	}
	series := emptySeries()
	series.Host, series.Item = host, item
	series.setLatest(q.Till)
	return series, nil
}

func (s *TrafficSeries) setLatest(till int64) {
	clock := s.Item.LastClock
	if clock > 0 && clock <= till {
		s.LastSampleAt = &clock
		if till-clock <= 300 {
			if rate, ok := s.Item.ValueType.sampleBPS(s.Item.Units, s.Item.LastValue); ok {
				s.CurrentBPS = new(rate)
			} else {
				s.LatestInvalid = true
			}
		}
	}
	s.Future = clock > till
	s.Stale = clock > 0 && till-clock > 300
}

func (s *TrafficSeries) readSamples(ctx context.Context, source MetricReader, query TrafficQuery) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	first := (query.From + trendHour - 1) / trendHour * trendHour
	end := (query.Till + 1) / trendHour * trendHour
	if query.UseTrends && first < end {
		if err := s.readTrendWindow(ctx, source, query, first, end); err != nil {
			return err
		}
	} else {
		result, err := source.History(ctx, HistoryQuery{
			ItemID: s.Item.ID, ValueType: s.Item.ValueType,
			Window: MetricWindow{From: query.From, Till: query.Till},
		})
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		s.Truncated = result.Truncated
		history := historyPoints(result.Samples, query.From, query.Till, s.Item.ValueType, s.Item.Units)
		s.Points, s.PeakBPS, s.SampleCount = history.points, history.peak, history.count
		s.Missing, s.Invalid = history.missing, history.invalid
	}
	s.Partial = s.Truncated || s.Missing || s.Invalid
	return ctx.Err()
}
