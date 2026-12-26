package zabbix

import "context"

// HousekeepingAPI wraps the "housekeeping" API namespace, a global singleton with
// only get and update.
type HousekeepingAPI struct{ client *Client }

// Housekeeping returns the housekeeping service.
func (c *Client) Housekeeping() HousekeepingAPI { return HousekeepingAPI{c} }

// Housekeeping object (global housekeeping/retention settings).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/housekeeping/object
type Housekeeping struct {
	HkEventsService         string `json:"hk_events_service,omitempty"`
	DBExtension             string `json:"db_extension,omitempty"`
	CompressionAvailability string `json:"compression_availability,omitempty"`

	HKEventsMode      string `json:"hk_events_mode,omitempty"`
	HKEventsTrigger   string `json:"hk_events_trigger,omitempty"`
	HKEventsInternal  string `json:"hk_events_internal,omitempty"`
	HKEventsDiscovery string `json:"hk_events_discovery,omitempty"`
	HKEventsAutoreg   string `json:"hk_events_autoreg,omitempty"`
	HKServicesMode    string `json:"hk_services_mode,omitempty"`
	HKServices        string `json:"hk_services,omitempty"`
	HKAuditMode       string `json:"hk_audit_mode,omitempty"`
	HKAudit           string `json:"hk_audit,omitempty"`
	HKSessionsMode    string `json:"hk_sessions_mode,omitempty"`
	HKSessions        string `json:"hk_sessions,omitempty"`
	HKHistoryMode     string `json:"hk_history_mode,omitempty"`
	HKHistoryGlobal   string `json:"hk_history_global,omitempty"`
	HKHistory         string `json:"hk_history,omitempty"`
	HKTrendsMode      string `json:"hk_trends_mode,omitempty"`
	HKTrendsGlobal    string `json:"hk_trends_global,omitempty"`
	HKTrends          string `json:"hk_trends,omitempty"`
	CompressionStatus string `json:"compression_status,omitempty"`
	CompressOlder     string `json:"compress_older,omitempty"`
}

// Get retrieves the global housekeeping settings.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/housekeeping/get
func (s HousekeepingAPI) Get(ctx context.Context) (*Housekeeping, error) {
	return s.GetFields(ctx, Extend())
}

// GetFields retrieves selected singleton properties using Fields or Extend.
func (s HousekeepingAPI) GetFields(ctx context.Context, output Selection) (*Housekeeping, error) {
	return getSingleton[Housekeeping](ctx, s.client, "housekeeping.get", output)
}

// Update updates the global housekeeping settings and returns the updated parameter
// names.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/housekeeping/update
func (s HousekeepingAPI) Update(ctx context.Context, params HousekeepingUpdateParams) (FieldReceipt, error) {
	return mutateFields(ctx, s.client, "housekeeping.update", params)
}
