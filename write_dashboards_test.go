package zabbix

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestWidgetFieldReferences(t *testing.T) {
	t.Parallel()
	client := queryFixtureClient(t, "dashboard.update", `[{"dashboardid":"1","pages":[{"dashboard_pageid":"2","widgets":[{"widgetid":"3","fields":[
		{"type":4,"name":"itemid","value":"9007199254740993"},{"type":0,"name":"period","value":0},{"type":1,"name":"text","value":""}
	]}]}],"userGroups":[]}]`, `{"dashboardids":["1"]}`)
	fields := []WidgetFieldInput{
		{Type: WidgetFieldTypeItem, Name: "itemid", Value: json.RawMessage(`"9007199254740993"`)},
		{Type: WidgetFieldTypeInt32, Name: "period", Value: json.RawMessage(`0`)},
		{Type: WidgetFieldTypeString, Name: "text", Value: json.RawMessage(`""`)},
	}
	_, err := client.Dashboard().Update(t.Context(), DashboardUpdateParams{DashboardID: "1", Pages: []DashboardPageUpdateInput{
		{DashboardPageID: new(DashboardPageID("2")), Widgets: []DashboardWidgetUpdateInput{{WidgetID: new(WidgetID("3")), Fields: fields}}},
	}, UserGroups: []DashboardUserGroupInput{}})
	if err != nil {
		t.Fatal(err)
	}
	client = queryFixtureClient(t, "templatedashboard.update", `[{"dashboardid":"10","pages":[{"dashboard_pageid":"2","widgets":[]}]}]`, `{"dashboardids":["10"]}`)
	_, err = client.TemplateDashboard().Update(t.Context(), TemplateDashboardUpdateParams{DashboardID: "10", Pages: []TemplateDashboardPageUpdateInput{
		{DashboardPageID: new(DashboardPageID("2")), Widgets: []TemplateDashboardWidgetUpdateInput{}},
	}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGraphItemReferences(t *testing.T) {
	t.Parallel()
	client := queryFixtureClient(t, "graph.update", `[{"graphid":"3","gitems":[{"gitemid":"1","sortorder":0},{"itemid":"7","color":"112233"}]}]`, `{"graphids":["3"]}`)
	_, err := client.Graph().Update(t.Context(), GraphUpdateParams{GraphID: "3", GItems: []GraphItemUpdateInput{
		{GItemID: new(GraphItemID("1")), SortOrder: new(0)}, {ItemID: new(ItemID("7")), Color: new("112233")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	client = queryFixtureClient(t, "graphprototype.create", `[{"name":"{#PORT}","width":400,"height":250,"ymin_type":2,"ymin_itemid":"13","gitems":[{"itemid":"13","color":"ABCDEF"}]}]`, `{"graphids":["4"]}`)
	_, err = client.GraphPrototype().Create(t.Context(), GraphPrototypeCreateParams{Name: "{#PORT}", Width: 400, Height: 250, YMinType: new(2), YMinItemID: new(ItemID("13")),
		GItems: []GraphItemInput{{ItemID: "13", Color: "ABCDEF"}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInvalidDashboardAndGraphWrites(t *testing.T) {
	t.Parallel()
	for _, p := range []writeParams{
		DashboardUpdateParams{DashboardID: "1", UserID: new(UserID("0"))},
		DashboardUpdateParams{DashboardID: "1", Pages: []DashboardPageUpdateInput{}},
		DashboardCreateParams{Name: "demo", Pages: []DashboardPageInput{{}}, Users: []DashboardUserInput{{UserID: "1", Permission: 0}}},
		DashboardWidgetUpdateInput{WidgetID: new(WidgetID("0"))},
		TemplateDashboardPageUpdateInput{DashboardPageID: new(DashboardPageID("x"))},
		TemplateDashboardWidgetInput{Type: "text", X: new(71), Width: new(2)},
		DashboardWidgetInput{Type: "text", Height: new(0)},
		WidgetFieldInput{Type: WidgetFieldTypeItem, Value: json.RawMessage(`"1.2"`)},
		WidgetFieldInput{Type: WidgetFieldTypeInt32, Value: json.RawMessage(`2147483648`)},
		WidgetFieldInput{Type: WidgetFieldTypeString, Value: json.RawMessage(`4`)},
		WidgetFieldInput{Type: 14, Value: json.RawMessage(`0`)},
		GraphItemUpdateInput{GItemID: new(GraphItemID("1")), ItemID: new(ItemID("-1"))},
		GraphItemUpdateInput{GItemID: new(GraphItemID("0"))},
		GraphUpdateParams{GraphID: "2", GItems: []GraphItemUpdateInput{}},
		GraphCreateParams{Name: "demo", YMinType: new(2), GItems: []GraphItemInput{{ItemID: "1", Color: "123456"}}},
		GraphPrototypeUpdateParams{GraphID: "2", YMaxItemID: new(ItemID("abc"))},
	} {
		if _, ok := errors.AsType[ValidationError](p.validate()); !ok {
			t.Errorf("invalid %T was accepted", p)
		}
	}
}
