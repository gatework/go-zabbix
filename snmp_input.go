package zabbix

import (
	"encoding/json"
	"strconv"
	"strings"
)

// SNMPAuthProtocol selects an SNMPv3 authentication protocol.
type SNMPAuthProtocol int

// SNMPv3 authentication protocols in Zabbix wire order.
const (
	SNMPAuthProtocolMD5 SNMPAuthProtocol = iota
	SNMPAuthProtocolSHA1
	SNMPAuthProtocolSHA224
	SNMPAuthProtocolSHA256
	SNMPAuthProtocolSHA384
	SNMPAuthProtocolSHA512
)

// Valid reports whether p is a supported SNMPv3 authentication protocol.
func (p SNMPAuthProtocol) Valid() bool {
	return p >= SNMPAuthProtocolMD5 && p <= SNMPAuthProtocolSHA512
}

// SNMPPrivProtocol selects an SNMPv3 privacy protocol.
type SNMPPrivProtocol int

// SNMPv3 privacy protocols in Zabbix wire order.
const (
	SNMPPrivProtocolDES SNMPPrivProtocol = iota
	SNMPPrivProtocolAES128
	SNMPPrivProtocolAES192
	SNMPPrivProtocolAES256
	SNMPPrivProtocolAES192C
	SNMPPrivProtocolAES256C
)

// Valid reports whether p is a supported SNMPv3 privacy protocol.
func (p SNMPPrivProtocol) Valid() bool {
	return p >= SNMPPrivProtocolDES && p <= SNMPPrivProtocolAES256C
}

// SNMPSecurityLevel selects the security properties to apply on a partial update.
type SNMPSecurityLevel int

// SNMPv3 security levels.
const (
	SNMPSecurityLevelNoAuthNoPriv SNMPSecurityLevel = iota
	SNMPSecurityLevelAuthNoPriv
	SNMPSecurityLevelAuthPriv
)

// Valid reports whether l is a supported security level.
func (l SNMPSecurityLevel) Valid() bool {
	return l >= SNMPSecurityLevelNoAuthNoPriv && l <= SNMPSecurityLevelAuthPriv
}

// SNMPSecurityInput groups the credentials for one SNMPv3 security level.
// The zero value selects no authentication and no privacy.
type SNMPSecurityInput struct {
	level                          SNMPSecurityLevel
	auth                           SNMPAuthProtocol
	priv                           SNMPPrivProtocol
	authPassphrase, privPassphrase string
}

// SNMPNoAuth selects noAuthNoPriv.
func SNMPNoAuth() SNMPSecurityInput { return SNMPSecurityInput{} }

// SNMPAuth selects authNoPriv.
func SNMPAuth(protocol SNMPAuthProtocol, passphrase string) SNMPSecurityInput {
	return SNMPSecurityInput{level: SNMPSecurityLevelAuthNoPriv, auth: protocol, authPassphrase: passphrase}
}

// SNMPAuthPriv selects authPriv, with separate authentication and privacy secrets.
func SNMPAuthPriv(auth SNMPAuthProtocol, authPassphrase string, priv SNMPPrivProtocol, privPassphrase string) SNMPSecurityInput {
	return SNMPSecurityInput{level: SNMPSecurityLevelAuthPriv, auth: auth, priv: priv, authPassphrase: authPassphrase, privPassphrase: privPassphrase}
}

// String redacts all credentials.
func (SNMPSecurityInput) String() string { return "[SNMP security]" }

// SNMPCredentialsInput associates a community or a security profile with its
// protocol version. Use SNMPv1, SNMPv2c or SNMPv3 to create an interface.
type SNMPCredentialsInput struct {
	version  SNMPVersion
	identity string
	security SNMPSecurityInput
}

// String redacts the community and security profile.
func (SNMPCredentialsInput) String() string { return "[SNMP credentials]" }

// SNMPInterfaceInput contains complete details for a new SNMP interface.
// Its zero value has no version. Use SNMPv1, SNMPv2c or SNMPv3.
type SNMPInterfaceInput struct {
	Credentials    SNMPCredentialsInput `json:"-"`
	Bulk           *int                 `json:"bulk,omitempty"`
	Retries        *string              `json:"retries,omitempty"`
	MaxRepetitions *string              `json:"max_repetitions,omitempty"`
	ContextName    *string              `json:"contextname,omitempty"`
}

// SNMPv1 creates SNMPv1 details with the supplied community.
func SNMPv1(community string) *SNMPInterfaceInput {
	return &SNMPInterfaceInput{Credentials: SNMPCredentialsInput{version: SNMPVersion1, identity: community}}
}

// SNMPv2c creates SNMPv2c details with the supplied community.
func SNMPv2c(community string) *SNMPInterfaceInput {
	return &SNMPInterfaceInput{Credentials: SNMPCredentialsInput{version: SNMPVersion2c, identity: community}}
}

// SNMPv3 creates SNMPv3 details for a security name and authentication profile.
func SNMPv3(name string, security SNMPSecurityInput) *SNMPInterfaceInput {
	return &SNMPInterfaceInput{Credentials: SNMPCredentialsInput{version: SNMPVersion3, identity: name, security: security}}
}

