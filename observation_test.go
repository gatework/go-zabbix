package zabbix_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetrics_Observe(t *testing.T) {
	t.Parallel()
	var calls []string
	client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		calls = append(calls, rpc.Method)
		p := rpc.Params
		switch rpc.Method {
		case "host.get":
			return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "1", MaintenanceType: "0"}}
		case "item.get":
			if !slices.Equal(p.HostIDs, []string{"1"}) || !slices.Equal(p.ItemIDs, []string{"12", "11"}) {
				t.Error("item selection lost")
			}
			item := rateItem("1", "12")
			item.LastClock, item.LastNS, item.LastValue = "4001", "999999999", "0"
			item.Tags = []zabbix.Tag{{Tag: "interface", Value: "Eth1/1"}}
			item.DiscoveryData = zabbix.SelectedObject[zabbix.DiscoveryData]{Present: true, Value: &zabbix.DiscoveryData{Status: "0", ParentItemID: "20"}}
			item.DiscoveryRule = zabbix.SelectedObject[zabbix.DiscoveryRule]{Present: true, Value: &zabbix.DiscoveryRule{ItemID: "30", HostID: "1", TemplateID: "31"}}
			return []zabbix.Item{rateItem("1", "11"), item}
		case "trigger.get":
			if !slices.Equal(p.ItemIDs, []string{"12", "11"}) || !slices.Equal(p.SelectItems, []string{"itemid", "hostid"}) {
				t.Error("trigger selection lost")
			}
			return []zabbix.Trigger{{TriggerID: "41", Priority: "5", Status: "0", State: "0", Value: "1", Items: []zabbix.Item{{HostID: "1", ItemID: "12"}, {HostID: "2", ItemID: "13"}}}}
		case "problem.get":
			if !slices.Equal(p.ObjectIDs, []string{"41"}) || p.TimeFrom != 0 || p.TimeTill != 0 || p.Recent == nil || *p.Recent {
				t.Error("open problems must not be restricted to recent events")
			}
			return []zabbix.Problem{{EventID: "51", Source: "0", Object: "0", ObjectID: "41", Clock: "5", NS: "0", REventID: "0", Suppressed: "1", Severity: "5"}}
		case "event.get":
			if !slices.Equal(p.ObjectIDs, []string{"41"}) || p.TimeFrom != 3000 || p.TimeTill != 4000 || p.Limit != 201 {
				t.Error("event window lost")
			}
			events := make([]zabbix.Event, p.Limit)
			for i := range events {
				events[i] = zabbix.Event{EventID: zabbix.EventID(strconv.Itoa(60 + i)), Source: "0", Object: "0", ObjectID: "41", Clock: "4000", NS: "1", Value: "1", Severity: "0"}
			}
			return events
		}
		return errors.New("unexpected operation")
	})
	obs, err := client.Metrics().Observe(t.Context(), zabbix.ObservationQuery{HostID: "1", ItemIDs: []zabbix.ItemID{"12", "11"}, From: 3000, Till: 4000})
	if err != nil || !slices.Equal(calls, []string{"host.get", "item.get", "trigger.get", "problem.get", "event.get"}) || !obs.Partial ||
		obs.Host.MaintenanceStatus != "1" || len(obs.Items) != 2 || len(obs.Triggers) != 1 || len(obs.Problems) != 1 || obs.Problems[0].Suppressed != "1" || len(obs.Events) != 200 {
		t.Fatalf("calls=%v, partial=%t, error=%v", calls, obs.Partial, err)
	}
	item := obs.Items[0]
	if item.ItemID != "12" || item.LastNS != "999999999" || item.LastClock != "4001" || item.LastValue != "0" ||
		item.DiscoveryData.Value == nil || item.DiscoveryData.Value.ParentItemID != "20" ||
		item.DiscoveryRule.Value == nil || item.DiscoveryRule.Value.TemplateID != "31" || len(item.Tags) != 1 || item.Tags[0].Value != "Eth1/1" {
		t.Fatal("discovery ownership, order or latest sample lost")
	}
}

func TestMetrics_ObserveNoIO(t *testing.T) {
	t.Parallel()
	m := newMetricClient(t, func(context.Context, metricRPC) any { t.Fatal("unexpected request"); return nil }).Metrics()
	obs, err := m.Observe(t.Context(), zabbix.ObservationQuery{})
	if err != nil || obs.Items == nil || obs.Problems == nil || obs.Events == nil || obs.Triggers == nil {
		t.Fatalf("empty observation: %+v, %v", obs, err)
	}
	for _, q := range []zabbix.ObservationQuery{
		{HostID: "1", ItemIDs: []zabbix.ItemID{"11", "11"}},
		{HostID: "1", ItemIDs: []zabbix.ItemID{"0"}},
		{HostID: "1", ItemIDs: []zabbix.ItemID{"11"}, From: 11, Till: 10},
		{HostID: "1", ItemIDs: make([]zabbix.ItemID, 65)},
		{ItemIDs: []zabbix.ItemID{"11"}},
	} {
		if _, err := m.Observe(t.Context(), q); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
			t.Errorf("invalid query error=%v", err)
		}
	}
}

