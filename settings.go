package zabbix

import "context"

// SettingsAPI wraps the "settings" API namespace, a global singleton with only
// get and update.
type SettingsAPI struct{ client *Client }

// Settings returns the settings service.
func (c *Client) Settings() SettingsAPI { return SettingsAPI{c} }

// Settings object (global GUI/frontend settings). This is a representative subset of
// the full parameter list.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/settings/object
type Settings struct {
	ServerID                   ServerID     `json:"serverid,omitempty"` // Zabbix 8.0
	MaxOverviewTableSize       string       `json:"max_overview_table_size,omitempty"`
	MaxInTable                 string       `json:"max_in_table,omitempty"`
	ServerCheckInterval        string       `json:"server_check_interval,omitempty"`
	SeverityColor0             string       `json:"severity_color_0,omitempty"`
	SeverityColor1             string       `json:"severity_color_1,omitempty"`
	SeverityColor2             string       `json:"severity_color_2,omitempty"`
	SeverityColor3             string       `json:"severity_color_3,omitempty"`
	SeverityColor4             string       `json:"severity_color_4,omitempty"`
	SeverityColor5             string       `json:"severity_color_5,omitempty"`
	CustomColor                string       `json:"custom_color,omitempty"`
	OkPeriod                   string       `json:"ok_period,omitempty"`
	ProblemUnackColor          string       `json:"problem_unack_color,omitempty"`
	ProblemAckColor            string       `json:"problem_ack_color,omitempty"`
	OkUnackColor               string       `json:"ok_unack_color,omitempty"`
	OkAckColor                 string       `json:"ok_ack_color,omitempty"`
	ProblemUnackStyle          string       `json:"problem_unack_style,omitempty"`
	ProblemAckStyle            string       `json:"problem_ack_style,omitempty"`
	OkUnackStyle               string       `json:"ok_unack_style,omitempty"`
	OkAckStyle                 string       `json:"ok_ack_style,omitempty"`
	URL                        string       `json:"url,omitempty"`
	DiscoveryGroupID           HostGroupID  `json:"discovery_groupid,omitempty"`
	AlertUserGroupID           UserGroupID  `json:"alert_usrgrpid,omitempty"`
	LoginAttempts              string       `json:"login_attempts,omitempty"`
	LoginBlock                 string       `json:"login_block,omitempty"`
	ValidateURISchemes         string       `json:"validate_uri_schemes,omitempty"`
	URIValidSchemes            string       `json:"uri_valid_schemes,omitempty"`
	XFrameOptions              string       `json:"x_frame_options,omitempty"`
	IframeSandboxingEnabled    string       `json:"iframe_sandboxing_enabled,omitempty"`
	IframeSandboxingExceptions string       `json:"iframe_sandboxing_exceptions,omitempty"`
	ConnectTimeout             string       `json:"connect_timeout,omitempty"`
	SocketTimeout              string       `json:"socket_timeout,omitempty"`
	MediaTypeTestTimeout       string       `json:"media_type_test_timeout,omitempty"`
	ItemTestTimeout            string       `json:"item_test_timeout,omitempty"`
	ScriptTimeout              string       `json:"script_timeout,omitempty"`
	ReportTestTimeout          string       `json:"report_test_timeout,omitempty"`
	AuditlogEnabled            string       `json:"auditlog_enabled,omitempty"`
	AuditlogMode               string       `json:"auditlog_mode,omitempty"`
	HaFailoverDelay            string       `json:"ha_failover_delay,omitempty"`
	GeomapsTileURL             string       `json:"geomaps_tile_url,omitempty"`
	GeomapsMaxZoom             string       `json:"geomaps_max_zoom,omitempty"`
	GeomapsAttribution         string       `json:"geomaps_attribution,omitempty"`
	VaultProvider              string       `json:"vault_provider,omitempty"`
	ProxySecretsProvider       string       `json:"proxy_secrets_provider,omitempty"`
	TimeoutZabbixAgent         string       `json:"timeout_zabbix_agent,omitempty"`
	TimeoutSimpleCheck         string       `json:"timeout_simple_check,omitempty"`
	TimeoutSNMPAgent           string       `json:"timeout_snmp_agent,omitempty"`
	TimeoutExternalCheck       string       `json:"timeout_external_check,omitempty"`
	TimeoutDBMonitor           string       `json:"timeout_db_monitor,omitempty"`
	TimeoutHTTPAgent           string       `json:"timeout_http_agent,omitempty"`
	TimeoutSSHAgent            string       `json:"timeout_ssh_agent,omitempty"`
	TimeoutTelnetAgent         string       `json:"timeout_telnet_agent,omitempty"`
	TimeoutScript              string       `json:"timeout_script,omitempty"`
	TimeoutBrowser             string       `json:"timeout_browser,omitempty"`
	DeviceLinkTimeout          string       `json:"device_link_timeout,omitempty"`
	TimeoutTelemetryQuery      string       `json:"timeout_telemetry_query,omitempty"`
	APMGlobalDB                *APMDatabase `json:"apm_global_db,omitempty"`

	DefaultLang          string `json:"default_lang,omitempty"`
	DefaultTimezone      string `json:"default_timezone,omitempty"`
	DefaultTheme         string `json:"default_theme,omitempty"`
	SearchLimit          string `json:"search_limit,omitempty"`
	SeverityName0        string `json:"severity_name_0,omitempty"`
	SeverityName1        string `json:"severity_name_1,omitempty"`
	SeverityName2        string `json:"severity_name_2,omitempty"`
	SeverityName3        string `json:"severity_name_3,omitempty"`
	SeverityName4        string `json:"severity_name_4,omitempty"`
	SeverityName5        string `json:"severity_name_5,omitempty"`
	BlinkPeriod          string `json:"blink_period,omitempty"`
	WorkPeriod           string `json:"work_period,omitempty"`
	ShowTechnicalErrors  string `json:"show_technical_errors,omitempty"`
	HistoryPeriod        string `json:"history_period,omitempty"`
	PeriodDefault        string `json:"period_default,omitempty"`
	MaxPeriod            string `json:"max_period,omitempty"`
	SNMPTrapLogging      string `json:"snmptrap_logging,omitempty"`
	DefaultInventoryMode string `json:"default_inventory_mode,omitempty"`
	GeomapsTileProvider  string `json:"geomaps_tile_provider,omitempty"`
}

// Get retrieves the global settings.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/settings/get
func (s SettingsAPI) Get(ctx context.Context) (*Settings, error) {
	return s.GetFields(ctx, Extend())
}

// GetFields retrieves selected singleton properties using Fields or Extend.
func (s SettingsAPI) GetFields(ctx context.Context, output Selection) (*Settings, error) {
	return getSingleton[Settings](ctx, s.client, "settings.get", output)
}

// Update updates the global settings and returns the updated parameter names.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/settings/update
func (s SettingsAPI) Update(ctx context.Context, params SettingsUpdateParams) (FieldReceipt, error) {
	return mutateFields(ctx, s.client, "settings.update", params)
}
