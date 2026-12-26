package zabbix

import "testing"

func TestInvalidEventDomainInput(t *testing.T) {
	t.Parallel()
	for name, p := range map[string]writeParams{
		"missing weekdays":         MaintenancePeriodInput{Schedule: WeeklyMaintenance{}},
		"empty trigger reference":  MaintenanceUpdateParams{MaintenanceID: "1", Triggers: []TriggerRef{{}}},
		"empty event name":         MaintenanceUpdateParams{MaintenanceID: "1", EventNames: []MaintenanceEventNameInput{{}}},
		"empty trigger dependency": TriggerUpdateParams{TriggerID: "7", Dependencies: []TriggerRef{{}}},
		"empty tag list":           ActionOperationInput{Operation: ChangeHostTags{}},
		"reversed schedule":        SLAUpdateParams{SLAID: "5", Schedule: []SLAScheduleInput{{PeriodFrom: 900, PeriodTo: 60}}},
		"percentage":               ServiceStatusRuleInput{Type: 1, LimitValue: 101},
		"missing CEP tags":         CEPRuleCreateParams{Name: "x", SortOrder: new(0), WindowType: new(CEPWindowTypeCauseSymptom), Window: &CEPWindowInput{GroupByTags: new(1)}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := p.validate(); err == nil {
				t.Fatal("invalid domain input accepted")
			}
		})
	}
}

// Invalid schedules used to be transmitted unchanged. Each variant now
// checks its own interval, mask and day before a mutation reaches transport.
func TestMaintenanceRecurrences(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		schedule MaintenanceSchedule
		want     string
	}{
		{OneTimeMaintenance{StartDate: new(int64(0))}, `{"timeperiod_type":0,"start_date":0}`},
		{&DailyMaintenance{StartTime: new(0)}, `{"timeperiod_type":2,"start_time":0}`},
		{&WeeklyMaintenance{Days: WeekdaysSunday}, `{"timeperiod_type":3,"dayofweek":64}`},
		{MonthlyMaintenanceByDay{Months: MonthsJanuary | MonthsDecember, Day: 31}, `{"timeperiod_type":4,"month":2049,"day":31}`},
		{&MonthlyMaintenanceByWeekday{Months: MonthsMarch, Days: WeekdaysTuesday, Every: new(5)}, `{"timeperiod_type":4,"month":4,"dayofweek":2,"every":5}`},
	} {
		assertQueryJSON(t, mustWriteJSON(t, MaintenancePeriodInput{Schedule: tc.schedule}), []byte(tc.want))
	}
	c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	for _, period := range []MaintenancePeriodInput{
		{Schedule: (*WeeklyMaintenance)(nil)},
		{Schedule: DailyMaintenance{Every: new(0)}},
		{Schedule: DailyMaintenance{StartTime: new(86341)}},
		{Schedule: WeeklyMaintenance{Days: 128}},
		{Schedule: WeeklyMaintenance{Days: WeekdaysMonday, Every: new(100)}},
		{Schedule: MonthlyMaintenanceByDay{Months: MonthsApril, Day: 32}},
		{Schedule: MonthlyMaintenanceByWeekday{Days: WeekdaysMonday}},
		{Schedule: MonthlyMaintenanceByWeekday{Days: WeekdaysFriday, Months: MonthsMarch, Every: new(6)}},
		{Schedule: OneTimeMaintenance{}, Period: new(299)},
	} {
		_, err := c.Maintenance().Update(t.Context(), MaintenanceUpdateParams{MaintenanceID: "1", Timeperiods: []MaintenancePeriodInput{period}})
		assertQueryError(t, err, "maintenance.update", ErrorKindInvalidParams)
	}
	if len(*requests) > 0 {
		t.Fatal("invalid maintenance schedules reached transport")
	}
}

