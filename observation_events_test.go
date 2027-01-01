package zabbix_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetrics_ObserveConsistentIdentities(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name             string
		otherHost        zabbix.HostID
		trigger          zabbix.EventObjectID
		clock, ns, value string
		wantErr          bool
	}{
		{"shared dependency and updated severity", "2", "1", "1", "7", "1", false},
		{"conflicting dependency in trigger probe", "3", "1", "1", "7", "1", true},
		{"problem ID reused by recovery", "2", "1", "1", "7", "0", true},
		{"conflicting trigger", "2", "2", "1", "7", "1", true},
		{"conflicting second", "2", "1", "2", "7", "1", true},
		{"conflicting nanosecond", "2", "1", "1", "8", "1", true},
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
					rows := make([]zabbix.Trigger, 201)
					for i := range rows {
						rows[i] = zabbix.Trigger{TriggerID: zabbix.TriggerID(strconv.Itoa(i + 1)), Status: "0", State: "0", Priority: "3", Value: "1",
							Items: []zabbix.Item{{ItemID: "10", HostID: "1"}, {ItemID: "11", HostID: "2"}}}
					}
					rows[200].Items[1].HostID = tc.otherHost
					return rows
				case "problem.get":
					if tc.otherHost != "2" {
						t.Fatal("queried alerts after conflicting trigger dependencies")
					}
					return []zabbix.Problem{{EventID: "51", ObjectID: "1", Source: "0", Object: "0", Clock: "1", NS: "7", Severity: "3", REventID: "0"}}
				case "event.get":
					return []zabbix.Event{{EventID: "51", ObjectID: tc.trigger, Source: "0", Object: "0", Clock: tc.clock, NS: tc.ns, Severity: "4", Value: tc.value, REventID: "52"}}
				}
				return errors.New("unexpected operation")
			}).Metrics()
			got, err := m.Observe(t.Context(), zabbix.ObservationQuery{HostID: "1", ItemIDs: []zabbix.ItemID{"10"}, Till: 2})
			if tc.wantErr {
				if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.Host.HostID != "" || len(got.Items)+len(got.Triggers)+len(got.Problems)+len(got.Events) != 0 {
					t.Fatalf("conflicting observation returned host %q, error = %v", got.Host.HostID, err)
				}
				return
			}
			if err != nil || !got.Partial || len(got.Triggers) != 200 || len(got.Problems) != 1 || len(got.Events) != 1 || got.Events[0].REventID != "52" {
				t.Fatalf("lost shared dependency or recovery, triggers = %d, error = %v", len(got.Triggers), err)
			}
		})
	}
}
