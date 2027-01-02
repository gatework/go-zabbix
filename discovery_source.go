package zabbix

import (
	"context"
	"encoding/json/jsontext"
	"strings"
)

// DiscoverySource identifies an item's low-level discovery (LLD) rule and
// prototype. An ordinary item has only HostID and ItemID. A host-local rule
// has no parent IDs. An inherited rule also identifies the directly linked
// template and its technical name. DiscoveryStatus is the item's discovery
// status. RuleStatus and RuleState describe the rule on the monitored host.
type DiscoverySource struct {
	HostID            HostID
	ItemID            ItemID
	PrototypeID       ItemPrototypeID
	RuleID            DiscoveryRuleID
	DiscoveryStatus   string
	RuleStatus        string
	RuleState         string
	ParentRuleID      DiscoveryRuleID
	ParentPrototypeID ItemPrototypeID
	TemplateID        TemplateID
	TemplateHost      string
}

// Discovered reports whether LLD created the item.
func (s DiscoverySource) Discovered() bool { return s.RuleID != "" }

// Inherited reports whether the LLD rule and prototype came from a template.
func (s DiscoverySource) Inherited() bool { return s.TemplateID != "" }

// DiscoverySource verifies the selected item's rule and prototype under one
// credential generation. For an inherited rule it verifies the direct parent
// rule, parent prototype and owning template. It does not walk ancestors.
// An invisible object returns [MetricErrorUnavailable]. Inconsistent ownership
// returns [MetricErrorInvalidData]. Either failure discards all evidence.
func (m Metrics) DiscoverySource(ctx context.Context, hostID HostID, itemID ItemID) (DiscoverySource, error) {
	if !metricIdentifier.MatchString(string(hostID)) || !metricIdentifier.MatchString(string(itemID)) {
		return DiscoverySource{}, MetricErrorInvalidQuery
	}
	if err := m.check(ctx); err != nil {
		return DiscoverySource{}, err
	}
	ctx = m.client.bindCredentials(ctx)
	item, err := m.discoveryRow(ctx, "item.get", ItemGetParams{
		HostIDs: []HostID{hostID}, ItemIDs: []ItemID{itemID}, Templated: new(false), Limit: 2,
		Output:              Fields("itemid", "hostid", "flags"),
		SelectDiscoveryData: Fields("parent_itemid", "status"),
		SelectDiscoveryRule: Fields("itemid", "hostid", "templateid", "status", "state"),
	}, decodeObservedItem)
	if err != nil {
		return DiscoverySource{}, err
	}
	if item.HostID != hostID || item.ItemID != itemID || !item.DiscoveryData.Present || !item.DiscoveryRule.Present {
		return DiscoverySource{}, MetricErrorInvalidData
	}
	out := DiscoverySource{HostID: hostID, ItemID: itemID}
	data, rule := item.DiscoveryData.Value, item.DiscoveryRule.Value
	if item.Flags == "0" && data == nil && rule == nil {
		return out, nil
	}
	if item.Flags != "4" || data == nil || rule == nil || rule.HostID != hostID ||
		!validBinaryFlag(data.Status) || !validBinaryFlag(rule.Status) || !validBinaryFlag(rule.State) ||
		!metricIdentifier.MatchString(string(rule.ItemID)) || !metricIdentifier.MatchString(string(data.ParentItemID)) ||
		uniqueIDs([]ItemID{itemID, data.ParentItemID, ItemID(rule.ItemID)}) != nil ||
		(rule.TemplateID != "0" && !metricIdentifier.MatchString(string(rule.TemplateID))) {
		return DiscoverySource{}, MetricErrorInvalidData
	}
	out.PrototypeID, out.RuleID = ItemPrototypeID(data.ParentItemID), rule.ItemID
	out.DiscoveryStatus, out.RuleStatus, out.RuleState = data.Status, rule.Status, rule.State
	if err := m.resolvePrototype(ctx, &out, rule.TemplateID); err != nil {
		return DiscoverySource{}, err
	}
	if err := m.check(ctx); err != nil {
		return DiscoverySource{}, err
	}
	return out, nil
}

