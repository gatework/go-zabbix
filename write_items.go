package zabbix

// ValueMappingInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/object
type ValueMappingInput struct {
	Type     *int    `json:"type,omitempty"`
	Value    *string `json:"value,omitempty"`
	NewValue string  `json:"newvalue"`
}

func (p ValueMappingInput) validate() error {
	if p.NewValue == "" {
		return ValidationError("valuemappinginput.newvalue is required")
	}
	return nil
}

// ValueMapCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/object
type ValueMapCreateParams struct {
	HostID   HostID              `json:"hostid"`
	Name     string              `json:"name"`
	UUID     *string             `json:"uuid,omitempty"`
	Mappings []ValueMappingInput `json:"mappings"`
}

func (p ValueMapCreateParams) validate() error {
	if err := requireWriteID(p.HostID, "ValueMapCreateParams.HostID"); err != nil {
		return err
	}
	if p.Name == "" {
		return ValidationError("valuemapcreateparams.name is required")
	}
	if len(p.Mappings) == 0 {
		return ValidationError("valuemapcreateparams.mappings must not be empty")
	}
	for _, value := range p.Mappings {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// ValueMapUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/object
type ValueMapUpdateParams struct {
	ValueMapID ValueMapID          `json:"valuemapid"`
	Name       *string             `json:"name,omitempty"`
	UUID       *string             `json:"uuid,omitempty"`
	Mappings   []ValueMappingInput `json:"mappings,omitzero"`
}

func (p ValueMapUpdateParams) validate() error {
	if err := requireWriteID(p.ValueMapID, "ValueMapUpdateParams.ValueMapID"); err != nil {
		return err
	}
	for _, value := range p.Mappings {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ValueMapUpdateParams) writeID() ValueMapID { return p.ValueMapID }

// ItemPrototypeCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/object
type ItemPrototypeCreateParams struct {
	URL             *string              `json:"url,omitempty"`
	AuthType        *int                 `json:"authtype,omitempty"`
	FollowRedirects *int                 `json:"follow_redirects,omitempty"`
	Headers         []ItemHTTPFieldInput `json:"headers,omitzero"`
	HTTPProxy       *string              `json:"http_proxy,omitempty"`
	IPMISensor      *string              `json:"ipmi_sensor,omitempty"`
	LogTimeFormat   *string              `json:"logtimefmt,omitempty"`
	OutputFormat    *int                 `json:"output_format,omitempty"`
	Parameters      []ItemHTTPFieldInput `json:"parameters,omitzero"`
	Password        *string              `json:"password,omitempty"`
	PostType        *int                 `json:"post_type,omitempty"`
	Posts           *string              `json:"posts,omitempty"`
	QueryFields     []ItemHTTPFieldInput `json:"query_fields,omitzero"`
	RequestMethod   *int                 `json:"request_method,omitempty"`
	RetrieveMode    *int                 `json:"retrieve_mode,omitempty"`
	SSLCertFile     *string              `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string              `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string              `json:"ssl_key_password,omitempty"`
	StatusCodes     *string              `json:"status_codes,omitempty"`
	Timeout         *string              `json:"timeout,omitempty"`
	Username        *string              `json:"username,omitempty"`
	UUID            *string              `json:"uuid,omitempty"`
	VerifyHost      *int                 `json:"verify_host,omitempty"`
	VerifyPeer      *int                 `json:"verify_peer,omitempty"`
	Query           *TelemetryQueryInput `json:"query,omitempty"`

	AllowTraps    *int    `json:"allow_traps,omitempty"`
	JMXEndpoint   *string `json:"jmx_endpoint,omitempty"`
	PrivateKey    *string `json:"privatekey,omitempty"`
	PublicKey     *string `json:"publickey,omitempty"`
	TrapperHosts  *string `json:"trapper_hosts,omitempty"`
	TimeShift     *string `json:"time_shift,omitempty"`
	LookbackLimit *string `json:"lookback_limit,omitempty"`
	Granularity   *string `json:"granularity,omitempty"`

	HostID        HostID                   `json:"hostid"`
	Name          string                   `json:"name"`
	Key           string                   `json:"key_"`
	Type          int                      `json:"type"`
	ValueType     ItemValueType            `json:"value_type"`
	Delay         *string                  `json:"delay,omitempty"`
	History       *string                  `json:"history,omitempty"`
	Trends        *string                  `json:"trends,omitempty"`
	Status        *int                     `json:"status,omitempty"`
	Units         *string                  `json:"units,omitempty"`
	ValueMapID    *ValueMapID              `json:"valuemapid,omitempty"`
	Description   *string                  `json:"description,omitempty"`
	InterfaceID   *HostInterfaceID         `json:"interfaceid,omitempty"`
	SNMPOID       *string                  `json:"snmp_oid,omitempty"`
	Params        *string                  `json:"params,omitempty"`
	MasterItemID  *ItemID                  `json:"master_itemid,omitempty"`
	Discover      *int                     `json:"discover,omitempty"`
	RuleID        DiscoveryRuleID          `json:"ruleid"`
	Tags          []TagInput               `json:"tags,omitzero"`
	Preprocessing []ItemPreprocessingInput `json:"preprocessing,omitzero"`
}

func (p ItemPrototypeCreateParams) validate() error {
	if err := p.ValueType.validate(); err != nil {
		return err
	}
	if err := requireWriteID(p.HostID, "ItemPrototypeCreateParams.HostID"); err != nil {
		return err
	}
	if p.Name == "" {
		return ValidationError("itemprototypecreateparams.name is required")
	}
	if p.Key == "" {
		return ValidationError("itemprototypecreateparams.key is required")
	}
	if err := requireWriteID(p.RuleID, "ItemPrototypeCreateParams.RuleID"); err != nil {
		return err
	}
	if p.Discover != nil && *p.Discover != 0 && *p.Discover != 1 {
		return ValidationError("discover must be 0 or 1")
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
	if err := optionalCollectionID(p.ValueMapID, "valuemapid"); err != nil {
		return err
	}
	if err := checkLinks(p.Tags); err != nil {
		return err
	}
	return checkLinks(p.Preprocessing)
}

// ItemPrototypeUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/object
type ItemPrototypeUpdateParams struct {
	URL             *string              `json:"url,omitempty"`
	AuthType        *int                 `json:"authtype,omitempty"`
	FollowRedirects *int                 `json:"follow_redirects,omitempty"`
	Headers         []ItemHTTPFieldInput `json:"headers,omitzero"`
	HTTPProxy       *string              `json:"http_proxy,omitempty"`
	IPMISensor      *string              `json:"ipmi_sensor,omitempty"`
	LogTimeFormat   *string              `json:"logtimefmt,omitempty"`
	OutputFormat    *int                 `json:"output_format,omitempty"`
	Parameters      []ItemHTTPFieldInput `json:"parameters,omitzero"`
	Password        *string              `json:"password,omitempty"`
	PostType        *int                 `json:"post_type,omitempty"`
	Posts           *string              `json:"posts,omitempty"`
	QueryFields     []ItemHTTPFieldInput `json:"query_fields,omitzero"`
	RequestMethod   *int                 `json:"request_method,omitempty"`
	RetrieveMode    *int                 `json:"retrieve_mode,omitempty"`
	SSLCertFile     *string              `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string              `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string              `json:"ssl_key_password,omitempty"`
	StatusCodes     *string              `json:"status_codes,omitempty"`
	Timeout         *string              `json:"timeout,omitempty"`
	Username        *string              `json:"username,omitempty"`
	UUID            *string              `json:"uuid,omitempty"`
	VerifyHost      *int                 `json:"verify_host,omitempty"`
	VerifyPeer      *int                 `json:"verify_peer,omitempty"`
	Query           *TelemetryQueryInput `json:"query,omitempty"`

	AllowTraps    *int    `json:"allow_traps,omitempty"`
	JMXEndpoint   *string `json:"jmx_endpoint,omitempty"`
	PrivateKey    *string `json:"privatekey,omitempty"`
	PublicKey     *string `json:"publickey,omitempty"`
	TrapperHosts  *string `json:"trapper_hosts,omitempty"`
	TimeShift     *string `json:"time_shift,omitempty"`
	LookbackLimit *string `json:"lookback_limit,omitempty"`
	Granularity   *string `json:"granularity,omitempty"`

	ItemID        ItemPrototypeID          `json:"itemid"`
	Name          *string                  `json:"name,omitempty"`
	Key           *string                  `json:"key_,omitempty"`
	Type          *int                     `json:"type,omitempty"`
	ValueType     *ItemValueType           `json:"value_type,omitempty"`
	Delay         *string                  `json:"delay,omitempty"`
	History       *string                  `json:"history,omitempty"`
	Trends        *string                  `json:"trends,omitempty"`
	Status        *int                     `json:"status,omitempty"`
	Units         *string                  `json:"units,omitempty"`
	ValueMapID    *ValueMapID              `json:"valuemapid,omitempty"`
	Description   *string                  `json:"description,omitempty"`
	InterfaceID   *HostInterfaceID         `json:"interfaceid,omitempty"`
	SNMPOID       *string                  `json:"snmp_oid,omitempty"`
	Params        *string                  `json:"params,omitempty"`
	MasterItemID  *ItemID                  `json:"master_itemid,omitempty"`
	Discover      *int                     `json:"discover,omitempty"`
	Tags          []TagInput               `json:"tags,omitzero"`
	Preprocessing []ItemPreprocessingInput `json:"preprocessing,omitzero"`
}

func (p ItemPrototypeUpdateParams) validate() error {
	if p.ValueType != nil {
		if err := p.ValueType.validate(); err != nil {
			return err
		}
	}
	if err := requireWriteID(p.ItemID, "ItemPrototypeUpdateParams.ItemID"); err != nil {
		return err
	}
	if p.Discover != nil && *p.Discover != 0 && *p.Discover != 1 {
		return ValidationError("discover must be 0 or 1")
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
	if err := optionalCollectionID(p.ValueMapID, "valuemapid"); err != nil {
		return err
	}
	if err := checkLinks(p.Tags); err != nil {
		return err
	}
	return checkLinks(p.Preprocessing)
}

func (p ItemPrototypeUpdateParams) writeID() ItemPrototypeID { return p.ItemID }

// ItemCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/item/object
type ItemCreateParams struct {
	InventoryLink *int                 `json:"inventory_link,omitempty"`
	IPMISensor    *string              `json:"ipmi_sensor,omitempty"`
	JMXEndpoint   *string              `json:"jmx_endpoint,omitempty"`
	LogTimeFormat *string              `json:"logtimefmt,omitempty"`
	Parameters    []ItemHTTPFieldInput `json:"parameters,omitzero"`
	PrivateKey    *string              `json:"privatekey,omitempty"`
	PublicKey     *string              `json:"publickey,omitempty"`
	UUID          *string              `json:"uuid,omitempty"`
	Query         *TelemetryQueryInput `json:"query,omitempty"`

	TimeShift     *string `json:"time_shift,omitempty"`
	LookbackLimit *string `json:"lookback_limit,omitempty"`
	Granularity   *string `json:"granularity,omitempty"`

	HostID          HostID                   `json:"hostid"`
	Name            string                   `json:"name"`
	Key             string                   `json:"key_"`
	Type            int                      `json:"type"`
	ValueType       ItemValueType            `json:"value_type"`
	Delay           *string                  `json:"delay,omitempty"`
	History         *string                  `json:"history,omitempty"`
	Trends          *string                  `json:"trends,omitempty"`
	Status          *int                     `json:"status,omitempty"`
	Units           *string                  `json:"units,omitempty"`
	ValueMapID      *ValueMapID              `json:"valuemapid,omitempty"`
	Description     *string                  `json:"description,omitempty"`
	InterfaceID     *HostInterfaceID         `json:"interfaceid,omitempty"`
	SNMPOID         *string                  `json:"snmp_oid,omitempty"`
	Params          *string                  `json:"params,omitempty"`
	MasterItemID    *ItemID                  `json:"master_itemid,omitempty"`
	URL             *string                  `json:"url,omitempty"`
	QueryFields     []ItemHTTPFieldInput     `json:"query_fields,omitzero"`
	Headers         []ItemHTTPFieldInput     `json:"headers,omitzero"`
	RequestMethod   *int                     `json:"request_method,omitempty"`
	PostType        *int                     `json:"post_type,omitempty"`
	Posts           *string                  `json:"posts,omitempty"`
	Timeout         *string                  `json:"timeout,omitempty"`
	StatusCodes     *string                  `json:"status_codes,omitempty"`
	FollowRedirects *int                     `json:"follow_redirects,omitempty"`
	RetrieveMode    *int                     `json:"retrieve_mode,omitempty"`
	OutputFormat    *int                     `json:"output_format,omitempty"`
	HTTPProxy       *string                  `json:"http_proxy,omitempty"`
	AuthType        *int                     `json:"authtype,omitempty"`
	Username        *string                  `json:"username,omitempty"`
	Password        *string                  `json:"password,omitempty"`
	VerifyPeer      *int                     `json:"verify_peer,omitempty"`
	VerifyHost      *int                     `json:"verify_host,omitempty"`
	SSLCertFile     *string                  `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string                  `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string                  `json:"ssl_key_password,omitempty"`
	AllowTraps      *int                     `json:"allow_traps,omitempty"`
	TrapperHosts    *string                  `json:"trapper_hosts,omitempty"`
	Preprocessing   []ItemPreprocessingInput `json:"preprocessing,omitzero"`
	Tags            []TagInput               `json:"tags,omitzero"`
}

func (p ItemCreateParams) validate() error {
	if err := p.ValueType.validate(); err != nil {
		return err
	}
	if err := requireWriteID(p.HostID, "ItemCreateParams.HostID"); err != nil {
		return err
	}
	if p.Name == "" {
		return ValidationError("itemcreateparams.name is required")
	}
	if p.Key == "" {
		return ValidationError("itemcreateparams.key is required")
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
	if err := optionalCollectionID(p.ValueMapID, "valuemapid"); err != nil {
		return err
	}
	if err := checkLinks(p.Tags); err != nil {
		return err
	}
	return checkLinks(p.Preprocessing)
}

// ItemUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/item/object
type ItemUpdateParams struct {
	InventoryLink *int                 `json:"inventory_link,omitempty"`
	IPMISensor    *string              `json:"ipmi_sensor,omitempty"`
	JMXEndpoint   *string              `json:"jmx_endpoint,omitempty"`
	LogTimeFormat *string              `json:"logtimefmt,omitempty"`
	Parameters    []ItemHTTPFieldInput `json:"parameters,omitzero"`
	PrivateKey    *string              `json:"privatekey,omitempty"`
	PublicKey     *string              `json:"publickey,omitempty"`
	UUID          *string              `json:"uuid,omitempty"`
	Query         *TelemetryQueryInput `json:"query,omitempty"`

	TimeShift     *string `json:"time_shift,omitempty"`
	LookbackLimit *string `json:"lookback_limit,omitempty"`
	Granularity   *string `json:"granularity,omitempty"`

	ItemID          ItemID                   `json:"itemid"`
	Name            *string                  `json:"name,omitempty"`
	Key             *string                  `json:"key_,omitempty"`
	Type            *int                     `json:"type,omitempty"`
	ValueType       *ItemValueType           `json:"value_type,omitempty"`
	Delay           *string                  `json:"delay,omitempty"`
	History         *string                  `json:"history,omitempty"`
	Trends          *string                  `json:"trends,omitempty"`
	Status          *int                     `json:"status,omitempty"`
	Units           *string                  `json:"units,omitempty"`
	ValueMapID      *ValueMapID              `json:"valuemapid,omitempty"`
	Description     *string                  `json:"description,omitempty"`
	InterfaceID     *HostInterfaceID         `json:"interfaceid,omitempty"`
	SNMPOID         *string                  `json:"snmp_oid,omitempty"`
	Params          *string                  `json:"params,omitempty"`
	MasterItemID    *ItemID                  `json:"master_itemid,omitempty"`
	URL             *string                  `json:"url,omitempty"`
	QueryFields     []ItemHTTPFieldInput     `json:"query_fields,omitzero"`
	Headers         []ItemHTTPFieldInput     `json:"headers,omitzero"`
	RequestMethod   *int                     `json:"request_method,omitempty"`
	PostType        *int                     `json:"post_type,omitempty"`
	Posts           *string                  `json:"posts,omitempty"`
	Timeout         *string                  `json:"timeout,omitempty"`
	StatusCodes     *string                  `json:"status_codes,omitempty"`
	FollowRedirects *int                     `json:"follow_redirects,omitempty"`
	RetrieveMode    *int                     `json:"retrieve_mode,omitempty"`
	OutputFormat    *int                     `json:"output_format,omitempty"`
	HTTPProxy       *string                  `json:"http_proxy,omitempty"`
	AuthType        *int                     `json:"authtype,omitempty"`
	Username        *string                  `json:"username,omitempty"`
	Password        *string                  `json:"password,omitempty"`
	VerifyPeer      *int                     `json:"verify_peer,omitempty"`
	VerifyHost      *int                     `json:"verify_host,omitempty"`
	SSLCertFile     *string                  `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string                  `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string                  `json:"ssl_key_password,omitempty"`
	AllowTraps      *int                     `json:"allow_traps,omitempty"`
	TrapperHosts    *string                  `json:"trapper_hosts,omitempty"`
	Preprocessing   []ItemPreprocessingInput `json:"preprocessing,omitzero"`
	Tags            []TagInput               `json:"tags,omitzero"`
}

func (p ItemUpdateParams) validate() error {
	if p.ValueType != nil {
		if err := p.ValueType.validate(); err != nil {
			return err
		}
	}
	if err := requireWriteID(p.ItemID, "ItemUpdateParams.ItemID"); err != nil {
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
	if err := optionalCollectionID(p.ValueMapID, "valuemapid"); err != nil {
		return err
	}
	if err := checkLinks(p.Tags); err != nil {
		return err
	}
	return checkLinks(p.Preprocessing)
}

func (p ItemUpdateParams) writeID() ItemID { return p.ItemID }
