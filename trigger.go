package zabbix

import "context"

// TriggerAPI wraps the "trigger" API namespace.
type TriggerAPI struct{ client *Client }

// Trigger returns the trigger service.
func (c *Client) Trigger() TriggerAPI { return TriggerAPI{c} }

// Trigger object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/object
type Trigger struct {
	Lastchange       string                        `json:"lastchange,omitempty"`
	Hostgroups       []HostGroup                   `json:"hostgroups,omitzero"`
	Functions        []TriggerFunction             `json:"functions,omitzero"`
	DiscoveryData    SelectedObject[DiscoveryData] `json:"discoveryData,omitzero"`
	DiscoveryRule    SelectedObject[DiscoveryRule] `json:"discoveryRule,omitzero"`
	LastEvent        SelectedObject[Event]         `json:"lastEvent,omitzero"`
	Templategroups   []TemplateGroup               `json:"templategroups,omitzero"`
	TriggerDiscovery SelectedObject[DiscoveryData] `json:"triggerDiscovery,omitzero"`
	InheritedTags    []InheritedTag                `json:"inheritedTags,omitzero"`

	TriggerID          TriggerID `json:"triggerid,omitempty"`
	Description        string    `json:"description,omitempty"`
	Expression         string    `json:"expression,omitempty"`
	EventName          string    `json:"event_name,omitempty"`
	OpData             string    `json:"opdata,omitempty"`
	Comments           string    `json:"comments,omitempty"`
	Priority           string    `json:"priority,omitempty"`
	Status             string    `json:"status,omitempty"`
	Value              string    `json:"value,omitempty"`
	State              string    `json:"state,omitempty"`
	Error              string    `json:"error,omitempty"`
	TemplateID         TriggerID `json:"templateid,omitempty"`
	Type               string    `json:"type,omitempty"`
	Flags              string    `json:"flags,omitempty"`
	RecoveryMode       string    `json:"recovery_mode,omitempty"`
	RecoveryExpression string    `json:"recovery_expression,omitempty"`
	CorrelationMode    string    `json:"correlation_mode,omitempty"`
	CorrelationTag     string    `json:"correlation_tag,omitempty"`
	ManualClose        string    `json:"manual_close,omitempty"`
	URL                string    `json:"url,omitempty"`
	URLName            string    `json:"url_name,omitempty"`
	UUID               string    `json:"uuid,omitempty"`
	Tags               []Tag     `json:"tags,omitzero"`
	Hosts              []Host    `json:"hosts,omitzero"`
	Items              []Item    `json:"items,omitzero"`
	Dependencies       []Trigger `json:"dependencies,omitzero"`
}

// TriggerGetParams are the parameters for trigger.get.
// TriggerGetParams queries the list form of trigger.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type TriggerGetParams struct {
	Functions                   []string        `json:"functions,omitzero"`
	Group                       string          `json:"group,omitempty"`
	Host                        string          `json:"host,omitempty"`
	Inherited                   *bool           `json:"inherited,omitempty"`
	Templated                   *bool           `json:"templated,omitempty"`
	Dependent                   *bool           `json:"dependent,omitempty"`
	WithUnacknowledgedEvents    *bool           `json:"withUnacknowledgedEvents,omitempty"`
	WithAcknowledgedEvents      *bool           `json:"withAcknowledgedEvents,omitempty"`
	WithLastEventUnacknowledged *bool           `json:"withLastEventUnacknowledged,omitempty"`
	LastChangeSince             *int64          `json:"lastChangeSince,omitempty"`
	LastChangeTill              *int64          `json:"lastChangeTill,omitempty"`
	ExpandComment               *bool           `json:"expandComment,omitempty"`
	ExpandDescription           *bool           `json:"expandDescription,omitempty"`
	SelectHostGroups            Selection       `json:"selectHostGroups,omitzero"`
	SelectFunctions             Selection       `json:"selectFunctions,omitzero"`
	SelectDiscoveryData         Selection       `json:"selectDiscoveryData,omitzero"`
	SelectDiscoveryRule         Selection       `json:"selectDiscoveryRule,omitzero"`
	SelectLastEvent             Selection       `json:"selectLastEvent,omitzero"`
	SelectTemplateGroups        Selection       `json:"selectTemplateGroups,omitzero"`
	LimitSelects                int             `json:"limitSelects,omitempty"`
	SelectTriggerDiscovery      Selection       `json:"selectTriggerDiscovery,omitzero"`
	MaintenanceIDs              []MaintenanceID `json:"maintenanceids,omitzero"`
	InheritedTags               *bool           `json:"inheritedTags,omitempty"`
	SelectInheritedTags         Selection       `json:"selectInheritedTags,omitzero"`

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
	TriggerIDs             []TriggerID   `json:"triggerids,omitzero"`
	GroupIDs               []HostGroupID `json:"groupids,omitzero"`
	TemplateIDs            []TemplateID  `json:"templateids,omitzero"`
	HostIDs                []HostID      `json:"hostids,omitzero"`
	ItemIDs                []ItemID      `json:"itemids,omitzero"`
	Tags                   []TagFilter   `json:"tags,omitzero"`
	EvalType               int           `json:"evaltype,omitempty"`
	Monitored              bool          `json:"monitored,omitempty"`
	Active                 bool          `json:"active,omitempty"`
	Maintenance            *bool         `json:"maintenance,omitempty"`
	MinSeverity            *Severity     `json:"min_severity,omitempty"`
	OnlyTrue               bool          `json:"only_true,omitempty"`
	SkipDependent          bool          `json:"skipDependent,omitempty"`
	ExpandExpression       bool          `json:"expandExpression,omitempty"`
	SelectHosts            Selection     `json:"selectHosts,omitzero"`
	SelectItems            Selection     `json:"selectItems,omitzero"`
	SelectTags             Selection     `json:"selectTags,omitzero"`
	SelectDependencies     Selection     `json:"selectDependencies,omitzero"`
}

// Get retrieves triggers matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/get
func (s TriggerAPI) Get(ctx context.Context, params TriggerGetParams) ([]Trigger, error) {
	return getList[Trigger](ctx, s.client, "trigger.get", params)
}

// Count returns the number of objects matching params.
func (s TriggerAPI) Count(ctx context.Context, params TriggerCountParams) (uint64, error) {
	return getCount(ctx, s.client, "trigger.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s TriggerAPI) GetMap(ctx context.Context, params TriggerGetParams) (map[TriggerID]Trigger, error) {
	return getMap[TriggerID, Trigger](ctx, s.client, "trigger.get", "triggerid", params)
}

// Create creates triggers and returns the new trigger ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/create
func (s TriggerAPI) Create(ctx context.Context, triggers ...TriggerCreateParams) (IDReceipt[TriggerID], error) {
	return mutateIDs[TriggerID](ctx, s.client, "trigger.create", "triggerids", triggers)
}

// Update updates triggers and returns the affected trigger ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/update
func (s TriggerAPI) Update(ctx context.Context, triggers ...TriggerUpdateParams) (IDReceipt[TriggerID], error) {
	return updateIDs[TriggerID](ctx, s.client, "trigger.update", "triggerids", triggers)
}

// Delete deletes triggers by id and returns the deleted trigger ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/delete
func (s TriggerAPI) Delete(ctx context.Context, triggerIDs ...TriggerID) (IDReceipt[TriggerID], error) {
	return deleteIDs(ctx, s.client, "trigger.delete", "triggerids", triggerIDs)
}
