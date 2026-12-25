package zabbix

import "context"

// ReportAPI wraps the "report" API namespace.
type ReportAPI struct{ client *Client }

// Report returns the report service.
func (c *Client) Report() ReportAPI { return ReportAPI{c} }

// Report object (Zabbix 7.x scheduled report).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type Report struct {
	Weekdays string `json:"weekdays,omitempty"`

	ReportID    string `json:"reportid,omitempty"`
	UserID      string `json:"userid,omitempty"`
	Name        string `json:"name,omitempty"`
	DashboardID string `json:"dashboardid,omitempty"`
	Period      string `json:"period,omitempty"`
	Cycle       string `json:"cycle,omitempty"`
	StartTime   string `json:"start_time,omitempty"`
	ActiveSince string `json:"active_since,omitempty"`
	ActiveTill  string `json:"active_till,omitempty"`
	State       string `json:"state,omitempty"`
	LastSent    string `json:"lastsent,omitempty"`
	Info        string `json:"info,omitempty"`
	Status      string `json:"status,omitempty"`
	Description string `json:"description,omitempty"`
	Subject     string `json:"subject,omitempty"`
	Message     string `json:"message,omitempty"`

	Users      []ReportUser      `json:"users,omitempty"`
	UserGroups []ReportUserGroup `json:"user_groups,omitempty"`
}

// ReportUser is a user recipient of a scheduled report.
type ReportUser struct {
	UserID       string `json:"userid,omitempty"`
	AccessUserID string `json:"access_userid,omitempty"`
	Exclude      string `json:"exclude,omitempty"`
}

// ReportUserGroup is a user group recipient of a scheduled report.
type ReportUserGroup struct {
	UsrGrpID     string `json:"usrgrpid,omitempty"`
	AccessUserID string `json:"access_userid,omitempty"`
}

// ReportGetParams are the parameters for report.get.
// ReportGetParams queries the list form of report.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type ReportGetParams struct {
	Expired *bool `json:"expired,omitempty"`

	Output                 any            `json:"output,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	SortField              []string       `json:"sortfield,omitzero"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	ReportIDs              []string       `json:"reportids,omitzero"`
	SelectUsers            any            `json:"selectUsers,omitempty"`
	SelectUserGroups       any            `json:"selectUserGroups,omitempty"`
}

// Get retrieves reports matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/get
func (s ReportAPI) Get(ctx context.Context, params ReportGetParams) ([]Report, error) {
	return getList[Report](ctx, s.client, "report.get", params)
}

// ReportCountParams contains the filters for report.get counts.
type ReportCountParams struct {
	Expired *bool `json:"expired,omitempty"`

	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	ReportIDs              []string       `json:"reportids,omitzero"`
}

// Count returns the number of objects matching params.
func (s ReportAPI) Count(ctx context.Context, params ReportCountParams) (uint64, error) {
	return getCount(ctx, s.client, "report.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ReportAPI) GetMap(ctx context.Context, params ReportGetParams) (map[string]Report, error) {
	return getMap[Report](ctx, s.client, "report.get", params)
}

// Create creates reports and returns the new report ids.
func (s ReportAPI) Create(ctx context.Context, items ...ReportCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "report.create", "reportids", items)
}

// Update updates reports and returns the affected report ids.
func (s ReportAPI) Update(ctx context.Context, items ...ReportUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "report.update", "reportids", items)
}

// Delete deletes reports by id and returns the deleted report ids.
func (s ReportAPI) Delete(ctx context.Context, ids ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "report.delete", "reportids", ids)
}
