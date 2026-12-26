package zabbix

import "context"

// ItemPrototypeAPI wraps the "itemprototype" API namespace.
type ItemPrototypeAPI struct{ client *Client }

// ItemPrototype returns the itemprototype service.
func (c *Client) ItemPrototype() ItemPrototypeAPI { return ItemPrototypeAPI{c} }

// ItemPrototype object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/object
type ItemPrototype struct {
	URL                    string                                 `json:"url,omitempty"`
	AllowTraps             string                                 `json:"allow_traps,omitempty"`
	AuthType               string                                 `json:"authtype,omitempty"`
	FollowRedirects        string                                 `json:"follow_redirects,omitempty"`
	Headers                []ItemHTTPField                        `json:"headers,omitzero"`
	HTTPProxy              string                                 `json:"http_proxy,omitempty"`
	IPMISensor             string                                 `json:"ipmi_sensor,omitempty"`
	JMXEndpoint            string                                 `json:"jmx_endpoint,omitempty"`
	LogTimeFormat          string                                 `json:"logtimefmt,omitempty"`
	OutputFormat           string                                 `json:"output_format,omitempty"`
	Parameters             []ItemHTTPField                        `json:"parameters,omitzero"`
	Password               string                                 `json:"password,omitempty"`
	PostType               string                                 `json:"post_type,omitempty"`
	Posts                  string                                 `json:"posts,omitempty"`
	PrivateKey             string                                 `json:"privatekey,omitempty"`
	PublicKey              string                                 `json:"publickey,omitempty"`
	QueryFields            []ItemHTTPField                        `json:"query_fields,omitzero"`
	RequestMethod          string                                 `json:"request_method,omitempty"`
	RetrieveMode           string                                 `json:"retrieve_mode,omitempty"`
	SSLCertFile            string                                 `json:"ssl_cert_file,omitempty"`
	SSLKeyFile             string                                 `json:"ssl_key_file,omitempty"`
	SSLKeyPassword         string                                 `json:"ssl_key_password,omitempty"`
	StatusCodes            string                                 `json:"status_codes,omitempty"`
	Timeout                string                                 `json:"timeout,omitempty"`
	TrapperHosts           string                                 `json:"trapper_hosts,omitempty"`
	Username               string                                 `json:"username,omitempty"`
	UUID                   string                                 `json:"uuid,omitempty"`
	VerifyHost             string                                 `json:"verify_host,omitempty"`
	VerifyPeer             string                                 `json:"verify_peer,omitempty"`
	Query                  SelectedObject[TelemetryQuery]         `json:"query,omitzero"`
	TimeShift              string                                 `json:"time_shift,omitempty"`
	LookbackLimit          string                                 `json:"lookback_limit,omitempty"`
	Granularity            string                                 `json:"granularity,omitempty"`
	DiscoveryData          SelectedObject[DiscoveryData]          `json:"discoveryData,omitzero"`
	DiscoveryRulePrototype SelectedObject[DiscoveryRulePrototype] `json:"discoveryRulePrototype,omitzero"`
	Graphs                 Relation[Graph]                        `json:"graphs,omitzero"`
	Triggers               Relation[Trigger]                      `json:"triggers,omitzero"`
	ValueMap               SelectedObject[ValueMap]               `json:"valuemap,omitzero"`
	InheritedTags          []InheritedTag                         `json:"inheritedTags,omitzero"`

	ItemID       ItemPrototypeID `json:"itemid,omitempty"`
	HostID       HostID          `json:"hostid,omitempty"`
	Name         string          `json:"name,omitempty"`
	Key          string          `json:"key_,omitempty"`
	Type         string          `json:"type,omitempty"`
	ValueType    string          `json:"value_type,omitempty"`
	Delay        string          `json:"delay,omitempty"`
	History      string          `json:"history,omitempty"`
	Trends       string          `json:"trends,omitempty"`
	Status       string          `json:"status,omitempty"`
	Units        string          `json:"units,omitempty"`
	ValueMapID   ValueMapID      `json:"valuemapid,omitempty"`
	Description  string          `json:"description,omitempty"`
	InterfaceID  HostInterfaceID `json:"interfaceid,omitempty"`
	TemplateID   ItemPrototypeID `json:"templateid,omitempty"`
	Flags        string          `json:"flags,omitempty"`
	State        string          `json:"state,omitempty"`
	Error        string          `json:"error,omitempty"`
	LastClock    string          `json:"lastclock,omitempty"`
	LastNS       string          `json:"lastns,omitempty"`
	LastValue    string          `json:"lastvalue,omitempty"`
	PrevValue    string          `json:"prevvalue,omitempty"`
	SNMPOID      string          `json:"snmp_oid,omitempty"`
	Params       string          `json:"params,omitempty"`
	MasterItemID ItemID          `json:"master_itemid,omitempty"`
	Discover     string          `json:"discover,omitempty"`
	RuleID       DiscoveryRuleID `json:"ruleid,omitempty"`
	Tags         []Tag           `json:"tags,omitzero"`

	Preprocessing []ItemPrototypePreprocessing  `json:"preprocessing,omitzero"`
	Hosts         []Host                        `json:"hosts,omitzero"`
	DiscoveryRule SelectedObject[DiscoveryRule] `json:"discoveryRule,omitzero"`
}

// ItemPrototypePreprocessing is a preprocessing step for an item prototype.
type ItemPrototypePreprocessing struct {
	Type               string `json:"type,omitempty"`
	Params             string `json:"params,omitempty"`
	ErrorHandler       string `json:"error_handler,omitempty"`
	ErrorHandlerParams string `json:"error_handler_params,omitempty"`
}

