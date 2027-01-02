package zabbix

import (
	"context"
	"encoding/json"
	"slices"
)

func loadObservationTriggers(ctx context.Context, c *Client, q ObservationQuery, o *Observation) error {
	rows, err := getProjection(ctx, c, "trigger.get", TriggerGetParams{
		ItemIDs: q.ItemIDs, Output: Fields("triggerid", "description", "priority", "status", "state", "value"),
		SelectItems: Fields("itemid", "hostid"), Limit: observationLimit + 1,
	}, decodeObservedTrigger)
	if err != nil {
		return err
	}
	if err := q.validateTriggers(rows); err != nil {
		return err
	}
	o.Coverage.TriggersTruncated = len(rows) > observationLimit
	o.Coverage.AlertScopeIncomplete = o.Coverage.TriggersTruncated
	o.Triggers = slices.Clip(rows[:min(len(rows), observationLimit)])
	return nil
}

func (q ObservationQuery) validateTriggers(rows []Trigger) error {
	seen := make(map[TriggerID]bool, len(rows))
	owners := make(map[ItemID]HostID)
	for i := range rows {
		t := &rows[i]
		if !metricIdentifier.MatchString(string(t.TriggerID)) || seen[t.TriggerID] || !q.ownsTrigger(t, owners) || !validTriggerState(t) {
			return MetricErrorInvalidData
		}
		seen[t.TriggerID] = true
	}
	return nil
}

// Absent severity and a reported zero severity have different meanings.
// Fail the read before a consumer can mistake an incomplete alert for OK.
func alertSeverity(v string) bool { return len(v) == 1 && v[0] >= '0' && v[0] <= '5' }

// Preserve absent acknowledgements and suppression flags as unknown.
func validAlertState(severity, acknowledged, suppressed string) bool {
	return alertSeverity(severity) &&
		optionalFlag(acknowledged) && optionalFlag(suppressed)
}

func optionalFlag(s string) bool { return s == "" || validBinaryFlag(s) }

func validTriggerState(t *Trigger) bool {
	return alertSeverity(t.Priority) && validBinaryFlag(t.Status) && validBinaryFlag(t.State) && validBinaryFlag(t.Value)
}

// A trigger can span hosts. At least one selected item must occur in its
// expression. Any shared dependency must have one owner across all triggers.
func (q ObservationQuery) ownsTrigger(t *Trigger, owners map[ItemID]HostID) bool {
	match := false
	seen := make(map[ItemID]bool, len(t.Items))
	for i := range t.Items {
		item := &t.Items[i]
		if !metricIdentifier.MatchString(string(item.ItemID)) || !metricIdentifier.MatchString(string(item.HostID)) || seen[item.ItemID] {
			return false
		}
		seen[item.ItemID] = true
		if host, ok := owners[item.ItemID]; ok && host != item.HostID {
			return false
		}
		owners[item.ItemID] = item.HostID
		if slices.Contains(q.ItemIDs, item.ItemID) {
			if item.HostID != q.HostID {
				return false
			}
			match = true
		}
	}
	return match
}

func (o Observation) triggerIDs() []EventObjectID {
	ids := make([]EventObjectID, len(o.Triggers))
	for i := range o.Triggers {
		ids[i] = EventObjectID(o.Triggers[i].TriggerID)
	}
	return ids
}

func loadObservationEvents(ctx context.Context, c *Client, q ObservationQuery, o *Observation) error {
	ids := o.triggerIDs()
	// Do not bound the age of unresolved problems. A pre-existing failure
	// may have started long before the event window.
	problems, err := getProjection(ctx, c, "problem.get", ProblemGetParams{
		Source: new(EventSourceTrigger), Object: new(0), ObjectIDs: ids, Recent: new(false),
		Output: Fields("eventid", "objectid", "source", "object", "clock", "ns", "severity", "acknowledged", "suppressed", "r_eventid"),
		Limit:  observationLimit + 1,
	}, decodeObservedProblem)
	if err != nil {
		return err
	}
	open, err := indexOpenProblems(ids, problems)
	if err != nil {
		return err
	}
	events, err := getProjection(ctx, c, "event.get", EventGetParams{
		Source: new(EventSourceTrigger), Object: new(0), ObjectIDs: ids, TimeFrom: &q.From, TimeTill: &q.Till,
		Output: Fields("eventid", "objectid", "source", "object", "clock", "ns", "severity", "acknowledged", "suppressed", "r_eventid", "value"),
		Limit:  observationLimit + 1,
	}, decodeObservedEvent)
	if err != nil {
		return err
	}
	if _, err := q.indexEvents(ids, open, events); err != nil {
		return err
	}
	o.Coverage.ProblemsTruncated = len(problems) > observationLimit
	o.Coverage.EventsTruncated = len(events) > observationLimit
	o.Problems = slices.Clip(problems[:min(len(problems), observationLimit)])
	o.Events = slices.Clip(events[:min(len(events), observationLimit)])
	return nil
}

func indexOpenProblems(ids []EventObjectID, problems []Problem) (map[EventID]alertIdentity, error) {
	open := make(map[EventID]alertIdentity, len(problems))
	for i := range problems {
		p := &problems[i]
		identity, ok := identifyAlert(ids, p.EventID, p.ObjectID, p.Source, p.Object, p.Clock, p.NS)
		_, duplicate := open[p.EventID]
		if !ok || duplicate || !validAlertState(p.Severity, p.Acknowledged, p.Suppressed) ||
			(p.REventID != "" && p.REventID != "0") {
			return nil, MetricErrorInvalidData
		}
		open[p.EventID] = identity
	}
	return open, nil
}

