package zabbix

import "time"

// CoverageAssessment describes the visible scope of an [Observation].
// Host carries only the ID, monitoring status and maintenance flags.
// Partial and Coverage describe truncation of the underlying reads.
type CoverageAssessment struct {
	Host     MonitoredHost
	Items    []ItemCoverage
	Triggers []TriggerCoverage
	Partial  bool
	Coverage ObservationCoverage
}

// ItemCoverage distinguishes all visible references from enabled, normal
// triggers scoped to the entire selection or a subset. Status and State retain
// the item's independent enabled and support flags. Empty means unknown.
// SampleAt is zero for an item with no latest sample. NSKnown reports
// whether the sample included a nanosecond field, even if its value was zero.
type ItemCoverage struct {
	ItemID                   ItemID
	Status                   string
	State                    string
	SampleAt                 time.Time
	NSKnown                  bool
	SampleQuality            SampleQuality
	TriggerIDs               []TriggerID
	ActiveInternalTriggerIDs []TriggerID
	InternalCoverage         CoverageStatus
}

// TriggerCoverage projects a trigger onto the selected items in dependency
// order. OtherItems counts unselected items on the same host. CrossHostItems
// counts items on other hosts. Neither count identifies a cause of the alert.
type TriggerCoverage struct {
	TriggerID      TriggerID
	Status         string
	State          string
	Value          string
	Priority       string
	Selected       []ItemID
	OtherItems     int
	CrossHostItems int
}

// ActiveInternal reports whether the trigger is enabled, its expression state
// is normal and every visible dependency belongs to the selection. Both OK
// and PROBLEM values qualify. Host and item availability are independent.
func (t TriggerCoverage) ActiveInternal() bool {
	return t.Status == "0" && t.State == "0" && len(t.Selected) > 0 && t.OtherItems == 0 && t.CrossHostItems == 0
}

// CoverageStatus describes the evidence for active internal triggers on an item.
type CoverageStatus string

// CoverageNotSeen applies only to the visible selection. CoverageUnknown means
// missing rows could hide a match. A positive match survives truncation.
const (
	CoverageUnset   CoverageStatus = ""
	CoverageSeen    CoverageStatus = "seen"
	CoverageNotSeen CoverageStatus = "not_seen"
	CoverageUnknown CoverageStatus = "unknown"
)

// Valid reports whether s records an assessment.
func (s CoverageStatus) Valid() bool {
	return s == CoverageSeen || s == CoverageNotSeen || s == CoverageUnknown
}

// String returns the coverage label.
func (s CoverageStatus) String() string { return string(s) }

// SampleQuality classifies the latest sample time independently of its value.
type SampleQuality string

// SampleCurrent includes both ends of [asOf-maxAge, asOf].
const (
	SampleUnset   SampleQuality = ""
	SampleMissing SampleQuality = "missing"
	SampleCurrent SampleQuality = "current"
	SampleStale   SampleQuality = "stale"
	SampleFuture  SampleQuality = "future"
)

// Valid reports whether q records a sample time assessment.
func (q SampleQuality) Valid() bool {
	return q == SampleMissing || q == SampleCurrent || q == SampleStale || q == SampleFuture
}

// String returns the sample time label.
func (q SampleQuality) String() string { return string(q) }

// AssessCoverage checks visible monitoring coverage without I/O. Item and
// trigger order follow the observation. It returns [MetricErrorInvalidQuery]
// for a zero asOf or nonpositive maxAge and [MetricErrorInvalidData] for
// inconsistent evidence. No host, item or service health is inferred.
func (o Observation) AssessCoverage(asOf time.Time, maxAge time.Duration) (CoverageAssessment, error) {
	if asOf.IsZero() || maxAge <= 0 {
		return CoverageAssessment{}, MetricErrorInvalidQuery
	}
	idx, err := o.index()
	if err != nil {
		return CoverageAssessment{}, err
	}
	out := CoverageAssessment{
		Host: MonitoredHost{ID: o.Host.HostID, Status: o.Host.Status,
			MaintenanceStatus: o.Host.MaintenanceStatus, MaintenanceType: o.Host.MaintenanceType},
		Items: make([]ItemCoverage, len(o.Items)), Triggers: make([]TriggerCoverage, len(o.Triggers)),
	}
	out.Coverage, out.Partial = o.coverage()
	absent := CoverageNotSeen
	if out.Coverage.AlertScopeIncomplete || (out.Partial && out.Coverage == (ObservationCoverage{})) {
		absent = CoverageUnknown
	}
	selected := make(map[ItemID]*ItemCoverage, len(o.Items))
	earliest := asOf.Add(-maxAge)
	for i := range o.Items {
		item := &o.Items[i]
		out.Items[i] = ItemCoverage{
			ItemID: item.ItemID, Status: item.Status, State: item.State,
			SampleAt: idx.samples[i], NSKnown: !idx.samples[i].IsZero() && item.LastNS != "",
			SampleQuality:    sampleQuality(idx.samples[i], earliest, asOf),
			InternalCoverage: absent,
		}
		selected[item.ItemID] = &out.Items[i]
	}
	for i := range o.Triggers {
		out.Triggers[i] = assessTrigger(&o.Triggers[i], o.Host.HostID, selected)
	}
	return out, nil
}

func sampleQuality(at, earliest, asOf time.Time) SampleQuality {
	switch {
	case at.IsZero():
		return SampleMissing
	case at.After(asOf):
		return SampleFuture
	case at.Before(earliest):
		return SampleStale
	default:
		return SampleCurrent
	}
}

func assessTrigger(t *Trigger, host HostID, selected map[ItemID]*ItemCoverage) TriggerCoverage {
	out := TriggerCoverage{TriggerID: t.TriggerID, Status: t.Status, State: t.State, Value: t.Value, Priority: t.Priority}
	for i := range t.Items {
		dep := &t.Items[i]
		switch {
		case dep.HostID != host:
			out.CrossHostItems++
		case selected[dep.ItemID] == nil:
			out.OtherItems++
		default:
			out.Selected = append(out.Selected, dep.ItemID)
		}
	}
	for _, id := range out.Selected {
		item := selected[id]
		item.TriggerIDs = append(item.TriggerIDs, t.TriggerID)
		if out.ActiveInternal() {
			item.ActiveInternalTriggerIDs = append(item.ActiveInternalTriggerIDs, t.TriggerID)
			item.InternalCoverage = CoverageSeen
		}
	}
	return out
}
