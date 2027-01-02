package zabbix

import "time"

// Recheck caller-built observations with the same identity, membership and
// timestamp rules as Observe. The original request window is unavailable here.
type observationIndex struct {
	samples []time.Time
	open    map[EventID]alertIdentity
	events  map[EventID]observedAlert
}

func (o Observation) index() (observationIndex, error) {
	if len(o.Items) > trafficBatchLimit || len(o.Triggers) > observationLimit ||
		len(o.Problems) > observationLimit || len(o.Events) > observationLimit {
		return observationIndex{}, MetricErrorInvalidData
	}
	if len(o.Items) == 0 && len(o.Triggers) == 0 && len(o.Problems) == 0 && len(o.Events) == 0 &&
		o.Host.HostID == "" && o.Host.Status == "" && o.Host.MaintenanceStatus == "" && o.Host.MaintenanceType == "" {
		return observationIndex{}, nil
	}
	if !optionalFlag(o.Host.Status) || !optionalFlag(o.Host.MaintenanceStatus) || !optionalFlag(o.Host.MaintenanceType) {
		return observationIndex{}, MetricErrorInvalidData
	}
	q := ObservationQuery{HostID: o.Host.HostID, ItemIDs: make([]ItemID, len(o.Items)), Till: maxMetricClock}
	idx := observationIndex{samples: make([]time.Time, len(o.Items))}
	for i := range o.Items {
		item := &o.Items[i]
		at, err := observedItemTime(item)
		if err != nil || item.HostID != q.HostID || !optionalFlag(item.Status) || !optionalFlag(item.State) {
			return observationIndex{}, MetricErrorInvalidData
		}
		idx.samples[i], q.ItemIDs[i] = at, item.ItemID
	}
	if !q.valid() || q.validateTriggers(o.Triggers) != nil {
		return observationIndex{}, MetricErrorInvalidData
	}
	ids := o.triggerIDs()
	var err error
	idx.open, err = indexOpenProblems(ids, o.Problems)
	if err != nil {
		return observationIndex{}, err
	}
	idx.events, err = q.indexEvents(ids, idx.open, o.Events)
	if err != nil {
		return observationIndex{}, err
	}
	return idx, nil
}

// Preserve known omissions even if a caller set only one of the related flags.
func (o Observation) coverage() (ObservationCoverage, bool) {
	c := o.Coverage
	c.AlertScopeIncomplete = c.AlertScopeIncomplete || c.TriggersTruncated
	return c, o.Partial || c.AlertScopeIncomplete || c.ProblemsTruncated || c.EventsTruncated
}
