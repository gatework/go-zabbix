package zabbix

import (
	"bytes"
	"encoding/json"
)

// AutoregistrationUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/autoregistration/object
type AutoregistrationUpdateParams struct {
	TLSAccept      *int    `json:"tls_accept,omitempty"`
	TLSPSKIdentity *string `json:"tls_psk_identity,omitempty"`
	TLSPSK         *string `json:"tls_psk,omitempty"`
}

func (p AutoregistrationUpdateParams) validate() error {
	return nil
}

// SettingsUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/settings/object
type SettingsUpdateParams struct {
	DefaultLang          *string `json:"default_lang,omitempty"`
	DefaultTimezone      *string `json:"default_timezone,omitempty"`
	DefaultTheme         *string `json:"default_theme,omitempty"`
	SearchLimit          *int    `json:"search_limit,omitempty"`
	SeverityName0        *string `json:"severity_name_0,omitempty"`
	SeverityName1        *string `json:"severity_name_1,omitempty"`
	SeverityName2        *string `json:"severity_name_2,omitempty"`
	SeverityName3        *string `json:"severity_name_3,omitempty"`
	SeverityName4        *string `json:"severity_name_4,omitempty"`
	SeverityName5        *string `json:"severity_name_5,omitempty"`
	BlinkPeriod          *string `json:"blink_period,omitempty"`
	WorkPeriod           *string `json:"work_period,omitempty"`
	ShowTechnicalErrors  *int    `json:"show_technical_errors,omitempty"`
	HistoryPeriod        *string `json:"history_period,omitempty"`
	PeriodDefault        *string `json:"period_default,omitempty"`
	MaxPeriod            *string `json:"max_period,omitempty"`
	SNMPTrapLogging      *int    `json:"snmptrap_logging,omitempty"`
	DefaultInventoryMode *int    `json:"default_inventory_mode,omitempty"`
	GeomapsTileProvider  *string `json:"geomaps_tile_provider,omitempty"`
}

func (p SettingsUpdateParams) validate() error {
	return nil
}

// AuthenticationUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/authentication/object
type AuthenticationUpdateParams struct {
	AuthenticationType   *int    `json:"authentication_type,omitempty"`
	HTTPAuthEnabled      *int    `json:"http_auth_enabled,omitempty"`
	HTTPLoginForm        *int    `json:"http_login_form,omitempty"`
	HTTPStripDomains     *string `json:"http_strip_domains,omitempty"`
	HTTPCaseSensitive    *int    `json:"http_case_sensitive,omitempty"`
	LDAPAuthEnabled      *int    `json:"ldap_auth_enabled,omitempty"`
	LDAPUserDirectoryID  *string `json:"ldap_userdirectoryid,omitempty"`
	LDAPCaseSensitive    *int    `json:"ldap_case_sensitive,omitempty"`
	SAMLAuthEnabled      *int    `json:"saml_auth_enabled,omitempty"`
	PasswdMinLength      *int    `json:"passwd_min_length,omitempty"`
	PasswdCheckRules     *int    `json:"passwd_check_rules,omitempty"`
	JITProvisionInterval *string `json:"jit_provision_interval,omitempty"`
	DisabledUsrGrpID     *string `json:"disabled_usrgrpid,omitempty"`
	MFAStatus            *int    `json:"mfa_status,omitempty"`
	MFAID                *string `json:"mfaid,omitempty"`
}

func (p AuthenticationUpdateParams) validate() error {
	return nil
}

// HousekeepingUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/housekeeping/object
type HousekeepingUpdateParams struct {
	HKEventsMode      *int    `json:"hk_events_mode,omitempty"`
	HKEventsTrigger   *string `json:"hk_events_trigger,omitempty"`
	HKEventsInternal  *string `json:"hk_events_internal,omitempty"`
	HKEventsDiscovery *string `json:"hk_events_discovery,omitempty"`
	HKEventsAutoreg   *string `json:"hk_events_autoreg,omitempty"`
	HKServicesMode    *int    `json:"hk_services_mode,omitempty"`
	HKServices        *string `json:"hk_services,omitempty"`
	HKAuditMode       *int    `json:"hk_audit_mode,omitempty"`
	HKAudit           *string `json:"hk_audit,omitempty"`
	HKSessionsMode    *int    `json:"hk_sessions_mode,omitempty"`
	HKSessions        *string `json:"hk_sessions,omitempty"`
	HKHistoryMode     *int    `json:"hk_history_mode,omitempty"`
	HKHistoryGlobal   *int    `json:"hk_history_global,omitempty"`
	HKHistory         *string `json:"hk_history,omitempty"`
	HKTrendsMode      *int    `json:"hk_trends_mode,omitempty"`
	HKTrendsGlobal    *int    `json:"hk_trends_global,omitempty"`
	HKTrends          *string `json:"hk_trends,omitempty"`
	CompressionStatus *int    `json:"compression_status,omitempty"`
	CompressOlder     *string `json:"compress_older,omitempty"`
}

func (p HousekeepingUpdateParams) validate() error {
	return nil
}

// ModuleCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/module/object
type ModuleCreateParams struct {
	ID           string          `json:"id"`
	RelativePath string          `json:"relative_path"`
	Status       *int            `json:"status,omitempty"`
	Config       json.RawMessage `json:"config,omitzero"`
}

func (p ModuleCreateParams) validate() error {
	if p.ID == "" {
		return ValidationError("modulecreateparams.id is required")
	}
	if p.RelativePath == "" {
		return ValidationError("modulecreateparams.relativepath is required")
	}
	return validateModuleConfig(p.Config)
}

// ModuleUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/module/object
type ModuleUpdateParams struct {
	ModuleID     string          `json:"moduleid"`
	ID           *string         `json:"id,omitempty"`
	RelativePath *string         `json:"relative_path,omitempty"`
	Status       *int            `json:"status,omitempty"`
	Config       json.RawMessage `json:"config,omitzero"`
}

func (p ModuleUpdateParams) validate() error {
	if err := requireWriteID(p.ModuleID, "ModuleUpdateParams.ModuleID"); err != nil {
		return err
	}
	return validateModuleConfig(p.Config)
}

func (p ModuleUpdateParams) writeID() string { return p.ModuleID }

func validateModuleConfig(raw json.RawMessage) error {
	if raw == nil {
		return nil
	}
	if data := bytes.TrimSpace(raw); len(data) == 0 || data[0] != '{' || !json.Valid(data) {
		return ValidationError("module config must be a json object")
	}
	return nil
}
