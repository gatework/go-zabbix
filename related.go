package zabbix

import "encoding/json"

// ProxyAPM models proxy configuration.
type ProxyAPM struct {
	DataCollectionStatus         string                 `json:"data_collection_status,omitempty"`
	MaxMessagesPerSecond         string                 `json:"max_messages_per_second,omitempty"`
	AdditionalResourceAttributes []APMResourceAttribute `json:"additional_resource_attributes,omitzero"`
}

// APMResourceAttribute models proxy configuration.
type APMResourceAttribute struct {
	Key        string `json:"key,omitempty"`
	Value      string `json:"value,omitempty"`
	SignalType string `json:"signal_type,omitempty"`
}

// APMDatabase models settings configuration.
type APMDatabase struct {
	Status             string `json:"status,omitempty"`
	URL                string `json:"url,omitempty"`
	AuthenticationType string `json:"authentication_type,omitempty"`
	Username           string `json:"username,omitempty"`
	DB                 string `json:"db,omitempty"`
	SSLVerifyPeer      string `json:"ssl_verify_peer,omitempty"`
	SSLVerifyHost      string `json:"ssl_verify_host,omitempty"`
}

// MaintenanceEventName models maintenance configuration.
type MaintenanceEventName struct {
	Operator string `json:"operator,omitempty"`
	Value    string `json:"value,omitempty"`
}

// APMFilter models usergroup configuration.
type APMFilter struct {
	Key        string `json:"key,omitempty"`
	Value      string `json:"value,omitempty"`
	SignalType string `json:"signal_type,omitempty"`
}

// TelemetryQuery models item configuration.
type TelemetryQuery struct {
	SignalType        string                 `json:"signal_type,omitempty"`
	MetricPointType   string                 `json:"metric_point_type,omitempty"`
	Columns           []TelemetryColumn      `json:"columns,omitzero"`
	AggregatedColumns []TelemetryAggregation `json:"aggregated_columns,omitzero"`
	Filter            *TelemetryFilter       `json:"filter,omitempty"`
}

// TelemetryColumn models item configuration.
type TelemetryColumn struct {
	Column       string `json:"column,omitempty"`
	AttributeKey string `json:"attribute_key,omitempty"`
}

// TelemetryAggregation models item configuration.
type TelemetryAggregation struct {
	Column     string   `json:"column,omitempty"`
	Function   string   `json:"function,omitempty"`
	Parameters []string `json:"parameters,omitzero"`
	Alias      string   `json:"alias,omitempty"`
}

// TelemetryFilter models item configuration.
type TelemetryFilter struct {
	Conditions  []TelemetryCondition `json:"conditions,omitzero"`
	EvalType    string               `json:"evaltype,omitempty"`
	EvalFormula string               `json:"eval_formula,omitempty"`
	Formula     string               `json:"formula,omitempty"`
}

// TelemetryCondition models item configuration.
type TelemetryCondition struct {
	Column       string `json:"column,omitempty"`
	AttributeKey string `json:"attribute_key,omitempty"`
	Operator     string `json:"operator,omitempty"`
	Value        string `json:"value,omitempty"`
	FormulaID    string `json:"formulaid,omitempty"`
}

// LLDOverride models discoveryrule configuration.
type LLDOverride struct {
	Name       string               `json:"name,omitempty"`
	Step       string               `json:"step,omitempty"`
	Stop       string               `json:"stop,omitempty"`
	Filter     *DiscoveryRuleFilter `json:"filter,omitempty"`
	Operations []LLDOperation       `json:"operations,omitzero"`
}

// LLDOperation models discoveryrule configuration.
type LLDOperation struct {
	Operationobject string        `json:"operationobject,omitempty"`
	Operator        string        `json:"operator,omitempty"`
	Value           string        `json:"value,omitempty"`
	Opstatus        *LLDStatus    `json:"opstatus,omitempty"`
	Opdiscover      *LLDDiscover  `json:"opdiscover,omitempty"`
	Opperiod        *LLDPeriod    `json:"opperiod,omitempty"`
	Ophistory       *LLDHistory   `json:"ophistory,omitempty"`
	Optrends        *LLDTrends    `json:"optrends,omitempty"`
	Opseverity      *LLDSeverity  `json:"opseverity,omitempty"`
	Optag           []LLDTag      `json:"optag,omitzero"`
	Optemplate      []LLDTemplate `json:"optemplate,omitzero"`
	Opinventory     *LLDInventory `json:"opinventory,omitempty"`
}

// LLDStatus models discoveryrule configuration.
type LLDStatus struct {
	Status string `json:"status,omitempty"`
}

// LLDDiscover models discoveryrule configuration.
type LLDDiscover struct {
	Discover string `json:"discover,omitempty"`
}

