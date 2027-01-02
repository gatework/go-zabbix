//go:build integration

package zabbix

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

// The disposable Docker frontend forwards a private bridge or loopback address.
const fixtureSources = "127.0.0.1,::1,192.168.0.0/16,172.16.0.0/12,10.0.0.0/8"

// integrationProblemEvent creates only disposable fixture data. The server's
// configuration cache may take a minute to see a new trapper item.
func integrationProblemEvent(ctx context.Context, t *testing.T, c *Client) (HostID, EventID) {
	t.Helper()
	hostID, hostName, _ := integrationHost(ctx, t, c)
	ids, err := c.Item().Create(ctx, ItemCreateParams{
		HostID: hostID, Name: "SDK trapper", Key: "sdk.problem", Type: 2, ValueType: 3, TrapperHosts: new(fixtureSources),
	})
	itemID := integrationID(t, ids, err)
	triggerReceipt, err := c.Trigger().Create(ctx, TriggerCreateParams{
		Description: "SDK problem", Expression: fmt.Sprintf("last(/%s/sdk.problem)>0", hostName),
		Priority: new(SeverityAverage), ManualClose: new(1),
	})
	triggerID := integrationID(t, triggerReceipt, err)
	poll, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var lastItemError string
	for {
		pushed, err := c.History().Push(poll, HistoryPushParams{Target: ByItemID(itemID), Value: json.RawMessage("1")})
		integrationCheck(t, err)
		lastItemError = pushed[0].Error
		if lastItemError == "" {
			events, err := c.Event().Get(poll, EventGetParams{
				ObjectIDs: []EventObjectID{EventObjectID(triggerID)}, Source: new(EventSourceTrigger), Object: new(0),
				Value: []int{1}, Output: Fields("eventid"),
			})
			integrationCheck(t, err)
			if len(events) == 1 && events[0].EventID != "" {
				related, err := c.Event().TriggerItems(poll, events[0].EventID)
				integrationCheck(t, err)
				if related.TriggerID != triggerID || len(related.Items) != 1 || related.Items[0].ItemID != itemID || related.Items[0].HostID != hostID {
					t.Fatal("unexpected trigger event ownership")
				}
				snapshot, err := c.Metrics().Observe(poll, ObservationQuery{
					HostID: hostID, ItemIDs: []ItemID{itemID}, Till: time.Now().Add(time.Minute).Unix(),
				})
				integrationCheck(t, err)
				if snapshot.Partial || snapshot.Host.HostID != hostID || len(snapshot.Items) != 1 ||
					snapshot.Items[0].LastValue != "1" || snapshot.Items[0].LastClock == "" || snapshot.Items[0].LastNS == "" ||
					len(snapshot.Triggers) != 1 || snapshot.Triggers[0].TriggerID != triggerID ||
					len(snapshot.Problems) != 1 || snapshot.Problems[0].EventID != events[0].EventID ||
					len(snapshot.Events) == 0 || snapshot.Events[0].ObjectID != EventObjectID(triggerID) {
					t.Fatal("incomplete monitoring observation")
				}
				checkOpenObservation(t, snapshot, itemID, triggerID, events[0].EventID)
				return hostID, events[0].EventID
			}
		}
		select {
		case <-poll.Done():
			t.Fatalf("fixture problem event was not created: %v (last item error %q)", poll.Err(), lastItemError)
		case <-ticker.C:
		}
	}
}

func TestIntegrationEventZeroValues(t *testing.T) {
	c, ctx := loginClient(t)
	_, eventID := integrationProblemEvent(ctx, t, c)
	ids, err := c.Event().Acknowledge(ctx, EventAcknowledgeParams{
		EventIDs: []EventID{eventID}, Severity: new(SeverityNotClassified),
	})
	if got := integrationID(t, ids, err); got != eventID {
		t.Fatalf("acknowledged event = %s, want %s", got, eventID)
	}
	_, err = c.Event().Acknowledge(ctx, EventAcknowledgeParams{
		EventIDs: []EventID{eventID}, SuppressUntil: new(int64(0)),
	})
	integrationCheck(t, err)
	events, err := c.Event().Get(ctx, EventGetParams{
		EventIDs: []EventID{eventID}, Output: Fields("eventid", "severity"), SelectAcknowledges: Extend(),
	})
	integrationCheck(t, err)
	if len(events) != 1 || events[0].Severity != "0" {
		t.Fatalf("severity zero did not persist: %+v", events)
	}
	if c.Version() == Version80 {
		problems, err := c.Problem().GetMap(ctx, ProblemGetParams{
			EventIDs: []EventID{eventID}, Output: Fields("eventid", "flags", "cep_ruleid"),
			SelectAcknowledges: Fields("action", "details", "cep_ruleid"), SelectSuppressionData: Fields("userid", "cep_ruleid"),
		})
		integrationCheck(t, err)
		if problems[eventID].Flags == "" || len(problems[eventID].Acknowledges.Items) < 2 {
			t.Fatal("missing problem flags or updates")
		}
		event, err := c.Event().GetMap(ctx, EventGetParams{
			EventIDs: []EventID{eventID}, Output: Fields("eventid", "flags", "cep_ruleid"), SelectSuppressionData: Fields("userid", "cep_ruleid"),
		})
		integrationCheck(t, err)
		if event[eventID].Flags != problems[eventID].Flags {
			t.Fatal("unexpected event flags")
		}
	}
	var changed, suppressed bool
	for _, update := range events[0].Acknowledges.Items {
		changed = changed || (update.Action == "8" && update.NewSeverity == "0")
		suppressed = suppressed || (update.Action == "32" && update.SuppressUntil == "0")
	}
	if !changed || !suppressed {
		t.Fatalf("explicit zero update records missing: %+v", events[0].Acknowledges.Items)
	}
}

func checkOpenObservation(t *testing.T, o Observation, item ItemID, trigger TriggerID, event EventID) {
	t.Helper()
	assessment, err := o.AssessCoverage(time.Now().Add(time.Minute), time.Hour)
	integrationCheck(t, err)
	if assessment.Partial || len(assessment.Items) != 1 || assessment.Items[0].ItemID != item ||
		assessment.Items[0].InternalCoverage != CoverageSeen || assessment.Items[0].SampleQuality != SampleCurrent ||
		len(assessment.Triggers) != 1 || assessment.Triggers[0].TriggerID != trigger || !assessment.Triggers[0].ActiveInternal() {
		t.Fatalf("unexpected coverage %+v", assessment)
	}
	report, err := o.Incidents()
	integrationCheck(t, err)
	if report.Partial || len(report.Incidents) != 1 || len(report.UnpairedOK) != 0 {
		t.Fatalf("unexpected report %+v", report)
	}
	incident := report.Incidents[0]
	if incident.EventID != event || incident.TriggerID != trigger || incident.State != IncidentOpenAtRead ||
		incident.Problem == nil || incident.Event == nil || incident.Recovery != nil || !incident.Event.At.Equal(incident.Problem.At) {
		t.Fatalf("unexpected problem %+v", incident)
	}
}
