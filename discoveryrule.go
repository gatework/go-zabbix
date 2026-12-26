package zabbix

import "context"

// DiscoveryRuleAPI wraps the "discoveryrule" API namespace (LLD rules).
type DiscoveryRuleAPI struct{ client *Client }

// DiscoveryRule returns the discoveryrule service.
func (c *Client) DiscoveryRule() DiscoveryRuleAPI { return DiscoveryRuleAPI{c} }

// DiscoveryRule object (low-level discovery rule).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object
type DiscoveryRule struct {
	Flags                   string                           `json:"flags,omitempty"`
	AllowTraps              string                           `json:"allow_traps,omitempty"`
	FollowRedirects         string                           `json:"follow_redirects,omitempty"`
	Headers                 []ItemHTTPField                  `json:"headers,omitzero"`
	HTTPProxy               string                           `json:"http_proxy,omitempty"`
	OutputFormat            string                           `json:"output_format,omitempty"`
	Parameters              []ItemHTTPField                  `json:"parameters,omitzero"`
	PostType                string                           `json:"post_type,omitempty"`
	Posts                   string                           `json:"posts,omitempty"`
	PrivateKey              string                           `json:"privatekey,omitempty"`
	PublicKey               string                           `json:"publickey,omitempty"`
	QueryFields             []ItemHTTPField                  `json:"query_fields,omitzero"`
	RequestMethod           string                           `json:"request_method,omitempty"`
	RetrieveMode            string                           `json:"retrieve_mode,omitempty"`
	SSLCertFile             string                           `json:"ssl_cert_file,omitempty"`
	SSLKeyFile              string                           `json:"ssl_key_file,omitempty"`
	SSLKeyPassword          string                           `json:"ssl_key_password,omitempty"`
	StatusCodes             string                           `json:"status_codes,omitempty"`
	UUID                    string                           `json:"uuid,omitempty"`
	VerifyHost              string                           `json:"verify_host,omitempty"`
	VerifyPeer              string                           `json:"verify_peer,omitempty"`
	Query                   SelectedObject[TelemetryQuery]   `json:"query,omitzero"`
	TimeShift               string                           `json:"time_shift,omitempty"`
	LookbackLimit           string                           `json:"lookback_limit,omitempty"`
	Granularity             string                           `json:"granularity,omitempty"`
	DiscoveryData           SelectedObject[DiscoveryData]    `json:"discoveryData,omitzero"`
	DiscoveryRulePrototypes Relation[DiscoveryRulePrototype] `json:"discoveryRulePrototypes,omitzero"`
	Graphs                  Relation[GraphPrototype]         `json:"graphs,omitzero"`
	HostPrototypes          Relation[HostPrototype]          `json:"hostPrototypes,omitzero"`
	Items                   Relation[ItemPrototype]          `json:"items,omitzero"`
	Triggers                Relation[TriggerPrototype]       `json:"triggers,omitzero"`
	LLDRuleOverrides        []LLDOverride                    `json:"overrides,omitzero"`

	ItemID              DiscoveryRuleID                     `json:"itemid,omitempty"`
	HostID              HostID                              `json:"hostid,omitempty"`
	Name                string                              `json:"name,omitempty"`
	Key                 string                              `json:"key_,omitempty"`
	Type                string                              `json:"type,omitempty"`
	Delay               string                              `json:"delay,omitempty"`
	Status              string                              `json:"status,omitempty"`
	State               string                              `json:"state,omitempty"`
	Error               string                              `json:"error,omitempty"`
	Lifetime            string                              `json:"lifetime,omitempty"`
	LifetimeType        string                              `json:"lifetime_type,omitempty"`
	EnabledLifetime     string                              `json:"enabled_lifetime,omitempty"`
	EnabledLifetimeType string                              `json:"enabled_lifetime_type,omitempty"`
	Description         string                              `json:"description,omitempty"`
	TemplateID          DiscoveryRuleID                     `json:"templateid,omitempty"`
	InterfaceID         HostInterfaceID                     `json:"interfaceid,omitempty"`
	Params              string                              `json:"params,omitempty"`
	SNMPOID             string                              `json:"snmp_oid,omitempty"`
	MasterItemID        ItemID                              `json:"master_itemid,omitempty"`
	URL                 string                              `json:"url,omitempty"`
	IPMISensor          string                              `json:"ipmi_sensor,omitempty"`
	JMXEndpoint         string                              `json:"jmx_endpoint,omitempty"`
	Timeout             string                              `json:"timeout,omitempty"`
	TrapperHosts        string                              `json:"trapper_hosts,omitempty"`
	Username            string                              `json:"username,omitempty"`
	Password            string                              `json:"password,omitempty"`
	AuthType            string                              `json:"authtype,omitempty"`
	Filter              SelectedObject[DiscoveryRuleFilter] `json:"filter,omitzero"`
	LLDMacroPaths       []DiscoveryRuleLLDMacroPath         `json:"lld_macro_paths,omitzero"`
	Preprocessing       []DiscoveryRulePreprocessing        `json:"preprocessing,omitzero"`
	Hosts               []Host                              `json:"hosts,omitzero"`
}

