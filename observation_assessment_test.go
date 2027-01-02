package zabbix_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/gatework/go-zabbix"
)

func coverageFixture() zabbix.Observation {
	items := []zabbix.Item{
		{HostID: "1", ItemID: "12", Status: "0", State: "0", LastClock: "9", LastNS: "7"},
		{HostID: "1", ItemID: "11", Status: "1", State: "0", LastClock: "9", LastNS: "6"},
		{HostID: "1", ItemID: "13", Status: "0", State: "1", LastClock: "10", LastNS: "8"},
		{HostID: "1", ItemID: "14", LastClock: "0"},
	}
	first := zabbix.Item{HostID: "1", ItemID: "12"}
	second := zabbix.Item{HostID: "1", ItemID: "11"}
	third := zabbix.Item{HostID: "1", ItemID: "13"}
	return zabbix.Observation{
		Host:  zabbix.Host{HostID: "1", Status: "0", MaintenanceStatus: "1", MaintenanceType: "1"},
		Items: items,
		Triggers: []zabbix.Trigger{
			{TriggerID: "21", Status: "0", State: "0", Value: "1", Priority: "3", Items: []zabbix.Item{second, first}},
			{TriggerID: "22", Status: "0", State: "0", Value: "0", Priority: "2", Items: []zabbix.Item{
				third, first, {HostID: "1", ItemID: "15"}, {HostID: "2", ItemID: "16"},
			}},
			{TriggerID: "23", Status: "1", State: "0", Value: "0", Priority: "2", Items: []zabbix.Item{third}},
			{TriggerID: "24", Status: "0", State: "1", Value: "0", Priority: "2", Items: []zabbix.Item{third}},
		},
	}
}

func TestObservationAssessCoverage(t *testing.T) {
	t.Parallel()
	o := coverageFixture()
	got, err := o.AssessCoverage(time.Unix(10, 7), time.Second)
	if err != nil || len(got.Items) != 4 || len(got.Triggers) != 4 {
		t.Fatalf("assessment sizes %d/%d, error %v", len(got.Items), len(got.Triggers), err)
	}
	if got.Host.ID != "1" || got.Host.Collecting() || got.Host.MaintenanceStatus != "1" || got.Host.MaintenanceType != "1" {
		t.Fatal("lost maintenance status")
	}
	for i, want := range []zabbix.SampleQuality{zabbix.SampleCurrent, zabbix.SampleStale, zabbix.SampleFuture, zabbix.SampleMissing} {
		item, raw := got.Items[i], o.Items[i]
		if item.ItemID != raw.ItemID || item.Status != raw.Status || item.State != raw.State || item.SampleQuality != want || !want.Valid() {
			t.Errorf("item %d = %+v, want quality %v", i, item, want)
		}
	}
	if got.Items[0].SampleAt != time.Unix(9, 7).UTC() || !got.Items[0].NSKnown ||
		!got.Items[3].SampleAt.IsZero() || got.Items[3].NSKnown {
		t.Fatal("lost sample precision or fabricated sample")
	}
	if !slices.Equal(got.Items[0].TriggerIDs, []zabbix.TriggerID{"21", "22"}) ||
		!slices.Equal(got.Items[2].TriggerIDs, []zabbix.TriggerID{"22", "23", "24"}) {
		t.Fatal("lost mixed or inactive triggers")
	}
	for i, item := range got.Items {
		if i < 2 {
			if !slices.Equal(item.ActiveInternalTriggerIDs, []zabbix.TriggerID{"21"}) || item.InternalCoverage != zabbix.CoverageSeen {
				t.Errorf("lost internal trigger for %v", item.ItemID)
			}
		} else if len(item.ActiveInternalTriggerIDs) != 0 || item.InternalCoverage != zabbix.CoverageNotSeen {
			t.Errorf("overstated coverage for %v", item.ItemID)
		}
	}
	mixed := got.Triggers[1]
	if mixed.TriggerID != "22" || mixed.OtherItems != 1 || mixed.CrossHostItems != 1 ||
		!slices.Equal(mixed.Selected, []zabbix.ItemID{"13", "12"}) {
		t.Fatalf("mixed scope = %+v", mixed)
	}
	for i, trigger := range got.Triggers {
		raw := o.Triggers[i]
		if trigger.ActiveInternal() != (i == 0) || trigger.Status != raw.Status ||
			trigger.State != raw.State || trigger.Value != raw.Value || trigger.Priority != raw.Priority {
			t.Errorf("trigger %d = %+v", i, trigger)
		}
	}
	got.Items[0].TriggerIDs[0], got.Triggers[0].Selected[0] = "90", "99"
	if got.Items[0].ActiveInternalTriggerIDs[0] != "21" || got.Items[1].TriggerIDs[0] != "21" ||
		o.Triggers[0].Items[0].ItemID != "11" || o.Triggers[0].TriggerID != "21" {
		t.Fatal("coverage shares mutable data")
	}
}

