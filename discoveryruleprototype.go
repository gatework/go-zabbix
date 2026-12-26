package zabbix

import "context"

// DiscoveryRulePrototypeAPI provides the discoveryruleprototype methods.
type DiscoveryRulePrototypeAPI struct{ client *Client }

// DiscoveryRulePrototype returns the discoveryruleprototype service.
func (c *Client) DiscoveryRulePrototype() DiscoveryRulePrototypeAPI {
	return DiscoveryRulePrototypeAPI{c}
}

// DiscoveryRulePrototype describes the DiscoveryRulePrototype object.
type DiscoveryRulePrototype struct {
	Discover                string                                 `json:"discover,omitempty"`
	DiscoveryRule           SelectedObject[DiscoveryRule]          `json:"discoveryRule,omitzero"`
	DiscoveryRulePrototype  SelectedObject[DiscoveryRulePrototype] `json:"discoveryRulePrototype,omitzero"`
	DiscoveryRulePrototypes Relation[DiscoveryRulePrototype]       `json:"discoveryRulePrototypes,omitzero"`
	Graphs                  Relation[GraphPrototype]               `json:"graphs,omitzero"`
	HostPrototypes          Relation[HostPrototype]                `json:"hostPrototypes,omitzero"`
	Hosts                   []Host                                 `json:"hosts,omitzero"`
	Items                   Relation[ItemPrototype]                `json:"items,omitzero"`
	Triggers                Relation[TriggerPrototype]             `json:"triggers,omitzero"`
	LLDRuleOverrides        []LLDOverride                          `json:"overrides,omitzero"`

	Filter              SelectedObject[DiscoveryRuleFilter] `json:"filter,omitzero"`
	LLDMacroPaths       []DiscoveryRuleLLDMacroPath         `json:"lld_macro_paths,omitzero"`
	Preprocessing       []DiscoveryRulePreprocessing        `json:"preprocessing,omitzero"`
	ItemID              DiscoveryRulePrototypeID            `json:"itemid,omitempty"`
	RuleID              DiscoveryRuleID                     `json:"ruleid,omitempty"`
	Delay               string                              `json:"delay,omitempty"`
	HostID              HostID                              `json:"hostid,omitempty"`
	Flags               string                              `json:"flags,omitempty"`
	InterfaceID         HostInterfaceID                     `json:"interfaceid,omitempty"`
	Key                 string                              `json:"key_,omitempty"`
	Name                string                              `json:"name,omitempty"`
	Type                string                              `json:"type,omitempty"`
	URL                 string                              `json:"url,omitempty"`
	AllowTraps          string                              `json:"allow_traps,omitempty"`
	AuthType            string                              `json:"authtype,omitempty"`
	Description         string                              `json:"description,omitempty"`
	Error               string                              `json:"error,omitempty"`
	FollowRedirects     string                              `json:"follow_redirects,omitempty"`
	Headers             []ItemHTTPField                     `json:"headers,omitzero"`
	HTTPProxy           string                              `json:"http_proxy,omitempty"`
	IPMISensor          string                              `json:"ipmi_sensor,omitempty"`
	JMXEndpoint         string                              `json:"jmx_endpoint,omitempty"`
	Lifetime            string                              `json:"lifetime,omitempty"`
	LifetimeType        string                              `json:"lifetime_type,omitempty"`
	EnabledLifetime     string                              `json:"enabled_lifetime,omitempty"`
	EnabledLifetimeType string                              `json:"enabled_lifetime_type,omitempty"`
	MasterItemID        ItemID                              `json:"master_itemid,omitempty"`
	OutputFormat        string                              `json:"output_format,omitempty"`
	Params              string                              `json:"params,omitempty"`
	Parameters          []ItemHTTPField                     `json:"parameters,omitzero"`
	Password            string                              `json:"password,omitempty"`
	PostType            string                              `json:"post_type,omitempty"`
	Posts               string                              `json:"posts,omitempty"`
	PrivateKey          string                              `json:"privatekey,omitempty"`
	PublicKey           string                              `json:"publickey,omitempty"`
	QueryFields         []ItemHTTPField                     `json:"query_fields,omitzero"`
	RequestMethod       string                              `json:"request_method,omitempty"`
	RetrieveMode        string                              `json:"retrieve_mode,omitempty"`
	SNMPOID             string                              `json:"snmp_oid,omitempty"`
	SSLCertFile         string                              `json:"ssl_cert_file,omitempty"`
	SSLKeyFile          string                              `json:"ssl_key_file,omitempty"`
	SSLKeyPassword      string                              `json:"ssl_key_password,omitempty"`
	State               string                              `json:"state,omitempty"`
	Status              string                              `json:"status,omitempty"`
	StatusCodes         string                              `json:"status_codes,omitempty"`
	TemplateID          DiscoveryRulePrototypeID            `json:"templateid,omitempty"`
	Timeout             string                              `json:"timeout,omitempty"`
	TrapperHosts        string                              `json:"trapper_hosts,omitempty"`
	Username            string                              `json:"username,omitempty"`
	UUID                string                              `json:"uuid,omitempty"`
	VerifyHost          string                              `json:"verify_host,omitempty"`
	VerifyPeer          string                              `json:"verify_peer,omitempty"`
	Query               SelectedObject[TelemetryQuery]      `json:"query,omitzero"`
	TimeShift           string                              `json:"time_shift,omitempty"`
	LookbackLimit       string                              `json:"lookback_limit,omitempty"`
	Granularity         string                              `json:"granularity,omitempty"`
}

