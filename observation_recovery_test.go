package zabbix_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/gatework/go-zabbix"
)

func observeAlerts(t *testing.T, problems []zabbix.Problem, events []zabbix.Event) (zabbix.Observation, error) {
	t.Helper()
	m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		switch rpc.Method {
		case "host.get":
			return []zabbix.Host{{HostID: "1"}}
		case "item.get":
			return []zabbix.Item{rateItem("1", "10")}
		case "trigger.get":
			items := []zabbix.Item{{HostID: "1", ItemID: "10"}}
			return []zabbix.Trigger{
				{TriggerID: "21", Status: "0", State: "0", Value: "1", Priority: "2", Items: items},
				{TriggerID: "22", Status: "0", State: "0", Value: "1", Priority: "2", Items: items},
			}
		case "problem.get":
			return problems
		case "event.get":
			return events
		}
		return errors.New("unexpected alert request")
	}).Metrics()
	return m.Observe(t.Context(), zabbix.ObservationQuery{HostID: "1", ItemIDs: []zabbix.ItemID{"10"}, From: 1, Till: 3})
}

func TestMetricsObserveRecovery(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		adjust func(*zabbix.Event, *zabbix.Event)
		valid  bool
	}{
		{"recovery first on wire", func(_, _ *zabbix.Event) {}, true},
		{"same timestamp", func(_, r *zabbix.Event) { r.NS = "7" }, true},
		{"unknown precision", func(_, r *zabbix.Event) { r.NS = "" }, true},
		{"recovery outside window", func(p, _ *zabbix.Event) { p.REventID = "99" }, true},
		{"self reference", func(p, _ *zabbix.Event) { p.REventID = p.EventID }, false},
		{"invalid reference", func(p, _ *zabbix.Event) { p.REventID = "bad" }, false},
		{"recovery of recovery", func(_, r *zabbix.Event) { r.REventID = "99" }, false},
		{"other trigger", func(_, r *zabbix.Event) { r.ObjectID = "22" }, false},
		{"target is problem", func(_, r *zabbix.Event) { r.Value = "1" }, false},
		{"earlier second", func(_, r *zabbix.Event) { r.Clock = "1" }, false},
		{"earlier nanosecond", func(_, r *zabbix.Event) { r.NS = "6" }, false},
		{"nonbinary acknowledgement", func(p, _ *zabbix.Event) { p.Acknowledged = "2" }, false},
		{"nonbinary suppression", func(_, r *zabbix.Event) { r.Suppressed = "yes" }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := zabbix.Event{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "2", NS: "7", Value: "1", REventID: "32", Severity: "2", Acknowledged: "1"}
			r := zabbix.Event{EventID: "32", ObjectID: "21", Source: "0", Object: "0", Clock: "2", NS: "8", Value: "0", REventID: "0", Severity: "0", Suppressed: "0"}
			tc.adjust(&p, &r)
			got, err := observeAlerts(t, []zabbix.Problem{}, []zabbix.Event{r, p})
			if tc.valid {
				if err != nil || len(got.Events) != 2 || got.Events[1].REventID != p.REventID {
					t.Fatalf("lost recovery, events = %d, err = %v", len(got.Events), err)
				}
				return
			}
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.Host.HostID != "" || len(got.Events) != 0 {
				t.Fatalf("inconsistent events published, events = %d, err = %v", len(got.Events), err)
			}
		})
	}
}

func TestMetricsObserveRecoveryConflicts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, ack, suppressed string
		id                    zabbix.EventID
	}{
		{"open incident as recovery", "0", "1", "32"},
		{"nonbinary problem acknowledgement", "2", "0", "33"},
		{"nonbinary problem suppression", "1", "-1", "33"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			problems := []zabbix.Problem{{EventID: tc.id, ObjectID: "21", Source: "0", Object: "0", Clock: "0", Severity: "1", Acknowledged: tc.ack, Suppressed: tc.suppressed}}
			events := []zabbix.Event{{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "2", Value: "1", REventID: "32", Severity: "3"}}
			got, err := observeAlerts(t, problems, events)
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.Host.HostID != "" {
				t.Fatalf("inconsistent problem published, problems = %d, err = %v", len(got.Problems), err)
			}
		})
	}
}

func TestMetricsObserveRecoveryProbe(t *testing.T) {
	t.Parallel()
	events := make([]zabbix.Event, 201)
	for i := range events {
		events[i] = zabbix.Event{EventID: zabbix.EventID(strconv.Itoa(100 + i)), ObjectID: "21", Source: "0", Object: "0", Clock: "1", Value: "1", Severity: "2", REventID: "300"}
	}
	events[200].Clock, events[200].Value, events[200].REventID = "2", "0", "0"
	got, err := observeAlerts(t, []zabbix.Problem{}, events)
	if err != nil || !got.Coverage.EventsTruncated || len(got.Events) != 200 {
		t.Fatalf("lost shared recovery, events = %d, err = %v", len(got.Events), err)
	}
	report, err := got.Incidents()
	if err != nil || !report.Partial || !report.Coverage.EventsTruncated || len(report.Incidents) != 200 || len(report.UnpairedOK) != 0 {
		t.Fatalf("lost event truncation, incidents = %d, err = %v", len(report.Incidents), err)
	}
	for _, issue := range report.Incidents {
		if issue.State != zabbix.IncidentRecoveryReferenced || issue.RecoveryID != "300" || issue.Recovery != nil {
			t.Fatal("inferred recovery details from an omitted probe")
		}
	}
	events[200].ObjectID = "22"
	got, err = observeAlerts(t, []zabbix.Problem{}, events)
	if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.Host.HostID != "" {
		t.Fatalf("ignored mismatched recovery probe, events = %d, err = %v", len(got.Events), err)
	}
}

func TestMetricsObserveSharedRecoveryOutsideWindow(t *testing.T) {
	t.Parallel()
	events := []zabbix.Event{
		{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "1", Value: "1", Severity: "2", REventID: "99"},
		{EventID: "32", ObjectID: "21", Source: "0", Object: "0", Clock: "2", Value: "1", Severity: "4", REventID: "99"},
	}
	got, err := observeAlerts(t, []zabbix.Problem{}, events)
	if err != nil || len(got.Events) != 2 || got.Events[0].REventID != "99" || got.Events[1].REventID != "99" {
		t.Fatalf("shared recovery lost, events = %d, err = %v", len(got.Events), err)
	}
	events[1].ObjectID = "22"
	got, err = observeAlerts(t, []zabbix.Problem{}, events)
	if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.Host.HostID != "" || len(got.Events) != 0 {
		t.Fatalf("shared recovery across triggers, events = %d, err = %v", len(got.Events), err)
	}
}
