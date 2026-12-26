package zabbix

import "context"

// UserGroupAPI wraps the "usergroup" API namespace.
type UserGroupAPI struct{ client *Client }

// UserGroup returns the usergroup service.
func (c *Client) UserGroup() UserGroupAPI { return UserGroupAPI{c} }

// UserGroup object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/object
type UserGroup struct {
	ProxyMode      string       `json:"proxy_mode,omitempty"`
	ProxyGroupMode string       `json:"proxy_group_mode,omitempty"`
	Proxies        []Proxy      `json:"proxies,omitzero"`
	ProxyGroups    []ProxyGroup `json:"proxy_groups,omitzero"`
	APMFilters     []APMFilter  `json:"apm_filters,omitzero"`

	UsrGrpID        UserGroupID     `json:"usrgrpid,omitempty"`
	Name            string          `json:"name,omitempty"`
	GUIAccess       string          `json:"gui_access,omitempty"`
	UsersStatus     string          `json:"users_status,omitempty"`
	DebugMode       string          `json:"debug_mode,omitempty"`
	UserDirectoryID UserDirectoryID `json:"userdirectoryid,omitempty"`
	MFAStatus       string          `json:"mfa_status,omitempty"`
	MFAID           MFAID           `json:"mfaid,omitempty"`

	TagFilters          []UserGroupTagFilter              `json:"tag_filters,omitzero"`
	Users               []User                            `json:"users,omitzero"`
	HostGroupRights     []UserGroupRight[HostGroupID]     `json:"hostgroup_rights,omitzero"`
	TemplateGroupRights []UserGroupRight[TemplateGroupID] `json:"templategroup_rights,omitzero"`
}

// UserGroupRight grants a user group permission on a host group or template group.
type UserGroupRight[I HostGroupID | TemplateGroupID] struct {
	Permission string `json:"permission,omitempty"`
	ID         I      `json:"id,omitempty"`
}

// UserGroupTagFilter restricts a user group's visibility by tag on a host group.
type UserGroupTagFilter struct {
	GroupID HostGroupID `json:"groupid,omitempty"`
	Tag     string      `json:"tag,omitempty"`
	Value   string      `json:"value,omitempty"`
}

// UserGroupGetParams are the parameters for usergroup.get.
// UserGroupGetParams queries the list form of usergroup.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type UserGroupGetParams struct {
	MFAIDs            []MFAID        `json:"mfaids,omitzero"`
	MFAStatus         *int           `json:"mfa_status,omitempty"`
	ProxyIDs          []ProxyID      `json:"proxyids,omitzero"`
	ProxyGroupIDs     []ProxyGroupID `json:"proxy_groupids,omitzero"`
	SelectProxies     Selection      `json:"selectProxies,omitzero"`
	SelectProxyGroups Selection      `json:"selectProxyGroups,omitzero"`
	SelectAPMFilters  Selection      `json:"selectApmFilters,omitzero"`

	Output                    Selection     `json:"output,omitzero"`
	Filter                    Filter        `json:"filter,omitzero"`
	Search                    Search        `json:"search,omitzero"`
	SearchByAny               bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled    bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch               bool          `json:"startSearch,omitempty"`
	ExcludeSearch             bool          `json:"excludeSearch,omitempty"`
	SortField                 []string      `json:"sortfield,omitzero"`
	SortOrder                 []string      `json:"sortorder,omitzero"`
	Limit                     int           `json:"limit,omitempty"`
	Editable                  bool          `json:"editable,omitempty"`
	UsrGrpIDs                 []UserGroupID `json:"usrgrpids,omitzero"`
	UserIDs                   []UserID      `json:"userids,omitzero"`
	Status                    *int          `json:"status,omitempty"`
	SelectUsers               Selection     `json:"selectUsers,omitzero"`
	SelectTagFilters          Selection     `json:"selectTagFilters,omitzero"`
	SelectHostGroupRights     Selection     `json:"selectHostGroupRights,omitzero"`
	SelectTemplateGroupRights Selection     `json:"selectTemplateGroupRights,omitzero"`
}

// Get retrieves user groups matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/get
func (s UserGroupAPI) Get(ctx context.Context, params UserGroupGetParams) ([]UserGroup, error) {
	return getList[UserGroup](ctx, s.client, "usergroup.get", params)
}

// Count returns the number of objects matching params.
func (s UserGroupAPI) Count(ctx context.Context, params UserGroupCountParams) (uint64, error) {
	return getCount(ctx, s.client, "usergroup.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s UserGroupAPI) GetMap(ctx context.Context, params UserGroupGetParams) (map[UserGroupID]UserGroup, error) {
	return getMap[UserGroupID, UserGroup](ctx, s.client, "usergroup.get", "usrgrpid", params)
}

// Create creates user groups and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/create
func (s UserGroupAPI) Create(ctx context.Context, items ...UserGroupCreateParams) (IDReceipt[UserGroupID], error) {
	return mutateIDs[UserGroupID](ctx, s.client, "usergroup.create", "usrgrpids", items)
}

// Update updates user groups and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/update
func (s UserGroupAPI) Update(ctx context.Context, items ...UserGroupUpdateParams) (IDReceipt[UserGroupID], error) {
	return updateIDs[UserGroupID](ctx, s.client, "usergroup.update", "usrgrpids", items)
}

// Delete deletes user groups by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/delete
func (s UserGroupAPI) Delete(ctx context.Context, ids ...UserGroupID) (IDReceipt[UserGroupID], error) {
	return deleteIDs(ctx, s.client, "usergroup.delete", "usrgrpids", ids)
}