// DiscoveryRulePrototypeCreateParams describes the DiscoveryRulePrototypeCreateParams object.
type DiscoveryRulePrototypeCreateParams struct {
	Discover            *int                          `json:"discover,omitempty"`
	Filter              *DiscoveryFilterInput         `json:"filter,omitempty"`
	LLDMacroPaths       []LLDMacroPathInput           `json:"lld_macro_paths,omitzero"`
	Preprocessing       []DiscoveryPreprocessingInput `json:"preprocessing,omitzero"`
	Overrides           []LLDOverrideInput            `json:"overrides,omitzero"`
	RuleID              DiscoveryRuleID               `json:"ruleid"`
	Delay               *string                       `json:"delay,omitempty"`
	HostID              HostID                        `json:"hostid"`
	InterfaceID         *HostInterfaceID              `json:"interfaceid,omitempty"`
	Key                 string                        `json:"key_"`
	Name                string                        `json:"name"`
	Type                int                           `json:"type"`
	URL                 *string                       `json:"url,omitempty"`
	AllowTraps          *int                          `json:"allow_traps,omitempty"`
	AuthType            *int                          `json:"authtype,omitempty"`
	Description         *string                       `json:"description,omitempty"`
	FollowRedirects     *int                          `json:"follow_redirects,omitempty"`
	Headers             []ItemHTTPFieldInput          `json:"headers,omitzero"`
	HTTPProxy           *string                       `json:"http_proxy,omitempty"`
	IPMISensor          *string                       `json:"ipmi_sensor,omitempty"`
	JMXEndpoint         *string                       `json:"jmx_endpoint,omitempty"`
	Lifetime            *string                       `json:"lifetime,omitempty"`
	LifetimeType        *int                          `json:"lifetime_type,omitempty"`
	EnabledLifetime     *string                       `json:"enabled_lifetime,omitempty"`
	EnabledLifetimeType *int                          `json:"enabled_lifetime_type,omitempty"`
	MasterItemID        *ItemID                       `json:"master_itemid,omitempty"`
	OutputFormat        *int                          `json:"output_format,omitempty"`
	Params              *string                       `json:"params,omitempty"`
	Parameters          []ItemHTTPFieldInput          `json:"parameters,omitzero"`
	Password            *string                       `json:"password,omitempty"`
	PostType            *int                          `json:"post_type,omitempty"`
	Posts               *string                       `json:"posts,omitempty"`
	PrivateKey          *string                       `json:"privatekey,omitempty"`
	PublicKey           *string                       `json:"publickey,omitempty"`
	QueryFields         []ItemHTTPFieldInput          `json:"query_fields,omitzero"`
	RequestMethod       *int                          `json:"request_method,omitempty"`
	RetrieveMode        *int                          `json:"retrieve_mode,omitempty"`
	SNMPOID             *string                       `json:"snmp_oid,omitempty"`
	SSLCertFile         *string                       `json:"ssl_cert_file,omitempty"`
	SSLKeyFile          *string                       `json:"ssl_key_file,omitempty"`
	SSLKeyPassword      *string                       `json:"ssl_key_password,omitempty"`
	Status              *int                          `json:"status,omitempty"`
	StatusCodes         *string                       `json:"status_codes,omitempty"`
	Timeout             *string                       `json:"timeout,omitempty"`
	TrapperHosts        *string                       `json:"trapper_hosts,omitempty"`
	Username            *string                       `json:"username,omitempty"`
	UUID                *string                       `json:"uuid,omitempty"`
	VerifyHost          *int                          `json:"verify_host,omitempty"`
	VerifyPeer          *int                          `json:"verify_peer,omitempty"`
	Query               *TelemetryQueryInput          `json:"query,omitempty"`
	TimeShift           *string                       `json:"time_shift,omitempty"`
	LookbackLimit       *string                       `json:"lookback_limit,omitempty"`
	Granularity         *string                       `json:"granularity,omitempty"`
}

