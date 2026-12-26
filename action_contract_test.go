package zabbix

import (
	"encoding/json"
	"testing"
)

func TestActionOperationSelections(t *testing.T) {
	t.Parallel()
	const params = `{"selectOperations":"extend","selectRecoveryOperations":"extend","selectUpdateOperations":"extend"}`
	const result = `[{
  "operations":[{"opmessage":{"mediatypeid":"8"},"opmessage_usr":[{"userid":"9007199254740993"}],"opmessage_grp":[],"opconditions":[{"conditiontype":"14","value":"1"}]}],
  "recovery_operations":[{"opcommand":{"scriptid":"19"},"opcommand_hst":[{"hostid":"0"}],"opcommand_grp":[{"groupid":"11"}]}],
  "update_operations":[{"opmessage":[]}]
 }]`
	c := queryFixtureClient(t, "action.get", params, result)
	rows, err := c.Action().Get(t.Context(), ActionGetParams{SelectOperations: Extend(), SelectRecoveryOperations: Extend(), SelectUpdateOperations: Extend()})
	if err != nil || len(rows) != 1 {
		t.Fatal("action selection failed", err)
	}
	op := rows[0].Operations[0]
	if op.OpMessage.Value == nil || op.OpMessage.Value.MediaTypeID != "8" || op.OpMessageUsr[0].UserID != "9007199254740993" || op.OpMessageGrp == nil || op.OpConditions[0].Value != "1" {
		t.Fatal("message routing lost")
	}
	recovery := rows[0].RecoveryOperations[0]
	if recovery.OpCommand.Value == nil || recovery.OpCommand.Value.ScriptID != "19" || recovery.OpCommandHst[0].HostID != "0" || recovery.OpCommandGrp[0].GroupID != "11" {
		t.Fatal("command targets lost")
	}
	update := rows[0].UpdateOperations[0]
	if !update.OpMessage.Present || update.OpMessage.Value != nil || update.OpCommand.Present {
		t.Fatal("empty and omitted selections confused")
	}
}

func TestDashboardFieldValues(t *testing.T) {
	t.Parallel()
	for kind, raw := range map[WidgetFieldType]string{WidgetFieldTypeItem: `"9007199254740993"`, WidgetFieldTypeInt32: `0`, WidgetFieldTypeString: `""`} {
		var field DashboardWidgetField
		if err := json.Unmarshal([]byte(`{"value":`+raw+`}`), &field); err != nil {
			t.Fatal(err)
		}
		input := WidgetFieldInput{Type: kind, Name: "itemid", Value: field.Value}
		if err := input.validate(); err != nil {
			t.Fatal(err)
		}
		if string(writeJSON(t, input)["value"]) != raw {
			t.Fatal("widget value changed")
		}
	}
	for _, raw := range []string{`null`, `{}`, `true`, `[]`, `"`} {
		if err := (WidgetFieldInput{Name: "itemid", Value: json.RawMessage(raw)}).validate(); err == nil {
			t.Fatalf("unsupported widget value %s", raw)
		}
	}
}
