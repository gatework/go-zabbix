package zabbix

import "time"

// IncidentReport joins visible problem and event rows. UnpairedOK contains
// OK events with no visible problem referencing them. Coverage and Partial
// record the limits of the underlying reads.
type IncidentReport struct {
	Incidents  []Incident
	UnpairedOK []AlertRead
	Partial    bool
	Coverage   ObservationCoverage
}

// Incident identifies one problem by its original EventID. TriggerID links
// it to [TriggerCoverage]. Problem and Event preserve the independent reads
// from problem.get and event.get. Each missing read is nil. RecoveryID is set
// only for an explicit recovery reference, Recovery only for a visible match.
type Incident struct {
	EventID    EventID
	TriggerID  TriggerID
	State      IncidentState
	Problem    *AlertRead
	Event      *AlertRead
	RecoveryID EventID
	Recovery   *AlertRead
}

// AlertRead retains the event timestamp in UTC and flags from a single read.
// At is the event time, not the time of the request. NSKnown distinguishes
// explicit zero nanoseconds from omitted precision. Missing acknowledgement
// and suppression flags remain empty.
type AlertRead struct {
	EventID      EventID
	TriggerID    TriggerID
	At           time.Time
	NSKnown      bool
	Severity     string
	Acknowledged string
	Suppressed   string
}

// IncidentState describes the strongest direct evidence across both reads.
type IncidentState string

const (
	// IncidentUnset is the zero value, before assessment.
	IncidentUnset IncidentState = ""
	// IncidentOpenAtRead was unresolved at problem.get with no later recovery reference.
	IncidentOpenAtRead IncidentState = "open_at_read"
	// IncidentRecovered has an explicit reference to a visible matching OK.
	IncidentRecovered IncidentState = "recovered"
	// IncidentRecoveryReferenced has a recovery ID without a visible OK row.
	IncidentRecoveryReferenced IncidentState = "recovery_referenced"
	// IncidentUnknown is visible only as a problem event without a recovery ID.
	IncidentUnknown IncidentState = "unknown"
)

// Valid reports whether s records an incident assessment.
func (s IncidentState) Valid() bool {
	return s == IncidentOpenAtRead || s == IncidentRecovered || s == IncidentRecoveryReferenced || s == IncidentUnknown
}

// String returns the incident state label.
func (s IncidentState) String() string { return string(s) }

// Incidents joins [Observation] evidence by problem event ID without I/O.
// Open problem rows come first, followed by event-only problems, each in
// response order. It never pairs events by proximity or infers current state
// from absence. Inconsistent evidence returns [MetricErrorInvalidData].
func (o Observation) Incidents() (IncidentReport, error) {
	idx, err := o.index()
	if err != nil {
		return IncidentReport{}, err
	}
	var out IncidentReport
	out.Coverage, out.Partial = o.coverage()
	positions := make(map[EventID]int, len(o.Problems))
	for i := range o.Problems {
		p := &o.Problems[i]
		read := idx.open[p.EventID].read(p.EventID, p.Severity, p.Acknowledged, p.Suppressed)
		positions[p.EventID] = len(out.Incidents)
		out.Incidents = append(out.Incidents, Incident{
			EventID: p.EventID, TriggerID: read.TriggerID, State: IncidentOpenAtRead, Problem: &read,
		})
	}

	// OK can appear first or resolve multiple problems. Index the explicit
	// references before attaching any OK details, preserving response order.
	links := make(map[EventID][]int)
	for i := range o.Events {
		e := &o.Events[i]
		alert := idx.events[e.EventID]
		if alert.isOK {
			continue
		}
		read := alert.identity.read(e.EventID, e.Severity, e.Acknowledged, e.Suppressed)
		pos, found := positions[e.EventID]
		if !found {
			pos = len(out.Incidents)
			out.Incidents = append(out.Incidents, Incident{EventID: e.EventID, TriggerID: read.TriggerID, State: IncidentUnknown})
		}
		incident := &out.Incidents[pos]
		incident.Event = &read
		if id := e.REventID; id != "" && id != "0" {
			incident.RecoveryID, incident.State = id, IncidentRecoveryReferenced
			links[id] = append(links[id], pos)
		}
	}
	for i := range o.Events {
		e := &o.Events[i]
		alert := idx.events[e.EventID]
		if !alert.isOK {
			continue
		}
		read := alert.identity.read(e.EventID, e.Severity, e.Acknowledged, e.Suppressed)
		if len(links[e.EventID]) == 0 {
			out.UnpairedOK = append(out.UnpairedOK, read)
		}
		for _, pos := range links[e.EventID] {
			incident := &out.Incidents[pos]
			incident.Recovery, incident.State = new(read), IncidentRecovered
		}
	}
	return out, nil
}

func (a alertIdentity) read(id EventID, severity, ack, suppressed string) AlertRead {
	return AlertRead{
		EventID: id, TriggerID: TriggerID(a.trigger), At: time.Unix(a.seconds, a.nanos).UTC(), NSKnown: a.hasNS,
		Severity: severity, Acknowledged: ack, Suppressed: suppressed,
	}
}
