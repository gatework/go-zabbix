package zabbix

import (
	"context"
	"encoding/json"
)

// DashboardAPI wraps the "dashboard" API namespace.
type DashboardAPI struct{ client *Client }

// Dashboard returns the dashboard service.
func (c *Client) Dashboard() DashboardAPI { return DashboardAPI{c} }

// Dashboard object (Zabbix 7.x).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type Dashboard struct {
	DashboardID   DashboardID `json:"dashboardid,omitempty"`
	Name          string      `json:"name,omitempty"`
	UserID        UserID      `json:"userid,omitempty"`
	Private       string      `json:"private,omitempty"`
	DisplayPeriod string      `json:"display_period,omitempty"`
	AutoStart     string      `json:"auto_start,omitempty"`
	UUID          string      `json:"uuid,omitempty"`
	TemplateID    TemplateID  `json:"templateid,omitempty"`

	Pages      []DashboardPage      `json:"pages,omitzero"`
	Users      []DashboardUser      `json:"users,omitzero"`
	UserGroups []DashboardUserGroup `json:"userGroups,omitzero"`
}

// DashboardPage is a single page of a dashboard. Shared with template dashboards.
type DashboardPage struct {
	DashboardPageID DashboardPageID   `json:"dashboard_pageid,omitempty"`
	Name            string            `json:"name,omitempty"`
	DisplayPeriod   string            `json:"display_period,omitempty"`
	Widgets         []DashboardWidget `json:"widgets,omitzero"`
}

// DashboardWidget is a widget placed on a dashboard page.
type DashboardWidget struct {
	WidgetID WidgetID               `json:"widgetid,omitempty"`
	Type     string                 `json:"type,omitempty"`
	Name     string                 `json:"name,omitempty"`
	X        string                 `json:"x,omitempty"`
	Y        string                 `json:"y,omitempty"`
	Width    string                 `json:"width,omitempty"`
	Height   string                 `json:"height,omitempty"`
	ViewMode string                 `json:"view_mode,omitempty"`
	Fields   []DashboardWidgetField `json:"fields,omitzero"`
}

// DashboardWidgetField is a configuration field of a dashboard widget.
type DashboardWidgetField struct {
	Type  string          `json:"type,omitempty"`
	Name  string          `json:"name,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
}

// DashboardUser grants a user access to a dashboard.
type DashboardUser struct {
	UserID     UserID `json:"userid,omitempty"`
	Permission string `json:"permission,omitempty"`
}

// DashboardUserGroup grants a user group access to a dashboard.
type DashboardUserGroup struct {
	UsrGrpID   UserGroupID `json:"usrgrpid,omitempty"`
	Permission string      `json:"permission,omitempty"`
}

// DashboardGetParams are the parameters for dashboard.get.
// DashboardGetParams queries the list form of dashboard.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type DashboardGetParams struct {
	Output                 Selection     `json:"output,omitzero"`
	Filter                 Filter        `json:"filter,omitzero"`
	Search                 Search        `json:"search,omitzero"`
	SearchByAny            bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool          `json:"startSearch,omitempty"`
	ExcludeSearch          bool          `json:"excludeSearch,omitempty"`
	SortField              []string      `json:"sortfield,omitzero"`
	SortOrder              []string      `json:"sortorder,omitzero"`
	Limit                  int           `json:"limit,omitempty"`
	Editable               bool          `json:"editable,omitempty"`
	DashboardIDs           []DashboardID `json:"dashboardids,omitzero"`
	SelectPages            Selection     `json:"selectPages,omitzero"`
	SelectUsers            Selection     `json:"selectUsers,omitzero"`
	SelectUserGroups       Selection     `json:"selectUserGroups,omitzero"`
}

// Get retrieves dashboards matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/get
func (s DashboardAPI) Get(ctx context.Context, params DashboardGetParams) ([]Dashboard, error) {
	return getList[Dashboard](ctx, s.client, "dashboard.get", params)
}

// Count returns the number of objects matching params.
func (s DashboardAPI) Count(ctx context.Context, params DashboardCountParams) (uint64, error) {
	return getCount(ctx, s.client, "dashboard.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s DashboardAPI) GetMap(ctx context.Context, params DashboardGetParams) (map[DashboardID]Dashboard, error) {
	return getMap[DashboardID, Dashboard](ctx, s.client, "dashboard.get", "dashboardid", params)
}

// Create creates dashboards and returns the new dashboard ids.
func (s DashboardAPI) Create(ctx context.Context, items ...DashboardCreateParams) (IDReceipt[DashboardID], error) {
	return mutateIDs[DashboardID](ctx, s.client, "dashboard.create", "dashboardids", items)
}

// Update updates dashboards and returns the affected dashboard ids.
func (s DashboardAPI) Update(ctx context.Context, items ...DashboardUpdateParams) (IDReceipt[DashboardID], error) {
	return updateIDs[DashboardID](ctx, s.client, "dashboard.update", "dashboardids", items)
}

// Delete deletes dashboards by id and returns the deleted dashboard ids.
func (s DashboardAPI) Delete(ctx context.Context, ids ...DashboardID) (IDReceipt[DashboardID], error) {
	return deleteIDs(ctx, s.client, "dashboard.delete", "dashboardids", ids)
}
