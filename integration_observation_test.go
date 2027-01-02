//go:build integration

package zabbix

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// Exercise the real LLD hierarchy with a trapper rule on a disposable
// template. The inherited rule and the item prototype have different IDs.
func TestIntegrationObservedDiscovery(t *testing.T) {
	c, ctx := loginClient(t)
	host, name, _ := integrationHost(ctx, t, c)
	groups, err := c.TemplateGroup().Create(ctx, TemplateGroupCreateParams{Name: name})
	group := integrationID(t, groups, err)
	integrationDelete(ctx, t, c.TemplateGroup().Delete, group)
	templates, err := c.Template().Create(ctx, TemplateCreateParams{Host: name + "-template", Groups: []TemplateGroupRef{{GroupID: group}}})
	template := integrationID(t, templates, err)
	integrationDelete(ctx, t, c.Template().Delete, template)
	rules, err := c.DiscoveryRule().Create(ctx, DiscoveryRuleCreateParams{
		HostID: HostID(template), Name: "Interface discovery", Key: "sdk.ports", Type: 2, TrapperHosts: new(fixtureSources),
	})
	parent := integrationID(t, rules, err)
	_, err = c.ItemPrototype().Create(ctx, ItemPrototypeCreateParams{
		HostID: HostID(template), RuleID: parent, Name: "Interface {#NAME}: status", Key: "net.if.status[ifOperStatus.{#INDEX}]", Type: 2, ValueType: 3,
		Tags: []TagInput{{Tag: "interface", Value: new("{#NAME}")}},
	})
	integrationCheck(t, err)
	_, err = c.Host().Update(ctx, HostUpdateParams{HostID: host, Templates: []TemplateRef{{TemplateID: template}}})
	integrationCheck(t, err)
	inherited, err := c.DiscoveryRule().Get(ctx, DiscoveryRuleGetParams{HostIDs: []HostID{host}, Output: Fields("itemid", "templateid")})
	integrationCheck(t, err)
	if len(inherited) != 1 || inherited[0].TemplateID != parent {
		t.Fatal("missing inherited discovery rule")
	}
	id := inherited[0].ItemID
	item := discoverInterface(ctx, t, c, host, id)
	obs, err := c.Metrics().Observe(ctx, ObservationQuery{HostID: host, ItemIDs: []ItemID{item}, Till: time.Now().Unix()})
	integrationCheck(t, err)
	if len(obs.Items) != 1 || len(obs.Triggers) != 0 || obs.Partial {
		t.Fatal("incomplete observation")
	}
	coverage, err := obs.AssessCoverage(time.Now(), time.Hour)
	integrationCheck(t, err)
	if len(coverage.Items) != 1 || coverage.Items[0].SampleQuality != SampleMissing ||
		coverage.Items[0].InternalCoverage != CoverageNotSeen || len(coverage.Triggers) != 0 {
		t.Fatalf("unexpected coverage for a newly discovered item: %+v", coverage)
	}
	row := obs.Items[0]
	d, r := row.DiscoveryData.Value, row.DiscoveryRule.Value
	if d == nil || d.Status != "0" || d.ParentItemID == "" || r == nil || r.HostID != host || r.ItemID != id || r.TemplateID != parent || r.Status != "0" || r.State != "0" ||
		len(row.Tags) != 1 || row.Tags[0].Tag != "interface" || row.Tags[0].Value != "Eth1/1" {
		t.Fatal("missing prototype metadata, rule ownership or interface tags")
	}
	owners, err := c.DiscoveryRule().Get(ctx, DiscoveryRuleGetParams{ItemIDs: []DiscoveryRuleID{parent}, Templated: new(true), Output: Fields("itemid", "hostid")})
	integrationCheck(t, err)
	if len(owners) != 1 || TemplateID(owners[0].HostID) != template {
		t.Fatal("missing governing template")
	}
}

func discoverInterface(ctx context.Context, t *testing.T, c *Client, host HostID, id DiscoveryRuleID) ItemID {
	t.Helper()
	poll, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	payload := json.RawMessage(`"[{\"{#NAME}\":\"Eth1/1\",\"{#INDEX}\":\"101\"}]"`)
	accepted := false
	for {
		if !accepted {
			out, err := c.History().Push(poll, HistoryPushParams{Target: ByItemID(ItemID(id)), Value: payload})
			integrationCheck(t, err)
			accepted = out[0].Error == ""
		}
		if accepted {
			items, err := c.Item().Get(poll, ItemGetParams{
				HostIDs: []HostID{host}, Search: Search{"key_": Text("net.if.")}, StartSearch: true, Output: Fields("itemid", "key_"),
			})
			integrationCheck(t, err)
			if len(items) == 1 && items[0].Key == "net.if.status[ifOperStatus.101]" {
				return items[0].ItemID
			}
		}
		select {
		case <-poll.Done():
			t.Fatalf("no discovered item, trapper accepted=%v", accepted)
		case <-ticker.C:
		}
	}
}