// LLDPeriod models discoveryrule configuration.
type LLDPeriod struct {
	Delay string `json:"delay,omitempty"`
}

// LLDHistory models discoveryrule configuration.
type LLDHistory struct {
	History string `json:"history,omitempty"`
}

// LLDTrends models discoveryrule configuration.
type LLDTrends struct {
	Trends string `json:"trends,omitempty"`
}

// LLDSeverity models discoveryrule configuration.
type LLDSeverity struct {
	Severity string `json:"severity,omitempty"`
}

// LLDTag models discoveryrule configuration.
type LLDTag struct {
	Tag   string `json:"tag,omitempty"`
	Value string `json:"value,omitempty"`
}

// LLDTemplate models discoveryrule configuration.
type LLDTemplate struct {
	TemplateID TemplateID `json:"templateid,omitempty"`
}

// LLDInventory models discoveryrule configuration.
type LLDInventory struct {
	InventoryMode string `json:"inventory_mode,omitempty"`
}

// ProxyAPMInput models proxy configuration.
type ProxyAPMInput struct {
	DataCollectionStatus         *int                        `json:"data_collection_status,omitempty"`
	MaxMessagesPerSecond         *int                        `json:"max_messages_per_second,omitempty"`
	AdditionalResourceAttributes []APMResourceAttributeInput `json:"additional_resource_attributes,omitzero"`
}

// APMResourceAttributeInput models proxy configuration.
type APMResourceAttributeInput struct {
	Key        *string `json:"key,omitempty"`
	Value      *string `json:"value,omitempty"`
	SignalType *int    `json:"signal_type,omitempty"`
}

// APMDatabaseInput models settings configuration.
type APMDatabaseInput struct {
	Status             *int    `json:"status,omitempty"`
	URL                *string `json:"url,omitempty"`
	AuthenticationType *int    `json:"authentication_type,omitempty"`
	Username           *string `json:"username,omitempty"`
	Password           *string `json:"password,omitempty"`
	DB                 *string `json:"db,omitempty"`
	SSLVerifyPeer      *int    `json:"ssl_verify_peer,omitempty"`
	SSLVerifyHost      *int    `json:"ssl_verify_host,omitempty"`
}

