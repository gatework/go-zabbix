package zabbix

import "context"

// AuditLogAPI wraps the "auditlog" API namespace.
type AuditLogAPI struct{ client *Client }

// AuditLog returns the auditlog service.
func (c *Client) AuditLog() AuditLogAPI { return AuditLogAPI{c} }

// AuditLog is a single audit log record.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/auditlog/object
type AuditLog struct {
	AuditID      AuditID `json:"auditid,omitempty"`
	UserID       UserID  `json:"userid,omitempty"`
	Username     string  `json:"username,omitempty"`
	Clock        string  `json:"clock,omitempty"`
	IP           string  `json:"ip,omitempty"`
	Action       string  `json:"action,omitempty"`
	ResourceType string  `json:"resourcetype,omitempty"`
	ResourceID   string  `json:"resourceid,omitempty"`
	ResourceCUID string  `json:"resource_cuid,omitempty"`
	ResourceName string  `json:"resourcename,omitempty"`
	RecordSetID  string  `json:"recordsetid,omitempty"`
	Details      string  `json:"details,omitempty"`
}

// AuditLogGetParams are the parameters for auditlog.get.
// AuditLogGetParams queries the list form of auditlog.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type AuditLogGetParams struct {
	AuditIDs []AuditID `json:"auditids,omitzero"`

	Output                 Selection `json:"output,omitzero"`
	Filter                 Filter    `json:"filter,omitzero"`
	Search                 Search    `json:"search,omitzero"`
	SearchByAny            bool      `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool      `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool      `json:"startSearch,omitempty"`
	ExcludeSearch          bool      `json:"excludeSearch,omitempty"`
	SortField              []string  `json:"sortfield,omitzero"`
	SortOrder              []string  `json:"sortorder,omitzero"`
	Limit                  int       `json:"limit,omitempty"`
	UserIDs                []UserID  `json:"userids,omitzero"`
	TimeFrom               *int64    `json:"time_from,omitempty"`
	TimeTill               *int64    `json:"time_till,omitempty"`
}

// Get retrieves audit log records matching params. The auditlog API is read-only.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/auditlog/get
func (s AuditLogAPI) Get(ctx context.Context, params AuditLogGetParams) ([]AuditLog, error) {
	return getList[AuditLog](ctx, s.client, "auditlog.get", params)
}

// Count returns the number of objects matching params.
func (s AuditLogAPI) Count(ctx context.Context, params AuditLogCountParams) (uint64, error) {
	return getCount(ctx, s.client, "auditlog.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s AuditLogAPI) GetMap(ctx context.Context, params AuditLogGetParams) (map[AuditID]AuditLog, error) {
	return getMap[AuditID, AuditLog](ctx, s.client, "auditlog.get", "auditid", params)
}
