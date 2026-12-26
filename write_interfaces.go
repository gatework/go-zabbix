package zabbix

// SNMPInterfaceUpdateInput patches only the supplied SNMP properties. Use
// SNMPInterfaceInput.Update for complete details on a new interface.
type SNMPInterfaceUpdateInput struct {
	Retries *string `json:"retries,omitempty"`

	Version        *SNMPVersion       `json:"version,omitempty"`
	Bulk           *int               `json:"bulk,omitempty"`
	Community      *string            `json:"community,omitempty"`
	SecurityName   *string            `json:"securityname,omitempty"`
	SecurityLevel  *SNMPSecurityLevel `json:"securitylevel,omitempty"`
	AuthPassphrase *string            `json:"authpassphrase,omitempty"`
	PrivPassphrase *string            `json:"privpassphrase,omitempty"`
	AuthProtocol   *SNMPAuthProtocol  `json:"authprotocol,omitempty"`
	PrivProtocol   *SNMPPrivProtocol  `json:"privprotocol,omitempty"`
	ContextName    *string            `json:"contextname,omitempty"`
	MaxRepetitions *string            `json:"max_repetitions,omitempty"`
}

// HostInterfaceInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterfaceInput struct {
	Main    int                 `json:"main"`
	Type    InterfaceType       `json:"type"`
	UseIP   int                 `json:"useip"`
	IP      string              `json:"ip"`
	DNS     string              `json:"dns"`
	Port    string              `json:"port"`
	Details *SNMPInterfaceInput `json:"details,omitempty"`
}

func (p HostInterfaceInput) validate() error {
	if p.Main != 0 && p.Main != 1 {
		return ValidationError("interface main must be 0 or 1")
	}
	if p.Port == "" {
		return ValidationError("hostinterfaceinput.port is required")
	}
	if p.Details != nil {
		if p.Type != InterfaceTypeSNMP {
			return ValidationError("SNMP details require an SNMP interface")
		}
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
	if p.UseIP != 0 && p.UseIP != 1 {
		return ValidationError("interface useip must be 0 or 1")
	}
	if p.UseIP == 1 && p.IP == "" || p.UseIP == 0 && p.DNS == "" {
		return ValidationError("the selected interface address must not be empty")
	}
	return nil
}

// HostInterfaceUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterfaceUpdateInput struct {
	InterfaceID *HostInterfaceID          `json:"interfaceid,omitempty"`
	Main        *int                      `json:"main,omitempty"`
	Type        *InterfaceType            `json:"type,omitempty"`
	UseIP       *int                      `json:"useip,omitempty"`
	IP          *string                   `json:"ip,omitempty"`
	DNS         *string                   `json:"dns,omitempty"`
	Port        *string                   `json:"port,omitempty"`
	Details     *SNMPInterfaceUpdateInput `json:"details,omitempty"`
}

func (p HostInterfaceUpdateInput) validate() error {
	if p.Main != nil && *p.Main != 0 && *p.Main != 1 {
		return ValidationError("interface main must be 0 or 1")
	}
	if p.UseIP != nil && *p.UseIP != 0 && *p.UseIP != 1 {
		return ValidationError("interface useip must be 0 or 1")
	}
	if p.Port != nil && *p.Port == "" {
		return ValidationError("interface port must not be empty")
	}
	if p.UseIP != nil && (*p.UseIP == 1 && p.IP != nil && *p.IP == "" || *p.UseIP == 0 && p.DNS != nil && *p.DNS == "") {
		return ValidationError("the selected interface address must not be empty")
	}
	if p.InterfaceID != nil {
		if err := requireWriteID(*p.InterfaceID, "HostInterfaceUpdateInput.InterfaceID"); err != nil {
			return err
		}
	}
	if p.Details != nil {
		if p.Type != nil && *p.Type != InterfaceTypeSNMP {
			return ValidationError("SNMP details require an SNMP interface")
		}
		if err := p.Details.validate(); err != nil {
			return err
		}
	}
	if p.Type != nil {
		if err := p.Type.validate(); err != nil {
			return err
		}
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
	if *p.UseIP == 1 && *p.IP == "" || *p.UseIP == 0 && *p.DNS == "" {
		return ValidationError("the selected interface address must not be empty")
	}
	if *p.Type == InterfaceTypeSNMP {
		if p.Details == nil {
			return ValidationError("new snmp interfaces require details and version")
		}
		return p.Details.validateComplete()
	}
	return nil
}

// HostInterfaceCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterfaceCreateParams struct {
	HostID  HostID              `json:"hostid"`
	Main    int                 `json:"main"`
	Type    InterfaceType       `json:"type"`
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
	return HostInterfaceInput{Main: p.Main, Type: p.Type, UseIP: p.UseIP, IP: p.IP, DNS: p.DNS, Port: p.Port, Details: p.Details}.validate()
}

// HostInterfaceUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterfaceUpdateParams struct {
	InterfaceID HostInterfaceID           `json:"interfaceid"`
	Main        *int                      `json:"main,omitempty"`
	Type        *InterfaceType            `json:"type,omitempty"`
	UseIP       *int                      `json:"useip,omitempty"`
	IP          *string                   `json:"ip,omitempty"`
	DNS         *string                   `json:"dns,omitempty"`
	Port        *string                   `json:"port,omitempty"`
	Details     *SNMPInterfaceUpdateInput `json:"details,omitempty"`
}

func (p HostInterfaceUpdateParams) validate() error {
	return HostInterfaceUpdateInput{InterfaceID: &p.InterfaceID, Main: p.Main, Type: p.Type, UseIP: p.UseIP, IP: p.IP, DNS: p.DNS, Port: p.Port, Details: p.Details}.validate()
}

func (p HostInterfaceUpdateParams) writeID() HostInterfaceID { return p.InterfaceID }
