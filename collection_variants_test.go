package zabbix

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestHostCollectorWire(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		p    writeParams
		want string
	}{
		{HostCreateParams{Host: "r", Groups: []HostGroupRef{{GroupID: "2"}}, Monitoring: MonitorByServer()}, `{"host":"r","groups":[{"groupid":"2"}],"monitored_by":0}`},
		{HostCreateParams{Host: "r", Groups: []HostGroupRef{{GroupID: "2"}}, Monitoring: MonitorByProxy("9007199254740993")}, `{"host":"r","groups":[{"groupid":"2"}],"monitored_by":1,"proxyid":"9007199254740993"}`},
		{HostUpdateParams{HostID: "1", Monitoring: MonitorByProxyGroup("4")}, `{"hostid":"1","monitored_by":2,"proxy_groupid":"4"}`},
		{HostUpdateParams{HostID: "1", Monitoring: RetargetProxy("0")}, `{"hostid":"1","proxyid":"0"}`},
		{HostUpdateParams{HostID: "1", Monitoring: RetargetProxyGroup("0")}, `{"hostid":"1","proxy_groupid":"0"}`},
	} {
		if err := tc.p.validate(); err != nil {
			t.Fatal(err)
		}
		assertCollectionWire(t, tc.p, tc.want)
	}
	c := queryFixtureClient(t, "host.massupdate", `{"hosts":[{"hostid":"1"}],"monitored_by":1,"proxyid":"8","templates":[]}`, `{"hostids":["1"]}`)
	_, err := c.Host().MassUpdate(t.Context(), HostMassUpdateParams{Hosts: []HostRef{{HostID: "1"}}, Monitoring: MonitorByProxy("8"), Templates: []TemplateRef{}})
	if err != nil {
		t.Fatal(err)
	}
}

func assertCollectionWire(t *testing.T, p writeParams, want string) {
	t.Helper()
	var expected map[string]json.RawMessage
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if got := writeJSON(t, p); !reflect.DeepEqual(got, expected) {
		t.Errorf("unexpected %T wire representation", p)
	}
}

func TestSNMPCredentials(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		details *SNMPInterfaceInput
		want    string
	}{
		{SNMPv1("fixture"), `{"version":1,"community":"fixture"}`},
		{SNMPv2c("fixture"), `{"version":2,"community":"fixture"}`},
		{SNMPv3("r", SNMPNoAuth()), `{"version":3,"securityname":"r","securitylevel":0}`},
		{SNMPv3("r", SNMPAuth(SNMPAuthProtocolSHA256, "fixture")), `{"version":3,"securityname":"r","securitylevel":1,"authprotocol":3,"authpassphrase":"fixture"}`},
		{SNMPv3("r", SNMPAuthPriv(SNMPAuthProtocolSHA256, "fixture", SNMPPrivProtocolAES128, "fixture2")), `{"version":3,"securityname":"r","securitylevel":2,"authprotocol":3,"authpassphrase":"fixture","privprotocol":1,"privpassphrase":"fixture2"}`},
	} {
		if err := tc.details.validate(); err != nil {
			t.Fatal(err)
		}
		assertCollectionWire(t, tc.details, tc.want)
		assertCollectionWire(t, tc.details.Update(), tc.want)
		if strings.Contains(fmt.Sprint(tc.details), "fixture") {
			t.Fatal("SNMP credentials were displayed")
		}
	}
	details := SNMPv2c("fixture")
	details.Bulk = new(0)
	details.MaxRepetitions = new("{$REPETITIONS}")
	patch := details.Update()
	*patch.Community = "changed"
	*patch.Bulk = 1
	*patch.MaxRepetitions = "12"
	assertCollectionWire(t, details, `{"version":2,"community":"fixture","bulk":0,"max_repetitions":"{$REPETITIONS}"}`)
}