// ItemPrototypeGetParams are the parameters for itemprototype.get.
// ItemPrototypeGetParams queries the list form of itemprototype.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ItemPrototypeGetParams struct {
	GraphIDs                     []GraphID         `json:"graphids,omitzero"`
	Inherited                    *bool             `json:"inherited,omitempty"`
	Monitored                    *bool             `json:"monitored,omitempty"`
	Templated                    *bool             `json:"templated,omitempty"`
	TriggerIDs                   []TriggerID       `json:"triggerids,omitzero"`
	SelectDiscoveryData          Selection         `json:"selectDiscoveryData,omitzero"`
	SelectDiscoveryRulePrototype Selection         `json:"selectDiscoveryRulePrototype,omitzero"`
	SelectGraphs                 RelationSelection `json:"selectGraphs,omitempty"`
	SelectTriggers               RelationSelection `json:"selectTriggers,omitempty"`
	SelectValueMap               Selection         `json:"selectValueMap,omitzero"`
	LimitSelects                 int               `json:"limitSelects,omitempty"`
	SelectInheritedTags          Selection         `json:"selectInheritedTags,omitzero"`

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
	ItemIDs                []ItemPrototypeID `json:"itemids,omitzero"`
	HostIDs                []HostID          `json:"hostids,omitzero"`
	TemplateIDs            []TemplateID      `json:"templateids,omitzero"`
	DiscoveryIDs           []DiscoveryRuleID `json:"discoveryids,omitzero"`
	SelectHosts            Selection         `json:"selectHosts,omitzero"`
	SelectTags             Selection         `json:"selectTags,omitzero"`
	SelectPreprocessing    Selection         `json:"selectPreprocessing,omitzero"`
	SelectDiscoveryRule    Selection         `json:"selectDiscoveryRule,omitzero"`
}

// Get retrieves item prototypes matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/get
func (s ItemPrototypeAPI) Get(ctx context.Context, params ItemPrototypeGetParams) ([]ItemPrototype, error) {
	return getList[ItemPrototype](ctx, s.client, "itemprototype.get", params)
}

// Count returns the number of objects matching params.
func (s ItemPrototypeAPI) Count(ctx context.Context, params ItemPrototypeCountParams) (uint64, error) {
	return getCount(ctx, s.client, "itemprototype.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ItemPrototypeAPI) GetMap(ctx context.Context, params ItemPrototypeGetParams) (map[ItemPrototypeID]ItemPrototype, error) {
	return getMap[ItemPrototypeID, ItemPrototype](ctx, s.client, "itemprototype.get", "itemid", params)
}

// Create creates item prototypes and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/create
func (s ItemPrototypeAPI) Create(ctx context.Context, items ...ItemPrototypeCreateParams) (IDReceipt[ItemPrototypeID], error) {
	return mutateIDs[ItemPrototypeID](ctx, s.client, "itemprototype.create", "itemids", items)
}

// Update updates item prototypes and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/update
func (s ItemPrototypeAPI) Update(ctx context.Context, items ...ItemPrototypeUpdateParams) (IDReceipt[ItemPrototypeID], error) {
	return updateIDs[ItemPrototypeID](ctx, s.client, "itemprototype.update", "itemids", items)
}

// Delete deletes item prototypes by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/delete
func (s ItemPrototypeAPI) Delete(ctx context.Context, ids ...ItemPrototypeID) (IDReceipt[ItemPrototypeID], error) {
	return deleteIDs(ctx, s.client, "itemprototype.delete", "prototypeids", ids)
}

// GetByHostGroups returns item prototypes on visible hosts in the specified
// groups. Neither an empty input nor an empty host result runs an unscoped
// itemprototype.get. Both server lines ignore groupids on itemprototype.get.
func (s ItemPrototypeAPI) GetByHostGroups(ctx context.Context, groups []HostGroupID) ([]ItemPrototype, error) {
	const method = "itemprototype.get"
	if err := s.client.checkRequest(ctx, method); err != nil {
		return nil, err
	}
	ctx = s.client.bindCredentials(ctx)
	if len(groups) == 0 {
		return []ItemPrototype{}, nil
	}
	if err := checkLinkIDs(groups); err != nil {
		return nil, requestError(method, ErrorKindInvalidParams, err)
	}
	ids, err := getProjection(ctx, s.client, "host.get", HostGetParams{
		GroupIDs: groups, Output: Fields("hostid"),
	}, func(raw []byte, id *HostID) error {
		return decodeProtocolObject(raw, map[string]any{"hostid": id})
	})
	if err != nil {
		return nil, err
	}
	if err := s.client.checkRead(ctx, method); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []ItemPrototype{}, nil
	}
	scope := make(map[string]bool, len(ids))
	for _, hostID := range ids {
		id := canonicalID(hostID)
		if !positiveDecimalID(hostID) || scope[id] {
			return nil, requestError("host.get", ErrorKindProtocol, errResultIdentity)
		}
		scope[id] = true
	}
	rows, err := getProjection(ctx, s.client, method, ItemPrototypeGetParams{HostIDs: ids},
		decodeIdentifiedRow[ItemPrototype]("itemid", "hostid"))
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(rows))
	for _, row := range rows {
		id := canonicalID(row.ItemID)
		if !positiveDecimalID(row.ItemID) || seen[id] || !scope[canonicalID(row.HostID)] {
			return nil, requestError(method, ErrorKindProtocol, errResultIdentity)
		}
		seen[id] = true
	}
	if err := s.client.checkRead(ctx, method); err != nil {
		return nil, err
	}
	return rows, nil
}