func TestMetrics_ObserveAtomic(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		want error
	}{
		{"foreign item", zabbix.MetricErrorInvalidData},
		{"absent item", zabbix.MetricErrorUnavailable},
		{"bad ns", zabbix.MetricErrorInvalidData},
		{"foreign trigger", zabbix.MetricErrorInvalidData},
		{"resolved", zabbix.MetricErrorInvalidData},
		{"foreign event", zabbix.MetricErrorInvalidData},
		{"missing trigger state", zabbix.MetricErrorInvalidData},
		{"missing severity", zabbix.MetricErrorInvalidData},
		{"invalid severity", zabbix.MetricErrorInvalidData},
		{"credentials", zabbix.AuthenticationErrorStateChanged},
		{"no triggers", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var c *zabbix.Client
			c = newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				switch rpc.Method {
				case "host.get":
					return []zabbix.Host{{HostID: "1"}}
				case "item.get":
					item := rateItem("1", "11")
					switch tc.name {
					case "foreign item":
						item.HostID = "2"
					case "absent item":
						return []zabbix.Item{}
					case "bad ns":
						item.LastNS = "1000000000"
					}
					return []zabbix.Item{item}
				case "trigger.get":
					if tc.name == "no triggers" {
						return []zabbix.Trigger{}
					}
					item := rateItem("1", "11")
					if tc.name == "foreign trigger" {
						item.ItemID = "12"
					}
					trigger := zabbix.Trigger{TriggerID: "21", Status: "0", State: "0", Value: "0", Priority: "0", Items: []zabbix.Item{item}}
					if tc.name == "missing trigger state" {
						trigger.State = ""
					}
					return []zabbix.Trigger{trigger}
				case "problem.get":
					if tc.name == "resolved" || tc.name == "missing severity" {
						problem := zabbix.Problem{EventID: "31", Source: "0", Object: "0", ObjectID: "21", Clock: "1", NS: "0"}
						if tc.name == "resolved" {
							problem.REventID, problem.Severity = "32", "1"
						}
						return []zabbix.Problem{problem}
					}
					return []zabbix.Problem{}
				case "event.get":
					if tc.name == "credentials" {
						c.ClearCredentials()
						return []zabbix.Event{}
					}
					event := zabbix.Event{EventID: "32", Source: "0", Object: "0", ObjectID: "21", Clock: "1", NS: "0", Value: "1", Severity: "0"}
					if tc.name == "foreign event" {
						event.ObjectID = "22"
					}
					if tc.name == "invalid severity" {
						event.Severity = "6"
					}
					return []zabbix.Event{event}
				}
				return errors.New("unexpected operation")
			})
			obs, err := c.Metrics().Observe(t.Context(), zabbix.ObservationQuery{HostID: "1", ItemIDs: []zabbix.ItemID{"11"}, Till: 10})
			if !errors.Is(err, tc.want) || err != nil && (obs.Host.HostID != "" || len(obs.Items) != 0) || err == nil && len(obs.Items) != 1 {
				t.Fatalf("observation=%+v, error=%v", obs, err)
			}
		})
	}
}

func TestMetricsObservationCoverage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                       string
		triggers, problems, events int
	}{
		{"full", 200, 200, 200}, {"triggers", 201, 0, 0}, {"problems", 1, 201, 0}, {"events", 1, 0, 201}, {"all", 201, 201, 201},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				switch rpc.Method {
				case "host.get":
					return []zabbix.Host{{HostID: "1"}}
				case "item.get":
					return []zabbix.Item{rateItem("1", "10")}
				case "trigger.get":
					rows := make([]zabbix.Trigger, tc.triggers)
					for i := range rows {
						rows[i] = zabbix.Trigger{TriggerID: zabbix.TriggerID(strconv.Itoa(i + 1)), Status: "0", State: "0", Value: "0", Priority: "0", Items: []zabbix.Item{{HostID: "1", ItemID: "10"}}}
					}
					return rows
				case "problem.get", "event.get":
					if len(rpc.Params.ObjectIDs) != min(200, tc.triggers) {
						t.Fatal("trigger probe escaped into alert lookup")
					}
					n := tc.problems
					if rpc.Method == "event.get" {
						n = tc.events
					}
					rows := make([]zabbix.Event, n)
					for i := range rows {
						rows[i] = zabbix.Event{EventID: zabbix.EventID(strconv.Itoa(i + 1)), Source: "0", Object: "0", ObjectID: "1", Clock: "1", Value: "0", Severity: "0"}
					}
					return rows
				}
				return errors.New("unexpected method")
			}).Metrics()
			got, err := m.Observe(t.Context(), zabbix.ObservationQuery{HostID: "1", ItemIDs: []zabbix.ItemID{"10"}, Till: 2})
			triggers, problems, events := got.Truncation()
			if err != nil || triggers != (tc.triggers > 200) || problems != (tc.problems > 200) || events != (tc.events > 200) ||
				got.Coverage.AlertScopeIncomplete != triggers || got.Partial != (triggers || problems || events) ||
				len(got.Triggers) != min(200, tc.triggers) || len(got.Problems) != min(200, tc.problems) || len(got.Events) != min(200, tc.events) {
				t.Fatalf("coverage=%+v, partial=%v, err=%v", got.Coverage, got.Partial, err)
			}
		})
	}
}
