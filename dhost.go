package zabbix

import "context"

// DHostAPI wraps the "dhost" API namespace.
type DHostAPI struct{ client *Client }

// DHost returns the dhost service.
func (c *Client) DHost() DHostAPI { return DHostAPI{c} }

// DHost object (discovered host).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dhost/object
type DHost struct {
	DRules    []DRule            `json:"drules,omitzero"`
	DHostID   DHostID            `json:"dhostid,omitempty"`
	DRuleID   DRuleID            `json:"druleid,omitempty"`
	Status    string             `json:"status,omitempty"`
	LastUp    string             `json:"lastup,omitempty"`
	LastDown  string             `json:"lastdown,omitempty"`
	DServices Relation[DService] `json:"dservices,omitzero"`
}

// DHostGetParams are the parameters for dhost.get.
// DHostGetParams queries the list form of dhost.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type DHostGetParams struct {
	SelectDRules Selection `json:"selectDRules,omitzero"`
	LimitSelects int       `json:"limitSelects,omitempty"`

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
	DHostIDs               []DHostID         `json:"dhostids,omitzero"`
	DRuleIDs               []DRuleID         `json:"druleids,omitzero"`
	DServiceIDs            []DServiceID      `json:"dserviceids,omitzero"`
	SelectDServices        RelationSelection `json:"selectDServices,omitempty"`
}

// Get retrieves discovered hosts matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dhost/get
func (s DHostAPI) Get(ctx context.Context, params DHostGetParams) ([]DHost, error) {
	return getList[DHost](ctx, s.client, "dhost.get", params)
}

// Count returns the number of objects matching params.
func (s DHostAPI) Count(ctx context.Context, params DHostCountParams) (uint64, error) {
	return getCount(ctx, s.client, "dhost.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s DHostAPI) GetMap(ctx context.Context, params DHostGetParams) (map[DHostID]DHost, error) {
	return getMap[DHostID, DHost](ctx, s.client, "dhost.get", "dhostid", params)
}
