package zabbix

import (
	"strings"
	"testing"
)

func TestStrictSpecialOutcomes(t *testing.T) {
	t.Parallel()
	for _, version := range []Version{Version74, Version80} {
		for _, body := range []string{
			`{"response":"failed","response":"success","value":"secret"}`,
			`{"Response":"success","value":"secret"}`,
			`{"response":"success","value":"secret","v\u0061lue":""}`,
		} {
			c := versionedQueryFixture(t, version, "script.execute", `{"scriptid":"1","eventid":"2"}`, body)
			got, err := c.Script().Execute(t.Context(), ScriptExecuteParams{ScriptID: "1", EventID: "2"})
			if got != nil {
				t.Error("ambiguous execution result published")
			}
			checkRemoteFailure(t, err, "script.execute")
		}
	}
	const params = `{"source":"{}","format":"json","rules":{},"returnMissingObjects":true}`
	p := ConfigurationImportParams{Source: "{}", Format: "json"}
	for _, body := range []string{
		`{"missingObjects":["secret"],"missingObjects":[]}`,
		`{"missingObjects":[],"MissingObjects":["secret"]}`,
		`{"missingObjects":[],"hosts":{"removed":[1]},"hosts":{}}`,
	} {
		c := versionedQueryFixture(t, Version80, "configuration.importcompare", params, body)
		report, err := c.Configuration().ImportCompareWithReport(t.Context(), p)
		if report != nil {
			t.Error("ambiguous preview published")
		}
		checkRemoteFailure(t, err, "configuration.importcompare")
	}
	c := versionedQueryFixture(t, Version80, "configuration.import", params, `{"missingObjects":{"groups":[]},"future":[9007199254740993]}`)
	report, err := c.Configuration().ImportWithReport(t.Context(), p)
	if err != nil || report == nil || string(report.MissingObjects) != `{"groups":[]}` || string(report.Changes["future"]) != `[9007199254740993]` {
		t.Error("valid report lost an extension")
	}
}

func TestSLIResponseScope(t *testing.T) {
	t.Parallel()
	const cell = `{"uptime":30,"downtime":30,"sli":50,"error_budget":-5,"excluded_downtimes":[]}`
	const result = `{"periods":[{"period_from":0,"period_to":60}],"serviceids":["0002",1],"sli":[[` + cell + `,` + cell + `]]}`
	const request = `{"slaid":"7","serviceids":["1","2","3"]}`
	p := SLAGetSLIParams{SLAID: "7", ServiceIDs: []ServiceID{"1", "2", "3"}}
	for _, v := range []Version{Version74, Version80} {
		c := versionedQueryFixture(t, v, "sla.getsli", request, result)
		got, err := c.SLA().GetSLI(t.Context(), p)
		if err != nil || len(got.ServiceIDs) != 2 || got.ServiceIDs[0] != "0002" || got.ServiceIDs[1] != "1" {
			t.Fatal("lost server order or valid subset", err)
		}
	}
	for _, tc := range []struct{ old, replacement string }{
		{`"0002"`, `"4"`}, {`"0002"`, `"01"`},
		{`"serviceids":`, `"serviceids":[4],"serviceids":`},
		{`"period_to":60`, `"period_to":0`}, {`"period_from":0`, `"period_from":7,"period_from":0`},
		{`"sli":50`, `"sli":0,"sli":50`}, {`"sli":50`, `"sli":101`},
		{`"uptime":30`, `"uptime":-1`}, {`"downtime":30`, `"downtime":-1`},
	} {
		c := queryFixtureClient(t, "sla.getsli", request, strings.Replace(result, tc.old, tc.replacement, 1))
		got, err := c.SLA().GetSLI(t.Context(), p)
		if got != nil {
			t.Errorf("invalid SLI result published for %s", tc.replacement)
		}
		checkRemoteFailure(t, err, "sla.getsli")
	}
	c := queryFixtureClient(t, "sla.getsli", `{"slaid":"7","serviceids":[]}`, result)
	p.ServiceIDs = []ServiceID{}
	_, err := c.SLA().GetSLI(t.Context(), p)
	checkRemoteFailure(t, err, "sla.getsli")
}
