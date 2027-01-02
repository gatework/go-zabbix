//go:build integration

package zabbix

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// A newly exposed selector must be accepted by the actual server and its
// response must decode. Keep the existing populated relation tests as well.
func TestIntegrationSelectors(t *testing.T) {
	c, ctx := loginClient(t)
	typ := reflect.TypeOf(c)
	for i := range typ.NumMethod() {
		fn := typ.Method(i)
		if fn.Type.NumIn() != 1 || fn.Type.NumOut() != 1 || !strings.HasSuffix(fn.Type.Out(0).Name(), "API") {
			continue
		}
		method := strings.ToLower(fn.Name) + ".get"
		if !c.Version().Supports(method) || len(querySelectors[method]) == 0 {
			continue
		}
		get := reflect.ValueOf(c).Method(i).Call(nil)[0].MethodByName("Get")
		if !get.IsValid() || get.Type().NumIn() != 2 {
			t.Fatalf("missing typed get for %s", method)
		}
		t.Run(method, func(t *testing.T) {
			p := reflect.New(get.Type().In(1)).Elem()
			for j := range p.NumField() {
				key, _, _ := strings.Cut(p.Type().Field(j).Tag.Get("json"), ",")
				if method == "hostdashboard.get" && key == "hostids" {
					p.Field(j).Set(reflect.ValueOf([]HostID{"10084"}))
				}
				if key == "limit" {
					p.Field(j).SetInt(3)
				}
				if _, ok := querySelectors[method][key]; !ok {
					continue
				}
				if c.Version() == Version74 && slices.Contains(addedArguments[method], key) {
					continue
				}
				p.Field(j).Set(reflect.ValueOf(Extend()))
			}
			result := get.Call([]reflect.Value{reflect.ValueOf(ctx), p})
			if err, ok := reflect.TypeAssert[error](result[1]); ok {
				if mismatch, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
					t.Fatalf("wrong field %s.%s: %s for %s", mismatch.Struct, mismatch.Field, mismatch.Value, mismatch.Type)
				}
				integrationCheck(t, err)
			}
			if result[0].IsNil() {
				t.Fatal("nil list")
			}
		})
	}
}

