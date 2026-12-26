package zabbix

import (
	"errors"
	"testing"
)

func TestIdentityAndNotificationContracts(t *testing.T) {
	t.Parallel()
	for _, version := range []Version{Version74, Version80} {
		client := versionedQueryFixture(t, version, "userdirectory.create", `[{
			"idp_type":1,"name":"LDAP","host":"example.invalid","port":389,"search_attribute":"uid","base_dn":"dc=example",
			"provision_status":1,"provision_groups":[{"name":"operators","roleid":"1","user_groups":[{"usrgrpid":"4"}]}],
			"provision_media":[{"name":"work","mediatypeid":"3","attribute":"mail","severity":0}]
		}]`, `{"userdirectoryids":["7"]}`)
		_, err := client.UserDirectory().Create(t.Context(), UserDirectoryCreateParams{
			IDPType: 1, Name: new("LDAP"), Host: new("example.invalid"), Port: new(389), SearchAttribute: new("uid"), BaseDN: new("dc=example"),
			ProvisionStatus: new(1), ProvisionGroups: []ProvisioningGroupInput{{Name: "operators", RoleID: "1", UserGroups: []UserGroupRef{{UsrGrpID: "4"}}}},
			ProvisionMedia: []ProvisioningMediaInput{{Name: "work", MediaTypeID: "3", Attribute: "mail", Severity: new(0)}},
		})
		if err != nil {
			t.Fatal(err)
		}
		client = versionedQueryFixture(t, version, "user.update", `[{"userid":"2","medias":[
			{"mediatypeid":"3","sendto":["mail@example.invalid"],"severity":0},
			{"mediatypeid":"4","sendto":"oncall","active":0}
		]}]`, `{"userids":["2"]}`)
		_, err = client.User().Update(t.Context(), UserUpdateParams{UserID: "2", Medias: []UserMediaInput{
			{MediaTypeID: "3", SendTo: RecipientList([]string{"mail@example.invalid"}), Severity: new(0)},
			{MediaTypeID: "4", SendTo: Recipient("oncall"), Active: new(0)},
		}})
		if err != nil {
			t.Fatal(err)
		}
		client = versionedQueryFixture(t, version, "script.update", `[{"scriptid":"1","parameters":[{"name":"tag","value":""}]}]`, `{"scriptids":["1"]}`)
		_, err = client.Script().Update(t.Context(), ScriptUpdateParams{ScriptID: "1", Parameters: []ScriptParameterInput{{Name: "tag", Value: new("")}}})
		if err != nil {
			t.Fatal(err)
		}
		client = versionedQueryFixture(t, version, "connector.update", `[{"connectorid":"9","tags":[],"max_records":0}]`, `{"connectorids":["9"]}`)
		_, err = client.Connector().Update(t.Context(), ConnectorUpdateParams{ConnectorID: "9", Tags: []ConnectorTagInput{}, MaxRecords: new(0)})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestPresentationContracts(t *testing.T) {
	t.Parallel()
	for _, version := range []Version{Version74, Version80} {
		client := versionedQueryFixture(t, version, "iconmap.create", `[{
			"name":"Servers","default_iconid":"2","mappings":[{"inventory_link":1,"expression":"Linux","iconid":"3"}]
		}]`, `{"iconmapids":["5"]}`)
		_, err := client.IconMap().Create(t.Context(), IconMapCreateParams{Name: "Servers", DefaultIconID: "2", Mappings: []IconMappingInput{{InventoryLink: 1, Expression: "Linux", IconID: "3"}}})
		if err != nil {
			t.Fatal(err)
		}
		client = versionedQueryFixture(t, version, "map.update", `[{"sysmapid":"1",
			"links":[{"selementid1":"2","selementid2":"3","indicator_type":2,"itemid":"5","thresholds":[{"threshold":"5K"}]}],
			"users":[{"userid":"7","permission":2}],"userGroups":[{"usrgrpid":"4","permission":3}]
		}]`, `{"sysmapids":["1"]}`)
		_, err = client.Map().Update(t.Context(), MapUpdateParams{SysmapID: "1",
			Links: []MapLinkInput{{SelementID1: "2", SelementID2: "3", IndicatorType: new(2), ItemID: new(ItemID("5")), Thresholds: []MapLinkIndicatorInput{{Threshold: new("5K")}}}},
			Users: []MapUserInput{{UserID: "7", Permission: PermissionRead}}, UserGroups: []MapUserGroupInput{{UsrGrpID: "4", Permission: PermissionReadWrite}},
		})
		if err != nil {
			t.Fatal(err)
		}
		client = versionedQueryFixture(t, version, "dashboard.create", `[{
			"name":"Ops","pages":[{"display_period":0,"widgets":[{"type":"clock","x":71,"width":1}]}],
			"userGroups":[{"usrgrpid":"4","permission":2}]}]`, `{"dashboardids":["3"]}`)
		_, err = client.Dashboard().Create(t.Context(), DashboardCreateParams{Name: "Ops", Pages: []DashboardPageInput{{DisplayPeriod: new(0),
			Widgets: []DashboardWidgetInput{{Type: "clock", X: new(71), Width: new(1)}}}}, UserGroups: []DashboardUserGroupInput{{UsrGrpID: "4", Permission: PermissionRead}}})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestRegexpDescriptionVersion(t *testing.T) {
	t.Parallel()
	params := RegexpUpdateParams{RegexpID: "4", Description: new(""), Expressions: []RegexpExpressionInput{{Expression: "one,two", ExpressionType: 1, ExpDelimiter: new(","), CaseSensitive: new(0)}}}
	client := versionedQueryFixture(t, Version80, "regexp.update", `[{"regexpid":"4","description":"",
		"expressions":[{"expression":"one,two","expression_type":1,"exp_delimiter":",","case_sensitive":0}]}]`, `{"regexpids":["4"]}`)
	if _, err := client.Regexp().Update(t.Context(), params); err != nil {
		t.Fatal(err)
	}
	client, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	if _, err := client.Regexp().Update(t.Context(), params); !errors.Is(err, ErrUnsupportedParameter) || len(*requests) != 0 {
		t.Fatalf("7.4 description guard: %v", err)
	}
}
