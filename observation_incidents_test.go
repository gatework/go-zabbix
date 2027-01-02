package zabbix_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/gatework/go-zabbix"
)

func TestObservationIncidents(t *testing.T) {
	t.Parallel()
	problems := []zabbix.Problem{
		{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "0", NS: "1", Severity: "5"},
		{EventID: "32", ObjectID: "21", Source: "0", Object: "0", Clock: "2", NS: "7", Severity: "3", Acknowledged: "0", Suppressed: "1"},
	}
	events := []zabbix.Event{
		{EventID: "36", ObjectID: "21", Source: "0", Object: "0", Clock: "2", NS: "8", Value: "0", Severity: "0"},
		{EventID: "33", ObjectID: "21", Source: "0", Object: "0", Clock: "1", Value: "1", Severity: "2", REventID: "36"},
		{EventID: "34", ObjectID: "22", Source: "0", Object: "0", Clock: "2", Value: "1", Severity: "1", REventID: "99"},
		{EventID: "37", ObjectID: "22", Source: "0", Object: "0", Clock: "3", NS: "0", Value: "0", Severity: "0"},
		{EventID: "32", ObjectID: "21", Source: "0", Object: "0", Clock: "2", NS: "7", Value: "1", Severity: "4", REventID: "36", Acknowledged: "1", Suppressed: "0"},
		{EventID: "35", ObjectID: "22", Source: "0", Object: "0", Clock: "2", Value: "1", Severity: "3", REventID: "0"},
	}
	o, err := observeAlerts(t, problems, events)
	if err != nil {
		t.Fatal(err)
	}
	o.Coverage.EventsTruncated = true
	got, err := o.Incidents()
	if err != nil || !got.Partial || !got.Coverage.EventsTruncated || len(got.Incidents) != 5 || len(got.UnpairedOK) != 1 {
		t.Fatalf("report sizes %d/%d, error %v", len(got.Incidents), len(got.UnpairedOK), err)
	}
	open, both, shared, ref, unknown := got.Incidents[0], got.Incidents[1], got.Incidents[2], got.Incidents[3], got.Incidents[4]
	if open.EventID != "31" || open.TriggerID != "21" || open.State != zabbix.IncidentOpenAtRead || open.Event != nil ||
		open.Problem == nil || open.Problem.At != time.Unix(0, 1).UTC() || open.Problem.Suppressed != "" || open.Problem.Acknowledged != "" {
		t.Fatal("lost pre-window open problem or unknown flags")
	}
	if both.EventID != "32" || both.State != zabbix.IncidentRecovered || both.Problem == nil || both.Event == nil ||
		both.Problem.Severity != "3" || both.Problem.Suppressed != "1" || both.Problem.Acknowledged != "0" ||
		both.Event.Severity != "4" || both.Event.Suppressed != "0" || both.Event.Acknowledged != "1" ||
		both.RecoveryID != "36" || both.Recovery == nil || both.Recovery.At != time.Unix(2, 8).UTC() ||
		!both.Event.NSKnown || both.Event.At != time.Unix(2, 7).UTC() {
		t.Fatal("lost read changes or recovery evidence")
	}
	if shared.EventID != "33" || shared.Problem != nil || shared.State != zabbix.IncidentRecovered || shared.Event.NSKnown ||
		shared.Recovery == nil || *shared.Recovery != *both.Recovery || shared.Recovery == both.Recovery {
		t.Fatal("shared OK requires independent recovery reads")
	}
	if ref.EventID != "34" || ref.State != zabbix.IncidentRecoveryReferenced || ref.RecoveryID != "99" || ref.Recovery != nil ||
		unknown.EventID != "35" || unknown.TriggerID != "22" || unknown.State != zabbix.IncidentUnknown || unknown.RecoveryID != "" ||
		got.UnpairedOK[0].EventID != "37" || !got.UnpairedOK[0].NSKnown {
		t.Fatal("inferred a recovery without an explicit matching reference")
	}
	both.Event.Severity = "1"
	if o.Events[4].Severity != "4" || both.Problem.Severity != "3" {
		t.Fatal("read aliases input or another read")
	}
}

