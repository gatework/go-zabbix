package zabbix

import (
	"errors"
	"testing"
)

func TestUserGroupAccess(t *testing.T) {
	t.Parallel()
	const response = `{"usrgrpids":["7"]}`
	client := versionedQueryFixture(t, Version80, "usergroup.update",
		`[{"usrgrpid":"7","proxy_mode":0,"proxies":[{"proxyid":"9007199254740993"}],"proxy_groups":[],"apm_filters":[{"key":"service.name","signal_type":0}]}]`, response)
	_, err := client.UserGroup().Update(t.Context(), UserGroupUpdateParams{
		UsrGrpID: "7", ProxyMode: new(0), Proxies: []ProxyRef{{ProxyID: "9007199254740993"}},
		ProxyGroups: []ProxyGroupRef{}, APMFilters: []APMFilterInput{{Key: new("service.name"), SignalType: new(0)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.UserGroup().Update(t.Context(), UserGroupUpdateParams{UsrGrpID: "7", Proxies: []ProxyRef{{ProxyID: "bad"}}})
	assertQueryError(t, err, "usergroup.update", ErrorKindInvalidParams)
	client = queryFixtureClient(t, "usergroup.update", `[{"usrgrpid":"7","hostgroup_rights":[]}]`, response)
	_, err = client.UserGroup().Update(t.Context(), UserGroupUpdateParams{UsrGrpID: "7", HostGroupRights: []UserGroupRightInput[HostGroupID]{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.UserGroup().Update(t.Context(), UserGroupUpdateParams{UsrGrpID: "7", Proxies: []ProxyRef{}})
	if !errors.Is(err, ErrUnsupportedParameter) {
		t.Fatalf("missing version guard, got %v", err)
	}
}

func TestInvalidAccessWrites(t *testing.T) {
	t.Parallel()
	for _, p := range []writeParams{
		UserGroupCreateParams{Name: "new", ProxyGroups: []ProxyGroupRef{{ProxyGroupID: "-1"}}},
		UserGroupUpdateParams{UsrGrpID: "42", Proxies: []ProxyRef{{ProxyID: "1"}, {ProxyID: "01"}}},
		UserGroupUpdateParams{UsrGrpID: "42", ProxyMode: new(2)},
		UserGroupUpdateParams{UsrGrpID: "42", HostGroupRights: []UserGroupRightInput[HostGroupID]{{ID: "3", Permission: 1}}},
		UserGroupCreateParams{Name: "new", MFAStatus: new(0), MFAID: new(MFAID("3"))},
		UserGroupCreateParams{Name: "new", APMFilters: []APMFilterInput{{}}},
		UserGroupCreateParams{Name: "new", APMFilters: []APMFilterInput{{Key: new("k"), SignalType: new(3)}}},
		UserGroupTagInput{GroupID: "2", Value: new("missing tag")},
		UserMediaInput{MediaTypeID: "1", SendTo: RecipientList(nil)},
		UserMediaInput{MediaTypeID: "1", SendTo: Recipient("user"), Severity: new(64)},
		UserUpdateParams{UserID: "42", RoleID: new(RoleID("invalid"))},
		UserCreateParams{Username: "operator", Autologin: new(2)},
		TokenCreateParams{Name: "token", UserID: new(UserID("0"))},
		TokenUpdateParams{TokenID: "1", Status: new(2)},
		RoleRulesInput{DevicesActions: []RoleActionInput{{Name: "a", Status: new(2)}}},
		RoleRulesInput{API: []string{"user.login", "user.login"}},
		RoleUpdateParams{RoleID: "1", Type: new(4)},
		MFACreateParams{Name: "TOTP", Type: new(1), HashFunction: new(1)},
		MFACreateParams{Name: "Duo", Type: new(2), ClientSecret: new("sensitive")},
		MFAUpdateParams{MFAID: "1", Type: new(1), CodeLength: new(7)},
		UserDirectoryCreateParams{IDPType: 3},
		ScriptCreateParams{Name: "demo", Type: 6, Scope: 1},
		ScriptUpdateParams{ScriptID: "10", UsrGrpID: new(UserGroupID("-1"))},
		ScriptUpdateParams{ScriptID: "10", HostAccess: new(1)},
		ScriptUpdateParams{ScriptID: "10", Type: new(5), Parameters: []ScriptParameterInput{{Name: "tag"}}},
		UserDirectoryUpdateParams{UserDirectoryID: "4", ProvisionStatus: new(2)},
	} {
		if _, ok := errors.AsType[ValidationError](p.validate()); !ok {
			t.Errorf("%T accepted invalid access", p)
		}
	}
}

func TestValidAccessUpdates(t *testing.T) {
	t.Parallel()
	for _, p := range []writeParams{
		UserGroupCreateParams{Name: "ops", MFAID: new(MFAID("0")), UserDirectoryID: new(UserDirectoryID("0")), HostGroupRights: []UserGroupRightInput[HostGroupID]{{ID: "3", Permission: 0}}},
		UserUpdateParams{UserID: "3", Medias: []UserMediaInput{{MediaTypeID: "4", SendTo: RecipientList([]string{}), Severity: new(0)}}},
		RoleUpdateParams{RoleID: "2", Rules: &RoleRulesInput{ServicesWriteTag: &ServiceAccessTagInput{}, ServicesReadList: []ServiceRef{}, API: []string{}}},
		MFACreateParams{Name: "TOTP", Type: new(1), HashFunction: new(3), CodeLength: new(8)},
		MFACreateParams{Name: "Duo", Type: new(2), APIHostname: new("example.invalid"), ClientID: new("app"), ClientSecret: new("redacted")},
		MFAUpdateParams{MFAID: "2", Name: new("new")},
		ScriptUpdateParams{ScriptID: "10", UsrGrpID: new(UserGroupID("0")), GroupID: new(HostGroupID("0"))},
		ScriptUpdateParams{ScriptID: "10", Type: new(5), Parameters: []ScriptParameterInput{{Name: "tag", Value: new("")}}},
		UserDirectoryUpdateParams{UserDirectoryID: "5", ProvisionGroups: []ProvisioningGroupInput{}},
	} {
		if err := p.validate(); err != nil {
			t.Errorf("%T: %v", p, err)
		}
	}
}
