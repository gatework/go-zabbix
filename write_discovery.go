package zabbix

// HostPrototypeGroupInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/object
type HostPrototypeGroupInput struct {
	Name string `json:"name"`
}

func (p HostPrototypeGroupInput) validate() error {
	if p.Name == "" {
		return ValidationError("hostprototypegroupinput.name is required")
	}
	return nil
}

// HostPrototypeGroupUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/object
type HostPrototypeGroupUpdateInput struct {
	GroupPrototypeID *string `json:"group_prototypeid,omitempty"`
	Name             *string `json:"name,omitempty"`
}

func (p HostPrototypeGroupUpdateInput) validate() error {
	return nil
}

// HostPrototypeInterfaceInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/object
type HostPrototypeInterfaceInput struct {
	Main    int                 `json:"main"`
	Type    InterfaceType       `json:"type"`
	UseIP   int                 `json:"useip"`
	IP      *string             `json:"ip,omitempty"`
	DNS     *string             `json:"dns,omitempty"`
	Port    string              `json:"port"`
	Details *SNMPInterfaceInput `json:"details,omitempty"`
}

func (p HostPrototypeInterfaceInput) validate() error {
	if p.Port == "" {
		return ValidationError("hostprototypeinterfaceinput.port is required")
	}
	if p.Details != nil {
		if err := p.Details.validate(); err != nil {
			return err
		}
	}
	if err := p.Type.validate(); err != nil {
		return err
	}
	if p.Type == InterfaceTypeSNMP && p.Details == nil {
		return ValidationError("snmp interfaces require details")
	}
	return nil
}

// DiscoveryCheckInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dcheck/object
type DiscoveryCheckInput struct {
	Type                 int     `json:"type"`
	Key                  *string `json:"key_,omitempty"`
	SNMPCommunity        *string `json:"snmp_community,omitempty"`
	Ports                *string `json:"ports,omitempty"`
	SNMPv3SecurityName   *string `json:"snmpv3_securityname,omitempty"`
	SNMPv3SecurityLevel  *int    `json:"snmpv3_securitylevel,omitempty"`
	SNMPv3AuthPassphrase *string `json:"snmpv3_authpassphrase,omitempty"`
	SNMPv3PrivPassphrase *string `json:"snmpv3_privpassphrase,omitempty"`
	SNMPv3AuthProtocol   *int    `json:"snmpv3_authprotocol,omitempty"`
	SNMPv3PrivProtocol   *int    `json:"snmpv3_privprotocol,omitempty"`
	SNMPv3ContextName    *string `json:"snmpv3_contextname,omitempty"`
	Uniq                 *int    `json:"uniq,omitempty"`
	HostSource           *int    `json:"host_source,omitempty"`
	NameSource           *int    `json:"name_source,omitempty"`
	AllowRedirect        *int    `json:"allow_redirect,omitempty"`
}

func (p DiscoveryCheckInput) validate() error {
	return nil
}

// DiscoveryCheckUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dcheck/object
type DiscoveryCheckUpdateInput struct {
	DCheckID             *string `json:"dcheckid,omitempty"`
	Type                 int     `json:"type"`
	Key                  *string `json:"key_,omitempty"`
	SNMPCommunity        *string `json:"snmp_community,omitempty"`
	Ports                *string `json:"ports,omitempty"`
	SNMPv3SecurityName   *string `json:"snmpv3_securityname,omitempty"`
	SNMPv3SecurityLevel  *int    `json:"snmpv3_securitylevel,omitempty"`
	SNMPv3AuthPassphrase *string `json:"snmpv3_authpassphrase,omitempty"`
	SNMPv3PrivPassphrase *string `json:"snmpv3_privpassphrase,omitempty"`
	SNMPv3AuthProtocol   *int    `json:"snmpv3_authprotocol,omitempty"`
	SNMPv3PrivProtocol   *int    `json:"snmpv3_privprotocol,omitempty"`
	SNMPv3ContextName    *string `json:"snmpv3_contextname,omitempty"`
	Uniq                 *int    `json:"uniq,omitempty"`
	HostSource           *int    `json:"host_source,omitempty"`
	NameSource           *int    `json:"name_source,omitempty"`
	AllowRedirect        *int    `json:"allow_redirect,omitempty"`
}

func (p DiscoveryCheckUpdateInput) validate() error {
	return nil
}

// DiscoveryPreprocessingInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object
type DiscoveryPreprocessingInput struct {
	Type               int     `json:"type"`
	Params             *string `json:"params,omitempty"`
	ErrorHandler       *int    `json:"error_handler,omitempty"`
	ErrorHandlerParams *string `json:"error_handler_params,omitempty"`
}

