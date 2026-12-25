package zabbix

import "context"

// HostDashboardAPI provides the hostdashboard methods.
type HostDashboardAPI struct{ client *Client }

// HostDashboard returns the hostdashboard service.
func (c *Client) HostDashboard() HostDashboardAPI { return HostDashboardAPI{c} }

// HostDashboard describes the HostDashboard object.
type HostDashboard struct {
	Pages         []DashboardPage `json:"pages,omitzero"`
	HostID        string          `json:"hostid,omitempty"`
	DashboardID   string          `json:"dashboardid,omitempty"`
	Name          string          `json:"name,omitempty"`
	DisplayPeriod string          `json:"display_period,omitempty"`
	AutoStart     string          `json:"auto_start,omitempty"`
	TemplateID    string          `json:"templateid,omitempty"`
}

// HostDashboardGetParams selects records for hostdashboard.get.
type HostDashboardGetParams struct {
	HostIDs                []string       `json:"hostids,omitzero"`
	DashboardIDs           []string       `json:"dashboardids,omitzero"`
	SelectPages            any            `json:"selectPages,omitempty"`
	SortField              []string       `json:"sortfield,omitzero"`
	Editable               *bool          `json:"editable,omitempty"`
	ExcludeSearch          *bool          `json:"excludeSearch,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	Output                 any            `json:"output,omitempty"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            *bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool          `json:"searchWildcardsEnabled,omitempty"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	StartSearch            *bool          `json:"startSearch,omitempty"`
}

// Get queries hostdashboard.get.
func (s HostDashboardAPI) Get(ctx context.Context, params HostDashboardGetParams) ([]HostDashboard, error) {
	return getList[HostDashboard](ctx, s.client, "hostdashboard.get", params)
}

// HostDashboardCountParams selects records for hostdashboard.get.
type HostDashboardCountParams struct {
	HostIDs                []string       `json:"hostids,omitzero"`
	DashboardIDs           []string       `json:"dashboardids,omitzero"`
	Editable               *bool          `json:"editable,omitempty"`
	ExcludeSearch          *bool          `json:"excludeSearch,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            *bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            *bool          `json:"startSearch,omitempty"`
}

// Count queries hostdashboard.get.
func (s HostDashboardAPI) Count(ctx context.Context, params HostDashboardCountParams) (uint64, error) {
	return getCount(ctx, s.client, "hostdashboard.get", params)
}
