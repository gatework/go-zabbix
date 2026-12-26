package zabbix

import (
	"errors"
	"strings"
	"testing"
)

func TestNotificationWrites(t *testing.T) {
	t.Parallel()
	client := queryFixtureClient(t, "mediatype.create", `[
	{"name":"shell","type":1,"exec_path":"notify","parameters":[{"sortorder":0,"value":""}]},
	{"name":"hook","type":4,"script":"return 1","parameters":[{"name":"reference","value":"{EVENT.ID}"}],"message_templates":[{"eventsource":0,"recovery":2}]}
	]`, `{"mediatypeids":["8","9"]}`)
	receipt, err := client.MediaType().Create(t.Context(),
		MediaTypeCreateParams{Name: "shell", Type: MediaChannelScript, ExecPath: new("notify"), Parameters: []MediaParameterInput{{SortOrder: new(0)}}},
		MediaTypeCreateParams{Name: "hook", Type: MediaChannelWebhook, Script: new("return 1"),
			Parameters:       []MediaParameterInput{{Name: new("reference"), Value: "{EVENT.ID}"}},
			MessageTemplates: []MediaMessageTemplateInput{{EventSource: 0, Recovery: 2}}},
	)
	if err != nil || receipt.Len() != 2 {
		t.Fatalf("media creation: %v", err)
	}
	client = queryFixtureClient(t, "mediatype.update", `[{"mediatypeid":"9","parameters":[],"message_templates":[]}]`, `{"mediatypeids":["9"]}`)
	_, err = client.MediaType().Update(t.Context(), MediaTypeUpdateParams{MediaTypeID: "9", Parameters: []MediaParameterInput{}, MessageTemplates: []MediaMessageTemplateInput{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.MediaType().Update(t.Context(), MediaTypeUpdateParams{MediaTypeID: "9", Type: new(MediaChannelPush)})
	if !errors.Is(err, ErrUnsupportedParameter) {
		t.Fatalf("expected version mismatch, got %v", err)
	}
}

func TestReportSchedule(t *testing.T) {
	t.Parallel()
	client := queryFixtureClient(t, "report.create", `[{"userid":"1","dashboardid":"2","name":"Monday","cycle":1,"weekdays":1,"start_time":0,"users":[{"userid":"7","access_userid":"0"}]}]`, `{"reportids":["8"]}`)
	_, err := client.Report().Create(t.Context(), ReportCreateParams{UserID: "1", DashboardID: "2", Name: "Monday", Cycle: new(ReportCycleWeekly),
		Weekdays: new(1), StartTime: new(0), Users: []ReportUserInput{{UserID: "7", AccessUserID: new(UserID("0"))}}})
	if err != nil {
		t.Fatal(err)
	}
	client = queryFixtureClient(t, "report.update", `[{"reportid":"8","weekdays":31,"users":[],"active_till":""}]`, `{"reportids":["8"]}`)
	_, err = client.Report().Update(t.Context(), ReportUpdateParams{ReportID: "8", Weekdays: new(31), Users: []ReportUserInput{}, ActiveTill: new("")})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInvalidNotificationWrites(t *testing.T) {
	t.Parallel()
	for _, p := range []writeParams{
		MediaTypeCreateParams{Name: "foo", Type: MediaChannelEmail},
		MediaTypeCreateParams{Name: "foo", Type: MediaChannelSMS},
		MediaTypeUpdateParams{MediaTypeID: "7", Type: new(MediaChannel(3))},
		MediaTypeUpdateParams{MediaTypeID: "7", Type: new(MediaChannelWebhook), Parameters: []MediaParameterInput{{SortOrder: new(1)}}},
		MediaTypeUpdateParams{MediaTypeID: "7", Parameters: []MediaParameterInput{{Name: new("x")}, {Name: new("x")}}},
		MediaTypeUpdateParams{MediaTypeID: "7", MessageTemplates: []MediaMessageTemplateInput{{}, {}}},
		MediaMessageTemplateInput{EventSource: 1, Recovery: 1}, MediaMessageTemplateInput{EventSource: 3, Recovery: 2},
		MediaMessageTemplateInput{EventSource: 4, Recovery: 4},
		ReportCreateParams{UserID: "1", DashboardID: "2", Name: "demo", Cycle: new(ReportCycleWeekly), Users: []ReportUserInput{{UserID: "3"}}},
		ReportUpdateParams{ReportID: "1", ActiveSince: new("2026-12-28"), ActiveTill: new("2026-12-27")},
		ReportUpdateParams{ReportID: "1", ActiveSince: new("2025-02-29")},
		ReportUpdateParams{ReportID: "1", StartTime: new(86400)},
		ReportUpdateParams{ReportID: "1", UserGroups: []ReportUserGroupInput{{UsrGrpID: "1", AccessUserID: new(UserID("x"))}}},
		ReportUpdateParams{ReportID: "1", Users: []ReportUserInput{}, UserGroups: []ReportUserGroupInput{}},
		ConnectorCreateParams{Name: "pipe", URL: "https://example.invalid", AuthType: new(5)},
		ConnectorUpdateParams{ConnectorID: "1", Tags: []ConnectorTagInput{{Tag: "present", Operator: new(12), Value: new("not empty")}}},
		RegexpExpressionInput{Expression: "a", ExpressionType: 1, ExpDelimiter: new(";")},
		RegexpUpdateParams{RegexpID: "1", Expressions: []RegexpExpressionInput{}},
	} {
		if _, ok := errors.AsType[ValidationError](p.validate()); !ok {
			t.Errorf("invalid %T was accepted", p)
		}
	}
	client, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	_, err := client.Connector().Update(t.Context(), ConnectorUpdateParams{ConnectorID: "9", Token: new("hidden"), AuthType: new(2)})
	assertQueryError(t, err, "connector.update", ErrorKindInvalidParams)
	if strings.Contains(err.Error(), "hidden") || len(*requests) != 0 {
		t.Fatal("invalid credentials leaked or reached transport")
	}
}
