package zabbix

// SNMPInterfaceInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type SNMPInterfaceInput struct {
	Version        int     `json:"version"`
	Bulk           *int    `json:"bulk,omitempty"`
	Community      *string `json:"community,omitempty"`
	SecurityName   *string `json:"securityname,omitempty"`
	SecurityLevel  *int    `json:"securitylevel,omitempty"`
	AuthPassphrase *string `json:"authpassphrase,omitempty"`
	PrivPassphrase *string `json:"privpassphrase,omitempty"`
	AuthProtocol   *int    `json:"authprotocol,omitempty"`
	PrivProtocol   *int    `json:"privprotocol,omitempty"`
	ContextName    *string `json:"contextname,omitempty"`
	MaxRepetitions *int    `json:"max_repetitions,omitempty"`
}

func (p SNMPInterfaceInput) validate() error {
	if p.Version < 1 || p.Version > 3 {
		return ValidationError("snmp version must be between 1 and 3")
	}
	if p.Version != 3 && (p.Community == nil || *p.Community == "") {
		return ValidationError("snmp v1/v2 require community")
	}
	return nil
}

// SNMPInterfaceUpdateInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type SNMPInterfaceUpdateInput struct {
	Version        *int    `json:"version,omitempty"`
	Bulk           *int    `json:"bulk,omitempty"`
	Community      *string `json:"community,omitempty"`
	SecurityName   *string `json:"securityname,omitempty"`
	SecurityLevel  *int    `json:"securitylevel,omitempty"`
	AuthPassphrase *string `json:"authpassphrase,omitempty"`
	PrivPassphrase *string `json:"privpassphrase,omitempty"`
	AuthProtocol   *int    `json:"authprotocol,omitempty"`
	PrivProtocol   *int    `json:"privprotocol,omitempty"`
	ContextName    *string `json:"contextname,omitempty"`
	MaxRepetitions *int    `json:"max_repetitions,omitempty"`
}

func (p SNMPInterfaceUpdateInput) validate() error {
	if p.Version != nil && (*p.Version < 1 || *p.Version > 3) {
		return ValidationError("snmp version must be between 1 and 3")
	}
	return nil
}

// HostInterfaceInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterfaceInput struct {
	Main    int                 `json:"main"`
	Type    int                 `json:"type"`
	UseIP   int                 `json:"useip"`
	IP      string              `json:"ip"`
	DNS     string              `json:"dns"`
	Port    string              `json:"port"`
	Details *SNMPInterfaceInput `json:"details,omitempty"`
}

func (p HostInterfaceInput) validate() error {
	if p.Port == "" {
		return ValidationError("hostinterfaceinput.port is required")
	}
	if p.Details != nil {
		if err := p.Details.validate(); err != nil {
			return err
		}
	}
	if p.Type < 1 || p.Type > 4 {
		return ValidationError("interface type must be between 1 and 4")
	}
	if p.Type == 2 && p.Details == nil {
		return ValidationError("snmp interfaces require details")
	}
	if p.UseIP != 0 && p.UseIP != 1 {
		return ValidationError("interface useip must be 0 or 1")
	}
	if p.UseIP == 1 && p.IP == "" || p.UseIP == 0 && p.DNS == "" {
		return ValidationError("the selected interface address must not be empty")
	}
	return nil
}

// HostInterfaceUpdateInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterfaceUpdateInput struct {
	InterfaceID *string                   `json:"interfaceid,omitempty"`
	Main        *int                      `json:"main,omitempty"`
	Type        *int                      `json:"type,omitempty"`
	UseIP       *int                      `json:"useip,omitempty"`
	IP          *string                   `json:"ip,omitempty"`
	DNS         *string                   `json:"dns,omitempty"`
	Port        *string                   `json:"port,omitempty"`
	Details     *SNMPInterfaceUpdateInput `json:"details,omitempty"`
}

