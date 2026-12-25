package zabbix

// ItemPreprocessingInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/item/object
type ItemPreprocessingInput struct {
	Type               int     `json:"type"`
	Params             *string `json:"params,omitempty"`
	ErrorHandler       *int    `json:"error_handler,omitempty"`
	ErrorHandlerParams *string `json:"error_handler_params,omitempty"`
}

func (p ItemPreprocessingInput) validate() error {
	if p.Type < 1 || p.Type > 30 {
		return ValidationError("itempreprocessinginput.type must be a supported preprocessing type")
	}
	// A supplied preprocessing list replaces complete steps. These required
	// properties therefore cannot be inherited from a previously stored step.
	switch p.Type {
	case 1, 2, 3, 4, 5, 11, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30:
		if p.Params == nil {
			return ValidationError("itempreprocessinginput.params is required for this type")
		}
	}
	switch p.Type {
	case 1, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 22, 23, 24, 26, 27, 28, 29, 30:
		if p.ErrorHandler == nil {
			return ValidationError("itempreprocessinginput.errorhandler is required for this type")
		}
	}
	if p.ErrorHandler == nil {
		return nil
	}
	if *p.ErrorHandler < 0 || *p.ErrorHandler > 3 || (p.Type == 26 && *p.ErrorHandler == 0) {
		return ValidationError("itempreprocessinginput.errorhandler is invalid for this type")
	}
	switch *p.ErrorHandler {
	case 2:
		if p.ErrorHandlerParams == nil {
			return ValidationError("itempreprocessinginput.errorhandlerparams is required when setting a value")
		}
	case 3:
		if p.ErrorHandlerParams == nil || *p.ErrorHandlerParams == "" {
			return ValidationError("itempreprocessinginput.errorhandlerparams must contain an error message")
		}
	}
	return nil
}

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
	HostID   string              `json:"hostid"`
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
	ValueMapID string              `json:"valuemapid"`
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

func (p ValueMapUpdateParams) writeID() string { return p.ValueMapID }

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

	HostID        string                   `json:"hostid"`
	Name          string                   `json:"name"`
	Key           string                   `json:"key_"`
	Type          int                      `json:"type"`
	ValueType     ItemValueType            `json:"value_type"`
	Delay         *string                  `json:"delay,omitempty"`
	History       *string                  `json:"history,omitempty"`
	Trends        *string                  `json:"trends,omitempty"`
	Status        *int                     `json:"status,omitempty"`
	Units         *string                  `json:"units,omitempty"`
	ValueMapID    *string                  `json:"valuemapid,omitempty"`
	Description   *string                  `json:"description,omitempty"`
	InterfaceID   *string                  `json:"interfaceid,omitempty"`
	SNMPOID       *string                  `json:"snmp_oid,omitempty"`
	Params        *string                  `json:"params,omitempty"`
	MasterItemID  *string                  `json:"master_itemid,omitempty"`
	Discover      *int                     `json:"discover,omitempty"`
	RuleID        string                   `json:"ruleid"`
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
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Preprocessing {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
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

	ItemID        string                   `json:"itemid"`
	Name          *string                  `json:"name,omitempty"`
	Key           *string                  `json:"key_,omitempty"`
	Type          *int                     `json:"type,omitempty"`
	ValueType     *ItemValueType           `json:"value_type,omitempty"`
	Delay         *string                  `json:"delay,omitempty"`
	History       *string                  `json:"history,omitempty"`
	Trends        *string                  `json:"trends,omitempty"`
	Status        *int                     `json:"status,omitempty"`
	Units         *string                  `json:"units,omitempty"`
	ValueMapID    *string                  `json:"valuemapid,omitempty"`
	Description   *string                  `json:"description,omitempty"`
	InterfaceID   *string                  `json:"interfaceid,omitempty"`
	SNMPOID       *string                  `json:"snmp_oid,omitempty"`
	Params        *string                  `json:"params,omitempty"`
	MasterItemID  *string                  `json:"master_itemid,omitempty"`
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
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Preprocessing {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ItemPrototypeUpdateParams) writeID() string { return p.ItemID }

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

	HostID          string                   `json:"hostid"`
	Name            string                   `json:"name"`
	Key             string                   `json:"key_"`
	Type            int                      `json:"type"`
	ValueType       ItemValueType            `json:"value_type"`
	Delay           *string                  `json:"delay,omitempty"`
	History         *string                  `json:"history,omitempty"`
	Trends          *string                  `json:"trends,omitempty"`
	Status          *int                     `json:"status,omitempty"`
	Units           *string                  `json:"units,omitempty"`
	ValueMapID      *string                  `json:"valuemapid,omitempty"`
	Description     *string                  `json:"description,omitempty"`
	InterfaceID     *string                  `json:"interfaceid,omitempty"`
	SNMPOID         *string                  `json:"snmp_oid,omitempty"`
	Params          *string                  `json:"params,omitempty"`
	MasterItemID    *string                  `json:"master_itemid,omitempty"`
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
	if p.Type == 19 {
		if p.URL == nil || *p.URL == "" {
			return ValidationError("itemcreateparams.url is required for http agent items")
		}
		if p.Delay == nil || *p.Delay == "" {
			return ValidationError("itemcreateparams.delay is required for http agent items")
		}
		if p.PostType != nil && (*p.PostType == 2 || *p.PostType == 3) && (p.Posts == nil || *p.Posts == "") {
			return ValidationError("itemcreateparams.posts is required for json or xml data")
		}
	}
	for _, value := range p.QueryFields {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Headers {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Preprocessing {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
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

	ItemID          string                   `json:"itemid"`
	Name            *string                  `json:"name,omitempty"`
	Key             *string                  `json:"key_,omitempty"`
	Type            *int                     `json:"type,omitempty"`
	ValueType       *ItemValueType           `json:"value_type,omitempty"`
	Delay           *string                  `json:"delay,omitempty"`
	History         *string                  `json:"history,omitempty"`
	Trends          *string                  `json:"trends,omitempty"`
	Status          *int                     `json:"status,omitempty"`
	Units           *string                  `json:"units,omitempty"`
	ValueMapID      *string                  `json:"valuemapid,omitempty"`
	Description     *string                  `json:"description,omitempty"`
	InterfaceID     *string                  `json:"interfaceid,omitempty"`
	SNMPOID         *string                  `json:"snmp_oid,omitempty"`
	Params          *string                  `json:"params,omitempty"`
	MasterItemID    *string                  `json:"master_itemid,omitempty"`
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
	for _, value := range p.QueryFields {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Headers {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Preprocessing {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ItemUpdateParams) writeID() string { return p.ItemID }