func TestIntegrationNewNamespaces(t *testing.T) {
	c, ctx := loginClient(t)
	discovered, err := Dial(ctx, *zbxURL)
	integrationCheck(t, err)
	defer discovered.CloseIdleConnections()
	if discovered.Version() != c.Version() {
		t.Fatal("version mismatch")
	}
	session, err := c.User().CheckAuthentication(ctx, UserCheckAuthenticationParams{SessionID: c.credentials.token, Extend: new(false)})
	integrationCheck(t, err)
	if session.Username != *zbxUser {
		t.Fatal("session user mismatch")
	}
	hostID, name, groupID := integrationHost(ctx, t, c)
	_, err = c.HostGroup().Propagate(ctx, HostGroupPropagateParams{Groups: []HostGroupRef{{GroupID: groupID}}, Permissions: new(true)})
	integrationCheck(t, err)
	dashboards, err := c.HostDashboard().Get(ctx, HostDashboardGetParams{HostIDs: []HostID{hostID}, SelectPages: Extend()})
	integrationCheck(t, err)
	if dashboards == nil {
		t.Fatal("missing dashboard list")
	}
	created, err := c.HTTPTest().Create(ctx, HTTPTestCreateParams{
		HostID: hostID, Name: name, Status: new(1),
		Steps: []HTTPTestStepInput{{Name: new("health"), No: new(1), URL: new("https://example.invalid/")}},
	})
	testID := integrationID(t, created, err)
	integrationDelete(ctx, t, c.HTTPTest().Delete, testID)
	_, err = c.HTTPTest().Update(ctx, HTTPTestUpdateParams{HTTPTestID: testID, Name: new(name + "-updated")})
	integrationCheck(t, err)
	scenarios, err := c.HTTPTest().Get(ctx, HTTPTestGetParams{HTTPTestIDs: []HTTPTestID{testID}, SelectSteps: Extend()})
	integrationCheck(t, err)
	if len(scenarios) != 1 || scenarios[0].Name != name+"-updated" || len(scenarios[0].Steps.Items) != 1 || scenarios[0].Steps.Items[0].Name != "health" {
		t.Fatal("web scenario not persisted")
	}
	overrides := []LLDOverrideInput{{
		Name: new("discover routers"), Step: new(1), Stop: new(0),
		Filter:     &DiscoveryFilterInput{EvalType: 2, Conditions: []DiscoveryConditionInput{{Macro: "{#NAME}", Operator: new(8), Value: new("^router")}}},
		Operations: []LLDOperationInput{{Operationobject: new(0), Operator: new(2), Value: new("Router"), Opstatus: &LLDStatusInput{Status: new(0)}}},
	}}
	checkOverrides := func(got []LLDOverride) {
		t.Helper()
		if len(got) != 1 || got[0].Name != "discover routers" || got[0].Filter == nil || len(got[0].Filter.Conditions) != 1 ||
			got[0].Filter.Conditions[0].Macro != "{#NAME}" || len(got[0].Operations) != 1 ||
			got[0].Operations[0].Opstatus == nil || got[0].Operations[0].Opstatus.Status != "0" {
			t.Fatal("discovery overrides not persisted")
		}
	}
	discoveryRuleReceipt, err := c.DiscoveryRule().Create(ctx, DiscoveryRuleCreateParams{HostID: hostID, Name: name, Key: "sdk.lld", Type: 2, Overrides: overrides})
	ruleID := integrationID(t, discoveryRuleReceipt, err)
	integrationDelete(ctx, t, c.DiscoveryRule().Delete, ruleID)
	rules, err := c.DiscoveryRule().GetMap(ctx, DiscoveryRuleGetParams{ItemIDs: []DiscoveryRuleID{ruleID}, SelectOverrides: Extend()})
	integrationCheck(t, err)
	checkOverrides(rules[ruleID].LLDRuleOverrides)
	discoveryRulePrototypeReceipt, err := c.DiscoveryRulePrototype().Create(ctx, DiscoveryRulePrototypeCreateParams{HostID: hostID, RuleID: ruleID, Name: name, Key: "sdk.lld[{#NAME}]", Type: 23, Discover: new(1), Overrides: overrides})
	prototypeID := integrationID(t, discoveryRulePrototypeReceipt, err)
	integrationDelete(ctx, t, c.DiscoveryRulePrototype().Delete, prototypeID)
	_, err = c.DiscoveryRulePrototype().Update(ctx, DiscoveryRulePrototypeUpdateParams{ItemID: prototypeID, Discover: new(0), Name: new(name + "-updated")})
	integrationCheck(t, err)
	prototypes, err := c.DiscoveryRulePrototype().Get(ctx, DiscoveryRulePrototypeGetParams{SelectOverrides: Extend(), ItemIDs: []DiscoveryRulePrototypeID{prototypeID}})
	integrationCheck(t, err)
	if len(prototypes) != 1 || prototypes[0].Discover != "0" || prototypes[0].Name != name+"-updated" {
		t.Fatal("discovery rule prototype not persisted")
	}
	checkOverrides(prototypes[0].LLDRuleOverrides)
}

func TestIntegrationCEP(t *testing.T) {
	if Version(*zbxVersion) != Version80 {
		t.Skip("requires 8.0")
	}
	c, ctx := loginClient(t)
	name := fmt.Sprintf("sdk-cep-%d", time.Now().UnixNano())
	ids, err := c.CEPRule().Create(ctx, CEPRuleCreateParams{
		Name: name, WindowType: new(CEPWindowTypeCauseSymptom), Stop: new(1), SortOrder: new(0), Status: new(1),
		Filter: &CEPFilterInput{EvalType: new(0), Conditions: []CEPConditionInput{{Type: new(3), Operator: new(2), EventName: new(name)}}},
		Window: &CEPWindowInput{Duration: new("1d"), GroupByHost: new(1)}, Operations: []CEPOperationInput{},
	})
	id := integrationID(t, ids, err)
	integrationDelete(ctx, t, c.CEPRule().Delete, id)
	_, err = c.CEPRule().Update(ctx, CEPRuleUpdateParams{CEPRuleID: id, Description: new("fixture")})
	integrationCheck(t, err)
	rows, err := c.CEPRule().Get(ctx, CEPRuleGetParams{CEPRuleIDs: []CEPRuleID{id}, SelectFilter: Extend(), SelectWindow: Extend(), SelectOperations: Extend()})
	integrationCheck(t, err)
	if len(rows) != 1 || rows[0].Description != "fixture" || rows[0].Window == nil || rows[0].Filter == nil {
		t.Fatal("CEP rule not persisted")
	}
	_, err = c.CEPRule().ResetTimeWindows(ctx, id)
	integrationCheck(t, err)
	devices, err := c.Device().Get(ctx, DeviceGetParams{Limit: 1})
	integrationCheck(t, err)
	if devices == nil {
		t.Fatal("missing device list")
	}
}

