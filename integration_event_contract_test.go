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
func integrationProblemEvent(t *testing.T, c *Client, ctx context.Context) (string, string) {
	t.Helper()
	hostID, hostName, _ := integrationHost(t, c, ctx)
	ids, err := c.Item().Create(ctx, ItemCreateParams{
		HostID: hostID, Name: "SDK trapper", Key: "sdk.problem", Type: 2, ValueType: 3, TrapperHosts: new(fixtureSources),
	})
	itemID := integrationID(t, ids, err)
	ids, err = c.Trigger().Create(ctx, TriggerCreateParams{
		Description: "SDK problem", Expression: fmt.Sprintf("last(/%s/sdk.problem)>0", hostName),
		Priority: new(SeverityAverage), ManualClose: integrationValue(1),
	})
	triggerID := integrationID(t, ids, err)
	poll, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var lastItemError string
	for {
		pushed, err := c.History().Push(poll, HistoryPushParams{ItemID: itemID, Value: json.RawMessage("1")})
		integrationCheck(t, err)
		lastItemError = pushed[0].Error
		if lastItemError == "" {
			events, err := c.Event().Get(poll, EventGetParams{
				ObjectIDs: []string{triggerID}, Source: integrationValue(0), Object: integrationValue(0),
				Value: []int{1}, Output: []string{"eventid"},
			})
			integrationCheck(t, err)
			if len(events) == 1 && events[0].EventID != "" {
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
	_, eventID := integrationProblemEvent(t, c, ctx)
	ids, err := c.Event().Acknowledge(ctx, EventAcknowledgeParams{
		EventIDs: []string{eventID}, Action: AckActionChangeSeverity, Severity: new(SeverityNotClassified),
	})
	if got := integrationID(t, ids, err); got != eventID {
		t.Fatalf("acknowledged event = %s, want %s", got, eventID)
	}
	_, err = c.Event().Acknowledge(ctx, EventAcknowledgeParams{
		EventIDs: []string{eventID}, Action: AckActionSuppress, SuppressUntil: integrationValue(int64(0)),
	})
	integrationCheck(t, err)
	events, err := c.Event().Get(ctx, EventGetParams{
		EventIDs: []string{eventID}, Output: []string{"eventid", "severity"}, SelectAcknowledges: "extend",
	})
	integrationCheck(t, err)
	if len(events) != 1 || events[0].Severity != "0" {
		t.Fatalf("severity zero did not persist: %+v", events)
	}
	if c.Version() == Version80 {
		problems, err := c.Problem().GetMap(ctx, ProblemGetParams{
			EventIDs: []string{eventID}, Output: []string{"eventid", "flags", "cep_ruleid"},
			SelectAcknowledges: []string{"action", "details", "cep_ruleid"}, SelectSuppressionData: []string{"userid", "cep_ruleid"},
		})
		integrationCheck(t, err)
		if problems[eventID].Flags == "" || len(problems[eventID].Acknowledges.Items) < 2 {
			t.Fatal("missing problem flags or updates")
		}
		event, err := c.Event().GetMap(ctx, EventGetParams{
			EventIDs: []string{eventID}, Output: []string{"eventid", "flags", "cep_ruleid"}, SelectSuppressionData: []string{"userid", "cep_ruleid"},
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