// DiscoveryRulePrototypeUpdateParams describes the DiscoveryRulePrototypeUpdateParams object.
type DiscoveryRulePrototypeUpdateParams struct {
	Discover            *int                          `json:"discover,omitempty"`
	Filter              *DiscoveryFilterInput         `json:"filter,omitempty"`
	LLDMacroPaths       []LLDMacroPathInput           `json:"lld_macro_paths,omitzero"`
	Preprocessing       []DiscoveryPreprocessingInput `json:"preprocessing,omitzero"`
	Overrides           []LLDOverrideInput            `json:"overrides,omitzero"`
	ItemID              DiscoveryRulePrototypeID      `json:"itemid"`
	Delay               *string                       `json:"delay,omitempty"`
	InterfaceID         *HostInterfaceID              `json:"interfaceid,omitempty"`
	Key                 *string                       `json:"key_,omitempty"`
	Name                *string                       `json:"name,omitempty"`
	Type                *int                          `json:"type,omitempty"`
	URL                 *string                       `json:"url,omitempty"`
	AllowTraps          *int                          `json:"allow_traps,omitempty"`
	AuthType            *int                          `json:"authtype,omitempty"`
	Description         *string                       `json:"description,omitempty"`
	FollowRedirects     *int                          `json:"follow_redirects,omitempty"`
	Headers             []ItemHTTPFieldInput          `json:"headers,omitzero"`
	HTTPProxy           *string                       `json:"http_proxy,omitempty"`
	IPMISensor          *string                       `json:"ipmi_sensor,omitempty"`
	JMXEndpoint         *string                       `json:"jmx_endpoint,omitempty"`
	Lifetime            *string                       `json:"lifetime,omitempty"`
	LifetimeType        *int                          `json:"lifetime_type,omitempty"`
	EnabledLifetime     *string                       `json:"enabled_lifetime,omitempty"`
	EnabledLifetimeType *int                          `json:"enabled_lifetime_type,omitempty"`
	MasterItemID        *ItemID                       `json:"master_itemid,omitempty"`
	OutputFormat        *int                          `json:"output_format,omitempty"`
	Params              *string                       `json:"params,omitempty"`
	Parameters          []ItemHTTPFieldInput          `json:"parameters,omitzero"`
	Password            *string                       `json:"password,omitempty"`
	PostType            *int                          `json:"post_type,omitempty"`
	Posts               *string                       `json:"posts,omitempty"`
	PrivateKey          *string                       `json:"privatekey,omitempty"`
	PublicKey           *string                       `json:"publickey,omitempty"`
	QueryFields         []ItemHTTPFieldInput          `json:"query_fields,omitzero"`
	RequestMethod       *int                          `json:"request_method,omitempty"`
	RetrieveMode        *int                          `json:"retrieve_mode,omitempty"`
	SNMPOID             *string                       `json:"snmp_oid,omitempty"`
	SSLCertFile         *string                       `json:"ssl_cert_file,omitempty"`
	SSLKeyFile          *string                       `json:"ssl_key_file,omitempty"`
	SSLKeyPassword      *string                       `json:"ssl_key_password,omitempty"`
	Status              *int                          `json:"status,omitempty"`
	StatusCodes         *string                       `json:"status_codes,omitempty"`
	Timeout             *string                       `json:"timeout,omitempty"`
	TrapperHosts        *string                       `json:"trapper_hosts,omitempty"`
	Username            *string                       `json:"username,omitempty"`
	UUID                *string                       `json:"uuid,omitempty"`
	VerifyHost          *int                          `json:"verify_host,omitempty"`
	VerifyPeer          *int                          `json:"verify_peer,omitempty"`
	Query               *TelemetryQueryInput          `json:"query,omitempty"`
	TimeShift           *string                       `json:"time_shift,omitempty"`
	LookbackLimit       *string                       `json:"lookback_limit,omitempty"`
	Granularity         *string                       `json:"granularity,omitempty"`
}