func TestSNMPRejectsInvalidCombinations(t *testing.T) {
	t.Parallel()
	for _, p := range []writeParams{
		SNMPv1(""), SNMPv3("user", SNMPAuth(SNMPAuthProtocolSHA256, "")),
		SNMPv3("user", SNMPAuthPriv(SNMPAuthProtocolSHA256, "a", SNMPPrivProtocolAES128, "")),
		SNMPv3("user", SNMPAuth(SNMPAuthProtocol(-1), "a")),
		SNMPInterfaceUpdateInput{Version: new(SNMPVersion1), MaxRepetitions: new("10")},
		SNMPInterfaceUpdateInput{Version: new(SNMPVersion2c), SecurityName: new("v3")},
		SNMPInterfaceUpdateInput{Version: new(SNMPVersion3), Community: new("fixture-private-password")},
		SNMPInterfaceUpdateInput{Bulk: new(3)}, SNMPInterfaceUpdateInput{Retries: new("101")},
		SNMPInterfaceUpdateInput{MaxRepetitions: new("0")},
		SNMPInterfaceUpdateInput{SecurityLevel: new(SNMPSecurityLevel(3))},
		SNMPInterfaceUpdateInput{SecurityLevel: new(SNMPSecurityLevelNoAuthNoPriv), AuthProtocol: new(SNMPAuthProtocolSHA256)},
		SNMPInterfaceUpdateInput{SecurityLevel: new(SNMPSecurityLevelAuthNoPriv), PrivPassphrase: new("fixture-private-password")},
		HostInterfaceUpdateInput{InterfaceID: new(HostInterfaceID("1")), Type: new(InterfaceTypeAgent), Details: SNMPv1("fixture-private-password").Update()},
	} {
		if err := p.validate(); err == nil || strings.Contains(err.Error(), "fixture-private-password") {
			t.Errorf("%T accepted invalid credentials or disclosed them", p)
		}
	}
	// A partial v3 patch can use the stored security level. Verified replacement
	// resolves that level before sending the write.
	patch := SNMPInterfaceUpdateInput{PrivPassphrase: new("fixture")}
	if err := patch.validate(); err != nil {
		t.Fatal(err)
	}
	c := snmpConfig{version: "3", securityLevel: "1"}
	if err := c.apply(&patch, Version80); err == nil {
		t.Error("stored security level did not permit privacy")
	}
	c.securityLevel = "2"
	if err := c.apply(&patch, Version80); err != nil {
		t.Fatal(err)
	}
}

