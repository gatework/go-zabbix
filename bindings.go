package zabbix

import "context"

// RateBinding identifies a rate item on its owning host.
type RateBinding struct {
	HostID HostID
	ItemID ItemID
}

// RateBindingResult reports the visible identities for one binding.
// Err describes an invalid or unavailable binding. A bound but currently
// unsupported item has no error and Sampleable is false.
type RateBindingResult struct {
	Host       MonitoredHost
	Item       MonitoredItem
	Sampleable bool
	Err        error `json:"-"`
}

// ResolveRateBindings checks up to 64 bindings without fetching any samples.
// It queries each resource class at most once. Results retain input order,
// including repeated pairs. A shared failure or a response containing an
// unrequested resource ID discards the entire result.
func (m Metrics) ResolveRateBindings(ctx context.Context, bindings []RateBinding) ([]RateBindingResult, error) {
	if len(bindings) > trafficBatchLimit {
		return nil, MetricErrorInvalidQuery
	}
	if err := m.check(ctx); err != nil {
		return nil, err
	}
	ctx = m.client.bindCredentials(ctx)
	results := make([]RateBindingResult, len(bindings))
	for i, b := range bindings {
		if !b.valid() {
			results[i].Err = MetricErrorInvalidQuery
		}
	}
	if err := m.resolveHosts(ctx, bindings, results); err != nil {
		return nil, err
	}
	if err := m.resolveItems(ctx, bindings, results); err != nil {
		return nil, err
	}
	if err := m.check(ctx); err != nil {
		return nil, err
	}
	return results, nil
}

func (b RateBinding) valid() bool {
	return metricIdentifier.MatchString(string(b.HostID)) && metricIdentifier.MatchString(string(b.ItemID))
}

func (m Metrics) resolveHosts(ctx context.Context, bindings []RateBinding, results []RateBindingResult) error {
	ids, requested := pendingIDs(bindings, results, func(b RateBinding) HostID { return b.HostID })
	if len(ids) == 0 {
		return nil
	}
	rows, err := m.hostsByID(ctx, ids)
	if err != nil {
		return err
	}
	hosts := make(map[HostID]MonitoredHost, len(ids))
	for _, row := range rows {
		if !requested[row.ID] {
			return MetricErrorInvalidData
		}
		host := row
		if _, duplicate := hosts[row.ID]; duplicate || !validMonitoredHost(row) {
			host = MonitoredHost{}
		}
		hosts[row.ID] = host
	}
	for i, b := range bindings {
		if results[i].Err != nil {
			continue
		}
		if host := hosts[b.HostID]; host.ID != "" {
			results[i].Host = host
		} else {
			results[i].Err = MetricErrorUnavailable
		}
	}
	return nil
}

func (m Metrics) resolveItems(ctx context.Context, bindings []RateBinding, results []RateBindingResult) error {
	ids, requested := pendingIDs(bindings, results, func(b RateBinding) ItemID { return b.ItemID })
	if len(ids) == 0 {
		return nil
	}
	rows, err := m.itemsByID(ctx, ids)
	if err != nil {
		return err
	}
	items := make(map[ItemID]MonitoredItem, len(ids))
	for _, row := range rows {
		if !requested[row.ID] {
			return MetricErrorInvalidData
		}
		item := row
		if _, duplicate := items[row.ID]; duplicate || !validMonitoredItem(item) {
			item = MonitoredItem{}
		}
		items[row.ID] = item
	}
	for i, b := range bindings {
		if results[i].Err != nil {
			continue
		}
		item := items[b.ItemID]
		if !item.IsRateFor(b.HostID) {
			results[i] = RateBindingResult{Err: MetricErrorUnavailable}
			continue
		}
		results[i].Item = item
		results[i].Sampleable = results[i].Host.Collecting() && item.State == "0"
	}
	return nil
}

// Use the same set to deduplicate outgoing IDs and check the response scope.
func pendingIDs[I ~string](bindings []RateBinding, results []RateBindingResult, key func(RateBinding) I) ([]I, map[I]bool) {
	seen := make(map[I]bool, len(bindings))
	ids := make([]I, 0, len(bindings))
	for i, b := range bindings {
		id := key(b)
		if results[i].Err == nil && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids, seen
}
