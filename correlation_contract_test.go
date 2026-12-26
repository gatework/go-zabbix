package zabbix

import (
	"errors"
	"testing"
)

func TestCorrelationGroupReadback(t *testing.T) {
	t.Parallel()
	const row = `[{"correlationid":"1","filter":{"evaltype":"0","conditions":[{"type":"2","groupid":"9007199254740993"}]}}]`
	for _, version := range []Version{Version74, Version80} {
		c := versionedQueryFixture(t, version, "correlation.get", `{"correlationids":["1"],"selectFilter":"extend"}`, row)
		rows, err := c.Correlation().Get(t.Context(), CorrelationGetParams{CorrelationIDs: []CorrelationID{"1"}, SelectFilter: Extend()})
		if err != nil || len(rows) != 1 || rows[0].Filter.Value == nil || len(rows[0].Filter.Value.Conditions) != 1 {
			t.Fatal("missing correlation filter", err)
		}
		if rows[0].Filter.Value.Conditions[0].GroupID != "9007199254740993" {
			t.Error("lost correlation group ID")
		}
	}
}

func TestCorrelationReplacements(t *testing.T) {
	t.Parallel()
	tag := CorrelationConditionInput{Type: 0, Tag: new("site")}
	idTag := tag
	idTag.FormulaID = new("A")
	operation := CorrelationOperationInput{Type: 0}
	for name, p := range map[string]writeParams{
		"empty list":          CorrelationUpdateParams{CorrelationID: "1", Operations: []CorrelationOperationInput{}},
		"duplicate operation": CorrelationUpdateParams{CorrelationID: "1", Operations: []CorrelationOperationInput{operation, operation}},
		"status":              CorrelationUpdateParams{CorrelationID: "1", Status: new(7)},
		"missing formula ID":  CorrelationFilterInput{EvalType: 3, Formula: new("A"), Conditions: []CorrelationConditionInput{tag}},
		"unused formula ID":   CorrelationFilterInput{Conditions: []CorrelationConditionInput{idTag}},
		"ambiguous ID":        CorrelationFilterInput{EvalType: 3, Formula: new("A"), Conditions: []CorrelationConditionInput{idTag, idTag}},
		"missing group":       CorrelationConditionInput{Type: 2},
		"invalid group":       CorrelationConditionInput{Type: 2, GroupID: new(HostGroupID("0"))},
		"wrong operator":      CorrelationConditionInput{Type: 2, GroupID: new(HostGroupID("1")), Operator: new(2)},
		"missing new tag":     CorrelationConditionInput{Type: 3, OldTag: new("site")},
		"missing value":       CorrelationConditionInput{Type: 4, Tag: new("site")},
		"unknown type":        CorrelationConditionInput{Type: 6},
		"invalid operation":   CorrelationOperationInput{Type: 2},
	} {
		if _, ok := errors.AsType[ValidationError](p.validate()); !ok {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestCorrelationOperations(t *testing.T) {
	t.Parallel()
	conditions := []CorrelationConditionInput{
		{Type: CorrelationNewEventTag, Tag: new("region")},
		{Type: CorrelationEventTagPair, OldTag: new("site"), NewTag: new("location")},
		{Type: CorrelationNewEventTagValue, Tag: new("owner"), Value: new(""), Operator: new(0)},
		{Type: CorrelationOldEventTagValue, Tag: new("owner"), Value: new("db"), Operator: new(2)},
	}
	p := CorrelationCreateParams{Name: "pair", Status: new(1), Filter: &CorrelationFilterInput{Conditions: conditions},
		Operations: []CorrelationOperationInput{{Type: CorrelationCloseOldEvent}, {Type: CorrelationCloseNewEvent}}}
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	c := queryFixtureClient(t, "correlation.update", `[{"correlationid":"1","status":0}]`, `{"correlationids":["1"]}`)
	if _, err := c.Correlation().Update(t.Context(), CorrelationUpdateParams{CorrelationID: "1", Status: new(0)}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []CorrelationCreateParams{
		{}, {Name: "rule"}, {Name: "rule", Filter: &CorrelationFilterInput{}},
		{Name: "rule", Filter: p.Filter}, {Name: "rule", Filter: &CorrelationFilterInput{Conditions: conditions, EvalType: 3}, Operations: p.Operations},
		{Name: "rule", Filter: &CorrelationFilterInput{Conditions: conditions, Formula: new("")}, Operations: p.Operations},
		{Name: "rule", Filter: &CorrelationFilterInput{Conditions: []CorrelationConditionInput{{Type: CorrelationOldEventTag}}}, Operations: p.Operations},
	} {
		if _, ok := errors.AsType[ValidationError](bad.validate()); !ok {
			t.Error("invalid correlation accepted")
		}
	}
}