func TestLLDPreprocessingContract(t *testing.T) {
	t.Parallel()
	shared := map[PreprocessingType]bool{5: true, 11: true, 12: true, 14: true, 15: true, 16: true, 17: true, 20: true, 21: true, 23: true, 24: true, 25: true, 27: true, 28: true, 29: true, 30: true}
	for typ := PreprocessingType(0); typ <= 31; typ++ {
		if typ.ValidForDiscovery() != shared[typ] {
			t.Errorf("incorrect LLD support for %d", typ)
		}
	}
	c := queryFixtureClient(t, "discoveryruleprototype.update", `[{"itemid":"2","preprocessing":[{"type":12,"params":"$.value","error_handler":2,"error_handler_params":""},{"type":27,"error_handler":1}],"overrides":[],"headers":[{"name":"X","value":"1"},{"name":"X","value":""}]}]`, `{"itemids":["2"]}`)
	_, err := c.DiscoveryRulePrototype().Update(t.Context(), DiscoveryRulePrototypeUpdateParams{ItemID: "2", Overrides: []LLDOverrideInput{}, Headers: []ItemHTTPFieldInput{{Name: "X", Value: "1"}, {Name: "X"}},
		Preprocessing: []DiscoveryPreprocessingInput{
			{Type: PreprocessingTypeJSONPath, Params: new("$.value"), OnFailure: PreprocessingFallback("")},
			{Type: PreprocessingTypeXMLToJSON, OnFailure: PreprocessingDiscard()},
		}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCollectionNestedSemantics(t *testing.T) {
	t.Parallel()
	for _, p := range []writeParams{
		ItemPrototypeCreateParams{HostID: "1", RuleID: "2", Name: "n", Key: "k", Type: 19, Delay: new("1m")},
		DiscoveryRuleCreateParams{HostID: "1", Name: "n", Key: "k", Type: 19, URL: new("url")},
		DiscoveryRulePrototypeCreateParams{HostID: "1", RuleID: "2", Name: "n", Key: "k", Parameters: []ItemHTTPFieldInput{{Name: "a"}, {Name: "a"}}},
		DiscoveryRuleUpdateParams{ItemID: "1", Filter: &DiscoveryFilterInput{EvalType: 3, Conditions: []DiscoveryConditionInput{}}},
		DiscoveryRulePrototypeUpdateParams{ItemID: "1", LLDMacroPaths: []LLDMacroPathInput{{}}},
		ItemPrototypeUpdateParams{ItemID: "1", RequestMethod: new(3), RetrieveMode: new(0)},
		ItemUpdateParams{ItemID: "1", MasterItemID: new(ItemID("bad"))},
		HostMacroUpdateInput{HostMacroID: new(HostMacroID("-1"))},
		DiscoveryPreprocessingInput{Type: PreprocessingTypeMultiplier, Params: new("2"), OnFailure: PreprocessingDiscard()},
		DiscoveryPreprocessingInput{Type: PreprocessingTypeJSONPath, Params: new("$.x")},
		DiscoveryPreprocessingInput{Type: PreprocessingTypeReplace, Params: new("a")},
		ItemPreprocessingInput{Type: PreprocessingTypeCheckUnsupported, Params: new("0"), OnFailure: PreprocessingDiscard()},
		ItemPreprocessingInput{Type: PreprocessingTypeDiscardUnchanged, OnFailure: PreprocessingError("wrong")},
		DiscoveryFilterInput{Conditions: []DiscoveryConditionInput{{Macro: "{#K}", Operator: new(8)}}},
		LLDOverrideInput{Name: new("name"), Step: new(1), Operations: []LLDOperationInput{{Operationobject: new(3), Optemplate: []LLDTemplateInput{{TemplateID: new(TemplateID("bad"))}}}}},
		LLDOperationInput{Operationobject: new(1), Opseverity: &LLDSeverityInput{Severity: new(6)}},
		DRuleCreateParams{Name: "r", IPRange: "192.0.2.1", DChecks: []DiscoveryCheckInput{{Type: 9}}},
		DRuleUpdateParams{DRuleID: "1", DChecks: []DiscoveryCheckUpdateInput{{Type: 10, Key: new("x")}}},
		DiscoveryCheckInput{Type: 16}, DiscoveryCheckUpdateInput{DCheckID: new(DCheckID("bad"))},
		HTTPTestUpdateParams{HTTPTestID: "1", Steps: []HTTPTestStepInput{{HTTPStepID: new(HTTPStepID("2")), Headers: []ItemHTTPFieldInput{{}}}}},
	} {
		if err := p.validate(); err == nil {
			t.Errorf("%T accepted invalid nested configuration", p)
		}
	}
	for _, p := range []writeParams{
		DiscoveryRulePrototypeUpdateParams{ItemID: "1", Type: new(19), PostType: new(2)},
		DiscoveryFilterInput{EvalType: 3, Formula: new("A"), Conditions: []DiscoveryConditionInput{{Macro: "{#K}", Operator: new(12), FormulaID: new("A")}}},
		LLDOverrideInput{Name: new("routers"), Step: new(1), Operations: []LLDOperationInput{{Operationobject: new(0), Opstatus: &LLDStatusInput{Status: new(0)}}}},
		DiscoveryCheckInput{Type: 10, Key: new("oid"), SNMPCommunity: new("fixture")},
		HTTPTestUpdateParams{HTTPTestID: "1", Steps: []HTTPTestStepInput{{HTTPStepID: new(HTTPStepID("2")), Headers: []ItemHTTPFieldInput{}}}},
	} {
		if err := p.validate(); err != nil {
			t.Errorf("%T: %v", p, err)
		}
	}
}