func TestIntegrationHostMassMembership(t *testing.T) {
	c, ctx := loginClient(t)
	hostID, name, _ := integrationHost(ctx, t, c)
	receipt, err := c.HostGroup().Create(ctx, HostGroupCreateParams{Name: name + "-extra"})
	groupID := integrationID(t, receipt, err)
	integrationDelete(ctx, t, c.HostGroup().Delete, groupID)
	groups := []HostGroupRef{{GroupID: groupID}}
	hosts := []HostRef{{HostID: hostID}}
	query := HostGroupCountParams{HostIDs: []HostID{hostID}, GroupIDs: []HostGroupID{groupID}}
	verify := func(want uint64, err error) {
		t.Helper()
		integrationCheck(t, err)
		count, err := c.HostGroup().Count(ctx, query)
		integrationCheck(t, err)
		if count != want {
			t.Fatalf("host memberships %d want %d", count, want)
		}
	}
	_, err = c.Host().MassAdd(ctx, HostMassAddParams{Hosts: hosts, Groups: groups})
	verify(1, err)
	_, err = c.HostGroup().MassRemove(ctx, HostGroupMassRemoveParams{HostIDs: query.HostIDs, GroupIDs: query.GroupIDs})
	verify(0, err)
	_, err = c.HostGroup().MassAdd(ctx, HostGroupMassAddParams{Hosts: hosts, Groups: groups})
	verify(1, err)
	_, err = c.Host().MassRemove(ctx, HostMassRemoveParams{HostIDs: query.HostIDs, GroupIDs: query.GroupIDs})
	verify(0, err)
	if c.Version() == Version74 {
		_, err = c.HostGroup().MassUpdate(ctx, HostGroupMassUpdateParams{Hosts: hosts, Groups: groups})
		verify(1, err)
		_, err = c.Host().MassUpdate(ctx, HostMassUpdateParams{Hosts: hosts, Description: new("changed")})
		verify(1, err)
		rows, err := c.Host().Get(ctx, HostGetParams{HostIDs: query.HostIDs, Output: Fields("description")})
		integrationCheck(t, err)
		if len(rows) != 1 || rows[0].Description != "changed" {
			t.Fatal("massupdate lost description")
		}
	}
}

func TestIntegrationTemplateMassMembership(t *testing.T) {
	c, ctx := loginClient(t)
	name := fmt.Sprintf("sdk-groups-%d", time.Now().UnixNano())
	receipt, err := c.TemplateGroup().Create(ctx, TemplateGroupCreateParams{Name: name})
	baseID := integrationID(t, receipt, err)
	integrationDelete(ctx, t, c.TemplateGroup().Delete, baseID)
	templateGroupReceipt, err := c.TemplateGroup().Create(ctx, TemplateGroupCreateParams{Name: name + "-extra"})
	groupID := integrationID(t, templateGroupReceipt, err)
	integrationDelete(ctx, t, c.TemplateGroup().Delete, groupID)
	base := []TemplateGroupRef{{GroupID: baseID}}
	templateReceipt, err := c.Template().Create(ctx, TemplateCreateParams{Host: name, Groups: base})
	templateID := integrationID(t, templateReceipt, err)
	integrationDelete(ctx, t, c.Template().Delete, templateID)
	groups := []TemplateGroupRef{{GroupID: groupID}}
	templates := []TemplateRef{{TemplateID: templateID}}
	query := TemplateGroupCountParams{TemplateIDs: []TemplateID{templateID}, GroupIDs: []TemplateGroupID{groupID}}
	verify := func(want uint64, err error) {
		t.Helper()
		integrationCheck(t, err)
		count, err := c.TemplateGroup().Count(ctx, query)
		integrationCheck(t, err)
		if count != want {
			t.Fatalf("template memberships %d want %d", count, want)
		}
	}
	_, err = c.TemplateGroup().Propagate(ctx, TemplateGroupPropagateParams{Groups: groups, Permissions: new(true)})
	verify(0, err)
	_, err = c.Template().MassAdd(ctx, TemplateMassAddParams{Templates: templates, Groups: groups})
	verify(1, err)
	_, err = c.TemplateGroup().MassRemove(ctx, TemplateGroupMassRemoveParams{TemplateIDs: query.TemplateIDs, GroupIDs: query.GroupIDs})
	verify(0, err)
	_, err = c.TemplateGroup().MassAdd(ctx, TemplateGroupMassAddParams{Templates: templates, Groups: groups})
	verify(1, err)
	_, err = c.Template().MassRemove(ctx, TemplateMassRemoveParams{TemplateIDs: query.TemplateIDs, GroupIDs: query.GroupIDs})
	verify(0, err)
	if c.Version() == Version74 {
		_, err = c.TemplateGroup().MassUpdate(ctx, TemplateGroupMassUpdateParams{Templates: templates, Groups: groups})
		verify(1, err)
		_, err = c.Template().MassUpdate(ctx, TemplateMassUpdateParams{Templates: templates, Groups: base})
		verify(0, err)
	}
}