func (p DiscoveryPreprocessingInput) validate() error {
	return nil
}

// LLDMacroPathInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object
type LLDMacroPathInput struct {
	LLDMacro string `json:"lld_macro"`
	Path     string `json:"path"`
}

func (p LLDMacroPathInput) validate() error {
	if p.LLDMacro == "" {
		return ValidationError("lldmacropathinput.lldmacro is required")
	}
	if p.Path == "" {
		return ValidationError("lldmacropathinput.path is required")
	}
	return nil
}

// DiscoveryFilterInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object
type DiscoveryFilterInput struct {
	Conditions []DiscoveryConditionInput `json:"conditions"`
	EvalType   int                       `json:"evaltype"`
	Formula    *string                   `json:"formula,omitempty"`
}

func (p DiscoveryFilterInput) validate() error {
	if p.Conditions == nil {
		return ValidationError("discoveryfilterinput.conditions is required")
	}
	for _, value := range p.Conditions {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// DiscoveryConditionInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object
type DiscoveryConditionInput struct {
	Macro     string  `json:"macro"`
	Value     *string `json:"value,omitempty"`
	FormulaID *string `json:"formulaid,omitempty"`
	Operator  *int    `json:"operator,omitempty"`
}

func (p DiscoveryConditionInput) validate() error {
	if p.Macro == "" {
		return ValidationError("discoveryconditioninput.macro is required")
	}
	return nil
}

// HostPrototypeCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/object
type HostPrototypeCreateParams struct {
	Host             string                        `json:"host"`
	Name             *string                       `json:"name,omitempty"`
	Status           *int                          `json:"status,omitempty"`
	Discover         *int                          `json:"discover,omitempty"`
	CustomInterfaces *int                          `json:"custom_interfaces,omitempty"`
	InventoryMode    *int                          `json:"inventory_mode,omitempty"`
	UUID             *string                       `json:"uuid,omitempty"`
	GroupLinks       []HostGroupRef                `json:"groupLinks"`
	GroupPrototypes  []HostPrototypeGroupInput     `json:"groupPrototypes,omitzero"`
	Templates        []TemplateRef                 `json:"templates,omitzero"`
	Interfaces       []HostPrototypeInterfaceInput `json:"interfaces,omitzero"`
	Tags             []TagInput                    `json:"tags,omitzero"`
	Macros           []HostMacroInput              `json:"macros,omitzero"`
	RuleID           string                        `json:"ruleid"`
}

func (p HostPrototypeCreateParams) validate() error {
	if p.Host == "" {
		return ValidationError("hostprototypecreateparams.host is required")
	}
	if len(p.GroupLinks) == 0 {
		return ValidationError("hostprototypecreateparams.grouplinks must not be empty")
	}
	for _, value := range p.GroupLinks {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.GroupPrototypes {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Templates {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Interfaces {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Macros {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if err := requireWriteID(p.RuleID, "HostPrototypeCreateParams.RuleID"); err != nil {
		return err
	}
	return nil
}

// HostPrototypeUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/object
type HostPrototypeUpdateParams struct {
	HostID           string                          `json:"hostid"`
	Host             *string                         `json:"host,omitempty"`
	Name             *string                         `json:"name,omitempty"`
	Status           *int                            `json:"status,omitempty"`
	Discover         *int                            `json:"discover,omitempty"`
	CustomInterfaces *int                            `json:"custom_interfaces,omitempty"`
	InventoryMode    *int                            `json:"inventory_mode,omitempty"`
	UUID             *string                         `json:"uuid,omitempty"`
	GroupLinks       []HostGroupRef                  `json:"groupLinks,omitzero"`
	GroupPrototypes  []HostPrototypeGroupUpdateInput `json:"groupPrototypes,omitzero"`
	Templates        []TemplateRef                   `json:"templates,omitzero"`
	Interfaces       []HostPrototypeInterfaceInput   `json:"interfaces,omitzero"`
	Tags             []TagInput                      `json:"tags,omitzero"`
	Macros           []HostMacroUpdateInput          `json:"macros,omitzero"`
}

func (p HostPrototypeUpdateParams) validate() error {
	if err := requireWriteID(p.HostID, "HostPrototypeUpdateParams.HostID"); err != nil {
		return err
	}
	for _, value := range p.GroupLinks {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.GroupPrototypes {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Templates {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Interfaces {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Macros {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p HostPrototypeUpdateParams) writeID() string { return p.HostID }

// DiscoveryRuleCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object
type DiscoveryRuleCreateParams struct {
	FollowRedirects *int                 `json:"follow_redirects,omitempty"`
	Headers         []ItemHTTPFieldInput `json:"headers,omitzero"`
	HTTPProxy       *string              `json:"http_proxy,omitempty"`
	OutputFormat    *int                 `json:"output_format,omitempty"`
	Parameters      []ItemHTTPFieldInput `json:"parameters,omitzero"`
	PostType        *int                 `json:"post_type,omitempty"`
	Posts           *string              `json:"posts,omitempty"`
	QueryFields     []ItemHTTPFieldInput `json:"query_fields,omitzero"`
	RequestMethod   *int                 `json:"request_method,omitempty"`
	RetrieveMode    *int                 `json:"retrieve_mode,omitempty"`
	SSLCertFile     *string              `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string              `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string              `json:"ssl_key_password,omitempty"`
	StatusCodes     *string              `json:"status_codes,omitempty"`
	UUID            *string              `json:"uuid,omitempty"`
	VerifyHost      *int                 `json:"verify_host,omitempty"`
	VerifyPeer      *int                 `json:"verify_peer,omitempty"`
	Query           *TelemetryQueryInput `json:"query,omitempty"`

	AllowTraps    *int               `json:"allow_traps,omitempty"`
	PrivateKey    *string            `json:"privatekey,omitempty"`
	PublicKey     *string            `json:"publickey,omitempty"`
	TimeShift     *string            `json:"time_shift,omitempty"`
	LookbackLimit *string            `json:"lookback_limit,omitempty"`
	Granularity   *string            `json:"granularity,omitempty"`
	Overrides     []LLDOverrideInput `json:"overrides,omitzero"`

	HostID              string                        `json:"hostid"`
	Name                string                        `json:"name"`
	Key                 string                        `json:"key_"`
	Type                int                           `json:"type"`
	Delay               *string                       `json:"delay,omitempty"`
	Status              *int                          `json:"status,omitempty"`
	Lifetime            *string                       `json:"lifetime,omitempty"`
	LifetimeType        *int                          `json:"lifetime_type,omitempty"`
	EnabledLifetime     *string                       `json:"enabled_lifetime,omitempty"`
	EnabledLifetimeType *int                          `json:"enabled_lifetime_type,omitempty"`
	Description         *string                       `json:"description,omitempty"`
	InterfaceID         *string                       `json:"interfaceid,omitempty"`
	Params              *string                       `json:"params,omitempty"`
	SNMPOID             *string                       `json:"snmp_oid,omitempty"`
	MasterItemID        *string                       `json:"master_itemid,omitempty"`
	URL                 *string                       `json:"url,omitempty"`
	IPMISensor          *string                       `json:"ipmi_sensor,omitempty"`
	JMXEndpoint         *string                       `json:"jmx_endpoint,omitempty"`
	Timeout             *string                       `json:"timeout,omitempty"`
	TrapperHosts        *string                       `json:"trapper_hosts,omitempty"`
	Username            *string                       `json:"username,omitempty"`
	Password            *string                       `json:"password,omitempty"`
	AuthType            *int                          `json:"authtype,omitempty"`
	Filter              *DiscoveryFilterInput         `json:"filter,omitempty"`
	LLDMacroPaths       []LLDMacroPathInput           `json:"lld_macro_paths,omitzero"`
	Preprocessing       []DiscoveryPreprocessingInput `json:"preprocessing,omitzero"`
}

func (p DiscoveryRuleCreateParams) validate() error {
	if err := requireWriteID(p.HostID, "DiscoveryRuleCreateParams.HostID"); err != nil {
		return err
	}
	if p.Name == "" {
		return ValidationError("discoveryrulecreateparams.name is required")
	}
	if p.Key == "" {
		return ValidationError("discoveryrulecreateparams.key is required")
	}
	if p.Filter != nil {
		if err := p.Filter.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.LLDMacroPaths {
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

// DiscoveryRuleUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object
type DiscoveryRuleUpdateParams struct {
	FollowRedirects *int                 `json:"follow_redirects,omitempty"`
	Headers         []ItemHTTPFieldInput `json:"headers,omitzero"`
	HTTPProxy       *string              `json:"http_proxy,omitempty"`
	OutputFormat    *int                 `json:"output_format,omitempty"`
	Parameters      []ItemHTTPFieldInput `json:"parameters,omitzero"`
	PostType        *int                 `json:"post_type,omitempty"`
	Posts           *string              `json:"posts,omitempty"`
	QueryFields     []ItemHTTPFieldInput `json:"query_fields,omitzero"`
	RequestMethod   *int                 `json:"request_method,omitempty"`
	RetrieveMode    *int                 `json:"retrieve_mode,omitempty"`
	SSLCertFile     *string              `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string              `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string              `json:"ssl_key_password,omitempty"`
	StatusCodes     *string              `json:"status_codes,omitempty"`
	UUID            *string              `json:"uuid,omitempty"`
	VerifyHost      *int                 `json:"verify_host,omitempty"`
	VerifyPeer      *int                 `json:"verify_peer,omitempty"`
	Query           *TelemetryQueryInput `json:"query,omitempty"`

	AllowTraps    *int               `json:"allow_traps,omitempty"`
	PrivateKey    *string            `json:"privatekey,omitempty"`
	PublicKey     *string            `json:"publickey,omitempty"`
	TimeShift     *string            `json:"time_shift,omitempty"`
	LookbackLimit *string            `json:"lookback_limit,omitempty"`
	Granularity   *string            `json:"granularity,omitempty"`
	Overrides     []LLDOverrideInput `json:"overrides,omitzero"`

	ItemID              string                        `json:"itemid"`
	Name                *string                       `json:"name,omitempty"`
	Key                 *string                       `json:"key_,omitempty"`
	Type                *int                          `json:"type,omitempty"`
	Delay               *string                       `json:"delay,omitempty"`
	Status              *int                          `json:"status,omitempty"`
	Lifetime            *string                       `json:"lifetime,omitempty"`
	LifetimeType        *int                          `json:"lifetime_type,omitempty"`
	EnabledLifetime     *string                       `json:"enabled_lifetime,omitempty"`
	EnabledLifetimeType *int                          `json:"enabled_lifetime_type,omitempty"`
	Description         *string                       `json:"description,omitempty"`
	InterfaceID         *string                       `json:"interfaceid,omitempty"`
	Params              *string                       `json:"params,omitempty"`
	SNMPOID             *string                       `json:"snmp_oid,omitempty"`
	MasterItemID        *string                       `json:"master_itemid,omitempty"`
	URL                 *string                       `json:"url,omitempty"`
	IPMISensor          *string                       `json:"ipmi_sensor,omitempty"`
	JMXEndpoint         *string                       `json:"jmx_endpoint,omitempty"`
	Timeout             *string                       `json:"timeout,omitempty"`
	TrapperHosts        *string                       `json:"trapper_hosts,omitempty"`
	Username            *string                       `json:"username,omitempty"`
	Password            *string                       `json:"password,omitempty"`
	AuthType            *int                          `json:"authtype,omitempty"`
	Filter              *DiscoveryFilterInput         `json:"filter,omitempty"`
	LLDMacroPaths       []LLDMacroPathInput           `json:"lld_macro_paths,omitzero"`
	Preprocessing       []DiscoveryPreprocessingInput `json:"preprocessing,omitzero"`
}

func (p DiscoveryRuleUpdateParams) validate() error {
	if err := requireWriteID(p.ItemID, "DiscoveryRuleUpdateParams.ItemID"); err != nil {
		return err
	}
	if p.Filter != nil {
		if err := p.Filter.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.LLDMacroPaths {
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

func (p DiscoveryRuleUpdateParams) writeID() string { return p.ItemID }

// DRuleCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/drule/object
type DRuleCreateParams struct {
	Name           string                `json:"name"`
	IPRange        string                `json:"iprange"`
	Delay          *string               `json:"delay,omitempty"`
	Status         *int                  `json:"status,omitempty"`
	ProxyID        *string               `json:"proxyid,omitempty"`
	ConcurrencyMax *int                  `json:"concurrency_max,omitempty"`
	DChecks        []DiscoveryCheckInput `json:"dchecks"`
}

func (p DRuleCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("drulecreateparams.name is required")
	}
	if p.IPRange == "" {
		return ValidationError("drulecreateparams.iprange is required")
	}
	if len(p.DChecks) == 0 {
		return ValidationError("drulecreateparams.dchecks must not be empty")
	}
	for _, value := range p.DChecks {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// DRuleUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/drule/object
type DRuleUpdateParams struct {
	DRuleID        string                      `json:"druleid"`
	Name           *string                     `json:"name,omitempty"`
	IPRange        *string                     `json:"iprange,omitempty"`
	Delay          *string                     `json:"delay,omitempty"`
	Status         *int                        `json:"status,omitempty"`
	ProxyID        *string                     `json:"proxyid,omitempty"`
	ConcurrencyMax *int                        `json:"concurrency_max,omitempty"`
	DChecks        []DiscoveryCheckUpdateInput `json:"dchecks,omitzero"`
}

func (p DRuleUpdateParams) validate() error {
	if err := requireWriteID(p.DRuleID, "DRuleUpdateParams.DRuleID"); err != nil {
		return err
	}
	for _, value := range p.DChecks {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p DRuleUpdateParams) writeID() string { return p.DRuleID }