func (p HostInterfaceUpdateInput) validate() error {
	if p.InterfaceID != nil {
		if err := requireWriteID(*p.InterfaceID, "HostInterfaceUpdateInput.InterfaceID"); err != nil {
			return err
		}
	}
	if p.Details != nil {
		if err := p.Details.validate(); err != nil {
			return err
		}
	}
	if p.Type != nil && (*p.Type < 1 || *p.Type > 4) {
		return ValidationError("interface type must be between 1 and 4")
	}
	if p.InterfaceID == nil && (p.Type == nil || p.Main == nil || p.UseIP == nil || p.IP == nil || p.DNS == nil || p.Port == nil || *p.Port == "") {
		return ValidationError("new host interfaces require type, main, useip, ip, dns and port")
	}
	if p.InterfaceID == nil {
		return p.validateNewInterface()
	}

	return nil
}

func (p HostInterfaceUpdateInput) validateNewInterface() error {
	if *p.UseIP != 0 && *p.UseIP != 1 {
		return ValidationError("interface useip must be 0 or 1")
	}
	if *p.UseIP == 1 && *p.IP == "" || *p.UseIP == 0 && *p.DNS == "" {
		return ValidationError("the selected interface address must not be empty")
	}
	if *p.Type == 2 {
		if p.Details == nil || p.Details.Version == nil {
			return ValidationError("new snmp interfaces require details and version")
		}
		if *p.Details.Version < 3 && (p.Details.Community == nil || *p.Details.Community == "") {
			return ValidationError("snmp versions 1 and 2 require community")
		}
	}
	return nil
}

// HostInterfaceCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterfaceCreateParams struct {
	HostID  string              `json:"hostid"`
	Main    int                 `json:"main"`
	Type    int                 `json:"type"`
	UseIP   int                 `json:"useip"`
	IP      string              `json:"ip"`
	DNS     string              `json:"dns"`
	Port    string              `json:"port"`
	Details *SNMPInterfaceInput `json:"details,omitempty"`
}

func (p HostInterfaceCreateParams) validate() error {
	if err := requireWriteID(p.HostID, "HostInterfaceCreateParams.HostID"); err != nil {
		return err
	}
	if p.Port == "" {
		return ValidationError("hostinterfacecreateparams.port is required")
	}
	if p.Details != nil {
		if err := p.Details.validate(); err != nil {
			return err
		}
	}
	if p.Type < 1 || p.Type > 4 {
		return ValidationError("interface type must be between 1 and 4")
	}
	if p.Type == 2 && p.Details == nil {
		return ValidationError("snmp interfaces require details")
	}
	if p.UseIP != 0 && p.UseIP != 1 {
		return ValidationError("interface useip must be 0 or 1")
	}
	if p.UseIP == 1 && p.IP == "" || p.UseIP == 0 && p.DNS == "" {
		return ValidationError("the selected interface address must not be empty")
	}
	return nil
}

// HostInterfaceUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterfaceUpdateParams struct {
	InterfaceID string                    `json:"interfaceid"`
	Main        *int                      `json:"main,omitempty"`
	Type        *int                      `json:"type,omitempty"`
	UseIP       *int                      `json:"useip,omitempty"`
	IP          *string                   `json:"ip,omitempty"`
	DNS         *string                   `json:"dns,omitempty"`
	Port        *string                   `json:"port,omitempty"`
	Details     *SNMPInterfaceUpdateInput `json:"details,omitempty"`
}

func (p HostInterfaceUpdateParams) validate() error {
	if err := requireWriteID(p.InterfaceID, "HostInterfaceUpdateParams.InterfaceID"); err != nil {
		return err
	}
	if p.Details != nil {
		if err := p.Details.validate(); err != nil {
			return err
		}
	}
	if p.Type != nil && (*p.Type < 1 || *p.Type > 4) {
		return ValidationError("interface type must be between 1 and 4")
	}
	return nil
}

func (p HostInterfaceUpdateParams) writeID() string { return p.InterfaceID }
