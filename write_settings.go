package zabbix

import (
	"bytes"
	"encoding/json"
	"strings"
)

// AutoregistrationUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/autoregistration/object
type AutoregistrationUpdateParams struct {
	TLSAccept      *int    `json:"tls_accept,omitempty"`
	TLSPSKIdentity *string `json:"tls_psk_identity,omitempty"`
	TLSPSK         *string `json:"tls_psk,omitempty"`
}

func (p AutoregistrationUpdateParams) validate() error {
	if outsideWriteRange(p.TLSAccept, 1, 3) {
		return ValidationError("unsupported autoregistration connection type")
	}
	if p.TLSPSK != nil && *p.TLSPSK != "" {
		text := *p.TLSPSK
		if len(text) < 32 || len(text)%2 != 0 || strings.Trim(text, "0123456789abcdefABCDEF") != "" {
			return ValidationError("invalid autoregistration PSK")
		}
	}
	return nil
}

// SettingsUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/settings/object
type SettingsUpdateParams struct {
	MaxOverviewTableSize       *int              `json:"max_overview_table_size,omitempty"`
	MaxInTable                 *int              `json:"max_in_table,omitempty"`
	ServerCheckInterval        *int              `json:"server_check_interval,omitempty"`
	SeverityColor0             *string           `json:"severity_color_0,omitempty"`
	SeverityColor1             *string           `json:"severity_color_1,omitempty"`
	SeverityColor2             *string           `json:"severity_color_2,omitempty"`
	SeverityColor3             *string           `json:"severity_color_3,omitempty"`
	SeverityColor4             *string           `json:"severity_color_4,omitempty"`
	SeverityColor5             *string           `json:"severity_color_5,omitempty"`
	CustomColor                *int              `json:"custom_color,omitempty"`
	OkPeriod                   *string           `json:"ok_period,omitempty"`
	ProblemUnackColor          *string           `json:"problem_unack_color,omitempty"`
	ProblemAckColor            *string           `json:"problem_ack_color,omitempty"`
	OkUnackColor               *string           `json:"ok_unack_color,omitempty"`
	OkAckColor                 *string           `json:"ok_ack_color,omitempty"`
	ProblemUnackStyle          *int              `json:"problem_unack_style,omitempty"`
	ProblemAckStyle            *int              `json:"problem_ack_style,omitempty"`
	OkUnackStyle               *int              `json:"ok_unack_style,omitempty"`
	OkAckStyle                 *int              `json:"ok_ack_style,omitempty"`
	URL                        *string           `json:"url,omitempty"`
	DiscoveryGroupID           *HostGroupID      `json:"discovery_groupid,omitempty"`
	AlertUserGroupID           *UserGroupID      `json:"alert_usrgrpid,omitempty"`
	LoginAttempts              *int              `json:"login_attempts,omitempty"`
	LoginBlock                 *string           `json:"login_block,omitempty"`
	ValidateURISchemes         *int              `json:"validate_uri_schemes,omitempty"`
	URIValidSchemes            *string           `json:"uri_valid_schemes,omitempty"`
	XFrameOptions              *string           `json:"x_frame_options,omitempty"`
	IframeSandboxingEnabled    *int              `json:"iframe_sandboxing_enabled,omitempty"`
	IframeSandboxingExceptions *string           `json:"iframe_sandboxing_exceptions,omitempty"`
	ConnectTimeout             *string           `json:"connect_timeout,omitempty"`
	SocketTimeout              *string           `json:"socket_timeout,omitempty"`
	MediaTypeTestTimeout       *string           `json:"media_type_test_timeout,omitempty"`
	ItemTestTimeout            *string           `json:"item_test_timeout,omitempty"`
	ScriptTimeout              *string           `json:"script_timeout,omitempty"`
	ReportTestTimeout          *string           `json:"report_test_timeout,omitempty"`
	AuditlogEnabled            *int              `json:"auditlog_enabled,omitempty"`
	AuditlogMode               *int              `json:"auditlog_mode,omitempty"`
	GeomapsTileURL             *string           `json:"geomaps_tile_url,omitempty"`
	GeomapsMaxZoom             *int              `json:"geomaps_max_zoom,omitempty"`
	GeomapsAttribution         *string           `json:"geomaps_attribution,omitempty"`
	VaultProvider              *int              `json:"vault_provider,omitempty"`
	ProxySecretsProvider       *int              `json:"proxy_secrets_provider,omitempty"`
	TimeoutZabbixAgent         *string           `json:"timeout_zabbix_agent,omitempty"`
	TimeoutSimpleCheck         *string           `json:"timeout_simple_check,omitempty"`
	TimeoutSNMPAgent           *string           `json:"timeout_snmp_agent,omitempty"`
	TimeoutExternalCheck       *string           `json:"timeout_external_check,omitempty"`
	TimeoutDBMonitor           *string           `json:"timeout_db_monitor,omitempty"`
	TimeoutHTTPAgent           *string           `json:"timeout_http_agent,omitempty"`
	TimeoutSSHAgent            *string           `json:"timeout_ssh_agent,omitempty"`
	TimeoutTelnetAgent         *string           `json:"timeout_telnet_agent,omitempty"`
	TimeoutScript              *string           `json:"timeout_script,omitempty"`
	TimeoutBrowser             *string           `json:"timeout_browser,omitempty"`
	DeviceLinkTimeout          *string           `json:"device_link_timeout,omitempty"`
	TimeoutTelemetryQuery      *string           `json:"timeout_telemetry_query,omitempty"`
	APMGlobalDB                *APMDatabaseInput `json:"apm_global_db,omitempty"`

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
	if !validWriteFlags(p.CustomColor, p.AuditlogEnabled, p.AuditlogMode, p.ValidateURISchemes, p.IframeSandboxingEnabled, p.ShowTechnicalErrors, p.SNMPTrapLogging) {
		return ValidationError("invalid settings switch")
	}
	if p.SearchLimit != nil && *p.SearchLimit <= 0 {
		return ValidationError("search_limit must be positive")
	}
	if err := validateOptionalRef(p.DiscoveryGroupID, "discovery_groupid"); err != nil {
		return err
	}
	if db := p.APMGlobalDB; db != nil && !validWriteFlags(db.Status, db.SSLVerifyHost, db.SSLVerifyPeer) {
		return ValidationError("invalid APM database switch")
	}
	return validateDefaultRef(p.AlertUserGroupID, "alert_usrgrpid")
}

// AuthenticationUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/authentication/object
type AuthenticationUpdateParams struct {
	SAMLCaseSensitive *int `json:"saml_case_sensitive,omitempty"`
	LDAPJITStatus     *int `json:"ldap_jit_status,omitempty"`
	SAMLJITStatus     *int `json:"saml_jit_status,omitempty"`

	AuthenticationType   *int             `json:"authentication_type,omitempty"`
	HTTPAuthEnabled      *int             `json:"http_auth_enabled,omitempty"`
	HTTPLoginForm        *int             `json:"http_login_form,omitempty"`
	HTTPStripDomains     *string          `json:"http_strip_domains,omitempty"`
	HTTPCaseSensitive    *int             `json:"http_case_sensitive,omitempty"`
	LDAPAuthEnabled      *int             `json:"ldap_auth_enabled,omitempty"`
	LDAPUserDirectoryID  *UserDirectoryID `json:"ldap_userdirectoryid,omitempty"`
	LDAPCaseSensitive    *int             `json:"ldap_case_sensitive,omitempty"`
	SAMLAuthEnabled      *int             `json:"saml_auth_enabled,omitempty"`
	PasswdMinLength      *int             `json:"passwd_min_length,omitempty"`
	PasswdCheckRules     *int             `json:"passwd_check_rules,omitempty"`
	JITProvisionInterval *string          `json:"jit_provision_interval,omitempty"`
	DisabledUsrGrpID     *UserGroupID     `json:"disabled_usrgrpid,omitempty"`
	MFAStatus            *int             `json:"mfa_status,omitempty"`
	MFAID                *MFAID           `json:"mfaid,omitempty"`
}

func (p AuthenticationUpdateParams) validate() error {
	if !validWriteFlags(p.SAMLCaseSensitive, p.LDAPJITStatus, p.SAMLJITStatus, p.AuthenticationType, p.HTTPAuthEnabled, p.HTTPLoginForm, p.HTTPCaseSensitive, p.LDAPAuthEnabled, p.LDAPCaseSensitive, p.SAMLAuthEnabled, p.MFAStatus) {
		return ValidationError("invalid authentication switch")
	}
	if outsideWriteRange(p.PasswdMinLength, 1, 70) {
		return ValidationError("password minimum length must be in 1..70")
	}
	if err := validateDefaultRef(p.LDAPUserDirectoryID, "ldap_userdirectoryid"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.DisabledUsrGrpID, "disabled_usrgrpid"); err != nil {
		return err
	}
	return validateDefaultRef(p.MFAID, "mfaid")
}

// HousekeepingUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/housekeeping/object
type HousekeepingUpdateParams struct {
	HkEventsService *string `json:"hk_events_service,omitempty"`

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
	if !validWriteFlags(p.HKEventsMode, p.HKServicesMode, p.HKAuditMode, p.HKSessionsMode, p.HKHistoryMode, p.HKHistoryGlobal, p.HKTrendsMode, p.HKTrendsGlobal, p.CompressionStatus) {
		return ValidationError("invalid housekeeping switch")
	}
	return nil
}

// ModuleCreateParams contains writable Zabbix fields.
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
	if !validWriteFlags(p.Status) {
		return ValidationError("invalid module status")
	}
	return validateModuleConfig(p.Config)
}

// ModuleUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/module/object
type ModuleUpdateParams struct {
	ModuleID     ModuleID        `json:"moduleid"`
	ID           *string         `json:"id,omitempty"`
	RelativePath *string         `json:"relative_path,omitempty"`
	Status       *int            `json:"status,omitempty"`
	Config       json.RawMessage `json:"config,omitzero"`
}

func (p ModuleUpdateParams) validate() error {
	if err := requireWriteID(p.ModuleID, "ModuleUpdateParams.ModuleID"); err != nil {
		return err
	}
	if !validWriteFlags(p.Status) {
		return ValidationError("invalid module status")
	}
	return validateModuleConfig(p.Config)
}

func (p ModuleUpdateParams) writeID() ModuleID { return p.ModuleID }

func validateModuleConfig(raw json.RawMessage) error {
	if raw == nil {
		return nil
	}
	if data := bytes.TrimSpace(raw); len(data) == 0 || data[0] != '{' || !json.Valid(data) {
		return ValidationError("module config must be a json object")
	}
	return nil
}
