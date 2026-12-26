package zabbix

import "testing"

// These writes once skipped constraints enforced by an equivalent entry point.
func TestCollectionRejectsInvalidNestedInputsBeforeIO(t *testing.T) {
	t.Parallel()
	c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	ctx := t.Context()
	_, err := c.Host().MassUpdate(ctx, HostMassUpdateParams{Hosts: []HostRef{{HostID: "1"}}, Monitoring: KeepCollector(MonitoredBy(99))})
	assertQueryError(t, err, "host.massupdate", ErrorKindInvalidParams)
	_, err = c.ItemPrototype().Create(ctx, ItemPrototypeCreateParams{
		HostID: "1", RuleID: "2", Name: "x", Key: "y", Headers: []ItemHTTPFieldInput{{Name: ""}},
	})
	assertQueryError(t, err, "itemprototype.create", ErrorKindInvalidParams)
	_, err = c.DiscoveryRule().Update(ctx, DiscoveryRuleUpdateParams{ItemID: "1", QueryFields: []ItemHTTPFieldInput{{}}})
	assertQueryError(t, err, "discoveryrule.update", ErrorKindInvalidParams)
	_, err = c.DiscoveryRulePrototype().Update(ctx, DiscoveryRulePrototypeUpdateParams{ItemID: "1", Overrides: []LLDOverrideInput{{}}})
	assertQueryError(t, err, "discoveryruleprototype.update", ErrorKindInvalidParams)
	_, err = c.HTTPTest().Update(ctx, HTTPTestUpdateParams{HTTPTestID: "1", Steps: []HTTPTestStepInput{{}}})
	assertQueryError(t, err, "httptest.update", ErrorKindInvalidParams)
	if len(*requests) != 0 {
		t.Error("invalid configuration reached the server")
	}
}