func TestObservationIncidentsAtRead(t *testing.T) {
	t.Parallel()
	o := coverageFixture()
	o.Problems = []zabbix.Problem{{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "1", Severity: "2"}}
	o.Events = []zabbix.Event{{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "1", NS: "0", Value: "1", Severity: "2"}}
	got, err := o.Incidents()
	if err != nil || len(got.Incidents) != 1 {
		t.Fatalf("missing problem, error %v", err)
	}
	incident := got.Incidents[0]
	if incident.State != zabbix.IncidentOpenAtRead || !incident.State.Valid() || incident.Problem.NSKnown || !incident.Event.NSKnown {
		t.Fatal("lost first read or changed timestamp precision")
	}
	o.Events[0].REventID = "99"
	got, err = o.Incidents()
	if err != nil || got.Incidents[0].State != zabbix.IncidentRecoveryReferenced || got.Incidents[0].Problem == nil {
		t.Fatal("lost read change without recovery details")
	}
}

func TestObservationReportsOmitUnrelatedFields(t *testing.T) {
	t.Parallel()
	o := coverageFixture()
	o.Problems = []zabbix.Problem{{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "1", Severity: "2"}}
	o.Events = []zabbix.Event{{EventID: "32", ObjectID: "21", Source: "0", Object: "0", Clock: "2", Value: "0", Severity: "0"}}
	wantCoverage, err := o.AssessCoverage(time.Unix(10, 0), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	wantIncidents, err := o.Incidents()
	if err != nil {
		t.Fatal(err)
	}
	o.Host.Name, o.Host.Host = "device name", "technical name"
	o.Items[0].LastValue, o.Items[0].PrivateKey = "raw sample", "private key"
	o.Triggers[0].Description, o.Triggers[0].Expression = "description", "expression"
	o.Problems[0].Name, o.Events[0].Name = "problem", "event"
	o.Triggers[1].Items[3].ItemID = "101"
	gotCoverage, err := o.AssessCoverage(time.Unix(10, 0), time.Minute)
	if err != nil || !reflect.DeepEqual(gotCoverage, wantCoverage) {
		t.Fatal("coverage retained unrelated fields or identity of an unselected dependency")
	}
	gotIncidents, err := o.Incidents()
	if err != nil || !reflect.DeepEqual(gotIncidents, wantIncidents) {
		t.Fatal("incident report retained unrelated fields")
	}
}

func TestObservationAssessmentsRejectContradictions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		mutate func(*zabbix.Observation)
	}{
		{"invalid host", func(o *zabbix.Observation) { o.Host.HostID = "" }},
		{"maintenance", func(o *zabbix.Observation) { o.Host.MaintenanceStatus = "2" }},
		{"item state", func(o *zabbix.Observation) { o.Items[0].State = "?" }},
		{"item owner", func(o *zabbix.Observation) { o.Items[0].HostID = "2" }},
		{"duplicate item", func(o *zabbix.Observation) { o.Items[1] = o.Items[0] }},
		{"item nanoseconds", func(o *zabbix.Observation) { o.Items[0].LastNS = "1000000000" }},
		{"duplicate trigger", func(o *zabbix.Observation) { o.Triggers[1] = o.Triggers[0] }},
		{"trigger state", func(o *zabbix.Observation) { o.Triggers[0].State = "" }},
		{"trigger scope", func(o *zabbix.Observation) { o.Triggers[2].Items[0].ItemID = "19" }},
		{"conflicting owner", func(o *zabbix.Observation) {
			o.Triggers[2].Items = append(o.Triggers[2].Items, zabbix.Item{HostID: "1", ItemID: "16"})
		}},
		{"wrong problem trigger", func(o *zabbix.Observation) { o.Problems[0].ObjectID = "99" }},
		{"duplicate problem", func(o *zabbix.Observation) { o.Problems = append(o.Problems, o.Problems[0]) }},
		{"problem severity", func(o *zabbix.Observation) { o.Problems[0].Severity = "6" }},
		{"event identity change", func(o *zabbix.Observation) { o.Events[0].NS = "8" }},
		{"recovery on other trigger", func(o *zabbix.Observation) { o.Events[1].ObjectID = "22" }},
		{"recovery before problem", func(o *zabbix.Observation) { o.Events[1].NS = "6" }},
		{"self reference", func(o *zabbix.Observation) { o.Events[0].REventID = "31" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o := coverageFixture()
			o.Problems = []zabbix.Problem{{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "1", NS: "7", Severity: "2"}}
			o.Events = []zabbix.Event{
				{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "1", NS: "7", Value: "1", Severity: "2", REventID: "32"},
				{EventID: "32", ObjectID: "21", Source: "0", Object: "0", Clock: "1", NS: "9", Value: "0", Severity: "0"},
			}
			tc.mutate(&o)
			a, err := o.AssessCoverage(time.Unix(10, 0), time.Minute)
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || !reflect.DeepEqual(a, zabbix.CoverageAssessment{}) {
				t.Fatalf("accepted inconsistent coverage, error %v", err)
			}
			b, err := o.Incidents()
			if !errors.Is(err, zabbix.MetricErrorInvalidData) || !reflect.DeepEqual(b, zabbix.IncidentReport{}) {
				t.Fatalf("accepted inconsistent incidents, error %v", err)
			}
		})
	}
}

