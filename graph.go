package zabbix

import "context"

// GraphAPI wraps the "graph" API namespace.
type GraphAPI struct{ client *Client }

// Graph returns the graph service.
func (c *Client) Graph() GraphAPI { return GraphAPI{c} }

// Graph object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/object
type Graph struct {
	DiscoveryData  SelectedObject[DiscoveryData] `json:"discoveryData,omitzero"`
	DiscoveryRule  SelectedObject[DiscoveryRule] `json:"discoveryRule,omitzero"`
	Hostgroups     []HostGroup                   `json:"hostgroups,omitzero"`
	Templategroups []TemplateGroup               `json:"templategroups,omitzero"`
	GraphDiscovery SelectedObject[DiscoveryData] `json:"graphDiscovery,omitzero"`

	GraphID        GraphID     `json:"graphid,omitempty"`
	Name           string      `json:"name,omitempty"`
	Width          string      `json:"width,omitempty"`
	Height         string      `json:"height,omitempty"`
	YAxisMin       string      `json:"yaxismin,omitempty"`
	YAxisMax       string      `json:"yaxismax,omitempty"`
	TemplateID     GraphID     `json:"templateid,omitempty"`
	ShowWorkPeriod string      `json:"show_work_period,omitempty"`
	ShowTriggers   string      `json:"show_triggers,omitempty"`
	GraphType      string      `json:"graphtype,omitempty"`
	ShowLegend     string      `json:"show_legend,omitempty"`
	Show3D         string      `json:"show_3d,omitempty"`
	PercentLeft    string      `json:"percent_left,omitempty"`
	PercentRight   string      `json:"percent_right,omitempty"`
	YMinType       string      `json:"ymin_type,omitempty"`
	YMaxType       string      `json:"ymax_type,omitempty"`
	YMinItemID     ItemID      `json:"ymin_itemid,omitempty"`
	YMaxItemID     ItemID      `json:"ymax_itemid,omitempty"`
	Flags          string      `json:"flags,omitempty"`
	UUID           string      `json:"uuid,omitempty"`
	GItems         []GraphItem `json:"gitems,omitzero"`
	Hosts          []Host      `json:"hosts,omitzero"`
	Items          []Item      `json:"items,omitzero"`
	Templates      []Template  `json:"templates,omitzero"`
}

// GraphGItem is a graph item (a metric line) belonging to a graph.
type GraphGItem struct {
	GItemID   GraphItemID `json:"gitemid,omitempty"`
	GraphID   GraphID     `json:"graphid,omitempty"`
	ItemID    ItemID      `json:"itemid,omitempty"`
	DrawType  string      `json:"drawtype,omitempty"`
	SortOrder string      `json:"sortorder,omitempty"`
	Color     string      `json:"color,omitempty"`
	YAxisSide string      `json:"yaxisside,omitempty"`
	CalcFnc   string      `json:"calc_fnc,omitempty"`
	Type      string      `json:"type,omitempty"`
}

// GraphGetParams are the parameters for graph.get.
// GraphGetParams queries the list form of graph.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type GraphGetParams struct {
	Inherited            *bool     `json:"inherited,omitempty"`
	ExpandName           *bool     `json:"expandName,omitempty"`
	SelectDiscoveryData  Selection `json:"selectDiscoveryData,omitzero"`
	SelectDiscoveryRule  Selection `json:"selectDiscoveryRule,omitzero"`
	SelectHostGroups     Selection `json:"selectHostGroups,omitzero"`
	SelectTemplateGroups Selection `json:"selectTemplateGroups,omitzero"`
	SelectGraphDiscovery Selection `json:"selectGraphDiscovery,omitzero"`

	Output                 Selection     `json:"output,omitzero"`
	Filter                 Filter        `json:"filter,omitzero"`
	Search                 Search        `json:"search,omitzero"`
	SearchByAny            bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool          `json:"startSearch,omitempty"`
	ExcludeSearch          bool          `json:"excludeSearch,omitempty"`
	SortField              []string      `json:"sortfield,omitzero"`
	SortOrder              []string      `json:"sortorder,omitzero"`
	Limit                  int           `json:"limit,omitempty"`
	Editable               bool          `json:"editable,omitempty"`
	GraphIDs               []GraphID     `json:"graphids,omitzero"`
	GroupIDs               []HostGroupID `json:"groupids,omitzero"`
	TemplateIDs            []TemplateID  `json:"templateids,omitzero"`
	HostIDs                []HostID      `json:"hostids,omitzero"`
	ItemIDs                []ItemID      `json:"itemids,omitzero"`
	Templated              *bool         `json:"templated,omitempty"`
	SelectGraphItems       Selection     `json:"selectGraphItems,omitzero"`
	SelectHosts            Selection     `json:"selectHosts,omitzero"`
	SelectItems            Selection     `json:"selectItems,omitzero"`
	SelectTemplates        Selection     `json:"selectTemplates,omitzero"`
}

// Zabbix expands graph names when the key is present, even if it is false.
func (p GraphGetParams) normalized() GraphGetParams {
	if p.ExpandName != nil && !*p.ExpandName {
		p.ExpandName = nil
	}
	return p
}

// Get retrieves graphs matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/get
func (s GraphAPI) Get(ctx context.Context, params GraphGetParams) ([]Graph, error) {
	return getList[Graph](ctx, s.client, "graph.get", params.normalized())
}

// Count returns the number of objects matching params.
func (s GraphAPI) Count(ctx context.Context, params GraphCountParams) (uint64, error) {
	return getCount(ctx, s.client, "graph.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s GraphAPI) GetMap(ctx context.Context, params GraphGetParams) (map[GraphID]Graph, error) {
	return getMap[GraphID, Graph](ctx, s.client, "graph.get", "graphid", params.normalized())
}

// Create creates graphs and returns the new graph ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/create
func (s GraphAPI) Create(ctx context.Context, graphs ...GraphCreateParams) (IDReceipt[GraphID], error) {
	return mutateIDs[GraphID](ctx, s.client, "graph.create", "graphids", graphs)
}

// Update updates graphs and returns the affected graph ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/update
func (s GraphAPI) Update(ctx context.Context, graphs ...GraphUpdateParams) (IDReceipt[GraphID], error) {
	return updateIDs[GraphID](ctx, s.client, "graph.update", "graphids", graphs)
}

// Delete deletes graphs by id and returns the deleted graph ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/delete
func (s GraphAPI) Delete(ctx context.Context, graphIDs ...GraphID) (IDReceipt[GraphID], error) {
	return deleteIDs(ctx, s.client, "graph.delete", "graphids", graphIDs)
}