func TestObservationCoverageLimitedScope(t *testing.T) {
	t.Parallel()
	o := coverageFixture()
	o.Items[0].LastNS, o.Items[1].LastNS = "0", ""
	o.Items[3].LastNS = "0"
	third := o.Triggers[1].Items[0]
	other, crossHost := o.Triggers[1].Items[2], o.Triggers[1].Items[3]
	o.Triggers[0].Items = []zabbix.Item{other, third}
	o.Triggers[1].Items = []zabbix.Item{third, crossHost}
	got, err := o.AssessCoverage(time.Unix(9, 0), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got.Items[2].InternalCoverage != zabbix.CoverageNotSeen || got.Triggers[0].ActiveInternal() ||
		got.Triggers[1].ActiveInternal() || got.Triggers[0].OtherItems != 1 || got.Triggers[1].CrossHostItems != 1 {
		t.Fatal("overstated coverage from a same-host or cross-host dependency")
	}
	if !got.Items[0].NSKnown || got.Items[1].NSKnown || got.Items[3].NSKnown ||
		got.Items[0].SampleQuality != zabbix.SampleCurrent || got.Items[1].SampleQuality != zabbix.SampleCurrent {
		t.Fatal("misrepresented sample precision or asOf boundary")
	}
}

func TestObservationCoverageTruncation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		flags zabbix.ObservationCoverage
		want  zabbix.CoverageStatus
	}{
		{"triggers", zabbix.ObservationCoverage{TriggersTruncated: true}, zabbix.CoverageUnknown},
		{"problems", zabbix.ObservationCoverage{ProblemsTruncated: true}, zabbix.CoverageNotSeen},
		{"events", zabbix.ObservationCoverage{EventsTruncated: true}, zabbix.CoverageNotSeen},
		{"unspecified", zabbix.ObservationCoverage{}, zabbix.CoverageUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o := coverageFixture()
			o.Partial, o.Coverage = true, tc.flags
			got, err := o.AssessCoverage(time.Unix(10, 0), time.Second)
			if err != nil || !got.Partial || got.Items[0].InternalCoverage != zabbix.CoverageSeen ||
				got.Items[2].InternalCoverage != tc.want || !tc.want.Valid() || got.Items[3].InternalCoverage != tc.want {
				t.Fatalf("incorrect partial assessment, error %v", err)
			}
			if tc.flags.TriggersTruncated && !got.Coverage.AlertScopeIncomplete {
				t.Fatal("trigger truncation lost alert scope")
			}
		})
	}
}

func TestObservationAssessmentBounds(t *testing.T) {
	t.Parallel()
	o := coverageFixture()
	for _, tc := range []struct {
		asOf time.Time
		age  time.Duration
	}{
		{time.Time{}, time.Hour}, {time.Unix(10, 0), 0}, {time.Unix(10, 0), -time.Second},
	} {
		got, err := o.AssessCoverage(tc.asOf, tc.age)
		if !errors.Is(err, zabbix.MetricErrorInvalidQuery) || !reflect.DeepEqual(got, zabbix.CoverageAssessment{}) {
			t.Fatalf("invalid age accepted, error %v", err)
		}
	}
	var empty zabbix.Observation
	got, err := empty.AssessCoverage(time.Unix(10, 0), time.Second)
	if err != nil || len(got.Items) != 0 || len(got.Triggers) != 0 || got.Host.Collecting() {
		t.Fatalf("empty assessment, error %v", err)
	}
}

func ExampleObservation_AssessCoverage() {
	o := zabbix.Observation{
		Host:  zabbix.Host{HostID: "1", Status: "0", MaintenanceStatus: "0"},
		Items: []zabbix.Item{{HostID: "1", ItemID: "10", Status: "0", State: "0", LastClock: "90"}},
		Triggers: []zabbix.Trigger{{
			TriggerID: "21", Status: "0", State: "0", Value: "1", Priority: "4",
			Items: []zabbix.Item{{HostID: "1", ItemID: "10"}},
		}},
	}
	report, err := o.AssessCoverage(time.Unix(100, 0), time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, item := range report.Items {
		fmt.Println(item.ItemID, item.SampleQuality, item.InternalCoverage, item.ActiveInternalTriggerIDs)
	}
	// Output:
	// 10 current seen [21]
}
