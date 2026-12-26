package zabbix

import "context"

// HANodeAPI wraps the "hanode" API namespace (high availability nodes).
type HANodeAPI struct{ client *Client }

// HANode returns the hanode service.
func (c *Client) HANode() HANodeAPI { return HANodeAPI{c} }

// HANode is a Zabbix server high availability node.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hanode/object
type HANode struct {
	HANodeID   HANodeID `json:"ha_nodeid,omitempty"`
	Name       string   `json:"name,omitempty"`
	Address    string   `json:"address,omitempty"`
	Port       string   `json:"port,omitempty"`
	LastAccess string   `json:"lastaccess,omitempty"`
	Status     string   `json:"status,omitempty"`
}

// HANodeGetParams are the parameters for hanode.get.
// HANodeGetParams queries the list form of hanode.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type HANodeGetParams struct {
	Output    Selection  `json:"output,omitzero"`
	Filter    Filter     `json:"filter,omitzero"`
	SortField []string   `json:"sortfield,omitzero"`
	SortOrder []string   `json:"sortorder,omitzero"`
	Limit     int        `json:"limit,omitempty"`
	HANodeIDs []HANodeID `json:"ha_nodeids,omitzero"`
}

// Get retrieves HA nodes matching params. The hanode API is read-only.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hanode/get
func (s HANodeAPI) Get(ctx context.Context, params HANodeGetParams) ([]HANode, error) {
	return getList[HANode](ctx, s.client, "hanode.get", params)
}

// Count returns the number of objects matching params.
func (s HANodeAPI) Count(ctx context.Context, params HANodeCountParams) (uint64, error) {
	return getCount(ctx, s.client, "hanode.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s HANodeAPI) GetMap(ctx context.Context, params HANodeGetParams) (map[HANodeID]HANode, error) {
	return getMap[HANodeID, HANode](ctx, s.client, "hanode.get", "ha_nodeid", params)
}
