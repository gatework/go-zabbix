package zabbix

import (
	"cmp"
	"slices"
	"strconv"
)

// Zabbix returns credentials alongside the readable settings in details.
// Decode only the allowlisted fields. Missing names are distinct from "".
type snmpReadback struct {
	Version        string  `json:"version"`
	Bulk           string  `json:"bulk"`
	MaxRepetitions string  `json:"max_repetitions"`
	Retries        string  `json:"retries"`
	SecurityName   *string `json:"securityname"`
	ContextName    *string `json:"contextname"`
	SecurityLevel  string  `json:"securitylevel"`
	AuthProtocol   string  `json:"authprotocol"`
	PrivProtocol   string  `json:"privprotocol"`
}

func (r *snmpReadback) valid(version Version) bool {
	if r == nil || (r.Bulk != "0" && r.Bulk != "1") || (version == Version80 && r.Retries == "") {
		return false
	}
	switch r.Version {
	case "1":
		return true
	case "2":
		return r.MaxRepetitions != ""
	case "3":
		return r.MaxRepetitions != "" && r.SecurityName != nil && r.ContextName != nil &&
			r.SecurityLevel != "" && r.AuthProtocol != "" && r.PrivProtocol != ""
	default:
		return false
	}
}

// The comparable form contains no credentials, identity or pointer fields.
type snmpConfig struct {
	version, bulk, maxRepetitions, retries                               string
	securityName, contextName, securityLevel, authProtocol, privProtocol string
}

func (r *snmpReadback) config() snmpConfig {
	c := snmpConfig{version: r.Version, bulk: r.Bulk, retries: r.Retries}
	if r.Version != "1" {
		c.maxRepetitions = r.MaxRepetitions
	}
	if r.Version == "3" {
		c.securityName = *r.SecurityName
		c.contextName = *r.ContextName
		c.securityLevel = r.SecurityLevel
		c.authProtocol = r.AuthProtocol
		c.privProtocol = r.PrivProtocol
	}
	return c
}

// Start with the existing settings. Apply server defaults only for new
// fields, including those made applicable by an SNMP version change.
func (c *snmpConfig) apply(p *SNMPInterfaceUpdateInput, version Version) error {
	if c.version == "" && (p == nil || p.Version == nil) {
		return ValidationError("new snmp configuration requires a version")
	}
	if p == nil {
		return nil
	}
	if p.Version != nil {
		c.version = strconv.Itoa(int(*p.Version))
	}
	c.bulk = snmpNumber(p.Bulk, c.bulk, "1")
	if version == Version80 {
		c.retries = snmpText(p.Retries, c.retries, "5")
	}
	if c.version == "1" {
		if p.MaxRepetitions != nil {
			return ValidationError("max_repetitions requires snmp v2 or v3")
		}
		c.maxRepetitions = ""
	} else {
		c.maxRepetitions = snmpText(p.MaxRepetitions, c.maxRepetitions, "10")
	}
	if c.version != "3" {
		if p.SecurityName != nil || p.ContextName != nil || p.SecurityLevel != nil || p.AuthProtocol != nil || p.PrivProtocol != nil || p.AuthPassphrase != nil || p.PrivPassphrase != nil {
			return ValidationError("snmp security fields require v3")
		}
		c.securityName, c.contextName, c.securityLevel, c.authProtocol, c.privProtocol = "", "", "", "", ""
		return nil
	}
	if p.Community != nil {
		return ValidationError("snmp v3 does not use community")
	}
	c.securityName = snmpText(p.SecurityName, c.securityName, "")
	c.contextName = snmpText(p.ContextName, c.contextName, "")
	c.securityLevel = snmpNumber(p.SecurityLevel, c.securityLevel, "0")
	c.authProtocol = snmpNumber(p.AuthProtocol, c.authProtocol, "0")
	c.privProtocol = snmpNumber(p.PrivProtocol, c.privProtocol, "0")
	return nil
}

func snmpNumber(value *int, current, fallback string) string {
	if value != nil {
		return strconv.Itoa(*value)
	}
	return cmp.Or(current, fallback)
}

func snmpText(value *string, current, fallback string) string {
	if value != nil {
		return *value
	}
	return cmp.Or(current, fallback)
}

func unverifiedSecrets(inputs []HostInterfaceUpdateInput) []string {
	var fields []string
	for _, input := range inputs {
		if d := input.Details; d != nil {
			if d.Community != nil {
				fields = append(fields, "community")
			}
			if d.AuthPassphrase != nil {
				fields = append(fields, "authpassphrase")
			}
			if d.PrivPassphrase != nil {
				fields = append(fields, "privpassphrase")
			}
		}
	}
	slices.Sort(fields)
	return slices.Compact(fields)
}
