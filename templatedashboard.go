package zabbix

import "context"

// TemplateDashboardAPI wraps the "templatedashboard" API namespace.
type TemplateDashboardAPI struct{ client *Client }

// TemplateDashboard returns the templatedashboard service.
func (c *Client) TemplateDashboard() TemplateDashboardAPI {
	return TemplateDashboardAPI{c}
}

// TemplateDashboard object (Zabbix 7.x). Reuses DashboardPage / DashboardWidget
// / DashboardWidgetField defined in dashboard.go.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboard struct {
	DashboardID   TemplateDashboardID `json:"dashboardid,omitempty"`
	TemplateID    TemplateID          `json:"templateid,omitempty"`
	Name          string              `json:"name,omitempty"`
	DisplayPeriod string              `json:"display_period,omitempty"`
	AutoStart     string              `json:"auto_start,omitempty"`
	UUID          string              `json:"uuid,omitempty"`

	Pages []DashboardPage `json:"pages,omitzero"`
}

// TemplateDashboardGetParams are the parameters for templatedashboard.get.
// TemplateDashboardGetParams queries the list form of templatedashboard.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type TemplateDashboardGetParams struct {
	Output                 Selection             `json:"output,omitzero"`
	Filter                 Filter                `json:"filter,omitzero"`
	Search                 Search                `json:"search,omitzero"`
	SearchByAny            bool                  `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool                  `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool                  `json:"startSearch,omitempty"`
	ExcludeSearch          bool                  `json:"excludeSearch,omitempty"`
	SortField              []string              `json:"sortfield,omitzero"`
	SortOrder              []string              `json:"sortorder,omitzero"`
	Limit                  int                   `json:"limit,omitempty"`
	Editable               bool                  `json:"editable,omitempty"`
	DashboardIDs           []TemplateDashboardID `json:"dashboardids,omitzero"`
	TemplateIDs            []TemplateID          `json:"templateids,omitzero"`
	SelectPages            Selection             `json:"selectPages,omitzero"`
}

// Get retrieves template dashboards matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/get
func (s TemplateDashboardAPI) Get(ctx context.Context, params TemplateDashboardGetParams) ([]TemplateDashboard, error) {
	return getList[TemplateDashboard](ctx, s.client, "templatedashboard.get", params)
}

// Count returns the number of objects matching params.
func (s TemplateDashboardAPI) Count(ctx context.Context, params TemplateDashboardCountParams) (uint64, error) {
	return getCount(ctx, s.client, "templatedashboard.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s TemplateDashboardAPI) GetMap(ctx context.Context, params TemplateDashboardGetParams) (map[TemplateDashboardID]TemplateDashboard, error) {
	return getMap[TemplateDashboardID, TemplateDashboard](ctx, s.client, "templatedashboard.get", "dashboardid", params)
}

// Create creates template dashboards and returns the new dashboard ids.
func (s TemplateDashboardAPI) Create(ctx context.Context, items ...TemplateDashboardCreateParams) (IDReceipt[TemplateDashboardID], error) {
	return mutateIDs[TemplateDashboardID](ctx, s.client, "templatedashboard.create", "dashboardids", items)
}

// Update updates template dashboards and returns the affected dashboard ids.
func (s TemplateDashboardAPI) Update(ctx context.Context, items ...TemplateDashboardUpdateParams) (IDReceipt[TemplateDashboardID], error) {
	return updateIDs[TemplateDashboardID](ctx, s.client, "templatedashboard.update", "dashboardids", items)
}

// Delete deletes template dashboards by id and returns the deleted dashboard ids.
func (s TemplateDashboardAPI) Delete(ctx context.Context, ids ...TemplateDashboardID) (IDReceipt[TemplateDashboardID], error) {
	return deleteIDs(ctx, s.client, "templatedashboard.delete", "dashboardids", ids)
}
