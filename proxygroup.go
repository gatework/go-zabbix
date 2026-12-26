package zabbix

import "context"

// ProxyGroupAPI wraps the "proxygroup" API namespace.
type ProxyGroupAPI struct{ client *Client }

// ProxyGroup returns the proxygroup service.
func (c *Client) ProxyGroup() ProxyGroupAPI { return ProxyGroupAPI{c} }

// ProxyGroup object (Zabbix 7.0+).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxygroup/object
type ProxyGroup struct {
	ProxyGroupID  ProxyGroupID    `json:"proxy_groupid,omitempty"`
	Name          string          `json:"name,omitempty"`
	Description   string          `json:"description,omitempty"`
	FailoverDelay string          `json:"failover_delay,omitempty"`
	MinOnline     string          `json:"min_online,omitempty"`
	State         string          `json:"state,omitempty"`
	Proxies       Relation[Proxy] `json:"proxies,omitzero"`
}

// ProxyGroupProxy is a proxy that is a member of a proxy group.
type ProxyGroupProxy struct {
	ProxyID ProxyID `json:"proxyid,omitempty"`
	Name    string  `json:"name,omitempty"`
}

// ProxyGroupGetParams are the parameters for proxygroup.get.
// ProxyGroupGetParams queries the list form of proxygroup.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ProxyGroupGetParams struct {
	ProxyIDs []ProxyID `json:"proxyids,omitzero"`

	Output                 Selection         `json:"output,omitzero"`
	Filter                 Filter            `json:"filter,omitzero"`
	Search                 Search            `json:"search,omitzero"`
	SearchByAny            bool              `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool              `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool              `json:"startSearch,omitempty"`
	ExcludeSearch          bool              `json:"excludeSearch,omitempty"`
	SortField              []string          `json:"sortfield,omitzero"`
	SortOrder              []string          `json:"sortorder,omitzero"`
	Limit                  int               `json:"limit,omitempty"`
	Editable               bool              `json:"editable,omitempty"`
	ProxyGroupIDs          []ProxyGroupID    `json:"proxy_groupids,omitzero"`
	SelectProxies          RelationSelection `json:"selectProxies,omitempty"`
}

// Get retrieves proxy groups matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxygroup/get
func (s ProxyGroupAPI) Get(ctx context.Context, params ProxyGroupGetParams) ([]ProxyGroup, error) {
	return getList[ProxyGroup](ctx, s.client, "proxygroup.get", params)
}

// Count returns the number of objects matching params.
func (s ProxyGroupAPI) Count(ctx context.Context, params ProxyGroupCountParams) (uint64, error) {
	return getCount(ctx, s.client, "proxygroup.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ProxyGroupAPI) GetMap(ctx context.Context, params ProxyGroupGetParams) (map[ProxyGroupID]ProxyGroup, error) {
	return getMap[ProxyGroupID, ProxyGroup](ctx, s.client, "proxygroup.get", "proxy_groupid", params)
}

// Create creates proxy groups and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxygroup/create
func (s ProxyGroupAPI) Create(ctx context.Context, groups ...ProxyGroupCreateParams) (IDReceipt[ProxyGroupID], error) {
	return mutateIDs[ProxyGroupID](ctx, s.client, "proxygroup.create", "proxy_groupids", groups)
}

// Update updates proxy groups and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxygroup/update
func (s ProxyGroupAPI) Update(ctx context.Context, groups ...ProxyGroupUpdateParams) (IDReceipt[ProxyGroupID], error) {
	return updateIDs[ProxyGroupID](ctx, s.client, "proxygroup.update", "proxy_groupids", groups)
}

// Delete deletes proxy groups by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxygroup/delete
func (s ProxyGroupAPI) Delete(ctx context.Context, ids ...ProxyGroupID) (IDReceipt[ProxyGroupID], error) {
	return deleteIDs(ctx, s.client, "proxygroup.delete", "proxy_groupids", ids)
}
