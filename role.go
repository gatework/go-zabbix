package zabbix

import (
	"context"
	"encoding/json"
)

// RoleAPI wraps the "role" API namespace.
type RoleAPI struct{ client *Client }

// Role returns the role service.
func (c *Client) Role() RoleAPI { return RoleAPI{c} }

// Role object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type Role struct {
	Users []User `json:"users,omitzero"`

	RoleID   RoleID `json:"roleid,omitempty"`
	Name     string `json:"name,omitempty"`
	Type     string `json:"type,omitempty"`
	ReadOnly string `json:"readonly,omitempty"`

	Rules SelectedObject[RoleRules] `json:"rules,omitzero"`
}

// RoleRules contains the permissions returned by selectRules.
type RoleRules struct {
	ProfileRedirectEnforce      string           `json:"profile.redirect.enforce,omitempty"`
	ProfileRedirectURL          string           `json:"profile.redirect.url,omitempty"`
	DevicesAccess               string           `json:"devices.access,omitempty"`
	DevicesActions              []RoleRuleStatus `json:"devices.actions,omitzero"`
	DevicesActionsDefaultAccess string           `json:"devices.actions.default_access,omitempty"`

	UI                   []RoleRuleStatus   `json:"ui,omitzero"`
	UIDefaultAccess      string             `json:"ui.default_access,omitempty"`
	ServicesReadMode     string             `json:"services.read.mode,omitempty"`
	ServicesReadList     []Service          `json:"services.read.list,omitempty"`
	ServicesReadTag      *ServiceAccessTag  `json:"services.read.tag,omitempty"`
	ServicesWriteMode    string             `json:"services.write.mode,omitempty"`
	ServicesWriteList    []Service          `json:"services.write.list,omitempty"`
	ServicesWriteTag     *ServiceAccessTag  `json:"services.write.tag,omitempty"`
	Modules              []RoleModuleStatus `json:"modules,omitzero"`
	ModulesDefaultAccess string             `json:"modules.default_access,omitempty"`
	APIAccess            string             `json:"api.access,omitempty"`
	APIMode              string             `json:"api.mode,omitempty"`
	API                  []string           `json:"api,omitzero"`
	Actions              []RoleRuleStatus   `json:"actions,omitzero"`
	ActionsDefaultAccess string             `json:"actions.default_access,omitempty"`
}

// ServiceAccessTag is a tag condition granting a role access to services.
// Empty Tag and Value fields mean there is no tag-based access condition.
type ServiceAccessTag struct {
	Tag   string `json:"tag"`
	Value string `json:"value"`
}

// RoleRuleStatus controls one UI element or action.
type RoleRuleStatus struct {
	Name   string `json:"name,omitempty"`
	Status string `json:"status,omitempty"`
}

// RoleModuleStatus controls access to one module.
type RoleModuleStatus struct {
	// PHP array keys can produce numeric module IDs even though IDs in stored
	// rules are strings. Number preserves both forms without float conversion.
	ModuleID json.Number `json:"moduleid,omitempty"`
	Status   string      `json:"status,omitempty"`
}

// RoleGetParams are the parameters for role.get.
// RoleGetParams queries the list form of role.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type RoleGetParams struct {
	SelectUsers Selection `json:"selectUsers,omitzero"`
	Current     *bool     `json:"current,omitempty"`

	Output                 Selection `json:"output,omitzero"`
	Filter                 Filter    `json:"filter,omitzero"`
	Search                 Search    `json:"search,omitzero"`
	SearchByAny            bool      `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool      `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool      `json:"startSearch,omitempty"`
	ExcludeSearch          bool      `json:"excludeSearch,omitempty"`
	SortField              []string  `json:"sortfield,omitzero"`
	SortOrder              []string  `json:"sortorder,omitzero"`
	Limit                  int       `json:"limit,omitempty"`
	Editable               bool      `json:"editable,omitempty"`
	RoleIDs                []RoleID  `json:"roleids,omitzero"`
	SelectRules            Selection `json:"selectRules,omitzero"`
}

// Get retrieves roles matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/get
func (s RoleAPI) Get(ctx context.Context, params RoleGetParams) ([]Role, error) {
	return getList[Role](ctx, s.client, "role.get", params)
}

// Count returns the number of objects matching params.
func (s RoleAPI) Count(ctx context.Context, params RoleCountParams) (uint64, error) {
	return getCount(ctx, s.client, "role.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s RoleAPI) GetMap(ctx context.Context, params RoleGetParams) (map[RoleID]Role, error) {
	return getMap[RoleID, Role](ctx, s.client, "role.get", "roleid", params)
}

// Create creates roles and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/create
func (s RoleAPI) Create(ctx context.Context, items ...RoleCreateParams) (IDReceipt[RoleID], error) {
	return mutateIDs[RoleID](ctx, s.client, "role.create", "roleids", items)
}

// Update updates roles and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/update
func (s RoleAPI) Update(ctx context.Context, items ...RoleUpdateParams) (IDReceipt[RoleID], error) {
	return updateIDs[RoleID](ctx, s.client, "role.update", "roleids", items)
}

// Delete deletes roles by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/delete
func (s RoleAPI) Delete(ctx context.Context, ids ...RoleID) (IDReceipt[RoleID], error) {
	return deleteIDs(ctx, s.client, "role.delete", "roleids", ids)
}
