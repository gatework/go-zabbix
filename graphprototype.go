package zabbix

import "context"

// GraphPrototypeAPI wraps the "graphprototype" API namespace.
type GraphPrototypeAPI struct{ client *Client }

// GraphPrototype returns the graphprototype service.
func (c *Client) GraphPrototype() GraphPrototypeAPI { return GraphPrototypeAPI{c} }

// GraphPrototype object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/object
type GraphPrototype struct {
	DiscoveryData          SelectedObject[DiscoveryData]          `json:"discoveryData,omitzero"`
	DiscoveryRulePrototype SelectedObject[DiscoveryRulePrototype] `json:"discoveryRulePrototype,omitzero"`
	Hostgroups             []HostGroup                            `json:"hostgroups,omitzero"`
	Templategroups         []TemplateGroup                        `json:"templategroups,omitzero"`
	Templates              []Template                             `json:"templates,omitzero"`

	GraphID        GraphPrototypeID              `json:"graphid,omitempty"`
	Name           string                        `json:"name,omitempty"`
	Width          string                        `json:"width,omitempty"`
	Height         string                        `json:"height,omitempty"`
	YAxisMin       string                        `json:"yaxismin,omitempty"`
	YAxisMax       string                        `json:"yaxismax,omitempty"`
	TemplateID     GraphPrototypeID              `json:"templateid,omitempty"`
	ShowWorkPeriod string                        `json:"show_work_period,omitempty"`
	ShowTriggers   string                        `json:"show_triggers,omitempty"`
	GraphType      string                        `json:"graphtype,omitempty"`
	ShowLegend     string                        `json:"show_legend,omitempty"`
	Show3D         string                        `json:"show_3d,omitempty"`
	PercentLeft    string                        `json:"percent_left,omitempty"`
	PercentRight   string                        `json:"percent_right,omitempty"`
	YMinType       string                        `json:"ymin_type,omitempty"`
	YMaxType       string                        `json:"ymax_type,omitempty"`
	YMinItemID     ItemID                        `json:"ymin_itemid,omitempty"`
	YMaxItemID     ItemID                        `json:"ymax_itemid,omitempty"`
	Discover       string                        `json:"discover,omitempty"`
	UUID           string                        `json:"uuid,omitempty"`
	Flags          string                        `json:"flags,omitempty"`
	GItems         []GraphItem                   `json:"gitems,omitzero"`
	Hosts          []Host                        `json:"hosts,omitzero"`
	Items          []ItemPrototype               `json:"items,omitzero"`
	DiscoveryRule  SelectedObject[DiscoveryRule] `json:"discoveryRule,omitzero"`
}

// GraphPrototypeGItem is a graph item (line) of a graph prototype.
type GraphPrototypeGItem struct {
	GItemID   GraphItemID      `json:"gitemid,omitempty"`
	GraphID   GraphPrototypeID `json:"graphid,omitempty"`
	ItemID    ItemID           `json:"itemid,omitempty"`
	DrawType  string           `json:"drawtype,omitempty"`
	SortOrder string           `json:"sortorder,omitempty"`
	Color     string           `json:"color,omitempty"`
	YAxisSide string           `json:"yaxisside,omitempty"`
	CalcFnc   string           `json:"calc_fnc,omitempty"`
	Type      string           `json:"type,omitempty"`
}

// GraphPrototypeGetParams are the parameters for graphprototype.get.
// GraphPrototypeGetParams queries the list form of graphprototype.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type GraphPrototypeGetParams struct {
	Inherited                    *bool     `json:"inherited,omitempty"`
	Templated                    *bool     `json:"templated,omitempty"`
	SelectDiscoveryData          Selection `json:"selectDiscoveryData,omitzero"`
	SelectDiscoveryRulePrototype Selection `json:"selectDiscoveryRulePrototype,omitzero"`
	SelectHostGroups             Selection `json:"selectHostGroups,omitzero"`
	SelectTemplateGroups         Selection `json:"selectTemplateGroups,omitzero"`
	SelectTemplates              Selection `json:"selectTemplates,omitzero"`

	Output                 Selection          `json:"output,omitzero"`
	Filter                 Filter             `json:"filter,omitzero"`
	Search                 Search             `json:"search,omitzero"`
	SearchByAny            bool               `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool               `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool               `json:"startSearch,omitempty"`
	ExcludeSearch          bool               `json:"excludeSearch,omitempty"`
	SortField              []string           `json:"sortfield,omitzero"`
	SortOrder              []string           `json:"sortorder,omitzero"`
	Limit                  int                `json:"limit,omitempty"`
	Editable               bool               `json:"editable,omitempty"`
	GraphIDs               []GraphPrototypeID `json:"graphids,omitzero"`
	GroupIDs               []HostGroupID      `json:"groupids,omitzero"`
	TemplateIDs            []TemplateID       `json:"templateids,omitzero"`
	HostIDs                []HostID           `json:"hostids,omitzero"`
	ItemIDs                []ItemID           `json:"itemids,omitzero"`
	DiscoveryIDs           []DiscoveryRuleID  `json:"discoveryids,omitzero"`
	SelectGraphItems       Selection          `json:"selectGraphItems,omitzero"`
	SelectHosts            Selection          `json:"selectHosts,omitzero"`
	SelectItems            Selection          `json:"selectItems,omitzero"`
	SelectDiscoveryRule    Selection          `json:"selectDiscoveryRule,omitzero"`
}

// Get retrieves graph prototypes matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/get
func (s GraphPrototypeAPI) Get(ctx context.Context, params GraphPrototypeGetParams) ([]GraphPrototype, error) {
	return getList[GraphPrototype](ctx, s.client, "graphprototype.get", params)
}

// Count returns the number of objects matching params.
func (s GraphPrototypeAPI) Count(ctx context.Context, params GraphPrototypeCountParams) (uint64, error) {
	return getCount(ctx, s.client, "graphprototype.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s GraphPrototypeAPI) GetMap(ctx context.Context, params GraphPrototypeGetParams) (map[GraphPrototypeID]GraphPrototype, error) {
	return getMap[GraphPrototypeID, GraphPrototype](ctx, s.client, "graphprototype.get", "graphid", params)
}

// Create creates graph prototypes and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/create
func (s GraphPrototypeAPI) Create(ctx context.Context, graphs ...GraphPrototypeCreateParams) (IDReceipt[GraphPrototypeID], error) {
	return mutateIDs[GraphPrototypeID](ctx, s.client, "graphprototype.create", "graphids", graphs)
}

// Update updates graph prototypes and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/update
func (s GraphPrototypeAPI) Update(ctx context.Context, graphs ...GraphPrototypeUpdateParams) (IDReceipt[GraphPrototypeID], error) {
	return updateIDs[GraphPrototypeID](ctx, s.client, "graphprototype.update", "graphids", graphs)
}

// Delete deletes graph prototypes by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/delete
func (s GraphPrototypeAPI) Delete(ctx context.Context, ids ...GraphPrototypeID) (IDReceipt[GraphPrototypeID], error) {
	return deleteIDs(ctx, s.client, "graphprototype.delete", "graphids", ids)
}
