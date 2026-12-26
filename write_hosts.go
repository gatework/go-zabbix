package zabbix

// HostMacroInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object
type HostMacroInput struct {
	Config *MacroConfigInput `json:"config,omitempty"`

	Macro       string  `json:"macro"`
	Value       string  `json:"value"`
	Type        *int    `json:"type,omitempty"`
	Description *string `json:"description,omitempty"`
}

func (p HostMacroInput) validate() error {
	if p.Macro == "" {
		return ValidationError("hostmacroinput.macro is required")
	}
	return nil
}

// HostMacroUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object
type HostMacroUpdateInput struct {
	Config    *MacroConfigInput `json:"config,omitempty"`
	Automatic *int              `json:"automatic,omitempty"`

	HostMacroID *HostMacroID `json:"hostmacroid,omitempty"`
	Macro       *string      `json:"macro,omitempty"`
	Value       *string      `json:"value,omitempty"`
	Type        *int         `json:"type,omitempty"`
	Description *string      `json:"description,omitempty"`
}

func (p HostMacroUpdateInput) validate() error {
	if p.HostMacroID != nil {
		return requireWriteID(*p.HostMacroID, "hostmacroid")
	}
	if p.Macro == nil || *p.Macro == "" || p.Value == nil {
		return ValidationError("new host macros require macro and value")
	}
	return nil
}

// TemplateGroupCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templategroup/object
type TemplateGroupCreateParams struct {
	UUID *string `json:"uuid,omitempty"`

	Name string `json:"name"`
}

func (p TemplateGroupCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("templategroupcreateparams.name is required")
	}
	return nil
}

// TemplateGroupUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templategroup/object
type TemplateGroupUpdateParams struct {
	UUID *string `json:"uuid,omitempty"`

	GroupID TemplateGroupID `json:"groupid"`
	Name    *string         `json:"name,omitempty"`
}

func (p TemplateGroupUpdateParams) validate() error {
	if err := requireWriteID(p.GroupID, "TemplateGroupUpdateParams.GroupID"); err != nil {
		return err
	}
	return nil
}

func (p TemplateGroupUpdateParams) writeID() TemplateGroupID { return p.GroupID }

// HostMacroCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object
type HostMacroCreateParams struct {
	Config *MacroConfigInput `json:"config,omitempty"`

	Macro       string  `json:"macro"`
	Value       string  `json:"value"`
	Type        *int    `json:"type,omitempty"`
	Description *string `json:"description,omitempty"`
	HostID      HostID  `json:"hostid"`
}

func (p HostMacroCreateParams) validate() error {
	if p.Macro == "" {
		return ValidationError("hostmacrocreateparams.macro is required")
	}
	if err := requireWriteID(p.HostID, "HostMacroCreateParams.HostID"); err != nil {
		return err
	}
	return nil
}

// HostMacroUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object
type HostMacroUpdateParams struct {
	Config    *MacroConfigInput `json:"config,omitempty"`
	Automatic *int              `json:"automatic,omitempty"`

	HostMacroID HostMacroID `json:"hostmacroid"`
	Macro       *string     `json:"macro,omitempty"`
	Value       *string     `json:"value,omitempty"`
	Type        *int        `json:"type,omitempty"`
	Description *string     `json:"description,omitempty"`
}

func (p HostMacroUpdateParams) validate() error {
	if err := requireWriteID(p.HostMacroID, "HostMacroUpdateParams.HostMacroID"); err != nil {
		return err
	}
	return nil
}

func (p HostMacroUpdateParams) writeID() HostMacroID { return p.HostMacroID }

// GlobalMacroCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object
type GlobalMacroCreateParams struct {
	Macro       string  `json:"macro"`
	Value       string  `json:"value"`
	Type        *int    `json:"type,omitempty"`
	Description *string `json:"description,omitempty"`
}

func (p GlobalMacroCreateParams) validate() error {
	if p.Macro == "" {
		return ValidationError("globalmacrocreateparams.macro is required")
	}
	return nil
}

// GlobalMacroUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object
type GlobalMacroUpdateParams struct {
	GlobalMacroID GlobalMacroID `json:"globalmacroid"`
	Macro         *string       `json:"macro,omitempty"`
	Value         *string       `json:"value,omitempty"`
	Type          *int          `json:"type,omitempty"`
	Description   *string       `json:"description,omitempty"`
}

func (p GlobalMacroUpdateParams) validate() error {
	if err := requireWriteID(p.GlobalMacroID, "GlobalMacroUpdateParams.GlobalMacroID"); err != nil {
		return err
	}
	return nil
}

func (p GlobalMacroUpdateParams) writeID() GlobalMacroID { return p.GlobalMacroID }

// HostGroupCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostgroup/object
type HostGroupCreateParams struct {
	Name string  `json:"name"`
	UUID *string `json:"uuid,omitempty"`
}

func (p HostGroupCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("hostgroupcreateparams.name is required")
	}
	return nil
}

// HostGroupUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostgroup/object
type HostGroupUpdateParams struct {
	GroupID HostGroupID `json:"groupid"`
	Name    *string     `json:"name,omitempty"`
	UUID    *string     `json:"uuid,omitempty"`
}

func (p HostGroupUpdateParams) validate() error {
	if err := requireWriteID(p.GroupID, "HostGroupUpdateParams.GroupID"); err != nil {
		return err
	}
	return nil
}

func (p HostGroupUpdateParams) writeID() HostGroupID { return p.GroupID }

// ProxyCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxy/object
type ProxyCreateParams struct {
	TimeoutTelemetryQuery *string        `json:"timeout_telemetry_query,omitempty"`
	APM                   *ProxyAPMInput `json:"apm,omitempty"`

	Name                 string        `json:"name"`
	ProxyGroupID         *ProxyGroupID `json:"proxy_groupid,omitempty"`
	LocalAddress         *string       `json:"local_address,omitempty"`
	LocalPort            *string       `json:"local_port,omitempty"`
	OperatingMode        int           `json:"operating_mode"`
	AllowedAddresses     *string       `json:"allowed_addresses,omitempty"`
	Address              *string       `json:"address,omitempty"`
	Port                 *string       `json:"port,omitempty"`
	Description          *string       `json:"description,omitempty"`
	TLSConnect           *int          `json:"tls_connect,omitempty"`
	TLSAccept            *int          `json:"tls_accept,omitempty"`
	TLSIssuer            *string       `json:"tls_issuer,omitempty"`
	TLSSubject           *string       `json:"tls_subject,omitempty"`
	CustomTimeouts       *int          `json:"custom_timeouts,omitempty"`
	TimeoutZabbixAgent   *string       `json:"timeout_zabbix_agent,omitempty"`
	TimeoutSimpleCheck   *string       `json:"timeout_simple_check,omitempty"`
	TimeoutSNMPAgent     *string       `json:"timeout_snmp_agent,omitempty"`
	TimeoutExternalCheck *string       `json:"timeout_external_check,omitempty"`
	TimeoutDBMonitor     *string       `json:"timeout_db_monitor,omitempty"`
	TimeoutHTTPAgent     *string       `json:"timeout_http_agent,omitempty"`
	TimeoutSSHAgent      *string       `json:"timeout_ssh_agent,omitempty"`
	TimeoutTelnetAgent   *string       `json:"timeout_telnet_agent,omitempty"`
	TimeoutScript        *string       `json:"timeout_script,omitempty"`
	TimeoutBrowser       *string       `json:"timeout_browser,omitempty"`
	Hosts                []HostRef     `json:"hosts,omitzero"`
	TLSPSKIdentity       *string       `json:"tls_psk_identity,omitempty"`
	TLSPSK               *string       `json:"tls_psk,omitempty"`
}