func TestTriggerOnlyMaintenance(t *testing.T) {
	t.Parallel()
	c := versionedQueryFixture(t, Version80, "maintenance.create",
		`[{"name":"T","active_since":60,"active_till":7200,"triggers":[{"triggerid":"5"}],"timeperiods":[{"timeperiod_type":2}]}]`,
		`{"maintenanceids":["12"]}`)
	input := MaintenanceCreateParams{Name: "T", ActiveSince: 60, ActiveTill: 7200, Triggers: []TriggerRef{{TriggerID: "5"}}, Timeperiods: []MaintenancePeriodInput{{Schedule: DailyMaintenance{}}}}
	ids, err := c.Maintenance().Create(t.Context(), input)
	if err != nil || ids.Len() != 1 {
		t.Fatal("trigger-only maintenance rejected", err)
	}
	input.MaintenanceType = new(1)
	if err := input.validate(); err == nil {
		t.Fatal("trigger maintenance accepted without data collection")
	}
}

func TestActionVariants(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		op   ActionEffect
		wire string
	}{
		{HostOperationAdd, `{"operationtype":2}`},
		{ChangeHostGroups{Groups: []HostGroupRef{{GroupID: "9"}}, Remove: true}, `{"operationtype":5,"opgroup":[{"groupid":"9"}]}`},
		{&ChangeTemplates{Templates: []TemplateRef{{TemplateID: "5"}}, Unlink: true}, `{"operationtype":7,"optemplate":[{"templateid":"5"}]}`},
		{&ActionInventoryInput{}, `{"operationtype":10,"opinventory":{"inventory_mode":0}}`},
		{ChangeHostTags{Tags: []TagInput{{Tag: "zone"}}}, `{"operationtype":13,"optag":[{"tag":"zone"}]}`},
		{&ChangeHostTags{Tags: []TagInput{{Tag: "zone"}}, Remove: true}, `{"operationtype":14,"optag":[{"tag":"zone"}]}`},
		{&SendMessage{Message: ActionMessageInput{MediaTypeID: new(MediaTypeID("0"))}, Groups: []UserGroupRef{{UsrGrpID: "4"}}}, `{"operationtype":0,"opmessage":{"mediatypeid":"0"},"opmessage_grp":[{"usrgrpid":"4"}]}`},
	} {
		assertQueryJSON(t, mustWriteJSON(t, ActionOperationInput{Operation: tc.op}), []byte(tc.wire))
	}
	input := ActionCreateParams{
		Name: "Notify", EventSource: EventSourceTrigger,
		RecoveryOperations: []ActionRecoveryOperationInput{{Operation: NotifyParticipants{}}},
		UpdateOperations:   []ActionUpdateOperationInput{{Operation: &NotifyParticipants{}}},
	}
	if err := input.validate(); err != nil {
		t.Fatal(err)
	}
	assertQueryJSON(t, mustWriteJSON(t, input), []byte(`{"name":"Notify","eventsource":0,"recovery_operations":[{"operationtype":11,"opmessage":{}}],"update_operations":[{"operationtype":12,"opmessage":{}}]}`))
}

func TestActionHostOperationSelections(t *testing.T) {
	t.Parallel()
	c := queryFixtureClient(t, "action.get", `{"selectOperations":"extend"}`, `[{"operations":[{"opgroup":[{"groupid":"7"}]},{"optemplate":[{"templateid":"9"}]},{"opinventory":{"inventory_mode":"0"}},{"optag":[{"tag":"zone"}]}]}]`)
	rows, err := c.Action().Get(t.Context(), ActionGetParams{SelectOperations: Extend()})
	if err != nil || len(rows) != 1 || len(rows[0].Operations) != 4 {
		t.Fatal("missing selected operations", err)
	}
	ops := rows[0].Operations
	if len(ops[0].OpGroup) != 1 || ops[0].OpGroup[0].GroupID != "7" || len(ops[1].OpTemplate) != 1 || ops[1].OpTemplate[0].TemplateID != "9" || ops[2].OpInventory.Value == nil || ops[2].OpInventory.Value.InventoryMode != "0" || len(ops[3].OpTag) != 1 || ops[3].OpTag[0].Tag != "zone" {
		t.Fatal("discovered host payloads lost")
	}
}

