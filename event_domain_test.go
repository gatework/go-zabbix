package zabbix

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestEventDomainWire(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		input writeParams
		want  string
	}{
		{"weekly", MaintenancePeriodInput{Schedule: WeeklyMaintenance{Days: WeekdaysMonday | WeekdaysWednesday, Every: new(2), StartTime: new(0)}, Period: new(3600)}, `{"timeperiod_type":3,"dayofweek":5,"every":2,"start_time":0,"period":3600}`},
		{"ack and message", EventAcknowledgeParams{EventIDs: []EventID{"7"}, Acknowledged: new(true), Message: new("checked")}, `{"eventids":["7"],"action":6,"message":"checked"}`},
		{"severity and suppression", EventAcknowledgeParams{EventIDs: []EventID{"7"}, Severity: new(SeverityNotClassified), SuppressUntil: new(int64(0))}, `{"eventids":["7"],"action":40,"severity":0,"suppress_until":0}`},
		{"script on current host", ActionOperationInput{Operation: RunScript{Script: ScriptRef{ScriptID: "8"}, Hosts: []ActionHostInput{{HostID: "0"}}}}, `{"operationtype":1,"opcommand":{"scriptid":"8"},"opcommand_hst":[{"hostid":"0"}]}`},
		{"link templates", ActionOperationInput{Operation: ChangeTemplates{Templates: []TemplateRef{{TemplateID: "5"}}}}, `{"operationtype":6,"optemplate":[{"templateid":"5"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := tc.input.validate(); err != nil {
				t.Fatal(err)
			}
			var want map[string]json.RawMessage
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			if got := writeJSON(t, tc.input); !reflect.DeepEqual(got, want) {
				t.Fatalf("unexpected wire payload %v", got)
			}
		})
	}
}

func TestEventGroupingByObject(t *testing.T) {
	t.Parallel()
	c := queryFixtureClient(t, "event.get", `{"groupBy":["objectid"],"eventids":["9"]}`, `[{"objectid":"712"}]`)
	rows, err := c.Event().GroupByObject(t.Context(), EventCountParams{EventIDs: []EventID{"9"}})
	if err != nil || len(rows) != 1 || rows[0].ObjectID != "712" {
		t.Fatal("object group missing", err)
	}
}

func TestEventEffects(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		p    EventAcknowledgeParams
		mask AckAction
	}{
		{EventAcknowledgeParams{Acknowledged: new(false), Close: true}, AckActionUnacknowledge | AckActionClose},
		{EventAcknowledgeParams{CauseEventID: new(EventID("8"))}, AckActionChangeToSymptom},
		{EventAcknowledgeParams{MakeCause: true, Unsuppress: true}, AckActionChangeToCause | AckActionUnsuppress},
	} {
		tc.p.EventIDs = []EventID{"7"}
		if got := tc.p.Action(); got != tc.mask {
			t.Errorf("action = %v, want %v", got, tc.mask)
		}
		if err := tc.p.validate(); err != nil {
			t.Fatal(err)
		}
	}
}
