package zabbix

import "context"

// TriggerPrototypeAPI wraps the "triggerprototype" API namespace.
type TriggerPrototypeAPI struct{ client *Client }

// TriggerPrototype returns the triggerprototype service.
func (c *Client) TriggerPrototype() TriggerPrototypeAPI { return TriggerPrototypeAPI{c} }

// TriggerPrototype object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/object
type TriggerPrototype struct {
	DiscoveryData          SelectedObject[DiscoveryData]          `json:"discoveryData,omitzero"`
	DiscoveryRule          SelectedObject[DiscoveryRule]          `json:"discoveryRule,omitzero"`
	DiscoveryRulePrototype SelectedObject[DiscoveryRulePrototype] `json:"discoveryRulePrototype,omitzero"`
	Functions              []TriggerFunction                      `json:"functions,omitzero"`
	Hostgroups             []HostGroup                            `json:"hostgroups,omitzero"`
	Templategroups         []TemplateGroup                        `json:"templategroups,omitzero"`
	InheritedTags          []InheritedTag                         `json:"inheritedTags,omitzero"`

	TriggerID          TriggerPrototypeID `json:"triggerid,omitempty"`
	Description        string             `json:"description,omitempty"`
	Expression         string             `json:"expression,omitempty"`
	EventName          string             `json:"event_name,omitempty"`
	OpData             string             `json:"opdata,omitempty"`
	Comments           string             `json:"comments,omitempty"`
	Priority           string             `json:"priority,omitempty"`
	Status             string             `json:"status,omitempty"`
	Value              string             `json:"value,omitempty"`
	State              string             `json:"state,omitempty"`
	Error              string             `json:"error,omitempty"`
	TemplateID         TriggerPrototypeID `json:"templateid,omitempty"`
	Type               string             `json:"type,omitempty"`
	Flags              string             `json:"flags,omitempty"`
	RecoveryMode       string             `json:"recovery_mode,omitempty"`
	RecoveryExpression string             `json:"recovery_expression,omitempty"`
	CorrelationMode    string             `json:"correlation_mode,omitempty"`
	CorrelationTag     string             `json:"correlation_tag,omitempty"`
	ManualClose        string             `json:"manual_close,omitempty"`
	URL                string             `json:"url,omitempty"`
	URLName            string             `json:"url_name,omitempty"`
	UUID               string             `json:"uuid,omitempty"`
	Discover           string             `json:"discover,omitempty"`
	Tags               []Tag              `json:"tags,omitzero"`
	Hosts              []Host             `json:"hosts,omitzero"`
	Items              []ItemPrototype    `json:"items,omitzero"`
	Dependencies       []TriggerPrototype `json:"dependencies,omitzero"`
}

// TriggerPrototypeGetParams are the parameters for triggerprototype.get.
// TriggerPrototypeGetParams queries the list form of triggerprototype.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type TriggerPrototypeGetParams struct {
	Active                       *bool     `json:"active,omitempty"`
	Functions                    []string  `json:"functions,omitzero"`
	Group                        string    `json:"group,omitempty"`
	Host                         string    `json:"host,omitempty"`
	Inherited                    *bool     `json:"inherited,omitempty"`
	Maintenance                  *bool     `json:"maintenance,omitempty"`
	MinSeverity                  *Severity `json:"min_severity,omitempty"`
	Monitored                    *bool     `json:"monitored,omitempty"`
	Templated                    *bool     `json:"templated,omitempty"`
	ExpandExpression             *bool     `json:"expandExpression,omitempty"`
	SelectDiscoveryData          Selection `json:"selectDiscoveryData,omitzero"`
	SelectDiscoveryRule          Selection `json:"selectDiscoveryRule,omitzero"`
	SelectDiscoveryRulePrototype Selection `json:"selectDiscoveryRulePrototype,omitzero"`
	SelectFunctions              Selection `json:"selectFunctions,omitzero"`
	SelectHostGroups             Selection `json:"selectHostGroups,omitzero"`
	SelectTemplateGroups         Selection `json:"selectTemplateGroups,omitzero"`
	LimitSelects                 int       `json:"limitSelects,omitempty"`
	SelectInheritedTags          Selection `json:"selectInheritedTags,omitzero"`

	Output                 Selection            `json:"output,omitzero"`
	Filter                 Filter               `json:"filter,omitzero"`
	Search                 Search               `json:"search,omitzero"`
	SearchByAny            bool                 `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool                 `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool                 `json:"startSearch,omitempty"`
	ExcludeSearch          bool                 `json:"excludeSearch,omitempty"`
	SortField              []string             `json:"sortfield,omitzero"`
	SortOrder              []string             `json:"sortorder,omitzero"`
	Limit                  int                  `json:"limit,omitempty"`
	Editable               bool                 `json:"editable,omitempty"`
	TriggerIDs             []TriggerPrototypeID `json:"triggerids,omitzero"`
	GroupIDs               []HostGroupID        `json:"groupids,omitzero"`
	TemplateIDs            []TemplateID         `json:"templateids,omitzero"`
	HostIDs                []HostID             `json:"hostids,omitzero"`
	ItemIDs                []ItemID             `json:"itemids,omitzero"`
	DiscoveryIDs           []DiscoveryRuleID    `json:"discoveryids,omitzero"`
	SelectHosts            Selection            `json:"selectHosts,omitzero"`
	SelectItems            Selection            `json:"selectItems,omitzero"`
	SelectTags             Selection            `json:"selectTags,omitzero"`
	SelectDependencies     Selection            `json:"selectDependencies,omitzero"`
}

// Get retrieves trigger prototypes matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/get
func (s TriggerPrototypeAPI) Get(ctx context.Context, params TriggerPrototypeGetParams) ([]TriggerPrototype, error) {
	return getList[TriggerPrototype](ctx, s.client, "triggerprototype.get", params)
}

// Count returns the number of objects matching params.
func (s TriggerPrototypeAPI) Count(ctx context.Context, params TriggerPrototypeCountParams) (uint64, error) {
	return getCount(ctx, s.client, "triggerprototype.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s TriggerPrototypeAPI) GetMap(ctx context.Context, params TriggerPrototypeGetParams) (map[TriggerPrototypeID]TriggerPrototype, error) {
	return getMap[TriggerPrototypeID, TriggerPrototype](ctx, s.client, "triggerprototype.get", "triggerid", params)
}

// Create creates trigger prototypes and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/create
func (s TriggerPrototypeAPI) Create(ctx context.Context, triggers ...TriggerPrototypeCreateParams) (IDReceipt[TriggerPrototypeID], error) {
	return mutateIDs[TriggerPrototypeID](ctx, s.client, "triggerprototype.create", "triggerids", triggers)
}

// Update updates trigger prototypes and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/update
func (s TriggerPrototypeAPI) Update(ctx context.Context, triggers ...TriggerPrototypeUpdateParams) (IDReceipt[TriggerPrototypeID], error) {
	return updateIDs[TriggerPrototypeID](ctx, s.client, "triggerprototype.update", "triggerids", triggers)
}

// Delete deletes trigger prototypes by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/delete
func (s TriggerPrototypeAPI) Delete(ctx context.Context, ids ...TriggerPrototypeID) (IDReceipt[TriggerPrototypeID], error) {
	return deleteIDs(ctx, s.client, "triggerprototype.delete", "triggerids", ids)
}
