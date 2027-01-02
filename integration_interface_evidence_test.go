//go:build integration

package zabbix

import (
	"context"
	"net/netip"
	"slices"
	"testing"
	"time"
)

func TestIntegrationMatchSNMP(t *testing.T) {
	c, ctx := loginClient(t)
	host, _, _ := integrationHost(ctx, t, c)
	api := c.HostInterface()
	endpoint := func(main, useIP int, dns string) HostInterfaceUpdateInput {
		return HostInterfaceUpdateInput{
			Type: new(InterfaceTypeSNMP), Main: new(main), UseIP: new(useIP), DNS: new(dns),
			IP: new("192.0.2.1"), Port: new("161"), Details: SNMPv2c("fixture-only").Update(),
		}
	}
	created, err := api.ReplaceVerified(ctx, HostInterfaceReplaceParams{
		HostID: host, Interfaces: []HostInterfaceUpdateInput{endpoint(1, 1, ""), endpoint(0, 0, "snmp.example.test")},
	}, []HostInterfaceID{})
	integrationCheck(t, err)
	ids := created.ObservedIDs()
	got, err := api.MatchSNMP(ctx, host, netip.MustParseAddr("::ffff:192.0.2.1"))
	integrationCheck(t, err)
	if len(ids) != 2 || len(got.Matching) != 1 || len(got.Other) != 1 || got.Matching[0] == got.Other[0] ||
		!slices.Contains(ids, got.Matching[0]) || !slices.Contains(ids, got.Other[0]) {
		t.Fatalf("SNMP endpoints = %+v, created %v", got, ids)
	}
	rows, err := api.Get(ctx, HostInterfaceGetParams{HostIDs: []HostID{host}, InterfaceIDs: got.Matching, Output: Fields("useip")})
	integrationCheck(t, err)
	if len(rows) != 1 || rows[0].UseIP != "1" {
		t.Fatal("matched a DNS endpoint by its unused IP")
	}
}

func TestIntegrationDiscoverySource(t *testing.T) {
	c, ctx := loginClient(t)
	local, _, _ := integrationHost(ctx, t, c)
	host, name, _ := integrationHost(ctx, t, c)
	groups, err := c.TemplateGroup().Create(ctx, TemplateGroupCreateParams{Name: name})
	group := integrationID(t, groups, err)
	integrationDelete(ctx, t, c.TemplateGroup().Delete, group)
	templates, err := c.Template().Create(ctx, TemplateCreateParams{Host: name + "-source", Groups: []TemplateGroupRef{{GroupID: group}}})
	template := integrationID(t, templates, err)
	integrationDelete(ctx, t, c.Template().Delete, template)
	localRule, localPrototype := createSourceRule(ctx, t, c, local)
	parent, parentPrototype := createSourceRule(ctx, t, c, HostID(template))
	_, err = c.Host().Update(ctx, HostUpdateParams{HostID: host, Templates: []TemplateRef{{TemplateID: template}}})
	integrationCheck(t, err)
	rules, err := c.DiscoveryRule().Get(ctx, DiscoveryRuleGetParams{HostIDs: []HostID{host}, Output: Fields("itemid", "templateid")})
	integrationCheck(t, err)
	if len(rules) != 1 || rules[0].TemplateID != parent {
		t.Fatal("failed to establish direct inheritance")
	}
	items, err := c.Item().Create(ctx, ItemCreateParams{
		HostID: host, Name: "Manual item", Key: "sdk.manual", Type: 2, ValueType: ItemValueTypeUnsigned,
	})
	manual := integrationID(t, items, err)
	got, err := c.Metrics().DiscoverySource(ctx, host, manual)
	integrationCheck(t, err)
	if got != (DiscoverySource{HostID: host, ItemID: manual}) {
		t.Fatalf("ordinary item unexpectedly linked to a rule: %+v", got)
	}
	localItem := discoverInterface(ctx, t, c, local, localRule)
	got, err = c.Metrics().DiscoverySource(ctx, local, localItem)
	integrationCheck(t, err)
	if got.RuleID != localRule || got.PrototypeID != localPrototype || got.ParentRuleID != "" || got.Inherited() {
		t.Fatalf("wrong local discovery source: %+v", got)
	}
	item := discoverInterface(ctx, t, c, host, rules[0].ItemID)
	got, err = c.Metrics().DiscoverySource(ctx, host, item)
	integrationCheck(t, err)
	if got.RuleID != rules[0].ItemID || got.ParentRuleID != parent || got.ParentPrototypeID != parentPrototype ||
		got.TemplateID != template || got.TemplateHost != name+"-source" || got.RuleState != "0" || got.DiscoveryStatus != "0" {
		t.Fatalf("wrong inherited discovery source: %+v", got)
	}
	obs, err := c.Metrics().Observe(ctx, ObservationQuery{HostID: host, ItemIDs: []ItemID{item}, Till: time.Now().Unix()})
	integrationCheck(t, err)
	sample, err := obs.InterfaceSample(InterfaceBinding{
		HostID: host, ItemID: item, Key: InterfaceItemKey{IfIndex: 101, Role: InterfaceItemOperStatus},
	})
	integrationCheck(t, err)
	if !sample.At.IsZero() || sample.OperStatus != 0 || sample.RateBPS != nil || sample.Status != "0" || sample.State != "0" {
		t.Fatalf("unsampled trapper = %+v", sample)
	}
}

func createSourceRule(ctx context.Context, t *testing.T, c *Client, owner HostID) (DiscoveryRuleID, ItemPrototypeID) {
	t.Helper()
	rules, err := c.DiscoveryRule().Create(ctx, DiscoveryRuleCreateParams{
		HostID: owner, Name: "Interface discovery", Key: "sdk.ports", Type: 2, TrapperHosts: new(fixtureSources),
	})
	rule := integrationID(t, rules, err)
	items, err := c.ItemPrototype().Create(ctx, ItemPrototypeCreateParams{
		HostID: owner, RuleID: rule, Name: "Interface {#NAME}: status", Key: "net.if.status[ifOperStatus.{#INDEX}]", Type: 2, ValueType: 3,
	})
	return rule, integrationID(t, items, err)
}
