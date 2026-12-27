package zabbix

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
)

func loadObservationTriggers(ctx context.Context, c *Client, q ObservationQuery, o *Observation) error {
	rows, err := getProjection(ctx, c, "trigger.get", TriggerGetParams{
		ItemIDs: q.ItemIDs, Output: Fields("triggerid", "description", "priority", "status", "state", "value"),
		SelectItems: Fields("itemid", "hostid"), Limit: observationLimit + 1,
	}, decodeObservedTrigger)
	if err != nil {
		return err
	}
	seen := make(map[TriggerID]bool, len(rows))
	for _, t := range rows {
		if !metricIdentifier.MatchString(string(t.TriggerID)) || seen[t.TriggerID] || !q.ownsTrigger(t) || !validTriggerState(t) {
			return MetricErrorInvalidData
		}
		seen[t.TriggerID] = true
	}
	o.Coverage.TriggersTruncated = len(rows) > observationLimit
	o.Coverage.AlertScopeIncomplete = o.Coverage.TriggersTruncated
	o.Triggers = rows[:min(len(rows), observationLimit)]
	return nil
}

// Absent severity and a reported zero severity have different meanings.
// Fail the read before a consumer can mistake an incomplete alert for OK.
func alertSeverity(v string) bool { return len(v) == 1 && v[0] >= '0' && v[0] <= '5' }

func validTriggerState(t Trigger) bool {
	return alertSeverity(t.Priority) && (t.Status == "0" || t.Status == "1") &&
		(t.State == "0" || t.State == "1") && (t.Value == "0" || t.Value == "1")
}

// A trigger can span hosts. At least one selected item must occur in its
// expression, and every occurrence of a selected ID must agree on its owner.
func (q ObservationQuery) ownsTrigger(t Trigger) bool {
	match := false
	seen := make(map[ItemID]bool, len(t.Items))
	for _, item := range t.Items {
		if !metricIdentifier.MatchString(string(item.ItemID)) || !metricIdentifier.MatchString(string(item.HostID)) || seen[item.ItemID] {
			return false
		}
		seen[item.ItemID] = true
		if slices.Contains(q.ItemIDs, item.ItemID) {
			if item.HostID != q.HostID {
				return false
			}
			match = true
		}
	}
	return match
}

func loadObservationEvents(ctx context.Context, c *Client, q ObservationQuery, o *Observation) error {
	ids := make([]EventObjectID, len(o.Triggers))
	for i, trigger := range o.Triggers {
		ids[i] = EventObjectID(trigger.TriggerID)
	}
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
	seen := make(map[EventID]bool)
	for _, p := range problems {
		if !alertSeverity(p.Severity) || (p.REventID != "" && p.REventID != "0") ||
			!validAlert(ids, p.EventID, p.ObjectID, p.Source, p.Object, p.Clock, p.NS, seen) {
			return MetricErrorInvalidData
		}
	}
	events, err := getProjection(ctx, c, "event.get", EventGetParams{
		Source: new(EventSourceTrigger), Object: new(0), ObjectIDs: ids, TimeFrom: &q.From, TimeTill: &q.Till,
		Output: Fields("eventid", "objectid", "source", "object", "clock", "ns", "severity", "acknowledged", "suppressed", "r_eventid", "value"),
		Limit:  observationLimit + 1,
	}, decodeObservedEvent)
	if err != nil {
		return err
	}
	clear(seen)
	for _, e := range events {
		at, err := strconv.ParseInt(e.Clock, 10, 64)
		if err != nil || at < q.From || at > q.Till || !alertSeverity(e.Severity) || (e.Value != "0" && e.Value != "1") ||
			!validAlert(ids, e.EventID, e.ObjectID, e.Source, e.Object, e.Clock, e.NS, seen) {
			return MetricErrorInvalidData
		}
	}
	o.Coverage.ProblemsTruncated = len(problems) > observationLimit
	o.Coverage.EventsTruncated = len(events) > observationLimit
	o.Problems = problems[:min(len(problems), observationLimit)]
	o.Events = events[:min(len(events), observationLimit)]
	return nil
}

func validAlert(ids []EventObjectID, id EventID, owner EventObjectID, source, object, clock, ns string, seen map[EventID]bool) bool {
	if seen[id] || !metricIdentifier.MatchString(string(id)) || source != "0" || object != "0" || !slices.Contains(ids, owner) {
		return false
	}
	seen[id] = true
	_, _, ok := parseObservationTime(clock, ns)
	return clock != "" && ok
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