func (m Metrics) resolvePrototype(ctx context.Context, out *DiscoverySource, parentRule DiscoveryRuleID) error {
	p, err := m.discoveryRow(ctx, "itemprototype.get", ItemPrototypeGetParams{
		HostIDs: []HostID{out.HostID}, ItemIDs: []ItemPrototypeID{out.PrototypeID}, DiscoveryIDs: []DiscoveryRuleID{out.RuleID}, Limit: 2,
		Output: Fields("itemid", "hostid", "templateid"), SelectDiscoveryRule: Fields("itemid", "hostid", "templateid"),
	}, decodeSourcePrototype)
	if err != nil {
		return err
	}
	if p.id != out.PrototypeID || p.host != out.HostID || p.ruleID != out.RuleID ||
		p.ruleHost != out.HostID || p.parentRule != parentRule {
		return MetricErrorInvalidData
	}
	if parentRule == "0" && p.parent == "0" {
		return nil
	}
	if parentRule == "0" || !metricIdentifier.MatchString(string(p.parent)) ||
		uniqueIDs([]ItemID{out.ItemID, ItemID(out.PrototypeID), ItemID(out.RuleID), ItemID(parentRule), ItemID(p.parent)}) != nil {
		return MetricErrorInvalidData
	}
	out.ParentRuleID, out.ParentPrototypeID = parentRule, p.parent
	return m.resolveDiscoveryTemplate(ctx, out)
}

func (m Metrics) resolveDiscoveryTemplate(ctx context.Context, out *DiscoverySource) error {
	// A discovery rule's templateid identifies another rule. Its hostid
	// identifies the template that owns it.
	rule, err := m.discoveryRow(ctx, "discoveryrule.get", DiscoveryRuleGetParams{
		ItemIDs: []DiscoveryRuleID{out.ParentRuleID}, Templated: new(true), Output: Fields("itemid", "hostid"), Limit: 2,
	}, func(raw []byte, r *DiscoveryRule) error {
		return decodeProtocolObject(raw, map[string]any{"itemid": &r.ItemID, "hostid": &r.HostID})
	})
	if err != nil {
		return err
	}
	if rule.ItemID != out.ParentRuleID || rule.HostID == out.HostID || !metricIdentifier.MatchString(string(rule.HostID)) {
		return MetricErrorInvalidData
	}
	owner := TemplateID(rule.HostID)
	p, err := m.discoveryRow(ctx, "itemprototype.get", ItemPrototypeGetParams{
		TemplateIDs: []TemplateID{owner}, ItemIDs: []ItemPrototypeID{out.ParentPrototypeID}, DiscoveryIDs: []DiscoveryRuleID{out.ParentRuleID}, Limit: 2,
		Output: Fields("itemid", "hostid"), SelectDiscoveryRule: Fields("itemid", "hostid"),
	}, decodeSourcePrototype)
	if err != nil {
		return err
	}
	if p.id != out.ParentPrototypeID || p.host != rule.HostID || p.ruleID != out.ParentRuleID || p.ruleHost != rule.HostID {
		return MetricErrorInvalidData
	}
	template, err := m.discoveryRow(ctx, "template.get", TemplateGetParams{
		TemplateIDs: []TemplateID{owner}, HostIDs: []HostID{out.HostID}, Output: Fields("templateid", "host"), Limit: 2,
	}, func(raw []byte, tmpl *Template) error {
		return decodeProtocolObject(raw, map[string]any{"templateid": &tmpl.TemplateID, "host": &tmpl.Host})
	})
	if err != nil {
		return err
	}
	if template.TemplateID != owner || strings.TrimSpace(template.Host) == "" || !validMetricText(template.Host, 512) {
		return MetricErrorInvalidData
	}
	out.TemplateID, out.TemplateHost = owner, template.Host
	return nil
}

func (m Metrics) discoveryRow[T any](ctx context.Context, method string, params any, decode func([]byte, *T) error) (*T, error) {
	rows, err := m.query(ctx, func(ctx context.Context) ([]T, error) {
		return getProjection(ctx, m.client, method, params, decode)
	})
	if err != nil {
		return nil, err
	}
	switch len(rows) {
	case 0:
		return nil, MetricErrorUnavailable
	case 1:
		return &rows[0], nil
	default:
		return nil, MetricErrorInvalidData
	}
}

type sourcePrototype struct {
	id, parent         ItemPrototypeID
	host, ruleHost     HostID
	ruleID, parentRule DiscoveryRuleID
}

func decodeSourcePrototype(raw []byte, p *sourcePrototype) error {
	var rule jsontext.Value
	if err := decodeProtocolObject(raw, map[string]any{
		"itemid": &p.id, "hostid": &p.host, "templateid": &p.parent, "discoveryRule": &rule,
	}); err != nil {
		return err
	}
	if rule == nil || isEmptyArray(rule) {
		return MetricErrorInvalidData
	}
	return decodeProtocolObject(rule, map[string]any{
		"itemid": &p.ruleID, "hostid": &p.ruleHost, "templateid": &p.parentRule,
	})
}
