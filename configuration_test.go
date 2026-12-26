package zabbix

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestConfigurationImportRules(t *testing.T) {
	t.Parallel()
	p := ConfigurationImportParams{
		Format: "json", Source: "opaque-source",
		Rules: ConfigurationImportRules{
			Items:           &ImportSyncRule{UpdateExisting: new(true), DeleteMissing: new(false)},
			Hosts:           &ImportRule{CreateMissing: new(true)},
			TemplateLinkage: &ImportLinkRule{DeleteMissing: new(false)},
		},
	}
	const body = `{"format":"json","source":"opaque-source","rules":{"items":{"updateExisting":true,"deleteMissing":false},"hosts":{"createMissing":true},"templateLinkage":{"deleteMissing":false}}}`
	for _, value := range []string{"true", "false", "null", `"true"`, `{}`} {
		c := queryFixtureClient(t, "configuration.import", body, value)
		if err := c.Configuration().Import(t.Context(), p); (err == nil) != (value == "true") {
			t.Errorf("import result %s, error %v", value, err)
		}
	}
	for _, value := range []string{`[]`, `{"hosts":{"added":[{"extension":9007199254740993}]}}`} {
		c := queryFixtureClient(t, "configuration.importcompare", body, value)
		raw, err := c.Configuration().ImportCompare(t.Context(), p)
		if err != nil || string(raw) != value {
			t.Fatalf("compare returned %s, %v", raw, err)
		}
	}
	c := queryFixtureClient(t, "configuration.importcompare", body, "true")
	raw, err := c.Configuration().ImportCompare(t.Context(), p)
	if raw != nil {
		t.Fatal("unexpected result published")
	}
	assertQueryError(t, err, "configuration.importcompare", ErrorKindProtocol)
}

func TestDynamicConfiguration(t *testing.T) {
	t.Parallel()
	const extension = `{"sequence":9007199254740993}`
	c := queryFixtureClient(t, "module.update", `[{"moduleid":"42","config":`+extension+`}]`, `{"moduleids":["42"]}`)
	if _, err := c.Module().Update(t.Context(), ModuleUpdateParams{ModuleID: "42", Config: json.RawMessage(extension)}); err != nil {
		t.Fatal(err)
	}
	c = queryFixtureClient(t, "module.get", `{}`, `[{"moduleid":"42","config":`+extension+`}]`)
	modules, err := c.Module().Get(t.Context(), ModuleGetParams{})
	if err != nil || len(modules) != 1 || string(modules[0].Config) != extension {
		t.Fatalf("configuration precision lost: %v", err)
	}
}

func TestDirectoryTest(t *testing.T) {
	t.Parallel()
	const body = `{"userdirectoryid":"5","test_username":"operator","test_password":"fixture-only"}`
	p := UserDirectoryTestParams{UserDirectoryID: new(UserDirectoryID("5")), TestUsername: "operator", TestPassword: "fixture-only"}
	const result = `{"username":"operator","extension":9007199254740993}`
	c := queryFixtureClient(t, "userdirectory.test", body, result)
	raw, err := c.UserDirectory().Test(t.Context(), p)
	if err != nil || string(raw) != result {
		t.Fatal("unexpected provisioning result", err)
	}
	c = queryFixtureClient(t, "userdirectory.test", body, `{"username":""}`)
	raw, err = c.UserDirectory().Test(t.Context(), p)
	if raw != nil || err == nil || strings.Contains(err.Error(), p.TestPassword) {
		t.Fatal("invalid directory result or secret disclosure")
	}
	assertQueryError(t, err, "userdirectory.test", ErrorKindProtocol)
	p.TestUsername = ""
	_, err = c.UserDirectory().Test(t.Context(), p)
	if _, ok := errors.AsType[ValidationError](err); !ok || strings.Contains(err.Error(), p.TestPassword) {
		t.Fatal("unsafe validation error")
	}
}
