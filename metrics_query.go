package zabbix

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
)

const (
	metricHostLimit = 50
	metricItemLimit = 200
)

// Hosts searches device names and technical host names, returning at most 50 matches.
func (m Metrics) Hosts(ctx context.Context, keyword string) (MonitoredHostList, error) {
	empty := MonitoredHostList{Items: []MonitoredHost{}}
	keyword = strings.TrimSpace(keyword)
	if keyword == "" || !validMetricText(keyword, 128) {
		return empty, MetricErrorInvalidQuery
	}
	rows, err := m.query(ctx, func(ctx context.Context) ([]MonitoredHost, error) {
		return getProjection(ctx, m.client, "host.get", HostGetParams{
			Output:      metricHostOutput(),
			Search:      Search{"name": Text(keyword), "host": Text(keyword)},
			SearchByAny: true,
			SortField:   []string{"name"},
			Limit:       metricHostLimit + 1,
		}, decodeMonitoredHost)
	})
	if err != nil {
		return empty, err
	}
	if len(rows) > metricHostLimit+1 {
		return empty, MetricErrorInvalidData
	}
	seen := make(map[HostID]bool, len(rows))
	for _, host := range rows {
		if !validMonitoredHost(host) || seen[host.ID] {
			return empty, MetricErrorInvalidData
		}
		seen[host.ID] = true
	}
	items := slices.Clip(rows[:min(len(rows), metricHostLimit)])
	return MonitoredHostList{Items: items, HasMore: len(rows) > metricHostLimit}, nil
}

// Items searches enabled bps/Bps items on one host, returning at most 200 matches.
// With a keyword it combines two bounded searches, ordered by name then numeric ID.
// A failed search discards both results.
func (m Metrics) Items(ctx context.Context, hostID HostID, keyword string) (MonitoredItemList, error) {
	empty := MonitoredItemList{Items: []MonitoredItem{}}
	keyword = strings.TrimSpace(keyword)
	if !metricIdentifier.MatchString(string(hostID)) || !validMetricText(keyword, 128) {
		return empty, MetricErrorInvalidQuery
	}
	if err := m.check(ctx); err != nil {
		return empty, err
	}
	// Zabbix 7.4 searchByAny also ORs the exact filters. Separate name and
	// key searches keep unrelated items from consuming the truncation probe.
	fields := []string{""}
	if keyword != "" {
		fields = []string{"name", "key_"}
		ctx = m.client.bindCredentials(ctx)
	}
	byID := make(map[ItemID]MonitoredItem)
	for _, field := range fields {
		rows, err := m.searchItems(ctx, hostID, field, keyword)
		if err != nil {
			return empty, err
		}
		if err := mergeItemSearch(byID, rows); err != nil {
			return empty, err
		}
	}
	items := make([]MonitoredItem, 0, len(byID))
	for item := range maps.Values(byID) {
		if item.IsRateFor(hostID) {
			items = append(items, item)
		}
	}
	slices.SortFunc(items, compareMonitoredItems)
	if err := m.check(ctx); err != nil {
		return empty, err
	}
	n := min(len(items), metricItemLimit)
	return MonitoredItemList{Items: slices.Clip(items[:n]), HasMore: len(items) > n}, nil
}

// An item may match both searches, but must occur only once in each.
// Check identities before filtering so a changed owner cannot go unnoticed.
func mergeItemSearch(byID map[ItemID]MonitoredItem, rows []MonitoredItem) error {
	if len(rows) > metricItemLimit+1 {
		return MetricErrorInvalidData
	}
	seen := make(map[ItemID]bool, len(rows))
	for _, item := range rows {
		if !validMonitoredItem(item) || seen[item.ID] {
			return MetricErrorInvalidData
		}
		seen[item.ID] = true
		if old, found := byID[item.ID]; found {
			if old.HostID != item.HostID || old.Key != item.Key || old.Units != item.Units || old.ValueType != item.ValueType {
				return MetricErrorInvalidData
			}
			// State follows the later lookup. Samples can arrive out of order.
			if old.LastClock > item.LastClock || old.LastClock == item.LastClock && old.LastNS > item.LastNS {
				item.LastClock, item.LastNS, item.LastValue = old.LastClock, old.LastNS, old.LastValue
			}
		}
		byID[item.ID] = item
	}
	return nil
}

