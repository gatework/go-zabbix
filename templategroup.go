package zabbix

import "context"

// TemplateGroupAPI wraps the "templategroup" API namespace.
type TemplateGroupAPI struct{ client *Client }

// TemplateGroup returns the templategroup service.
func (c *Client) TemplateGroup() TemplateGroupAPI { return TemplateGroupAPI{c} }

// TemplateGroupGetParams are the parameters for templategroup.get.
// TemplateGroupGetParams queries the list form of templategroup.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type TemplateGroupGetParams struct {
	WithGraphs                    *bool `json:"with_graphs,omitempty"`
	WithGraphPrototypes           *bool `json:"with_graph_prototypes,omitempty"`
	WithHttptests                 *bool `json:"with_httptests,omitempty"`
	WithItemPrototypes            *bool `json:"with_item_prototypes,omitempty"`
	WithSimpleGraphItemPrototypes *bool `json:"with_simple_graph_item_prototypes,omitempty"`
	WithSimpleGraphItems          *bool `json:"with_simple_graph_items,omitempty"`
	WithTemplates                 *bool `json:"with_templates,omitempty"`
	LimitSelects                  int   `json:"limitSelects,omitempty"`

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
	GroupIDs               []TemplateGroupID `json:"groupids,omitzero"`
	TemplateIDs            []TemplateID      `json:"templateids,omitzero"`
	GraphIDs               []GraphID         `json:"graphids,omitzero"`
	TriggerIDs             []TriggerID       `json:"triggerids,omitzero"`
	WithItems              bool              `json:"with_items,omitempty"`
	WithTriggers           bool              `json:"with_triggers,omitempty"`
	SelectTemplates        RelationSelection `json:"selectTemplates,omitempty"`
}

// Get retrieves template groups matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templategroup/get
func (s TemplateGroupAPI) Get(ctx context.Context, params TemplateGroupGetParams) ([]TemplateGroup, error) {
	return getList[TemplateGroup](ctx, s.client, "templategroup.get", params)
}

// Count returns the number of objects matching params.
func (s TemplateGroupAPI) Count(ctx context.Context, params TemplateGroupCountParams) (uint64, error) {
	return getCount(ctx, s.client, "templategroup.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s TemplateGroupAPI) GetMap(ctx context.Context, params TemplateGroupGetParams) (map[TemplateGroupID]TemplateGroup, error) {
	return getMap[TemplateGroupID, TemplateGroup](ctx, s.client, "templategroup.get", "groupid", params)
}

// Create creates template groups and returns the new group ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templategroup/create
func (s TemplateGroupAPI) Create(ctx context.Context, groups ...TemplateGroupCreateParams) (IDReceipt[TemplateGroupID], error) {
	return mutateIDs[TemplateGroupID](ctx, s.client, "templategroup.create", "groupids", groups)
}

// Update updates template groups and returns the affected group ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templategroup/update
func (s TemplateGroupAPI) Update(ctx context.Context, groups ...TemplateGroupUpdateParams) (IDReceipt[TemplateGroupID], error) {
	return updateIDs[TemplateGroupID](ctx, s.client, "templategroup.update", "groupids", groups)
}

// Delete deletes template groups by id and returns the deleted group ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templategroup/delete
func (s TemplateGroupAPI) Delete(ctx context.Context, groupIDs ...TemplateGroupID) (IDReceipt[TemplateGroupID], error) {
	return deleteIDs(ctx, s.client, "templategroup.delete", "groupids", groupIDs)
}
