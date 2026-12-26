package zabbix

import "context"

// IconMapAPI wraps the "iconmap" API namespace.
type IconMapAPI struct{ client *Client }

// IconMap returns the iconmap service.
func (c *Client) IconMap() IconMapAPI { return IconMapAPI{c} }

// IconMap object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/object
type IconMap struct {
	IconMapID     IconMapID `json:"iconmapid,omitempty"`
	Name          string    `json:"name,omitempty"`
	DefaultIconID ImageID   `json:"default_iconid,omitempty"`

	Mappings []IconMapMapping `json:"mappings,omitzero"`
}

// IconMapMapping is a single icon mapping within an icon map.
type IconMapMapping struct {
	IconMappingID IconMappingID `json:"iconmappingid,omitempty"`
	IconMapID     IconMapID     `json:"iconmapid,omitempty"`
	IconID        ImageID       `json:"iconid,omitempty"`
	InventoryLink string        `json:"inventory_link,omitempty"`
	Expression    string        `json:"expression,omitempty"`
	SortOrder     string        `json:"sortorder,omitempty"`
}

// IconMapGetParams are the parameters for iconmap.get.
// IconMapGetParams queries the list form of iconmap.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type IconMapGetParams struct {
	Output                 Selection   `json:"output,omitzero"`
	Filter                 Filter      `json:"filter,omitzero"`
	Search                 Search      `json:"search,omitzero"`
	SearchByAny            bool        `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool        `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool        `json:"startSearch,omitempty"`
	ExcludeSearch          bool        `json:"excludeSearch,omitempty"`
	SortField              []string    `json:"sortfield,omitzero"`
	SortOrder              []string    `json:"sortorder,omitzero"`
	Limit                  int         `json:"limit,omitempty"`
	Editable               bool        `json:"editable,omitempty"`
	IconMapIDs             []IconMapID `json:"iconmapids,omitzero"`
	SysmapIDs              []MapID     `json:"sysmapids,omitzero"`
	SelectMappings         Selection   `json:"selectMappings,omitzero"`
}

// Get retrieves icon maps matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/get
func (s IconMapAPI) Get(ctx context.Context, params IconMapGetParams) ([]IconMap, error) {
	return getList[IconMap](ctx, s.client, "iconmap.get", params)
}

// Count returns the number of objects matching params.
func (s IconMapAPI) Count(ctx context.Context, params IconMapCountParams) (uint64, error) {
	return getCount(ctx, s.client, "iconmap.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s IconMapAPI) GetMap(ctx context.Context, params IconMapGetParams) (map[IconMapID]IconMap, error) {
	return getMap[IconMapID, IconMap](ctx, s.client, "iconmap.get", "iconmapid", params)
}

// Create creates icon maps and returns the new icon map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/create
func (s IconMapAPI) Create(ctx context.Context, iconmaps ...IconMapCreateParams) (IDReceipt[IconMapID], error) {
	return mutateIDs[IconMapID](ctx, s.client, "iconmap.create", "iconmapids", iconmaps)
}

// Update updates icon maps and returns the affected icon map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/update
func (s IconMapAPI) Update(ctx context.Context, iconmaps ...IconMapUpdateParams) (IDReceipt[IconMapID], error) {
	return updateIDs[IconMapID](ctx, s.client, "iconmap.update", "iconmapids", iconmaps)
}

// Delete deletes icon maps by id and returns the deleted icon map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/delete
func (s IconMapAPI) Delete(ctx context.Context, iconmapIDs ...IconMapID) (IDReceipt[IconMapID], error) {
	return deleteIDs(ctx, s.client, "iconmap.delete", "iconmapids", iconmapIDs)
}