// Host resolves exactly one visible host.
func (m Metrics) Host(ctx context.Context, id HostID) (MonitoredHost, error) {
	if !metricIdentifier.MatchString(string(id)) {
		return MonitoredHost{}, MetricErrorUnavailable
	}
	rows, err := m.hostsByID(ctx, []HostID{id})
	if err != nil {
		return MonitoredHost{}, err
	}
	if len(rows) != 1 || rows[0].ID != id || !validMonitoredHost(rows[0]) {
		return MonitoredHost{}, MetricErrorUnavailable
	}
	return rows[0], nil
}

// Item resolves exactly one visible item.
func (m Metrics) Item(ctx context.Context, id ItemID) (MonitoredItem, error) {
	if !metricIdentifier.MatchString(string(id)) {
		return MonitoredItem{}, MetricErrorUnavailable
	}
	rows, err := m.itemsByID(ctx, []ItemID{id})
	if err != nil {
		return MonitoredItem{}, err
	}
	if len(rows) != 1 || rows[0].ID != id || !validMonitoredItem(rows[0]) {
		return MonitoredItem{}, MetricErrorUnavailable
	}
	return rows[0], nil
}

func (m Metrics) searchItems(ctx context.Context, hostID HostID, field, keyword string) ([]MonitoredItem, error) {
	params := ItemGetParams{
		Output:    metricItemOutput(),
		HostIDs:   []HostID{hostID},
		Filter:    Filter{"value_type": Values("0", "3"), "status": Scalar("0"), "units": Values(RateUnitBitsPerSecond, RateUnitBytesPerSecond)},
		SortField: []string{"name", "itemid"},
		Limit:     metricItemLimit + 1,
	}
	if field != "" {
		params.Search = Search{field: Text(keyword)}
	}
	return m.query(ctx, func(ctx context.Context) ([]MonitoredItem, error) {
		return getProjection(ctx, m.client, "item.get", params, decodeMonitoredItem)
	})
}

func (m Metrics) hostsByID(ctx context.Context, ids []HostID) ([]MonitoredHost, error) {
	return m.query(ctx, func(ctx context.Context) ([]MonitoredHost, error) {
		return getProjection(ctx, m.client, "host.get", HostGetParams{
			Output: metricHostOutput(), HostIDs: ids, Limit: len(ids) + 1,
		}, decodeMonitoredHost)
	})
}

func (m Metrics) itemsByID(ctx context.Context, ids []ItemID) ([]MonitoredItem, error) {
	return m.query(ctx, func(ctx context.Context) ([]MonitoredItem, error) {
		return getProjection(ctx, m.client, "item.get", ItemGetParams{
			Output: metricItemOutput(), ItemIDs: ids, Limit: len(ids) + 1,
		}, decodeMonitoredItem)
	})
}

func decodeMonitoredHost(raw []byte, row *MonitoredHost) error {
	var h Host
	if err := decodeObservedHost(raw, &h); err != nil {
		return err
	}
	*row = MonitoredHost{ID: h.HostID, Name: h.Name, Host: h.Host,
		Status: h.Status, MaintenanceStatus: h.MaintenanceStatus, MaintenanceType: h.MaintenanceType}
	return nil
}

func decodeMonitoredItem(raw []byte, row *MonitoredItem) error {
	var lastClock, lastNS string
	if err := decodeProtocolObject(raw, map[string]any{
		"itemid": &row.ID, "hostid": &row.HostID, "name": &row.Name, "key_": &row.Key,
		"units": &row.Units, "value_type": &row.ValueType, "status": &row.Status,
		"state": &row.State, "lastvalue": &row.LastValue, "lastclock": &lastClock, "lastns": &lastNS,
	}); err != nil {
		return err
	}
	var ok bool
	row.LastClock, row.LastNS, ok = parseObservationTime(lastClock, lastNS)
	if !ok || !validLastSample(row.LastClock, row.LastNS) {
		return MetricErrorInvalidData
	}
	return nil
}

func validMonitoredHost(row MonitoredHost) bool {
	return metricIdentifier.MatchString(string(row.ID)) && validMetricText(row.Name, 512) && validMetricText(row.Host, 512)
}

func validMonitoredItem(item MonitoredItem) bool {
	return metricIdentifier.MatchString(string(item.ID)) && metricIdentifier.MatchString(string(item.HostID)) &&
		validMetricText(item.Name, 512) && validMetricText(item.Key, 2048)
}

func compareMonitoredItems(a, b MonitoredItem) int {
	// Canonical positive decimal IDs sort by length, then lexicographically.
	return cmp.Or(strings.Compare(a.Name, b.Name), cmp.Compare(len(a.ID), len(b.ID)), cmp.Compare(a.ID, b.ID))
}
