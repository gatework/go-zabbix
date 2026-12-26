package zabbix

import "context"

// DServiceAPI wraps the "dservice" API namespace.
type DServiceAPI struct{ client *Client }

// DService returns the dservice service.
func (c *Client) DService() DServiceAPI { return DServiceAPI{c} }

// DService object (discovered service).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dservice/object
type DService struct {
	DServiceID DServiceID     `json:"dserviceid,omitempty"`
	DHostID    DHostID        `json:"dhostid,omitempty"`
	Type       string         `json:"type,omitempty"`
	Key        string         `json:"key_,omitempty"`
	Value      string         `json:"value,omitempty"`
	Port       string         `json:"port,omitempty"`
	Status     string         `json:"status,omitempty"`
	LastUp     string         `json:"lastup,omitempty"`
	LastDown   string         `json:"lastdown,omitempty"`
	DCheckID   DCheckID       `json:"dcheckid,omitempty"`
	IP         string         `json:"ip,omitempty"`
	DNS        string         `json:"dns,omitempty"`
	DRules     []DRule        `json:"drules,omitzero"`
	DHosts     []DHost        `json:"dhosts,omitzero"`
	Hosts      Relation[Host] `json:"hosts,omitzero"`
}

// DServiceGetParams are the parameters for dservice.get.
// DServiceGetParams queries the list form of dservice.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type DServiceGetParams struct {
	LimitSelects int `json:"limitSelects,omitempty"`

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
	DServiceIDs            []DServiceID      `json:"dserviceids,omitzero"`
	DHostIDs               []DHostID         `json:"dhostids,omitzero"`
	DRuleIDs               []DRuleID         `json:"druleids,omitzero"`
	DCheckIDs              []DCheckID        `json:"dcheckids,omitzero"`
	SelectDRules           Selection         `json:"selectDRules,omitzero"`
	SelectDHosts           Selection         `json:"selectDHosts,omitzero"`
	SelectHosts            RelationSelection `json:"selectHosts,omitempty"`
}

// Get retrieves discovered services matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dservice/get
func (s DServiceAPI) Get(ctx context.Context, params DServiceGetParams) ([]DService, error) {
	return getList[DService](ctx, s.client, "dservice.get", params)
}

// Count returns the number of objects matching params.
func (s DServiceAPI) Count(ctx context.Context, params DServiceCountParams) (uint64, error) {
	return getCount(ctx, s.client, "dservice.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s DServiceAPI) GetMap(ctx context.Context, params DServiceGetParams) (map[DServiceID]DService, error) {
	return getMap[DServiceID, DService](ctx, s.client, "dservice.get", "dserviceid", params)
}
