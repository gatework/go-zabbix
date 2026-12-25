package zabbix

// Severity is the problem severity used by triggers, events and problems.
// A media severity mask is a different protocol field.
type Severity int

// Zabbix problem severities in ascending order.
const (
	SeverityNotClassified Severity = iota
	SeverityInformation
	SeverityWarning
	SeverityAverage
	SeverityHigh
	SeverityDisaster
)

// Valid reports whether the value is defined by a supported Zabbix version.
func (s Severity) Valid() bool { return s.validate() == nil }

func (s Severity) validate() error {
	if s < SeverityNotClassified || s > SeverityDisaster {
		return ValidationError("severity must be between 0 and 5")
	}
	return nil
}

// InterfaceType selects a Zabbix host connection protocol.
type InterfaceType int

// Connection protocols supported by host interfaces.
const (
	InterfaceTypeUnset InterfaceType = iota
	InterfaceTypeAgent
	InterfaceTypeSNMP
	InterfaceTypeIPMI
	InterfaceTypeJMX
)

// Valid reports whether the value is defined by a supported Zabbix version.
func (t InterfaceType) Valid() bool { return t.validate() == nil }

func (t InterfaceType) validate() error {
	if t < InterfaceTypeAgent || t > InterfaceTypeJMX {
		return ValidationError("interface type must be between 1 and 4")
	}
	return nil
}

// SNMPVersion selects the SNMP protocol used by an interface.
type SNMPVersion int

// Supported SNMP versions.
const (
	SNMPVersionUnset SNMPVersion = iota
	SNMPVersion1
	SNMPVersion2c
	SNMPVersion3
)

// Valid reports whether the value is defined by a supported Zabbix version.
func (v SNMPVersion) Valid() bool { return v.validate() == nil }

func (v SNMPVersion) validate() error {
	if v < SNMPVersion1 || v > SNMPVersion3 {
		return ValidationError("snmp version must be between 1 and 3")
	}
	return nil
}

// MonitoredBy identifies the component responsible for collecting host data.
type MonitoredBy int

// Zabbix collectors. Server is the default for a new host.
const (
	MonitoredByServer MonitoredBy = iota
	MonitoredByProxy
	MonitoredByProxyGroup
)

// Valid reports whether the collector is a server, proxy or proxy group.
func (m MonitoredBy) Valid() bool { return m >= MonitoredByServer && m <= MonitoredByProxyGroup }

// ItemTypeTelemetryQuery is the type of an APM telemetry query item or LLD rule.
const ItemTypeTelemetryQuery = 24

// ConnectorValueTypeJSON selects JSON item values in a connector bitmask.
const ConnectorValueTypeJSON = 64

// ItemValueType selects the stored item value representation and history table.
type ItemValueType int

// Item and history value types. Float is an explicit zero on the wire.
const (
	ItemValueTypeFloat ItemValueType = iota
	ItemValueTypeCharacter
	ItemValueTypeLog
	ItemValueTypeUnsigned
	ItemValueTypeText
	ItemValueTypeBinary
	ItemValueTypeJSON // Zabbix 8.0 and later.
)

// Valid reports whether the value is defined by a supported Zabbix version.
func (v ItemValueType) Valid() bool { return v.validate() == nil }

func (v ItemValueType) validate() error {
	if v < ItemValueTypeFloat || v > ItemValueTypeJSON {
		return ValidationError("item value type must be between 0 and 6")
	}
	return nil
}
