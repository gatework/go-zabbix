package zabbix

import (
	"context"
	"encoding/json"
)

// ModuleAPI wraps the "module" API namespace.
type ModuleAPI struct{ client *Client }

// Module returns the module service.
func (c *Client) Module() ModuleAPI { return ModuleAPI{c} }

// Module object (Zabbix 7.x frontend module).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/module/object
type Module struct {
	ModuleID     ModuleID        `json:"moduleid,omitempty"`
	ID           string          `json:"id,omitempty"`
	RelativePath string          `json:"relative_path,omitempty"`
	Status       string          `json:"status,omitempty"`
	Config       json.RawMessage `json:"config,omitempty"`
}

// ModuleGetParams are the parameters for module.get.
// ModuleGetParams queries the list form of module.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ModuleGetParams struct {
	Output                 Selection  `json:"output,omitzero"`
	Filter                 Filter     `json:"filter,omitzero"`
	Search                 Search     `json:"search,omitzero"`
	SearchByAny            bool       `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool       `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool       `json:"startSearch,omitempty"`
	ExcludeSearch          bool       `json:"excludeSearch,omitempty"`
	SortField              []string   `json:"sortfield,omitzero"`
	SortOrder              []string   `json:"sortorder,omitzero"`
	Limit                  int        `json:"limit,omitempty"`
	ModuleIDs              []ModuleID `json:"moduleids,omitzero"`
}

// Get retrieves modules matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/module/get
func (s ModuleAPI) Get(ctx context.Context, params ModuleGetParams) ([]Module, error) {
	return getList[Module](ctx, s.client, "module.get", params)
}

// Count returns the number of objects matching params.
func (s ModuleAPI) Count(ctx context.Context, params ModuleCountParams) (uint64, error) {
	return getCount(ctx, s.client, "module.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ModuleAPI) GetMap(ctx context.Context, params ModuleGetParams) (map[ModuleID]Module, error) {
	return getMap[ModuleID, Module](ctx, s.client, "module.get", "moduleid", params)
}

// Create creates modules and returns the new module ids.
func (s ModuleAPI) Create(ctx context.Context, items ...ModuleCreateParams) (IDReceipt[ModuleID], error) {
	return mutateIDs[ModuleID](ctx, s.client, "module.create", "moduleids", items)
}

// Update updates modules and returns the affected module ids.
func (s ModuleAPI) Update(ctx context.Context, items ...ModuleUpdateParams) (IDReceipt[ModuleID], error) {
	return updateIDs[ModuleID](ctx, s.client, "module.update", "moduleids", items)
}

// Delete deletes modules by id and returns the deleted module ids.
func (s ModuleAPI) Delete(ctx context.Context, ids ...ModuleID) (IDReceipt[ModuleID], error) {
	return deleteIDs(ctx, s.client, "module.delete", "moduleids", ids)
}