// Update returns an independent set of details suitable for host updates
// and verified interface replacements.
func (p SNMPInterfaceInput) Update() *SNMPInterfaceUpdateInput {
	d := p.Credentials
	u := &SNMPInterfaceUpdateInput{
		Version:        &d.version,
		Bulk:           copySNMPValue(p.Bulk),
		Retries:        copySNMPValue(p.Retries),
		MaxRepetitions: copySNMPValue(p.MaxRepetitions),
		ContextName:    copySNMPValue(p.ContextName),
	}
	if d.version != SNMPVersion3 {
		u.Community = &d.identity
		return u
	}
	s := d.security
	u.SecurityName = &d.identity
	u.SecurityLevel = &s.level
	if s.level >= SNMPSecurityLevelAuthNoPriv {
		u.AuthProtocol = &s.auth
		u.AuthPassphrase = &s.authPassphrase
	}
	if s.level == SNMPSecurityLevelAuthPriv {
		u.PrivProtocol = &s.priv
		u.PrivPassphrase = &s.privPassphrase
	}
	return u
}

func copySNMPValue[T string | int](p *T) *T {
	if p == nil {
		return nil
	}
	return new(*p)
}

// MarshalJSON encodes only properties applicable to the configured credentials.
func (p SNMPInterfaceInput) MarshalJSON() ([]byte, error) { return json.Marshal(p.Update()) }

func (p SNMPInterfaceInput) validate() error { return p.Update().validateComplete() }

func (p SNMPInterfaceUpdateInput) validateComplete() error {
	if p.Version == nil {
		return ValidationError("new SNMP interfaces require a version")
	}
	if err := p.validate(); err != nil {
		return err
	}
	if *p.Version != SNMPVersion3 {
		if p.Community == nil || *p.Community == "" {
			return ValidationError("SNMP v1 and v2 require community")
		}
		return nil
	}
	level := SNMPSecurityLevelNoAuthNoPriv
	if p.SecurityLevel != nil {
		level = *p.SecurityLevel
	}
	if err := p.validateLevel(level); err != nil {
		return err
	}
	if level >= SNMPSecurityLevelAuthNoPriv && (p.AuthPassphrase == nil || *p.AuthPassphrase == "") {
		return ValidationError("authenticated SNMP requires an authentication passphrase")
	}
	if level == SNMPSecurityLevelAuthPriv && (p.PrivPassphrase == nil || *p.PrivPassphrase == "") {
		return ValidationError("private SNMP requires a privacy passphrase")
	}
	return nil
}

func (p SNMPInterfaceUpdateInput) validateLevel(level SNMPSecurityLevel) error {
	if !level.Valid() {
		return ValidationError("unknown SNMP security level")
	}
	if level == SNMPSecurityLevelNoAuthNoPriv && (p.AuthProtocol != nil || p.AuthPassphrase != nil) {
		return ValidationError("SNMP authentication fields require authentication")
	}
	if level != SNMPSecurityLevelAuthPriv && (p.PrivProtocol != nil || p.PrivPassphrase != nil) {
		return ValidationError("SNMP privacy fields require privacy")
	}
	return nil
}

func (p SNMPInterfaceUpdateInput) validate() error {
	if p.Bulk != nil && *p.Bulk != 0 && *p.Bulk != 1 {
		return ValidationError("SNMP bulk must be 0 or 1")
	}
	if !validSNMPRange(p.Retries, 0, 100) || !validSNMPRange(p.MaxRepetitions, 1, 2147483647) {
		return ValidationError("invalid SNMP retries or max repetitions")
	}
	if p.Version != nil {
		if err := p.Version.validate(); err != nil {
			return err
		}
		if *p.Version == SNMPVersion1 && p.MaxRepetitions != nil {
			return ValidationError("max_repetitions requires SNMP v2 or v3")
		}
	}
	v3 := p.SecurityName != nil || p.ContextName != nil || p.SecurityLevel != nil || p.AuthProtocol != nil || p.PrivProtocol != nil || p.AuthPassphrase != nil || p.PrivPassphrase != nil
	if p.Community != nil && (v3 || *p.Community == "" || p.Version != nil && *p.Version == SNMPVersion3) {
		return ValidationError("a non-empty community is only supported by SNMP v1 and v2")
	}
	if v3 && p.Version != nil && *p.Version != SNMPVersion3 {
		return ValidationError("SNMP security fields require v3")
	}
	if p.AuthProtocol != nil && !p.AuthProtocol.Valid() || p.PrivProtocol != nil && !p.PrivProtocol.Valid() {
		return ValidationError("invalid SNMP security protocol")
	}
	if p.SecurityLevel != nil {
		return p.validateLevel(*p.SecurityLevel)
	}
	return nil
}

// Macros require server-side expansion. Version checks reject macros on 7.4.
func validSNMPRange(value *string, minimum, maximum uint64) bool {
	if value == nil || strings.Contains(*value, "{") {
		return true
	}
	n, err := strconv.ParseUint(*value, 10, 32)
	return err == nil && n >= minimum && n <= maximum
}
