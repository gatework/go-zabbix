//go:build integration

package zabbix

import (
	"context"
	"strconv"
	"testing"
	"time"
)

func TestIntegrationEventProblemWindow(t *testing.T) {
	c, ctx := loginClient(t)
	hostID, id := integrationProblemEvent(ctx, t, c)
	start := integrationEventClock(ctx, t, c, id, "1")
	check := func(at int64, want int) {
		t.Helper()
		rows, err := c.Event().Get(ctx, EventGetParams{
			EventIDs: []EventID{id}, Value: []int{1}, Output: Fields("eventid"),
			ProblemTimeFrom: &at, ProblemTimeTill: &at,
		})
		integrationCheck(t, err)
		if len(rows) != want || want == 1 && rows[0].EventID != id {
			t.Fatalf("problem overlap at %d returned %+v, want %d matches for %s", at, rows, want, id)
		}
	}
	check(start-1, 0)
	check(start, 1)
	check(start+1, 1)
	// The same problem was active after its opening second, but the event
	// itself was created before this ordinary timestamp filter.
	count, err := c.Event().Count(ctx, EventCountParams{EventIDs: []EventID{id}, TimeFrom: new(start + 1)})
	integrationCheck(t, err)
	if count != 0 {
		t.Fatalf("event time filter matched %d older events", count)
	}

	ids, err := c.Event().Acknowledge(ctx, EventAcknowledgeParams{EventIDs: []EventID{id}, Close: true})
	if got := integrationID(t, ids, err); got != id {
		t.Fatalf("closed event %s, want %s", got, id)
	}
	recovery := integrationWindowRecovery(ctx, t, c, id)
	end := integrationEventClock(ctx, t, c, recovery, "0")
	check(end, 1)
	check(end+1, 0)

	related, err := c.Event().TriggerItems(ctx, id)
	integrationCheck(t, err)
	if len(related.Items) != 1 || related.Items[0].HostID != hostID {
		t.Fatalf("unexpected fixture items for %s: %+v", id, related.Items)
	}
	observation, err := c.Metrics().Observe(ctx, ObservationQuery{
		HostID: hostID, ItemIDs: []ItemID{related.Items[0].ItemID}, From: start, Till: end,
	})
	integrationCheck(t, err)
	report, err := observation.Incidents()
	integrationCheck(t, err)
	if report.Partial || len(report.Incidents) != 1 || len(report.UnpairedOK) != 0 {
		t.Fatalf("unexpected incident coverage for %s: %+v", id, report)
	}
	incident := report.Incidents[0]
	if incident.State != IncidentRecovered || incident.EventID != id || incident.TriggerID != related.TriggerID ||
		incident.Event == nil || incident.Event.EventID != id || incident.Event.At.Unix() != start ||
		incident.RecoveryID != recovery || incident.Recovery == nil || incident.Recovery.EventID != recovery ||
		incident.Recovery.TriggerID != incident.TriggerID || incident.Recovery.At.Unix() != end {
		t.Fatalf("expected problem %s to recover at event %s: %+v", id, recovery, incident)
	}
}

func integrationEventClock(ctx context.Context, t *testing.T, c *Client, id EventID, value string) int64 {
	t.Helper()
	rows, err := c.Event().Get(ctx, EventGetParams{
		EventIDs: []EventID{id}, Output: Fields("eventid", "clock", "value"),
	})
	integrationCheck(t, err)
	if len(rows) != 1 || rows[0].EventID != id || rows[0].Value != value {
		t.Fatalf("unexpected fixture event for %s: %+v", id, rows)
	}
	clock, err := strconv.ParseInt(rows[0].Clock, 10, 64)
	integrationCheck(t, err)
	return clock
}

func integrationWindowRecovery(ctx context.Context, t *testing.T, c *Client, id EventID) EventID {
	t.Helper()
	poll, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		events, err := c.Event().GetMap(poll, EventGetParams{
			EventIDs: []EventID{id}, Output: Fields("eventid", "r_eventid"),
		})
		integrationCheck(t, err)
		if recovery := events[id].REventID; recovery != "" && recovery != "0" {
			return recovery
		}
		select {
		case <-poll.Done():
			t.Fatalf("event %s did not recover: %v", id, poll.Err())
		case <-ticker.C:
		}
	}
}