func ExampleObservation_Incidents() {
	o := zabbix.Observation{
		Host:  zabbix.Host{HostID: "1"},
		Items: []zabbix.Item{{HostID: "1", ItemID: "10"}},
		Triggers: []zabbix.Trigger{{
			TriggerID: "21", Status: "0", State: "0", Value: "0", Priority: "4",
			Items: []zabbix.Item{{HostID: "1", ItemID: "10"}},
		}},
		Events: []zabbix.Event{
			{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "90", Value: "1", Severity: "4", REventID: "32"},
			{EventID: "32", ObjectID: "21", Source: "0", Object: "0", Clock: "93", Value: "0", Severity: "0"},
		},
	}
	report, err := o.Incidents()
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, incident := range report.Incidents {
		fmt.Println(incident.TriggerID, incident.EventID, incident.State, incident.RecoveryID)
	}
	// Output:
	// 21 31 recovered 32
}

func TestIncidentTimestampPrecision(t *testing.T) {
	t.Parallel()
	o := coverageFixture()
	o.Problems = []zabbix.Problem{{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "1", Severity: "2"}}
	o.Events = []zabbix.Event{
		{EventID: "31", ObjectID: "21", Source: "0", Object: "0", Clock: "1", NS: "7", Value: "1", Severity: "2", REventID: "32"},
		{EventID: "32", ObjectID: "21", Source: "0", Object: "0", Clock: "1", NS: "8", Value: "0", Severity: "0"},
	}
	for range 2 {
		got, err := o.Incidents()
		if err != nil || len(got.Incidents) != 1 || got.Incidents[0].State != zabbix.IncidentRecovered ||
			got.Incidents[0].Event.NSKnown != (o.Events[0].NS != "") || got.Incidents[0].Problem.NSKnown != (o.Problems[0].NS != "") {
			t.Fatalf("lost original precision: %+v, %v", got, err)
		}
		o.Events[1].NS = "6"
		if _, err := o.Incidents(); !errors.Is(err, zabbix.MetricErrorInvalidData) {
			t.Fatalf("recovery precedes known problem time: %v", err)
		}
		o.Events[1].NS = "8"
		o.Events[0].NS, o.Problems[0].NS = o.Problems[0].NS, o.Events[0].NS
	}
}