func (p ProxyCreateParams) validate() error {
	if p.OperatingMode != 0 && p.OperatingMode != 1 {
		return ValidationError("invalid proxy operating mode")
	}
	if err := optionalCollectionID(p.ProxyGroupID, "proxy_groupid"); err != nil {
		return err
	}
	if p.Name == "" {
		return ValidationError("proxycreateparams.name is required")
	}
	for _, value := range p.Hosts {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// ProxyUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxy/object
type ProxyUpdateParams struct {
	TimeoutTelemetryQuery *string        `json:"timeout_telemetry_query,omitempty"`
	APM                   *ProxyAPMInput `json:"apm,omitempty"`

	ProxyID              ProxyID       `json:"proxyid"`
	Name                 *string       `json:"name,omitempty"`
	ProxyGroupID         *ProxyGroupID `json:"proxy_groupid,omitempty"`
	LocalAddress         *string       `json:"local_address,omitempty"`
	LocalPort            *string       `json:"local_port,omitempty"`
	OperatingMode        *int          `json:"operating_mode,omitempty"`
	AllowedAddresses     *string       `json:"allowed_addresses,omitempty"`
	Address              *string       `json:"address,omitempty"`
	Port                 *string       `json:"port,omitempty"`
	Description          *string       `json:"description,omitempty"`
	TLSConnect           *int          `json:"tls_connect,omitempty"`
	TLSAccept            *int          `json:"tls_accept,omitempty"`
	TLSIssuer            *string       `json:"tls_issuer,omitempty"`
	TLSSubject           *string       `json:"tls_subject,omitempty"`
	CustomTimeouts       *int          `json:"custom_timeouts,omitempty"`
	TimeoutZabbixAgent   *string       `json:"timeout_zabbix_agent,omitempty"`
	TimeoutSimpleCheck   *string       `json:"timeout_simple_check,omitempty"`
	TimeoutSNMPAgent     *string       `json:"timeout_snmp_agent,omitempty"`
	TimeoutExternalCheck *string       `json:"timeout_external_check,omitempty"`
	TimeoutDBMonitor     *string       `json:"timeout_db_monitor,omitempty"`
	TimeoutHTTPAgent     *string       `json:"timeout_http_agent,omitempty"`
	TimeoutSSHAgent      *string       `json:"timeout_ssh_agent,omitempty"`
	TimeoutTelnetAgent   *string       `json:"timeout_telnet_agent,omitempty"`
	TimeoutScript        *string       `json:"timeout_script,omitempty"`
	TimeoutBrowser       *string       `json:"timeout_browser,omitempty"`
	Hosts                []HostRef     `json:"hosts,omitzero"`
	TLSPSKIdentity       *string       `json:"tls_psk_identity,omitempty"`
	TLSPSK               *string       `json:"tls_psk,omitempty"`
}

func (p ProxyUpdateParams) validate() error {
	if p.OperatingMode != nil && *p.OperatingMode != 0 && *p.OperatingMode != 1 {
		return ValidationError("invalid proxy operating mode")
	}
	if err := optionalCollectionID(p.ProxyGroupID, "proxy_groupid"); err != nil {
		return err
	}
	if err := requireWriteID(p.ProxyID, "ProxyUpdateParams.ProxyID"); err != nil {
		return err
	}
	for _, value := range p.Hosts {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ProxyUpdateParams) writeID() ProxyID { return p.ProxyID }

// HostCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object
type HostCreateParams struct {
	Inventory map[string]string `json:"inventory,omitzero"`

	Host           string               `json:"host"`
	Name           *string              `json:"name,omitempty"`
	Description    *string              `json:"description,omitempty"`
	Status         *int                 `json:"status,omitempty"`
	InventoryMode  *int                 `json:"inventory_mode,omitempty"`
	Monitoring     HostMonitoringInput  `json:"-"`
	TLSConnect     *int                 `json:"tls_connect,omitempty"`
	TLSAccept      *int                 `json:"tls_accept,omitempty"`
	TLSIssuer      *string              `json:"tls_issuer,omitempty"`
	TLSSubject     *string              `json:"tls_subject,omitempty"`
	IPMIAuthType   *int                 `json:"ipmi_authtype,omitempty"`
	IPMIPrivilege  *int                 `json:"ipmi_privilege,omitempty"`
	IPMIUsername   *string              `json:"ipmi_username,omitempty"`
	IPMIPassword   *string              `json:"ipmi_password,omitempty"`
	Interfaces     []HostInterfaceInput `json:"interfaces,omitzero"`
	Tags           []TagInput           `json:"tags,omitzero"`
	Macros         []HostMacroInput     `json:"macros,omitzero"`
	Groups         []HostGroupRef       `json:"groups"`
	Templates      []TemplateRef        `json:"templates,omitzero"`
	TLSPSKIdentity *string              `json:"tls_psk_identity,omitempty"`
	TLSPSK         *string              `json:"tls_psk,omitempty"`
}

func (p HostCreateParams) validate() error {
	if p.Host == "" {
		return ValidationError("hostcreateparams.host is required")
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
	if len(p.Groups) == 0 {
		return ValidationError("hostcreateparams.groups must not be empty")
	}
	for _, value := range p.Groups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Templates {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return p.Monitoring.validate(true)
}

// HostUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object
type HostUpdateParams struct {
	Inventory map[string]string `json:"inventory,omitzero"`

	HostID         HostID                     `json:"hostid"`
	Host           *string                    `json:"host,omitempty"`
	Name           *string                    `json:"name,omitempty"`
	Description    *string                    `json:"description,omitempty"`
	Status         *int                       `json:"status,omitempty"`
	InventoryMode  *int                       `json:"inventory_mode,omitempty"`
	Monitoring     HostMonitoringInput        `json:"-"`
	TLSConnect     *int                       `json:"tls_connect,omitempty"`
	TLSAccept      *int                       `json:"tls_accept,omitempty"`
	TLSIssuer      *string                    `json:"tls_issuer,omitempty"`
	TLSSubject     *string                    `json:"tls_subject,omitempty"`
	IPMIAuthType   *int                       `json:"ipmi_authtype,omitempty"`
	IPMIPrivilege  *int                       `json:"ipmi_privilege,omitempty"`
	IPMIUsername   *string                    `json:"ipmi_username,omitempty"`
	IPMIPassword   *string                    `json:"ipmi_password,omitempty"`
	Interfaces     []HostInterfaceUpdateInput `json:"interfaces,omitzero"`
	Tags           []TagInput                 `json:"tags,omitzero"`
	Macros         []HostMacroUpdateInput     `json:"macros,omitzero"`
	Groups         []HostGroupRef             `json:"groups,omitzero"`
	Templates      []TemplateRef              `json:"templates,omitzero"`
	TLSPSKIdentity *string                    `json:"tls_psk_identity,omitempty"`
	TLSPSK         *string                    `json:"tls_psk,omitempty"`
	TemplatesClear []TemplateRef              `json:"templates_clear,omitzero"`
}

func (p HostUpdateParams) validate() error {
	if err := requireWriteID(p.HostID, "HostUpdateParams.HostID"); err != nil {
		return err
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
	for _, value := range p.Groups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Templates {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.TemplatesClear {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return p.Monitoring.validate(false)
}

func (p HostUpdateParams) writeID() HostID { return p.HostID }

// TemplateCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/object
type TemplateCreateParams struct {
	Readme      *string `json:"readme,omitempty"`
	WizardReady *int    `json:"wizard_ready,omitempty"`

	Host        string             `json:"host"`
	Name        *string            `json:"name,omitempty"`
	Description *string            `json:"description,omitempty"`
	UUID        *string            `json:"uuid,omitempty"`
	Vendor      *string            `json:"vendor_name,omitempty"`
	Version     *string            `json:"vendor_version,omitempty"`
	Groups      []TemplateGroupRef `json:"groups"`
	Tags        []TagInput         `json:"tags,omitzero"`
	Macros      []HostMacroInput   `json:"macros,omitzero"`
	Templates   []TemplateRef      `json:"templates,omitzero"`
}

func (p TemplateCreateParams) validate() error {
	if p.Host == "" {
		return ValidationError("templatecreateparams.host is required")
	}
	if len(p.Groups) == 0 {
		return ValidationError("templatecreateparams.groups must not be empty")
	}
	for _, value := range p.Groups {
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
	for _, value := range p.Templates {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// TemplateUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/object
type TemplateUpdateParams struct {
	Readme      *string `json:"readme,omitempty"`
	WizardReady *int    `json:"wizard_ready,omitempty"`

	TemplateID     TemplateID             `json:"templateid"`
	Host           *string                `json:"host,omitempty"`
	Name           *string                `json:"name,omitempty"`
	Description    *string                `json:"description,omitempty"`
	UUID           *string                `json:"uuid,omitempty"`
	Vendor         *string                `json:"vendor_name,omitempty"`
	Version        *string                `json:"vendor_version,omitempty"`
	Groups         []TemplateGroupRef     `json:"groups,omitzero"`
	Tags           []TagInput             `json:"tags,omitzero"`
	Macros         []HostMacroUpdateInput `json:"macros,omitzero"`
	Templates      []TemplateRef          `json:"templates,omitzero"`
	TemplatesClear []TemplateRef          `json:"templates_clear,omitzero"`
}

func (p TemplateUpdateParams) validate() error {
	if err := requireWriteID(p.TemplateID, "TemplateUpdateParams.TemplateID"); err != nil {
		return err
	}
	for _, value := range p.Groups {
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
	for _, value := range p.Templates {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.TemplatesClear {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p TemplateUpdateParams) writeID() TemplateID { return p.TemplateID }

// ProxyGroupCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxygroup/object
type ProxyGroupCreateParams struct {
	Name          string  `json:"name"`
	Description   *string `json:"description,omitempty"`
	FailoverDelay *string `json:"failover_delay,omitempty"`
	MinOnline     *string `json:"min_online,omitempty"`
}

func (p ProxyGroupCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("proxygroupcreateparams.name is required")
	}
	return nil
}

// ProxyGroupUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxygroup/object
type ProxyGroupUpdateParams struct {
	ProxyGroupID  ProxyGroupID `json:"proxy_groupid"`
	Name          *string      `json:"name,omitempty"`
	Description   *string      `json:"description,omitempty"`
	FailoverDelay *string      `json:"failover_delay,omitempty"`
	MinOnline     *string      `json:"min_online,omitempty"`
}

func (p ProxyGroupUpdateParams) validate() error {
	if err := requireWriteID(p.ProxyGroupID, "ProxyGroupUpdateParams.ProxyGroupID"); err != nil {
		return err
	}
	return nil
}

func (p ProxyGroupUpdateParams) writeID() ProxyGroupID { return p.ProxyGroupID }