type observedAlert struct {
	identity alertIdentity
	isOK     bool
}

func (q ObservationQuery) indexEvents(ids []EventObjectID, open map[EventID]alertIdentity, events []Event) (map[EventID]observedAlert, error) {
	seen := make(map[EventID]observedAlert, len(events))
	for i := range events {
		e := &events[i]
		identity, ok := identifyAlert(ids, e.EventID, e.ObjectID, e.Source, e.Object, e.Clock, e.NS)
		_, duplicate := seen[e.EventID]
		if !ok || duplicate || identity.seconds < q.From || identity.seconds > q.Till ||
			!validAlertState(e.Severity, e.Acknowledged, e.Suppressed) || !validBinaryFlag(e.Value) {
			return nil, MetricErrorInvalidData
		}
		if problem, found := open[e.EventID]; found && (!identity.agreesWith(problem) || e.Value != "1") {
			return nil, MetricErrorInvalidData
		}
		seen[e.EventID] = observedAlert{identity: identity, isOK: e.Value == "0"}
	}
	// Recovery may precede its problem in the response, be the probe, or
	// fall outside the requested event window. Never require a second read.
	// Multiple problems can share an OK event only on the same trigger.
	// A global correlation's closing event (c_eventid) is a different ID.
	recoveryOwners := make(map[EventID]EventObjectID)
	for i := range events {
		e := &events[i]
		id := e.REventID
		if id == "" || id == "0" {
			continue
		}
		_, isOpen := open[id]
		if e.Value != "1" || !metricIdentifier.MatchString(string(id)) || id == e.EventID || isOpen {
			return nil, MetricErrorInvalidData
		}
		if owner, found := recoveryOwners[id]; found && owner != e.ObjectID {
			return nil, MetricErrorInvalidData
		}
		recoveryOwners[id] = e.ObjectID
		// Use the more precise problem time for ordering only. Each read
		// still exposes exactly the precision it originally reported.
		start := seen[e.EventID].identity
		if p, found := open[e.EventID]; found && p.hasNS {
			start = p
		}
		if recovery, found := seen[id]; found && !recovery.resolves(start) {
			return nil, MetricErrorInvalidData
		}
	}
	return seen, nil
}

func (a observedAlert) resolves(start alertIdentity) bool {
	end := a.identity
	if !a.isOK || end.trigger != start.trigger || end.seconds < start.seconds {
		return false
	}
	return end.seconds > start.seconds || !end.hasNS || !start.hasNS || end.nanos >= start.nanos
}

// A problem can recover or change severity between reads. Its original
// trigger and timestamp must still identify the same problem event.
// Recovery has a separate ID and never changes the original event's value.
type alertIdentity struct {
	trigger        EventObjectID
	seconds, nanos int64
	hasNS          bool
}

func (a alertIdentity) agreesWith(b alertIdentity) bool {
	return a.trigger == b.trigger && a.seconds == b.seconds && (!a.hasNS || !b.hasNS || a.nanos == b.nanos)
}

func identifyAlert(ids []EventObjectID, id EventID, owner EventObjectID, source, object, clock, ns string) (alertIdentity, bool) {
	if !metricIdentifier.MatchString(string(id)) || source != "0" || object != "0" || !slices.Contains(ids, owner) {
		return alertIdentity{}, false
	}
	seconds, nanos, ok := parseObservationTime(clock, ns)
	return alertIdentity{trigger: owner, seconds: seconds, nanos: nanos, hasNS: ns != ""}, clock != "" && ok
}

func decodeObservedTrigger(raw []byte, t *Trigger) error {
	var items json.RawMessage
	if err := decodeProtocolObject(raw, map[string]any{
		"triggerid": &t.TriggerID, "description": &t.Description, "priority": &t.Priority,
		"status": &t.Status, "state": &t.State, "value": &t.Value, "items": &items,
	}); err != nil {
		return err
	}
	var err error
	t.Items, err = decodeObjectRows(items, func(raw []byte, item *Item) error {
		return decodeProtocolObject(raw, map[string]any{"itemid": &item.ItemID, "hostid": &item.HostID})
	})
	return err
}

func decodeObservedProblem(raw []byte, p *Problem) error {
	return decodeProtocolObject(raw, map[string]any{
		"eventid": &p.EventID, "objectid": &p.ObjectID, "source": &p.Source, "object": &p.Object,
		"clock": &p.Clock, "ns": &p.NS, "severity": &p.Severity, "acknowledged": &p.Acknowledged,
		"suppressed": &p.Suppressed, "r_eventid": &p.REventID,
	})
}

func decodeObservedEvent(raw []byte, e *Event) error {
	return decodeProtocolObject(raw, map[string]any{
		"eventid": &e.EventID, "objectid": &e.ObjectID, "source": &e.Source, "object": &e.Object,
		"clock": &e.Clock, "ns": &e.NS, "severity": &e.Severity, "acknowledged": &e.Acknowledged,
		"suppressed": &e.Suppressed, "r_eventid": &e.REventID, "value": &e.Value,
	})
}
