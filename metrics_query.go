package zabbix

import (
	"cmp"
	"context"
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
	rows, err := queryMetrics(ctx, m, func(ctx context.Context) ([]Host, error) {
		return m.client.Host().Get(ctx, HostGetParams{
			Output:      []string{"hostid", "name", "host"},
			Search:      map[string]any{"name": keyword, "host": keyword},
			SearchByAny: true,
			SortField:   []string{"name"},
			Limit:       metricHostLimit + 1,
		})
	})
	if err != nil {
		return empty, err
	}
	items := make([]MonitoredHost, min(len(rows), metricHostLimit))
	for i := range items {
		host, ok := monitoredHost(rows[i])
		if !ok {
			return empty, MetricErrorInvalidData
		}
		items[i] = host
	}
	return MonitoredHostList{Items: items, HasMore: len(rows) > metricHostLimit}, nil
}

// Items searches enabled bps/Bps items on one host, returning at most 200 matches.
// With a keyword it combines two bounded searches, ordered by name then numeric ID.
// A failed search discards both results.
func (m Metrics) Items(ctx context.Context, hostID, keyword string) (MonitoredItemList, error) {
	empty := MonitoredItemList{Items: []MonitoredItem{}}
	keyword = strings.TrimSpace(keyword)
	if !metricIdentifier.MatchString(hostID) || !validMetricText(keyword, 128) {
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
	items := []MonitoredItem{}
	seen := make(map[string]struct{})
	for _, field := range fields {
		rows, err := m.searchItems(ctx, hostID, field, keyword)
		if err != nil {
			return empty, err
		}
		// A probe can be the first usable match after validation and
		// deduplication. Only truncate the merged set of eligible items.
		for _, row := range rows[:min(len(rows), metricItemLimit+1)] {
			item := monitoredItem(row)
			_, duplicate := seen[item.ID]
			if duplicate || !item.IsRateFor(hostID) || !validMonitoredItem(item) {
				continue
			}
			seen[item.ID] = struct{}{}
			items = append(items, item)
		}
	}
	slices.SortFunc(items, compareMonitoredItems)
	if err := m.check(ctx); err != nil {
		return empty, err
	}
	n := min(len(items), metricItemLimit)
	return MonitoredItemList{Items: items[:n:n], HasMore: len(items) > n}, nil
}

// Host resolves exactly one visible host.
func (m Metrics) Host(ctx context.Context, id string) (MonitoredHost, error) {
	if !metricIdentifier.MatchString(id) {
		return MonitoredHost{}, MetricErrorUnavailable
	}
	rows, err := m.hostsByID(ctx, []string{id})
	if err != nil {
		return MonitoredHost{}, err
	}
	if len(rows) != 1 || rows[0].HostID != id {
		return MonitoredHost{}, MetricErrorUnavailable
	}
	host, ok := monitoredHost(rows[0])
	if !ok {
		return MonitoredHost{}, MetricErrorUnavailable
	}
	return host, nil
}

// Item resolves exactly one visible item.
func (m Metrics) Item(ctx context.Context, id string) (MonitoredItem, error) {
	if !metricIdentifier.MatchString(id) {
		return MonitoredItem{}, MetricErrorUnavailable
	}
	rows, err := m.itemsByID(ctx, []string{id})
	if err != nil {
		return MonitoredItem{}, err
	}
	if len(rows) != 1 || rows[0].ItemID != id {
		return MonitoredItem{}, MetricErrorUnavailable
	}
	item := monitoredItem(rows[0])
	if !validMonitoredItem(item) {
		return MonitoredItem{}, MetricErrorUnavailable
	}
	return item, nil
}

func (m Metrics) searchItems(ctx context.Context, hostID, field, keyword string) ([]Item, error) {
	params := ItemGetParams{
		Output:    metricItemOutput(),
		HostIDs:   []string{hostID},
		Filter:    map[string]any{"value_type": []string{"0", "3"}, "status": "0", "units": []string{"bps", "Bps"}},
		SortField: []string{"name", "itemid"},
		Limit:     metricItemLimit + 1,
	}
	if field != "" {
		params.Search = map[string]any{field: keyword}
	}
	return queryMetrics(ctx, m, func(ctx context.Context) ([]Item, error) {
		return m.client.Item().Get(ctx, params)
	})
}

func (m Metrics) hostsByID(ctx context.Context, ids []string) ([]Host, error) {
	return queryMetrics(ctx, m, func(ctx context.Context) ([]Host, error) {
		return m.client.Host().Get(ctx, HostGetParams{
			Output: []string{"hostid", "name", "host"}, HostIDs: ids, Limit: len(ids) + 1,
		})
	})
}

func (m Metrics) itemsByID(ctx context.Context, ids []string) ([]Item, error) {
	return queryMetrics(ctx, m, func(ctx context.Context) ([]Item, error) {
		return m.client.Item().Get(ctx, ItemGetParams{
			Output: metricItemOutput(), ItemIDs: ids, Limit: len(ids) + 1,
		})
	})
}

func monitoredHost(row Host) (MonitoredHost, bool) {
	if !metricIdentifier.MatchString(row.HostID) || !validMetricText(row.Name, 512) || !validMetricText(row.Host, 512) {
		return MonitoredHost{}, false
	}
	return MonitoredHost{ID: row.HostID, Name: row.Name, Host: row.Host}, true
}

func validMonitoredItem(item MonitoredItem) bool {
	return metricIdentifier.MatchString(item.ID) && metricIdentifier.MatchString(item.HostID) &&
		validMetricText(item.Name, 512) && validMetricText(item.Key, 2048)
}

func compareMonitoredItems(a, b MonitoredItem) int {
	// Canonical positive decimal IDs sort by length, then lexicographically.
	return cmp.Or(strings.Compare(a.Name, b.Name), cmp.Compare(len(a.ID), len(b.ID)), strings.Compare(a.ID, b.ID))
}