func TestIntegrationServerInfo(t *testing.T) {
	if Version(*zbxVersion) != Version80 {
		t.Skip("requires 8.0")
	}
	c, ctx := loginClient(t)
	settings, err := c.Settings().GetFields(ctx, Fields("serverid"))
	integrationCheck(t, err)
	id := settings.ServerID
	empty, err := c.ServerInfo().Get(ctx, ServerInfoGetParams{ServerID: id, Output: Fields()})
	integrationCheck(t, err)
	if *empty != (ServerInfo{}) {
		t.Fatal("unexpected heartbeat fields")
	}
	info, err := c.ServerInfo().Get(ctx, ServerInfoGetParams{ServerID: id})
	integrationCheck(t, err)
	if len(id) != 36 || info.ServerID != id || info.LastAccess <= 0 {
		t.Fatal("incorrect server information")
	}
}

func TestIntegrationJSONHistory(t *testing.T) {
	if Version(*zbxVersion) != Version80 {
		t.Skip("requires 8.0")
	}
	c, ctx := loginClient(t)
	hostID, _, _ := integrationHost(ctx, t, c)
	receipt, err := c.Item().Create(ctx, ItemCreateParams{
		HostID: hostID, Name: "SDK JSON", Key: "sdk.json", Type: 2, TrapperHosts: new(fixtureSources), ValueType: ItemValueTypeJSON,
	})
	itemID := integrationID(t, receipt, err)
	const value = `{"sample":"edge","count":42}`
	encoded, err := json.Marshal(value)
	integrationCheck(t, err)
	poll, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	p := HistoryGetParams{ItemIDs: []ItemID{itemID}, History: new(ItemValueTypeJSON), MaxValueSize: new(FullHistoryValue), Limit: 1}
	accepted := false
	for {
		if !accepted {
			results, err := c.History().Push(poll, HistoryPushParams{Target: ByItemID(itemID), Value: encoded})
			integrationCheck(t, err)
			accepted = results[0].Error == ""
		}
		if accepted {
			rows, err := c.History().Get(poll, p)
			integrationCheck(t, err)
			if len(rows) == 1 {
				var sample struct {
					Sample string
					Count  int
				}
				integrationCheck(t, json.Unmarshal([]byte(rows[0].Value), &sample))
				if rows[0].ItemID != itemID || sample.Sample != "edge" || sample.Count != 42 {
					t.Fatal("JSON history changed")
				}
				break
			}
		}
		select {
		case <-poll.Done():
			t.Fatalf("JSON history not visible, accepted=%v", accepted)
		case <-time.After(time.Second):
		}
	}
	p.MaxValueSize = new(HistoryValueSize(8))
	short, err := c.History().Get(ctx, p)
	integrationCheck(t, err)
	if len(short) != 1 || len(short[0].Value) > 8 {
		t.Fatal("history byte cap ignored")
	}
	_, err = c.History().Clear(ctx, itemID)
	integrationCheck(t, err)
	remaining, err := c.History().Get(ctx, p)
	integrationCheck(t, err)
	if len(remaining) != 0 {
		t.Fatal("history was not cleared")
	}
}
