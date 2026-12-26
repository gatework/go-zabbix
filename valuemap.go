package zabbix

import "context"

// ValueMapAPI wraps the "valuemap" API namespace.
type ValueMapAPI struct{ client *Client }

// ValueMap returns the valuemap service.
func (c *Client) ValueMap() ValueMapAPI { return ValueMapAPI{c} }

// ValueMap object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/object
type ValueMap struct {
	ValueMapID ValueMapID                `json:"valuemapid,omitempty"`
	HostID     HostID                    `json:"hostid,omitempty"`
	Name       string                    `json:"name,omitempty"`
	UUID       string                    `json:"uuid,omitempty"`
	Mappings   Relation[ValueMapMapping] `json:"mappings,omitzero"`
}

// ValueMapMapping is a single value mapping within a value map.
type ValueMapMapping struct {
	Type      string `json:"type,omitempty"`
	Value     string `json:"value,omitempty"`
	NewValue  string `json:"newvalue,omitempty"`
	SortOrder string `json:"sortorder,omitempty"`
}

// ValueMapGetParams are the parameters for valuemap.get.
// ValueMapGetParams queries the list form of valuemap.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ValueMapGetParams struct {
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
	ValueMapIDs            []ValueMapID      `json:"valuemapids,omitzero"`
	HostIDs                []HostID          `json:"hostids,omitzero"`
	SelectMappings         RelationSelection `json:"selectMappings,omitempty"`
}

// Get retrieves value maps matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/get
func (s ValueMapAPI) Get(ctx context.Context, params ValueMapGetParams) ([]ValueMap, error) {
	return getList[ValueMap](ctx, s.client, "valuemap.get", params)
}

// Count returns the number of objects matching params.
func (s ValueMapAPI) Count(ctx context.Context, params ValueMapCountParams) (uint64, error) {
	return getCount(ctx, s.client, "valuemap.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ValueMapAPI) GetMap(ctx context.Context, params ValueMapGetParams) (map[ValueMapID]ValueMap, error) {
	return getMap[ValueMapID, ValueMap](ctx, s.client, "valuemap.get", "valuemapid", params)
}

// Create creates value maps and returns the new value map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/create
func (s ValueMapAPI) Create(ctx context.Context, valuemaps ...ValueMapCreateParams) (IDReceipt[ValueMapID], error) {
	return mutateIDs[ValueMapID](ctx, s.client, "valuemap.create", "valuemapids", valuemaps)
}

// Update updates value maps and returns the affected value map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/update
func (s ValueMapAPI) Update(ctx context.Context, valuemaps ...ValueMapUpdateParams) (IDReceipt[ValueMapID], error) {
	return updateIDs[ValueMapID](ctx, s.client, "valuemap.update", "valuemapids", valuemaps)
}

// Delete deletes value maps by id and returns the deleted value map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/delete
func (s ValueMapAPI) Delete(ctx context.Context, valuemapIDs ...ValueMapID) (IDReceipt[ValueMapID], error) {
	return deleteIDs(ctx, s.client, "valuemap.delete", "valuemapids", valuemapIDs)
}