func TestActionGuards(t *testing.T) {
	t.Parallel()
	c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	for _, tc := range []struct {
		source EventSource
		op     ActionOperationInput
	}{
		{EventSourceTrigger, ActionOperationInput{Operation: (*RunScript)(nil)}},
		{EventSourceTrigger, ActionOperationInput{Operation: HostOperationAdd}},
		{EventSourceTrigger, ActionOperationInput{Operation: RunScript{Script: ScriptRef{ScriptID: "6"}}}},
		{EventSourceTrigger, ActionOperationInput{Operation: SendMessage{Users: []UserRef{{UserID: "bad"}}}}},
		{EventSourceTrigger, ActionOperationInput{Operation: SendMessage{Users: []UserRef{{UserID: "8"}}}, EscStepFrom: new(1)}},
		{EventSourceService, ActionOperationInput{Operation: RunScript{Script: ScriptRef{ScriptID: "6"}, Hosts: []ActionHostInput{{HostID: "0"}}}}},
		{EventSourceInternal, ActionOperationInput{Operation: RunScript{Script: ScriptRef{ScriptID: "6"}, Hosts: []ActionHostInput{{HostID: "0"}}}}},
		{EventSourceDiscovery, ActionOperationInput{Operation: HostOperationAdd, EscStepFrom: new(2), EscStepTo: new(0)}},
	} {
		_, err := c.Action().Create(t.Context(), ActionCreateParams{Name: "x", EventSource: tc.source, Operations: []ActionOperationInput{tc.op}})
		assertQueryError(t, err, "action.create", ErrorKindInvalidParams)
	}
	if len(*requests) > 0 {
		t.Fatal("invalid action reached transport")
	}
}

func TestServiceAndSLAPolicies(t *testing.T) {
	t.Parallel()
	for _, p := range []writeParams{
		ServiceUpdateParams{ServiceID: "2", Algorithm: new(ServiceAlgorithmMostCriticalOne), PropagationValue: new(2)},
		ServiceCreateParams{Name: "upstream", Algorithm: ServiceAlgorithmMostCriticalAll, PropagationRule: new(4), PropagationValue: new(-1)},
		ServiceStatusRuleInput{Type: 1, LimitStatus: -1, LimitValue: 100, NewStatus: SeverityHigh},
		SLAUpdateParams{SLAID: "5", Schedule: []SLAScheduleInput{}, ExcludedDowntimes: []SLAExcludedDowntimeInput{}},
		SLACreateParams{Name: "api", Period: SLAPeriodQuarterly, SLO: 99.9999, EffectiveDate: new(0), Timezone: "UTC", ServiceTags: []SLATagInput{{Tag: "api"}}, Schedule: []SLAScheduleInput{{PeriodFrom: 0, PeriodTo: 604800}}},
		SLAExcludedDowntimeInput{Name: "planned", PeriodFrom: 1_900_000_000, PeriodTo: 1_900_000_060},
	} {
		if err := p.validate(); err != nil {
			t.Errorf("%T rejected valid input: %v", p, err)
		}
	}
	for _, p := range []writeParams{
		ServiceCreateParams{Name: "x", Children: []ServiceRef{{ServiceID: "5"}}, ProblemTags: []ServiceProblemTagInput{{Tag: "api"}}},
		ServiceUpdateParams{ServiceID: "2", PropagationRule: new(2), PropagationValue: new(0)},
		ServiceUpdateParams{ServiceID: "2", PropagationRule: new(0), PropagationValue: new(-1)},
		ServiceStatusRuleInput{Type: 1, LimitValue: 100, LimitStatus: -2},
		SLAScheduleInput{PeriodFrom: 0, PeriodTo: 604801},
		SLAExcludedDowntimeInput{Name: "invalid", PeriodFrom: 60, PeriodTo: 60},
		SLAUpdateParams{SLAID: "5", SLO: new(99.99999)},
		SLAUpdateParams{SLAID: "5", Period: new(SLAPeriod(6))},
		SLAUpdateParams{SLAID: "5", Schedule: []SLAScheduleInput{{PeriodTo: 60}, {PeriodTo: 60}}},
		SLAUpdateParams{SLAID: "5", ServiceTags: []SLATagInput{}},
	} {
		if err := p.validate(); err == nil {
			t.Errorf("%T accepted invalid input", p)
		}
	}
	c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	for _, p := range []SLAGetSLIParams{
		{SLAID: "bad"}, {SLAID: "1", Periods: 101}, {SLAID: "1", ServiceIDs: []ServiceID{"5", "!"}}, {SLAID: "1", PeriodTo: new(int64(-1))},
	} {
		_, err := c.SLA().GetSLI(t.Context(), p)
		assertQueryError(t, err, "sla.getsli", ErrorKindInvalidParams)
	}
	for _, periods := range [][]ServicePeriod{{}, {{PeriodFrom: 60, PeriodTo: 30}}, {{PeriodTo: 60}, {PeriodTo: 60}}} {
		_, err := c.Service().Get(t.Context(), ServiceGetParams{SelectStatusTimeline: periods})
		assertQueryError(t, err, "service.get", ErrorKindInvalidParams)
		_, err = c.Service().GetMap(t.Context(), ServiceGetParams{SelectStatusTimeline: periods})
		assertQueryError(t, err, "service.get", ErrorKindInvalidParams)
	}
	if len(*requests) > 0 {
		t.Fatal("invalid query reached transport")
	}
}

