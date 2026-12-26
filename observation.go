package zabbix

import (
	"context"
	"strconv"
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
	if err := out.loadItems(ctx, m.client, q); err != nil {
		return Observation{}, err
	}
	if err := out.loadTriggers(ctx, m.client, q); err != nil {
		return Observation{}, err
	}
	if len(out.Triggers) > 0 {
		if err := out.loadEvents(ctx, m.client, q); err != nil {
			return Observation{}, err
		}
	}
	if err := m.check(ctx); err != nil {
		return Observation{}, err
	}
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
func (o *Observation) loadItems(ctx context.Context, c *Client, q ObservationQuery) error {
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
		if byID[item.ItemID] != nil || item.HostID != q.HostID || !validObservedItem(item) {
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

func validObservedItem(item *Item) bool {
	if rule := item.DiscoveryRule.Value; rule != nil && (rule.HostID != item.HostID || !positiveDecimalID(rule.ItemID)) {
		return false
	}
	if d := item.DiscoveryData.Value; d != nil && !positiveDecimalID(d.ParentItemID) {
		return false
	}
	return validObservationTime(item.LastClock, item.LastNS)
}

func validObservationTime(clock, ns string) bool {
	if clock != "" {
		v, err := strconv.ParseUint(clock, 10, 63)
		if err != nil || v > 9223372036854775 {
			return false
		}
	}
	if ns != "" {
		n, err := strconv.ParseUint(ns, 10, 32)
		return err == nil && n < 1e9 && clock != ""
	}
	return true
}
