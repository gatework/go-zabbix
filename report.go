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

	ReportID    ReportID    `json:"reportid,omitempty"`
	UserID      UserID      `json:"userid,omitempty"`
	Name        string      `json:"name,omitempty"`
	DashboardID DashboardID `json:"dashboardid,omitempty"`
	Period      string      `json:"period,omitempty"`
	Cycle       string      `json:"cycle,omitempty"`
	StartTime   string      `json:"start_time,omitempty"`
	ActiveSince string      `json:"active_since,omitempty"`
	ActiveTill  string      `json:"active_till,omitempty"`
	State       string      `json:"state,omitempty"`
	LastSent    string      `json:"lastsent,omitempty"`
	Info        string      `json:"info,omitempty"`
	Status      string      `json:"status,omitempty"`
	Description string      `json:"description,omitempty"`
	Subject     string      `json:"subject,omitempty"`
	Message     string      `json:"message,omitempty"`

	Users      []ReportUser      `json:"users,omitzero"`
	UserGroups []ReportUserGroup `json:"user_groups,omitzero"`
}

// ReportUser is a user recipient of a scheduled report.
type ReportUser struct {
	UserID       UserID `json:"userid,omitempty"`
	AccessUserID UserID `json:"access_userid,omitempty"`
	Exclude      string `json:"exclude,omitempty"`
}

// ReportUserGroup is a user group recipient of a scheduled report.
type ReportUserGroup struct {
	UsrGrpID     UserGroupID `json:"usrgrpid,omitempty"`
	AccessUserID UserID      `json:"access_userid,omitempty"`
}

// ReportGetParams are the parameters for report.get.
// ReportGetParams queries the list form of report.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ReportGetParams struct {
	Expired *bool `json:"expired,omitempty"`

	Output                 Selection  `json:"output,omitzero"`
	Filter                 Filter     `json:"filter,omitzero"`
	Search                 Search     `json:"search,omitzero"`
	SearchByAny            bool       `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool       `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool       `json:"startSearch,omitempty"`
	ExcludeSearch          bool       `json:"excludeSearch,omitempty"`
	SortField              []string   `json:"sortfield,omitzero"`
	SortOrder              []string   `json:"sortorder,omitzero"`
	Limit                  int        `json:"limit,omitempty"`
	ReportIDs              []ReportID `json:"reportids,omitzero"`
	SelectUsers            Selection  `json:"selectUsers,omitzero"`
	SelectUserGroups       Selection  `json:"selectUserGroups,omitzero"`
}

// Get retrieves reports matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/get
func (s ReportAPI) Get(ctx context.Context, params ReportGetParams) ([]Report, error) {
	return getList[Report](ctx, s.client, "report.get", params)
}

// Count returns the number of objects matching params.
func (s ReportAPI) Count(ctx context.Context, params ReportCountParams) (uint64, error) {
	return getCount(ctx, s.client, "report.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ReportAPI) GetMap(ctx context.Context, params ReportGetParams) (map[ReportID]Report, error) {
	return getMap[ReportID, Report](ctx, s.client, "report.get", "reportid", params)
}

// Create creates reports and returns the new report ids.
func (s ReportAPI) Create(ctx context.Context, items ...ReportCreateParams) (IDReceipt[ReportID], error) {
	return mutateIDs[ReportID](ctx, s.client, "report.create", "reportids", items)
}

// Update updates reports and returns the affected report ids.
func (s ReportAPI) Update(ctx context.Context, items ...ReportUpdateParams) (IDReceipt[ReportID], error) {
	return updateIDs[ReportID](ctx, s.client, "report.update", "reportids", items)
}

// Delete deletes reports by id and returns the deleted report ids.
func (s ReportAPI) Delete(ctx context.Context, ids ...ReportID) (IDReceipt[ReportID], error) {
	return deleteIDs(ctx, s.client, "report.delete", "reportids", ids)
}