// MaintenanceEventNameInput models maintenance configuration.
type MaintenanceEventNameInput struct {
	Operator *int    `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

// APMFilterInput models usergroup configuration.
type APMFilterInput struct {
	Key        *string `json:"key,omitempty"`
	Value      *string `json:"value,omitempty"`
	SignalType *int    `json:"signal_type,omitempty"`
}

// TelemetryQueryInput models item configuration.
type TelemetryQueryInput struct {
	SignalType        *int                        `json:"signal_type,omitempty"`
	MetricPointType   *int                        `json:"metric_point_type,omitempty"`
	Columns           []TelemetryColumnInput      `json:"columns,omitzero"`
	AggregatedColumns []TelemetryAggregationInput `json:"aggregated_columns,omitzero"`
	Filter            *TelemetryFilterInput       `json:"filter,omitempty"`
}

// TelemetryColumnInput models item configuration.
type TelemetryColumnInput struct {
	Column       *string `json:"column,omitempty"`
	AttributeKey *string `json:"attribute_key,omitempty"`
}

// TelemetryAggregationInput models item configuration.
type TelemetryAggregationInput struct {
	Column     *string  `json:"column,omitempty"`
	Function   *int     `json:"function,omitempty"`
	Parameters []string `json:"parameters,omitzero"`
	Alias      *string  `json:"alias,omitempty"`
}

// TelemetryFilterInput models item configuration.
type TelemetryFilterInput struct {
	Conditions []TelemetryConditionInput `json:"conditions,omitzero"`
	EvalType   *int                      `json:"evaltype,omitempty"`
	Formula    *string                   `json:"formula,omitempty"`
}

// TelemetryConditionInput models item configuration.
type TelemetryConditionInput struct {
	Column       *string `json:"column,omitempty"`
	AttributeKey *string `json:"attribute_key,omitempty"`
	Operator     *int    `json:"operator,omitempty"`
	Value        *string `json:"value,omitempty"`
	FormulaID    *string `json:"formulaid,omitempty"`
}

// LLDOverrideInput models discoveryrule configuration.
type LLDOverrideInput struct {
	Name       *string               `json:"name,omitempty"`
	Step       *int                  `json:"step,omitempty"`
	Stop       *int                  `json:"stop,omitempty"`
	Filter     *DiscoveryFilterInput `json:"filter,omitempty"`
	Operations []LLDOperationInput   `json:"operations,omitzero"`
}

// LLDOperationInput models discoveryrule configuration.
type LLDOperationInput struct {
	Operationobject *int               `json:"operationobject,omitempty"`
	Operator        *int               `json:"operator,omitempty"`
	Value           *string            `json:"value,omitempty"`
	Opstatus        *LLDStatusInput    `json:"opstatus,omitempty"`
	Opdiscover      *LLDDiscoverInput  `json:"opdiscover,omitempty"`
	Opperiod        *LLDPeriodInput    `json:"opperiod,omitempty"`
	Ophistory       *LLDHistoryInput   `json:"ophistory,omitempty"`
	Optrends        *LLDTrendsInput    `json:"optrends,omitempty"`
	Opseverity      *LLDSeverityInput  `json:"opseverity,omitempty"`
	Optag           []LLDTagInput      `json:"optag,omitzero"`
	Optemplate      []LLDTemplateInput `json:"optemplate,omitzero"`
	Opinventory     *LLDInventoryInput `json:"opinventory,omitempty"`
}

// LLDStatusInput models discoveryrule configuration.
type LLDStatusInput struct {
	Status *int `json:"status,omitempty"`
}

// LLDDiscoverInput models discoveryrule configuration.
type LLDDiscoverInput struct {
	Discover *int `json:"discover,omitempty"`
}

// LLDPeriodInput models discoveryrule configuration.
type LLDPeriodInput struct {
	Delay *string `json:"delay,omitempty"`
}

// LLDHistoryInput models discoveryrule configuration.
type LLDHistoryInput struct {
	History *string `json:"history,omitempty"`
}

// LLDTrendsInput models discoveryrule configuration.
type LLDTrendsInput struct {
	Trends *string `json:"trends,omitempty"`
}

// LLDSeverityInput models discoveryrule configuration.
type LLDSeverityInput struct {
	Severity *int `json:"severity,omitempty"`
}

// LLDTagInput models discoveryrule configuration.
type LLDTagInput struct {
	Tag   *string `json:"tag,omitempty"`
	Value *string `json:"value,omitempty"`
}

// LLDTemplateInput models discoveryrule configuration.
type LLDTemplateInput struct {
	TemplateID *TemplateID `json:"templateid,omitempty"`
}

// LLDInventoryInput models discoveryrule configuration.
type LLDInventoryInput struct {
	InventoryMode *int `json:"inventory_mode,omitempty"`
}

// InheritedTag models item configuration.
type InheritedTag struct {
	Tag      string `json:"tag,omitempty"`
	Value    string `json:"value,omitempty"`
	Object   string `json:"object,omitempty"`
	ObjectID string `json:"objectid,omitempty"`
}

// ProvisionMedia models userdirectory configuration.
type ProvisionMedia struct {
	UserDirectoryMediaID UserDirectoryMediaID `json:"userdirectory_mediaid,omitempty"`
	Name                 string               `json:"name,omitempty"`
	MediaTypeID          MediaTypeID          `json:"mediatypeid,omitempty"`
	Attribute            string               `json:"attribute,omitempty"`
	Active               string               `json:"active,omitempty"`
	Severity             string               `json:"severity,omitempty"`
	Period               string               `json:"period,omitempty"`
}

// ProvisionGroup models userdirectory configuration.
type ProvisionGroup struct {
	Name       string      `json:"name,omitempty"`
	RoleID     RoleID      `json:"roleid,omitempty"`
	UserGroups []UserGroup `json:"user_groups,omitzero"`
}

// ProxyRef describes the ProxyRef object.
type ProxyRef struct {
	ProxyID ProxyID `json:"proxyid"`
}

// ProxyGroupRef describes the ProxyGroupRef object.
type ProxyGroupRef struct {
	ProxyGroupID ProxyGroupID `json:"proxy_groupid"`
}

// EventURL describes the EventURL object.
type EventURL struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

// TriggerFunction describes the TriggerFunction object.
type TriggerFunction struct {
	FunctionID FunctionID `json:"functionid,omitempty"`
	ItemID     ItemID     `json:"itemid,omitempty"`
	Function   string     `json:"function,omitempty"`
	Parameter  string     `json:"parameter,omitempty"`
}

// ServicePeriod describes the ServicePeriod object.
type ServicePeriod struct {
	PeriodFrom int64 `json:"period_from"`
	PeriodTo   int64 `json:"period_to"`
}

// ServiceTimeline describes the ServiceTimeline object.
type ServiceTimeline struct {
	StartValue string         `json:"start_value,omitempty"`
	Alarms     []ServiceAlarm `json:"alarms,omitzero"`
}

// ServiceAlarm describes the ServiceAlarm object.
type ServiceAlarm struct {
	Clock string `json:"clock,omitempty"`
	Value string `json:"value,omitempty"`
}

// DiscoveryData describes the DiscoveryData object.
type DiscoveryData struct {
	ParentHostID           HostID             `json:"parent_hostid,omitempty"`
	ParentItemID           ItemID             `json:"parent_itemid,omitempty"`
	ParentTriggerID        TriggerID          `json:"parent_triggerid,omitempty"`
	ParentGraphID          GraphID            `json:"parent_graphid,omitempty"`
	ParentGroupPrototypeID GroupPrototypeID   `json:"parent_group_prototypeid,omitempty"`
	Key                    string             `json:"key_,omitempty"`
	Lastcheck              string             `json:"lastcheck,omitempty"`
	TSDelete               string             `json:"ts_delete,omitempty"`
	TSDisable              string             `json:"ts_disable,omitempty"`
	DisableSource          string             `json:"disable_source,omitempty"`
	Status                 string             `json:"status,omitempty"`
	Name                   string             `json:"name,omitempty"`
	Host                   string             `json:"host,omitempty"`
	HostID                 HostID             `json:"hostid,omitempty"`
	ItemID                 ItemID             `json:"itemid,omitempty"`
	TriggerID              TriggerID          `json:"triggerid,omitempty"`
	GraphID                GraphID            `json:"graphid,omitempty"`
	GroupID                HostGroupID        `json:"groupid,omitempty"`
	HostDiscoveryID        HostDiscoveryID    `json:"host_discoveryid,omitempty"`
	ItemdiscoveryID        ItemDiscoveryID    `json:"itemdiscoveryid,omitempty"`
	TriggerdiscoveryID     TriggerDiscoveryID `json:"triggerdiscoveryid,omitempty"`
	GraphdiscoveryID       GraphDiscoveryID   `json:"graphdiscoveryid,omitempty"`
	GroupdiscoveryID       GroupDiscoveryID   `json:"groupdiscoveryid,omitempty"`
}

// MapElementURL contains map properties.
type MapElementURL struct {
	SysmapelementurlID MapElementURLID `json:"sysmapelementurlid,omitempty"`
	Name               string          `json:"name,omitempty"`
	URL                string          `json:"url,omitempty"`
	SelementID         MapElementID    `json:"selementid,omitempty"`
}

// MapLinkTrigger contains map properties.
type MapLinkTrigger struct {
	TriggerID TriggerID `json:"triggerid,omitempty"`
	Color     string    `json:"color,omitempty"`
	Drawtype  string    `json:"drawtype,omitempty"`
}

// MapLinkIndicator contains map properties.
type MapLinkIndicator struct {
	Pattern   string `json:"pattern,omitempty"`
	SortOrder string `json:"sortorder,omitempty"`
	Threshold string `json:"threshold,omitempty"`
	Drawtype  string `json:"drawtype,omitempty"`
	Color     string `json:"color,omitempty"`
}

// MacroConfig contains usermacro properties.
type MacroConfig struct {
	Type        string          `json:"type,omitempty"`
	Label       string          `json:"label,omitempty"`
	Description string          `json:"description,omitempty"`
	Priority    string          `json:"priority,omitempty"`
	Required    string          `json:"required,omitempty"`
	Regex       string          `json:"regex,omitempty"`
	SectionName string          `json:"section_name,omitempty"`
	Options     json.RawMessage `json:"options,omitzero"`
}

// MapObject identifies the target of a network map element.
type MapObject struct {
	HostID    HostID      `json:"hostid,omitempty"`
	GroupID   HostGroupID `json:"groupid,omitempty"`
	SysmapID  MapID       `json:"sysmapid,omitempty"`
	TriggerID TriggerID   `json:"triggerid,omitempty"`
}

// MapElementURLInput contains map properties.
type MapElementURLInput struct {
	Name *string `json:"name,omitempty"`
	URL  *string `json:"url,omitempty"`
}

// MapLinkTriggerInput contains map properties.
type MapLinkTriggerInput struct {
	TriggerID *TriggerID `json:"triggerid,omitempty"`
	Color     *string    `json:"color,omitempty"`
	Drawtype  *int       `json:"drawtype,omitempty"`
}

// MapLinkIndicatorInput contains map properties.
type MapLinkIndicatorInput struct {
	Pattern   *string `json:"pattern,omitempty"`
	SortOrder *int    `json:"sortorder,omitempty"`
	Threshold *string `json:"threshold,omitempty"`
	Drawtype  *int    `json:"drawtype,omitempty"`
	Color     *string `json:"color,omitempty"`
}

// MacroConfigInput contains usermacro properties.
type MacroConfigInput struct {
	Type        *int            `json:"type,omitempty"`
	Label       *string         `json:"label,omitempty"`
	Description *string         `json:"description,omitempty"`
	Priority    *int            `json:"priority,omitempty"`
	Required    *int            `json:"required,omitempty"`
	Regex       *string         `json:"regex,omitempty"`
	SectionName *string         `json:"section_name,omitempty"`
	Options     json.RawMessage `json:"options,omitzero"`
}
