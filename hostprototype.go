package zabbix

import "context"

// HostPrototypeAPI wraps the "hostprototype" API namespace.
type HostPrototypeAPI struct{ client *Client }

// HostPrototype returns the hostprototype service.
func (c *Client) HostPrototype() HostPrototypeAPI { return HostPrototypeAPI{c} }

// HostPrototype object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/object
type HostPrototype struct {
	DiscoveryData          SelectedObject[DiscoveryData]          `json:"discoveryData,omitzero"`
	DiscoveryRulePrototype SelectedObject[DiscoveryRulePrototype] `json:"discoveryRulePrototype,omitzero"`
	InheritedTags          []InheritedTag                         `json:"inheritedTags,omitzero"`

	HostID           HostPrototypeID `json:"hostid,omitempty"`
	Host             string          `json:"host,omitempty"`
	Name             string          `json:"name,omitempty"`
	Status           string          `json:"status,omitempty"`
	TemplateID       HostPrototypeID `json:"templateid,omitempty"`
	Discover         string          `json:"discover,omitempty"`
	CustomInterfaces string          `json:"custom_interfaces,omitempty"`
	InventoryMode    string          `json:"inventory_mode,omitempty"`
	UUID             string          `json:"uuid,omitempty"`
	Flags            string          `json:"flags,omitempty"`

	GroupLinks      []HostPrototypeGroupLink      `json:"groupLinks,omitzero"`
	GroupPrototypes []HostPrototypeGroupPrototype `json:"groupPrototypes,omitzero"`
	Templates       Relation[Template]            `json:"templates,omitzero"`
	Interfaces      []HostInterface               `json:"interfaces,omitzero"`
	Tags            []Tag                         `json:"tags,omitzero"`
	Macros          []UserMacro                   `json:"macros,omitzero"`
	DiscoveryRule   SelectedObject[DiscoveryRule] `json:"discoveryRule,omitzero"`
	ParentHost      SelectedObject[Host]          `json:"parentHost,omitzero"`
}

// HostPrototypeGroupLink links a host prototype to an existing host group.
type HostPrototypeGroupLink struct {
	GroupPrototypeID GroupPrototypeID `json:"group_prototypeid,omitempty"`
	HostID           HostPrototypeID  `json:"hostid,omitempty"`
	GroupID          HostGroupID      `json:"groupid,omitempty"`
	TemplateID       TemplateID       `json:"templateid,omitempty"`
}

// HostPrototypeGroupPrototype defines a host group created per discovered host.
type HostPrototypeGroupPrototype struct {
	GroupPrototypeID GroupPrototypeID `json:"group_prototypeid,omitempty"`
	HostID           HostPrototypeID  `json:"hostid,omitempty"`
	Name             string           `json:"name,omitempty"`
	TemplateID       TemplateID       `json:"templateid,omitempty"`
}

// HostPrototypeGetParams are the parameters for hostprototype.get.
// HostPrototypeGetParams queries the list form of hostprototype.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type HostPrototypeGetParams struct {
	Inherited                    *bool     `json:"inherited,omitempty"`
	SelectDiscoveryData          Selection `json:"selectDiscoveryData,omitzero"`
	SelectDiscoveryRulePrototype Selection `json:"selectDiscoveryRulePrototype,omitzero"`
	SelectInheritedTags          Selection `json:"selectInheritedTags,omitzero"`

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
	HostIDs                []HostPrototypeID `json:"hostids,omitzero"`
	DiscoveryIDs           []DiscoveryRuleID `json:"discoveryids,omitzero"`
	SelectGroupLinks       Selection         `json:"selectGroupLinks,omitzero"`
	SelectGroupPrototypes  Selection         `json:"selectGroupPrototypes,omitzero"`
	SelectDiscoveryRule    Selection         `json:"selectDiscoveryRule,omitzero"`
	SelectParentHost       Selection         `json:"selectParentHost,omitzero"`
	SelectInterfaces       Selection         `json:"selectInterfaces,omitzero"`
	SelectTemplates        RelationSelection `json:"selectTemplates,omitempty"`
	SelectTags             Selection         `json:"selectTags,omitzero"`
	SelectMacros           Selection         `json:"selectMacros,omitzero"`
}

// Get retrieves host prototypes matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/get
func (s HostPrototypeAPI) Get(ctx context.Context, params HostPrototypeGetParams) ([]HostPrototype, error) {
	return getList[HostPrototype](ctx, s.client, "hostprototype.get", params)
}

// Count returns the number of objects matching params.
func (s HostPrototypeAPI) Count(ctx context.Context, params HostPrototypeCountParams) (uint64, error) {
	return getCount(ctx, s.client, "hostprototype.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s HostPrototypeAPI) GetMap(ctx context.Context, params HostPrototypeGetParams) (map[HostPrototypeID]HostPrototype, error) {
	return getMap[HostPrototypeID, HostPrototype](ctx, s.client, "hostprototype.get", "hostid", params)
}

// Create creates host prototypes and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/create
func (s HostPrototypeAPI) Create(ctx context.Context, hosts ...HostPrototypeCreateParams) (IDReceipt[HostPrototypeID], error) {
	return mutateIDs[HostPrototypeID](ctx, s.client, "hostprototype.create", "hostids", hosts)
}

// Update updates host prototypes and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/update
func (s HostPrototypeAPI) Update(ctx context.Context, hosts ...HostPrototypeUpdateParams) (IDReceipt[HostPrototypeID], error) {
	return updateIDs[HostPrototypeID](ctx, s.client, "hostprototype.update", "hostids", hosts)
}

// Delete deletes host prototypes by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/delete
func (s HostPrototypeAPI) Delete(ctx context.Context, ids ...HostPrototypeID) (IDReceipt[HostPrototypeID], error) {
	return deleteIDs(ctx, s.client, "hostprototype.delete", "hostids", ids)
}
