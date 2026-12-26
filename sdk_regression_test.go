package zabbix

import (
	"errors"
	"testing"
)

func TestValidationAttribution(t *testing.T) {
	t.Parallel()
	c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return map[string][]string{"groupids": {"bad"}}, nil })
	_, err := c.Host().Get(t.Context(), HostGetParams{SelectInterfaces: Fields("")})
	if _, ok := errors.AsType[ValidationError](err); !ok || len(*requests) != 0 {
		t.Errorf("local selector error = %v, RPC count %d", err, len(*requests))
	}
	_, err = c.HostGroup().Create(t.Context(), HostGroupCreateParams{Name: "test"})
	assertQueryError(t, err, "hostgroup.create", ErrorKindProtocol)
	if _, ok := errors.AsType[ValidationError](err); ok {
		t.Error("server ID reported as invalid local input")
	}
}

func TestScriptGroupCorrespondence(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`{}`, `{"8":[]}`, `{"7":[{}]}`, `{"7":[{"scriptid":"42"}]}`, `{"7":[{"scriptid":"9"},{"scriptid":"09"}]}`,
		`{"7":[{"scriptid":"1","scriptid":"9"}]}`, `{"7":[{"scriptid":"1","ScriptID":"9"}]}`,
	} {
		t.Run(body, func(t *testing.T) {
			t.Parallel()
			c := queryFixtureClient(t, "script.getscriptsbyhosts", `[{"hostid":"7","scriptid":"9"}]`, body)
			groups, err := c.Script().GetScriptsByHosts(t.Context(), []ScriptHostParams{{HostID: "7", ScriptID: "9"}})
			if groups != nil {
				t.Error("mismatched results returned")
			}
			assertQueryError(t, err, "script.getscriptsbyhosts", ErrorKindProtocol)
		})
	}
}
