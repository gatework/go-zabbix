package zabbix

import "context"

// TemplateAPI wraps the "template" API namespace.
type TemplateAPI struct{ client *Client }

// Template returns the template service.
func (c *Client) Template() TemplateAPI { return TemplateAPI{c} }

// Template object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/object
type Template struct {
	Readme          string                      `json:"readme,omitempty"`
	WizardReady     string                      `json:"wizard_ready,omitempty"`
	DiscoveryRules  Relation[DiscoveryRule]     `json:"discoveryRules,omitzero"`
	Templates       Relation[Template]          `json:"templates,omitzero"`
	ParentTemplates Relation[Template]          `json:"parentTemplates,omitzero"`
	HTTPTests       Relation[HTTPTest]          `json:"httpTests,omitzero"`
	Graphs          Relation[Graph]             `json:"graphs,omitzero"`
	Dashboards      Relation[TemplateDashboard] `json:"dashboards,omitzero"`
	ValueMaps       []ValueMap                  `json:"valuemaps,omitzero"`
	Discoveries     Relation[DiscoveryRule]     `json:"discoveries,omitzero"`
	InheritedTags   []InheritedTag              `json:"inheritedTags,omitzero"`

	TemplateID  TemplateID `json:"templateid,omitempty"`
	Host        string     `json:"host,omitempty"` // technical name
	Name        string     `json:"name,omitempty"` // visible name
	Description string     `json:"description,omitempty"`
	UUID        string     `json:"uuid,omitempty"`
	Vendor      string     `json:"vendor_name,omitempty"`
	Version     string     `json:"vendor_version,omitempty"`

	Tags           []Tag             `json:"tags,omitzero"`
	Macros         []UserMacro       `json:"macros,omitzero"`
	TemplateGroups []TemplateGroup   `json:"templategroups,omitzero"`
	Hosts          Relation[Host]    `json:"hosts,omitzero"`
	Items          Relation[Item]    `json:"items,omitzero"`
	Triggers       Relation[Trigger] `json:"triggers,omitzero"`
	LinkType       string            `json:"link_type,omitempty"`
}

// TemplateGroup is a template-group reference (Zabbix 6.2+ split templates into
// their own group type).
type TemplateGroup struct {
	UUID string `json:"uuid,omitempty"`

	GroupID   TemplateGroupID    `json:"groupid,omitempty"`
	Name      string             `json:"name,omitempty"`
	Templates Relation[Template] `json:"templates,omitzero"`
}

// TemplateGetParams are the parameters for template.get.
// TemplateGetParams queries the list form of template.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type TemplateGetParams struct {
	GraphIDs              []GraphID         `json:"graphids,omitzero"`
	WithItems             *bool             `json:"with_items,omitempty"`
	WithTriggers          *bool             `json:"with_triggers,omitempty"`
	WithGraphs            *bool             `json:"with_graphs,omitempty"`
	WithHttptests         *bool             `json:"with_httptests,omitempty"`
	SelectDiscoveryRules  RelationSelection `json:"selectDiscoveryRules,omitempty"`
	SelectTemplates       RelationSelection `json:"selectTemplates,omitempty"`
	SelectParentTemplates RelationSelection `json:"selectParentTemplates,omitempty"`
	SelectHTTPTests       RelationSelection `json:"selectHttpTests,omitempty"`
	SelectGraphs          RelationSelection `json:"selectGraphs,omitempty"`
	SelectDashboards      RelationSelection `json:"selectDashboards,omitempty"`
	SelectValueMaps       Selection         `json:"selectValueMaps,omitzero"`
	LimitSelects          int               `json:"limitSelects,omitempty"`
	SelectDiscoveries     RelationSelection `json:"selectDiscoveries,omitempty"`
	InheritedTags         *bool             `json:"inheritedTags,omitempty"`
	SelectInheritedTags   Selection         `json:"selectInheritedTags,omitzero"`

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
	TemplateIDs            []TemplateID      `json:"templateids,omitzero"`
	GroupIDs               []TemplateGroupID `json:"groupids,omitzero"`
	ParentTemplateIDs      []TemplateID      `json:"parentTemplateids,omitzero"`
	HostIDs                []HostID          `json:"hostids,omitzero"`
	ItemIDs                []ItemID          `json:"itemids,omitzero"`
	TriggerIDs             []TriggerID       `json:"triggerids,omitzero"`
	Tags                   []TagFilter       `json:"tags,omitzero"`
	EvalType               int               `json:"evaltype,omitempty"`
	SelectTemplateGroups   Selection         `json:"selectTemplateGroups,omitzero"`
	SelectHosts            RelationSelection `json:"selectHosts,omitempty"`
	SelectItems            RelationSelection `json:"selectItems,omitempty"`
	SelectTriggers         RelationSelection `json:"selectTriggers,omitempty"`
	SelectTags             Selection         `json:"selectTags,omitzero"`
	SelectMacros           Selection         `json:"selectMacros,omitzero"`
}

// Get retrieves templates matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/get
func (s TemplateAPI) Get(ctx context.Context, params TemplateGetParams) ([]Template, error) {
	return getList[Template](ctx, s.client, "template.get", params)
}

// Count returns the number of objects matching params.
func (s TemplateAPI) Count(ctx context.Context, params TemplateCountParams) (uint64, error) {
	return getCount(ctx, s.client, "template.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s TemplateAPI) GetMap(ctx context.Context, params TemplateGetParams) (map[TemplateID]Template, error) {
	return getMap[TemplateID, Template](ctx, s.client, "template.get", "templateid", params)
}

// Create creates templates and returns the new template ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/create
func (s TemplateAPI) Create(ctx context.Context, templates ...TemplateCreateParams) (IDReceipt[TemplateID], error) {
	return mutateIDs[TemplateID](ctx, s.client, "template.create", "templateids", templates)
}

// Update updates templates and returns the affected template ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/update
func (s TemplateAPI) Update(ctx context.Context, templates ...TemplateUpdateParams) (IDReceipt[TemplateID], error) {
	return updateIDs[TemplateID](ctx, s.client, "template.update", "templateids", templates)
}

// Delete deletes templates by id and returns the deleted template ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/delete
func (s TemplateAPI) Delete(ctx context.Context, templateIDs ...TemplateID) (IDReceipt[TemplateID], error) {
	return deleteIDs(ctx, s.client, "template.delete", "templateids", templateIDs)
}
