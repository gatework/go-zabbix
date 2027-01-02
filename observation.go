package zabbix

import (
	"context"
	"math"
	"strconv"
	"time"
)

// ObservationQuery selects up to 64 distinct items on one host. From and Till
// are inclusive Unix seconds for events. Latest samples and unresolved problems
// are independent of this window.
type ObservationQuery struct {
	HostID  HostID
	ItemIDs []ItemID
	From    int64
	Till    int64
}

// Observation contains visible monitoring evidence. Items follow request order.
// Triggers can also reference items on other hosts. Partial reports truncation.
// Empty alerts do not imply monitoring coverage. Inspect item and trigger state,
// timestamps and the selection's scope before making an operational decision.
type Observation struct {
	Host     Host
	Items    []Item
	Triggers []Trigger
	Problems []Problem
	Events   []Event
	Partial  bool
	Coverage ObservationCoverage
}

// ObservationCoverage reports truncation of visible rows. If triggers were
// omitted, both alert lookups covered only the retained trigger IDs, even
// when neither alert list reached its own limit.
type ObservationCoverage struct {
	TriggersTruncated    bool
	ProblemsTruncated    bool
	EventsTruncated      bool
	AlertScopeIncomplete bool
}

// Truncation reports whether each list exceeded its independent row limit.
func (o Observation) Truncation() (triggers, problems, events bool) {
	return o.Coverage.TriggersTruncated, o.Coverage.ProblemsTruncated, o.Coverage.EventsTruncated
}

const observationLimit = 200

// Observe reads host state, the requested items, their triggers, all visible
// open problems for those triggers and events in the requested interval.
// An empty item selection performs no I/O. Any request failure, changed
// credential generation or ambiguous owner discards the entire observation.
func (m Metrics) Observe(ctx context.Context, q ObservationQuery) (Observation, error) {
	if err := m.check(ctx); err != nil {
		return Observation{}, err
	}
	out := Observation{Items: []Item{}, Triggers: []Trigger{}, Problems: []Problem{}, Events: []Event{}}
	if len(q.ItemIDs) == 0 {
		return out, nil
	}
	if !q.valid() {
		return Observation{}, MetricErrorInvalidQuery
	}
	ctx = m.client.bindCredentials(ctx)
	if err := loadObservationItems(ctx, m.client, q, &out); err != nil {
		return Observation{}, err
	}
	if err := loadObservationTriggers(ctx, m.client, q, &out); err != nil {
		return Observation{}, err
	}
	if len(out.Triggers) > 0 {
		if err := loadObservationEvents(ctx, m.client, q, &out); err != nil {
			return Observation{}, err
		}
	}
	if err := m.check(ctx); err != nil {
		return Observation{}, err
	}
	out.Partial = out.Coverage.TriggersTruncated || out.Coverage.ProblemsTruncated || out.Coverage.EventsTruncated
	return out, nil
}

func (q ObservationQuery) valid() bool {
	if !validMetricWindow(q.From, q.Till) || !metricIdentifier.MatchString(string(q.HostID)) ||
		len(q.ItemIDs) > trafficBatchLimit || uniqueIDs(q.ItemIDs) != nil {
		return false
	}
	for _, id := range q.ItemIDs {
		if !metricIdentifier.MatchString(string(id)) {
			return false
		}
	}
	return true
}

// Only this projection is used for the monitoring workflow. The read models
// contain more fields, including credentials that should never be requested.
func loadObservationItems(ctx context.Context, c *Client, q ObservationQuery, o *Observation) error {
	hosts, err := getProjection(ctx, c, "host.get", HostGetParams{
		HostIDs: []HostID{q.HostID}, Output: metricHostOutput(), Limit: 2,
	}, decodeObservedHost)
	if err != nil {
		return err
	}
	if len(hosts) != 1 || hosts[0].HostID != q.HostID {
		return MetricErrorUnavailable
	}
	o.Host = hosts[0]
	rows, err := getProjection(ctx, c, "item.get", ItemGetParams{
		HostIDs: []HostID{q.HostID}, ItemIDs: q.ItemIDs, Limit: len(q.ItemIDs) + 1,
		Output: Fields("itemid", "hostid", "key_", "name", "status", "state", "type", "value_type",
			"units", "snmp_oid", "master_itemid", "flags", "lastclock", "lastns", "lastvalue"),
		SelectTags:          Fields("tag", "value"),
		SelectDiscoveryData: Fields("parent_itemid", "key_", "status"),
		SelectDiscoveryRule: Fields("itemid", "hostid", "templateid", "key_", "status", "state"),
	}, decodeObservedItem)
	if err != nil {
		return err
	}
	byID := make(map[ItemID]*Item, len(rows))
	for i := range rows {
		item := &rows[i]
		if _, err := observedItemTime(item); err != nil || byID[item.ItemID] != nil || item.HostID != q.HostID {
			return MetricErrorInvalidData
		}
		byID[item.ItemID] = item
	}
	for _, id := range q.ItemIDs {
		item := byID[id]
		if item == nil {
			return MetricErrorUnavailable
		}
		o.Items = append(o.Items, *item)
	}
	if len(o.Items) != len(rows) {
		return MetricErrorInvalidData
	}
	return nil
}

func observedItemTime(item *Item) (time.Time, error) {
	if rule := item.DiscoveryRule.Value; rule != nil && (rule.HostID != item.HostID || !positiveDecimalID(rule.ItemID)) {
		return time.Time{}, MetricErrorInvalidData
	}
	if d := item.DiscoveryData.Value; d != nil && !positiveDecimalID(d.ParentItemID) {
		return time.Time{}, MetricErrorInvalidData
	}
	at, _, err := item.LatestSampleTime()
	return at, err
}

// LatestSampleTime returns the latest observation time in UTC. A missing or
// zero clock returns a zero time and false. Invalid timestamps return an error.
func (i *Item) LatestSampleTime() (time.Time, bool, error) {
	if i == nil {
		return time.Time{}, false, MetricErrorInvalidData
	}
	clock, ns, ok := parseObservationTime(i.LastClock, i.LastNS)
	if !ok || !validLastSample(clock, ns) {
		return time.Time{}, false, MetricErrorInvalidData
	}
	if clock == 0 {
		return time.Time{}, false, nil
	}
	return time.Unix(clock, ns).UTC(), true, nil
}

// A latest item clock of zero means the item has never been sampled.
// An event timestamp, in contrast, can refer to the first Unix second.
func validLastSample(clock, ns int64) bool {
	return validObservationTime(clock, ns) && (clock != 0 || ns == 0)
}

// The final representable Unix second contains only part of a second's
// worth of valid milliseconds. Check the remainder before conversion.
func validObservationTime(clock, ns int64) bool {
	if clock < 0 || clock > maxMetricClock || ns < 0 || ns >= 1e9 {
		return false
	}
	return clock < maxMetricClock || ns/1e6 <= math.MaxInt64%1000
}

func parseObservationTime(clock, ns string) (seconds, nanos int64, ok bool) {
	if clock == "" {
		return 0, 0, ns == ""
	}
	v, err := strconv.ParseUint(clock, 10, 63)
	if err != nil || v > maxMetricClock {
		return 0, 0, false
	}
	if ns == "" {
		return int64(v), 0, true
	}
	n, err := strconv.ParseUint(ns, 10, 32)
	return int64(v), int64(n), err == nil && validObservationTime(int64(v), int64(n))
}