// DiscoveryRulePrototypeGetParams selects records for discoveryruleprototype.get.
type DiscoveryRulePrototypeGetParams struct {
	ItemIDs                       []DiscoveryRulePrototypeID `json:"itemids,omitzero"`
	GroupIDs                      []HostGroupID              `json:"groupids,omitzero"`
	HostIDs                       []HostID                   `json:"hostids,omitzero"`
	Inherited                     *bool                      `json:"inherited,omitempty"`
	InterfaceIDs                  []HostInterfaceID          `json:"interfaceids,omitzero"`
	Monitored                     *bool                      `json:"monitored,omitempty"`
	Templated                     *bool                      `json:"templated,omitempty"`
	TemplateIDs                   []TemplateID               `json:"templateids,omitzero"`
	SelectDiscoveryRule           Selection                  `json:"selectDiscoveryRule,omitzero"`
	SelectDiscoveryRulePrototype  Selection                  `json:"selectDiscoveryRulePrototype,omitzero"`
	SelectDiscoveryRulePrototypes RelationSelection          `json:"selectDiscoveryRulePrototypes,omitempty"`
	SelectFilter                  Selection                  `json:"selectFilter,omitzero"`
	SelectGraphs                  RelationSelection          `json:"selectGraphs,omitempty"`
	SelectHostPrototypes          RelationSelection          `json:"selectHostPrototypes,omitempty"`
	SelectHosts                   Selection                  `json:"selectHosts,omitzero"`
	SelectItems                   RelationSelection          `json:"selectItems,omitempty"`
	SelectTriggers                RelationSelection          `json:"selectTriggers,omitempty"`
	SelectLLDMacroPaths           Selection                  `json:"selectLLDMacroPaths,omitzero"`
	SelectPreprocessing           Selection                  `json:"selectPreprocessing,omitzero"`
	SelectOverrides               Selection                  `json:"selectOverrides,omitzero"`
	Filter                        Filter                     `json:"filter,omitzero"`
	LimitSelects                  *int                       `json:"limitSelects,omitempty"`
	SortField                     []string                   `json:"sortfield,omitzero"`
	Editable                      *bool                      `json:"editable,omitempty"`
	ExcludeSearch                 *bool                      `json:"excludeSearch,omitempty"`
	Limit                         int                        `json:"limit,omitempty"`
	Output                        Selection                  `json:"output,omitzero"`
	Search                        Search                     `json:"search,omitzero"`
	SearchByAny                   *bool                      `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled        *bool                      `json:"searchWildcardsEnabled,omitempty"`
	SortOrder                     []string                   `json:"sortorder,omitzero"`
	StartSearch                   *bool                      `json:"startSearch,omitempty"`
	DiscoveryIDs                  []DiscoveryRuleID          `json:"discoveryids,omitzero"`
}

// Get queries discoveryruleprototype.get.
func (s DiscoveryRulePrototypeAPI) Get(ctx context.Context, params DiscoveryRulePrototypeGetParams) ([]DiscoveryRulePrototype, error) {
	return getList[DiscoveryRulePrototype](ctx, s.client, "discoveryruleprototype.get", params)
}

// Count queries discoveryruleprototype.get.
func (s DiscoveryRulePrototypeAPI) Count(ctx context.Context, params DiscoveryRulePrototypeCountParams) (uint64, error) {
	return getCount(ctx, s.client, "discoveryruleprototype.get", params)
}

// GetMap returns records keyed by their IDs.
func (s DiscoveryRulePrototypeAPI) GetMap(ctx context.Context, params DiscoveryRulePrototypeGetParams) (map[DiscoveryRulePrototypeID]DiscoveryRulePrototype, error) {
	return getMap[DiscoveryRulePrototypeID, DiscoveryRulePrototype](ctx, s.client, "discoveryruleprototype.get", "itemid", params)
}

func (p DiscoveryRulePrototypeCreateParams) validate() error {
	if p.Discover != nil && *p.Discover != 0 && *p.Discover != 1 {
		return ValidationError("discover must be 0 or 1")
	}
	if p.Name == "" || p.Key == "" {
		return ValidationError("a prototype name and key are required")
	}
	if err := requireWriteID(p.HostID, "hostid"); err != nil {
		return err
	}
	if err := requireWriteID(p.RuleID, "ruleid"); err != nil {
		return err
	}
	if err := optionalCollectionID(p.InterfaceID, "interfaceid"); err != nil {
		return err
	}
	if err := optionalCollectionID(p.MasterItemID, "master_itemid"); err != nil {
		return err
	}
	httpFields := agentHTTP{
		kind: &p.Type, url: p.URL, delay: p.Delay, postType: p.PostType, posts: p.Posts,
		method: p.RequestMethod, retrieve: p.RetrieveMode, headers: p.Headers, query: p.QueryFields, parameters: p.Parameters,
	}
	if err := httpFields.validate(true); err != nil {
		return err
	}
	return validateLLDRule(p.Filter, p.LLDMacroPaths, p.Preprocessing, p.Overrides)
}
func (p DiscoveryRulePrototypeUpdateParams) validate() error {
	if p.Discover != nil && *p.Discover != 0 && *p.Discover != 1 {
		return ValidationError("discover must be 0 or 1")
	}
	if err := requireWriteID(p.ItemID, "itemid"); err != nil {
		return err
	}
	if err := optionalCollectionID(p.InterfaceID, "interfaceid"); err != nil {
		return err
	}
	if err := optionalCollectionID(p.MasterItemID, "master_itemid"); err != nil {
		return err
	}
	httpFields := agentHTTP{
		kind: p.Type, url: p.URL, delay: p.Delay, postType: p.PostType, posts: p.Posts,
		method: p.RequestMethod, retrieve: p.RetrieveMode, headers: p.Headers, query: p.QueryFields, parameters: p.Parameters,
	}
	if err := httpFields.validate(false); err != nil {
		return err
	}
	return validateLLDRule(p.Filter, p.LLDMacroPaths, p.Preprocessing, p.Overrides)
}
func (p DiscoveryRulePrototypeUpdateParams) writeID() DiscoveryRulePrototypeID { return p.ItemID }

// Create invokes discoveryruleprototype.create.
func (s DiscoveryRulePrototypeAPI) Create(ctx context.Context, params ...DiscoveryRulePrototypeCreateParams) (IDReceipt[DiscoveryRulePrototypeID], error) {
	return mutateIDs[DiscoveryRulePrototypeID](ctx, s.client, "discoveryruleprototype.create", "itemids", params)
}

// Update invokes discoveryruleprototype.update.
func (s DiscoveryRulePrototypeAPI) Update(ctx context.Context, params ...DiscoveryRulePrototypeUpdateParams) (IDReceipt[DiscoveryRulePrototypeID], error) {
	return updateIDs[DiscoveryRulePrototypeID](ctx, s.client, "discoveryruleprototype.update", "itemids", params)
}

// Delete invokes discoveryruleprototype.delete.
func (s DiscoveryRulePrototypeAPI) Delete(ctx context.Context, params ...DiscoveryRulePrototypeID) (IDReceipt[DiscoveryRulePrototypeID], error) {
	return deleteIDs(ctx, s.client, "discoveryruleprototype.delete", "ruleids", params)
}