// DiscoveryRuleLLDMacroPath maps an LLD macro to a JSONPath.
type DiscoveryRuleLLDMacroPath struct {
	LLDMacro string `json:"lld_macro,omitempty"`
	Path     string `json:"path,omitempty"`
}

// DiscoveryRuleFilter is a low-level discovery filter selected by selectFilter.
type DiscoveryRuleFilter struct {
	EvalType    string                         `json:"evaltype,omitempty"`
	Formula     string                         `json:"formula,omitempty"`
	EvalFormula string                         `json:"eval_formula,omitempty"`
	Conditions  []DiscoveryRuleFilterCondition `json:"conditions,omitzero"`
}

// DiscoveryRuleFilterCondition tests one low-level discovery macro.
type DiscoveryRuleFilterCondition struct {
	Macro     string `json:"macro,omitempty"`
	Value     string `json:"value,omitempty"`
	FormulaID string `json:"formulaid,omitempty"`
	Operator  string `json:"operator,omitempty"`
}

// DiscoveryRulePreprocessing is a preprocessing step for an LLD rule.
type DiscoveryRulePreprocessing struct {
	Type               string `json:"type,omitempty"`
	Params             string `json:"params,omitempty"`
	ErrorHandler       string `json:"error_handler,omitempty"`
	ErrorHandlerParams string `json:"error_handler_params,omitempty"`
}

// DiscoveryRuleGetParams are the parameters for discoveryrule.get.
// DiscoveryRuleGetParams queries the list form of discoveryrule.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type DiscoveryRuleGetParams struct {
	SelectDiscoveryData           Selection         `json:"selectDiscoveryData,omitzero"`
	SelectDiscoveryRulePrototypes RelationSelection `json:"selectDiscoveryRulePrototypes,omitempty"`
	SelectGraphs                  RelationSelection `json:"selectGraphs,omitempty"`
	SelectHostPrototypes          RelationSelection `json:"selectHostPrototypes,omitempty"`
	SelectItems                   RelationSelection `json:"selectItems,omitempty"`
	SelectTriggers                RelationSelection `json:"selectTriggers,omitempty"`
	SelectOverrides               Selection         `json:"selectOverrides,omitzero"`
	LimitSelects                  int               `json:"limitSelects,omitempty"`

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
	ItemIDs                []DiscoveryRuleID `json:"itemids,omitzero"`
	HostIDs                []HostID          `json:"hostids,omitzero"`
	GroupIDs               []HostGroupID     `json:"groupids,omitzero"`
	TemplateIDs            []TemplateID      `json:"templateids,omitzero"`
	InterfaceIDs           []HostInterfaceID `json:"interfaceids,omitzero"`
	Inherited              *bool             `json:"inherited,omitempty"`
	Templated              *bool             `json:"templated,omitempty"`
	Monitored              *bool             `json:"monitored,omitempty"`
	SelectHosts            Selection         `json:"selectHosts,omitzero"`
	SelectFilter           Selection         `json:"selectFilter,omitzero"`
	SelectLLDMacroPaths    Selection         `json:"selectLLDMacroPaths,omitzero"`
	SelectPreprocessing    Selection         `json:"selectPreprocessing,omitzero"`
}

// Get retrieves LLD rules matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/get
func (s DiscoveryRuleAPI) Get(ctx context.Context, params DiscoveryRuleGetParams) ([]DiscoveryRule, error) {
	return getList[DiscoveryRule](ctx, s.client, "discoveryrule.get", params)
}

// Count returns the number of objects matching params.
func (s DiscoveryRuleAPI) Count(ctx context.Context, params DiscoveryRuleCountParams) (uint64, error) {
	return getCount(ctx, s.client, "discoveryrule.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s DiscoveryRuleAPI) GetMap(ctx context.Context, params DiscoveryRuleGetParams) (map[DiscoveryRuleID]DiscoveryRule, error) {
	return getMap[DiscoveryRuleID, DiscoveryRule](ctx, s.client, "discoveryrule.get", "itemid", params)
}

// Create creates LLD rules and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/create
func (s DiscoveryRuleAPI) Create(ctx context.Context, rules ...DiscoveryRuleCreateParams) (IDReceipt[DiscoveryRuleID], error) {
	return mutateIDs[DiscoveryRuleID](ctx, s.client, "discoveryrule.create", "itemids", rules)
}

// Update updates LLD rules and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/update
func (s DiscoveryRuleAPI) Update(ctx context.Context, rules ...DiscoveryRuleUpdateParams) (IDReceipt[DiscoveryRuleID], error) {
	return updateIDs[DiscoveryRuleID](ctx, s.client, "discoveryrule.update", "itemids", rules)
}

// Delete deletes LLD rules by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/delete
func (s DiscoveryRuleAPI) Delete(ctx context.Context, ids ...DiscoveryRuleID) (IDReceipt[DiscoveryRuleID], error) {
	return deleteIDs(ctx, s.client, "discoveryrule.delete", "ruleids", ids)
}
