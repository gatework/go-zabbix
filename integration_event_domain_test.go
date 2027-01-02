//go:build integration

package zabbix

import (
	"testing"
	"time"
)

func TestIntegrationMaintenanceSchedules(t *testing.T) {
	c, ctx := loginClient(t)
	hostID, name, _ := integrationHost(ctx, t, c)
	start := time.Now().Add(24 * time.Hour).Truncate(time.Minute)
	ids, err := c.Maintenance().Create(ctx, MaintenanceCreateParams{
		Name: name, Hosts: []HostRef{{HostID: hostID}},
		ActiveSince: start.Unix(), ActiveTill: start.Add(28 * 24 * time.Hour).Unix(),
		Timeperiods: []MaintenancePeriodInput{{Schedule: WeeklyMaintenance{Days: WeekdaysMonday | WeekdaysWednesday, Every: new(2), StartTime: new(0)}, Period: new(900)}},
	})
	id := integrationID(t, ids, err)
	integrationDelete(ctx, t, c.Maintenance().Delete, id)
	readPeriod := func() MaintenanceTimeperiod {
		t.Helper()
		rows, getErr := c.Maintenance().Get(ctx, MaintenanceGetParams{MaintenanceIDs: []MaintenanceID{id}, SelectTimeperiods: Extend()})
		integrationCheck(t, getErr)
		if len(rows) != 1 || len(rows[0].Timeperiods) != 1 {
			t.Fatal("maintenance schedule missing")
		}
		return rows[0].Timeperiods[0]
	}
	if period := readPeriod(); period.TimeperiodType != "3" || period.DayOfWeek != "5" || period.Every != "2" || period.Period != "900" {
		t.Fatal("weekly schedule did not persist")
	}
	_, err = c.Maintenance().Update(ctx, MaintenanceUpdateParams{
		MaintenanceID: id, Timeperiods: []MaintenancePeriodInput{{Schedule: DailyMaintenance{StartTime: new(600), Every: new(3)}}},
	})
	integrationCheck(t, err)
	if period := readPeriod(); period.TimeperiodType != "2" || period.StartTime != "600" || period.Every != "3" {
		t.Fatal("daily schedule did not replace weekly schedule")
	}
}

func TestIntegrationDisabledDiscoveryAction(t *testing.T) {
	c, ctx := loginClient(t)
	_, name, groupID := integrationHost(ctx, t, c)
	ids, err := c.Action().Create(ctx, ActionCreateParams{
		Name: name, Status: new(1), EventSource: EventSourceDiscovery,
		Operations: []ActionOperationInput{{Operation: ChangeHostGroups{Groups: []HostGroupRef{{GroupID: groupID}}}}},
	})
	id := integrationID(t, ids, err)
	integrationDelete(ctx, t, c.Action().Delete, id)
	rows, err := c.Action().Get(ctx, ActionGetParams{ActionIDs: []ActionID{id}, SelectOperations: Extend()})
	integrationCheck(t, err)
	if len(rows) != 1 || rows[0].Status != "1" || len(rows[0].Operations) != 1 {
		t.Fatal("disabled discovery action missing")
	}
	op := rows[0].Operations[0]
	if op.OperationType != "4" || len(op.OpGroup) != 1 || op.OpGroup[0].GroupID != groupID {
		t.Fatal("action group target did not persist")
	}
}

func TestIntegrationDisabledCorrelation(t *testing.T) {
	c, ctx := loginClient(t)
	_, name, group := integrationHost(ctx, t, c)
	ids, err := c.Correlation().Create(ctx, CorrelationCreateParams{
		Name: name, Status: new(1),
		Filter: &CorrelationFilterInput{EvalType: 3, Formula: new("A and B"), Conditions: []CorrelationConditionInput{
			{Type: CorrelationOldEventTag, Tag: new("site"), FormulaID: new("A")},
			{Type: CorrelationNewEventHostGroup, GroupID: &group, FormulaID: new("B"), Operator: new(0)},
		}},
		Operations: []CorrelationOperationInput{{Type: CorrelationCloseOldEvent}},
	})
	id := integrationID(t, ids, err)
	integrationDelete(ctx, t, c.Correlation().Delete, id)
	read := func(want string) {
		t.Helper()
		rows, getErr := c.Correlation().Get(ctx, CorrelationGetParams{
			CorrelationIDs: []CorrelationID{id}, SelectFilter: Extend(), SelectOperations: Extend(),
		})
		integrationCheck(t, getErr)
		if len(rows) != 1 || rows[0].Status != "1" || rows[0].Filter.Value == nil ||
			len(rows[0].Operations) != 1 || rows[0].Operations[0].Type != want {
			t.Fatal("missing disabled correlation or unexpected operation")
		}
		filter := rows[0].Filter.Value
		if filter.EvalType != "3" || len(filter.Conditions) != 2 {
			t.Fatal("custom correlation filter did not persist")
		}
		for _, condition := range filter.Conditions {
			if condition.Type == "2" && condition.GroupID == group {
				return
			}
		}
		t.Fatal("missing host group in correlation filter")
	}
	read("0")
	_, err = c.Correlation().Update(ctx, CorrelationUpdateParams{
		CorrelationID: id, Operations: []CorrelationOperationInput{{Type: CorrelationCloseNewEvent}},
	})
	integrationCheck(t, err)
	read("1")
}