func TestCEPWindows(t *testing.T) {
	t.Parallel()
	c := versionedQueryFixture(t, Version80, "ceprule.create",
		`[{"name":"derive","sortorder":0,"window_type":4,"window":{"script":"return true;","duration":"1h"},"operations":[{"type":4,"sortorder":0,"execute_when":4,"severity":0}]}]`,
		`{"cep_ruleids":["17"]}`)
	input := CEPRuleCreateParams{
		Name: "derive", SortOrder: new(0), WindowType: new(CEPWindowTypePatternMatch),
		Window:     &CEPWindowInput{Script: new("return true;"), Duration: new("1h")},
		Operations: []CEPOperationInput{{Type: new(CEPEffectTypeSetSeverity), SortOrder: new(0), ExecuteWhen: new(CEPWhenPatternMatched), Severity: new(SeverityNotClassified)}},
	}
	ids, err := c.CEPRule().Create(t.Context(), input)
	if err != nil || ids.Len() != 1 {
		t.Fatal("CEP rule rejected", err)
	}
	for _, p := range []writeParams{
		CEPRuleCreateParams{Name: "group", SortOrder: new(1), WindowType: new(CEPWindowTypeCauseSymptom), Window: &CEPWindowInput{Duration: new("{$WINDOW}")}, Operations: []CEPOperationInput{}},
		CEPRuleUpdateParams{CEPRuleID: "1", Window: &CEPWindowInput{Tags: []string{"site"}}},
		CEPRuleUpdateParams{CEPRuleID: "1", Filter: &CEPFilterInput{EvalType: new(0), Conditions: []CEPConditionInput{{Type: new(3), Operator: new(2), EventName: new("warning")}}}},
	} {
		if err := p.validate(); err != nil {
			t.Errorf("%T rejected valid input: %v", p, err)
		}
	}
	for _, p := range []writeParams{
		CEPRuleCreateParams{Name: "no operations", SortOrder: new(1)},
		CEPRuleCreateParams{Name: "missing window", SortOrder: new(0), WindowType: new(CEPWindowTypeCauseSymptom)},
		CEPRuleCreateParams{Name: "missing script", SortOrder: new(0), WindowType: new(CEPWindowTypePatternMatch), Window: &CEPWindowInput{}, Operations: input.Operations},
		CEPRuleUpdateParams{CEPRuleID: "1", Window: &CEPWindowInput{Duration: new("0s")}},
		CEPRuleUpdateParams{CEPRuleID: "1", Window: &CEPWindowInput{Duration: new("53w")}},
		CEPRuleUpdateParams{CEPRuleID: "1", Window: &CEPWindowInput{Capacity: new(-1)}},
		CEPRuleUpdateParams{CEPRuleID: "1", Operations: []CEPOperationInput{input.Operations[0], input.Operations[0]}},
		CEPRuleUpdateParams{CEPRuleID: "1", Operations: []CEPOperationInput{{Type: new(CEPEffectTypeSetSeverity), SortOrder: new(1), ExecuteWhen: new(CEPWhenEventOccurred)}}},
		CEPRuleUpdateParams{CEPRuleID: "1", Operations: []CEPOperationInput{{Type: new(CEPEffectTypeCloseWindow), SortOrder: new(1), ExecuteWhen: new(CEPWhenEventOccurred)}}},
		CEPRuleUpdateParams{CEPRuleID: "1", Filter: &CEPFilterInput{EvalType: new(0), Conditions: []CEPConditionInput{{Type: new(26), Operator: new(2), Tag: new("zone")}}}},
	} {
		if err := p.validate(); err == nil {
			t.Errorf("%T accepted invalid input", p)
		}
	}
}

