package zabbix

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestAmbiguousOutcomes(t *testing.T) {
	t.Parallel()
	for _, body := range []string{
		`{"response":"success","data":[{"itemid":"12","itemid":"11"}]}`,
		`{"response":"success","data":[{"itemid":"11","error":"secret","error":""}]}`,
		`{"response":"success","data":[{"itemid":"11","Error":""}]}`,
		`{"response":"failed","response":"success","data":[{"itemid":"11"}]}`,
		`{"response":"success","data":[{"itemid":"12"}]}`,
	} {
		c := queryFixtureClient(t, "history.push", `[{"itemid":"11","value":1}]`, body)
		rows, err := c.History().Push(t.Context(), HistoryPushParams{Target: ByItemID("11"), Value: json.RawMessage("1")})
		if rows != nil {
			t.Error("ambiguous sample accepted")
		}
		checkRemoteFailure(t, err, "history.push")
	}
	for _, body := range []string{
		`[{"tokenid":"2","tokenid":"1","token":"secret"}]`,
		`[{"tokenid":"1","token":"secret","token":"replacement"}]`,
		`[{"tokenid":"1","Token":"secret"}]`,
	} {
		c := queryFixtureClient(t, "token.generate", `["1"]`, body)
		rows, err := c.APIToken().Generate(t.Context(), "1")
		if rows != nil {
			t.Error("ambiguous rotation accepted")
		}
		checkRemoteFailure(t, err, "token.generate")
	}
	c := queryFixtureClient(t, "user.provision", `["1"]`, `{"userids":["2"]}`)
	_, err := c.User().Provision(t.Context(), "1")
	checkRemoteFailure(t, err, "user.provision")
}

func checkRemoteFailure(t *testing.T, err error, method string) {
	t.Helper()
	if err == nil {
		t.Errorf("%s accepted invalid response", method)
		return
	}
	if _, ok := errors.AsType[ValidationError](err); ok || strings.Contains(err.Error(), "secret") {
		t.Errorf("%s unsafe or misclassified failure", method)
	}
	assertQueryError(t, err, method, ErrorKindProtocol)
}

func TestMapIdentity(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`{"4":{},"4":{}}`, `{"4":{},"04":{}}`, `{"4":{"hostid":"5"}}`, `{"4":{"hostid":"5","hostid":"4"}}`, `{"4":{"HostID":"4"}}`, `{"4":{"hostid":null}}`, `{"":{}}`, `{"x":{}}`} {
		c := queryFixtureClient(t, "host.get", `{"preservekeys":true}`, body)
		got, err := c.Host().GetMap(t.Context(), HostGetParams{})
		if got != nil {
			t.Error("partial or ambiguous map returned")
		}
		checkRemoteFailure(t, err, "host.get")
	}
	c := queryFixtureClient(t, "host.get", `{"preservekeys":true}`, `{"0004":{"hostid":"4","extra":1},"5":{}}`)
	rows, err := c.Host().GetMap(t.Context(), HostGetParams{})
	if err != nil || len(rows) != 2 || rows["0004"].HostID != "4" {
		t.Errorf("unexpected map %v, %v", rows, err)
	}
}