func TestCEPOperationScope(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		stage  CEPWhen
		scope  int
		effect CEPOperationInput
		valid  bool
	}{
		{CEPWhenEventOccurred, 0, CEPOperationInput{Type: new(CEPEffectTypeSetName), EventName: new("critical")}, true},
		{CEPWhenEventOccurred, 1, CEPOperationInput{Type: new(CEPEffectTypeSetName), EventName: new("critical")}, false},
		{CEPWhenEventAdded, 1, CEPOperationInput{Type: new(CEPEffectTypeSetTag), Tag: new("site"), TagValue: new("")}, true},
		{CEPWhenEventAdded, 1, CEPOperationInput{Type: new(CEPEffectTypeSetTag), Tag: new("site")}, false},
		{CEPWhenWindowClosed, 2, CEPOperationInput{Type: new(CEPEffectTypeCloneFirst)}, true},
		{CEPWhenWindowClosed, 0, CEPOperationInput{Type: new(CEPEffectTypeCloneFirst)}, false},
		{CEPWhenEventClosed, 0, CEPOperationInput{Type: new(CEPEffectTypeCloseEvent)}, false},
		{CEPWhenEventEvicted, 0, CEPOperationInput{Type: new(CEPEffectTypeDiscard)}, false},
		{CEPWhenEventAdded, 0, CEPOperationInput{Type: new(CEPEffectTypeSuppress)}, false},
		{CEPWhenEventAdded, 0, CEPOperationInput{Type: new(CEPEffectTypeRenameTag), Tag: new("rack")}, false},
		{CEPWhenEventAdded, 0, CEPOperationInput{Type: new(CEPEffectTypeRemoveTag), Tag: new("rack")}, true},
	} {
		op := tc.effect
		op.SortOrder, op.ExecuteWhen, op.Scope = new(0), &tc.stage, &tc.scope
		p := CEPRuleUpdateParams{CEPRuleID: "1", Operations: []CEPOperationInput{op}}
		if err := p.validate(); (err == nil) != tc.valid {
			t.Errorf("stage %d, scope %d, effect %d, error %v", tc.stage, tc.scope, *op.Type, err)
		}
	}
}

func TestCEPConditions(t *testing.T) {
	t.Parallel()
	filter := CEPFilterInput{EvalType: new(0), Conditions: []CEPConditionInput{
		{Type: new(4), Operator: new(5), Severity: new(SeverityNotClassified)},
		{Type: new(6), Operator: new(4), TimePeriod: new("1-5,09:00-17:00")},
		{Type: new(25), Operator: new(0), Tag: new("site")},
		{Type: new(26), Operator: new(0), Tag: new("site"), TagValue: new("")},
		{Type: new(36), Operator: new(2), HostName: new("edge")},
		{Type: new(37), Operator: new(2), HostGroupName: new("core")},
	}}
	op := CEPOperationInput{SortOrder: new(0), ExecuteWhen: new(CEPWhenEventAdded), Type: new(CEPEffectTypeIncreaseSeverity)}
	op.Filter = &CEPOperationFilterInput{EvalType: new(0), Conditions: []CEPOperationConditionInput{
		{Type: new(25), Operator: new(0), Tag: new("priority")},
		{Type: new(26), Operator: new(0), Tag: new("priority"), TagValue: new("high")},
		{Type: new(30), Operator: new(10)},
	}}
	p := CEPRuleUpdateParams{CEPRuleID: "2", Filter: &filter, Operations: []CEPOperationInput{op}}
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []CEPOperationConditionInput{
		{}, {Type: new(25), Operator: new(0)}, {Type: new(26), Operator: new(2), Tag: new("site"), TagValue: new("")},
		{Type: new(30), Operator: new(0)}, {Type: new(100), Operator: new(11)},
	} {
		p.Operations[0].ScopeFilter = &CEPOperationFilterInput{EvalType: new(0), Conditions: []CEPOperationConditionInput{c}}
		if err := p.validate(); err == nil {
			t.Error("invalid operation condition accepted")
		}
	}
}
