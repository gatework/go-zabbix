package zabbix

import "context"

// MaintenanceAPI wraps the "maintenance" API namespace.
type MaintenanceAPI struct{ client *Client }

// Maintenance returns the maintenance service.
func (c *Client) Maintenance() MaintenanceAPI { return MaintenanceAPI{c} }

// Maintenance object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/object
type Maintenance struct {
	Triggers   []Trigger              `json:"triggers,omitzero"`
	EventNames []MaintenanceEventName `json:"event_names,omitzero"`

	MaintenanceID   MaintenanceID `json:"maintenanceid,omitempty"`
	Name            string        `json:"name,omitempty"`
	ActiveSince     string        `json:"active_since,omitempty"`
	ActiveTill      string        `json:"active_till,omitempty"`
	Description     string        `json:"description,omitempty"`
	MaintenanceType string        `json:"maintenance_type,omitempty"`
	TagsEvalType    string        `json:"tags_evaltype,omitempty"`

	Timeperiods []MaintenanceTimeperiod `json:"timeperiods,omitzero"`
	Tags        []MaintenanceTag        `json:"tags,omitzero"`

	// HostGroups and Hosts are selected by selectHostGroups and selectHosts.

	Hosts      []Host      `json:"hosts,omitzero"`
	HostGroups []HostGroup `json:"hostgroups,omitzero"`
}

// MaintenanceTimeperiod is a maintenance time period.
type MaintenanceTimeperiod struct {
	TimeperiodID   TimePeriodID `json:"timeperiodid,omitempty"`
	TimeperiodType string       `json:"timeperiod_type,omitempty"`
	Every          string       `json:"every,omitempty"`
	Month          string       `json:"month,omitempty"`
	DayOfWeek      string       `json:"dayofweek,omitempty"`
	Day            string       `json:"day,omitempty"`
	StartTime      string       `json:"start_time,omitempty"`
	Period         string       `json:"period,omitempty"`
	StartDate      string       `json:"start_date,omitempty"`
}

// MaintenanceTag is a problem tag filter of a maintenance.
type MaintenanceTag struct {
	Tag      string `json:"tag,omitempty"`
	Operator string `json:"operator,omitempty"`
	Value    string `json:"value,omitempty"`
}

// MaintenanceGetParams are the parameters for maintenance.get.
// MaintenanceGetParams queries the list form of maintenance.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type MaintenanceGetParams struct {
	TriggerIDs       []TriggerID `json:"triggerids,omitzero"`
	SelectTriggers   Selection   `json:"selectTriggers,omitzero"`
	SelectEventNames Selection   `json:"selectEventNames,omitzero"`

	Output                 Selection       `json:"output,omitzero"`
	Filter                 Filter          `json:"filter,omitzero"`
	Search                 Search          `json:"search,omitzero"`
	SearchByAny            bool            `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool            `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool            `json:"startSearch,omitempty"`
	ExcludeSearch          bool            `json:"excludeSearch,omitempty"`
	SortField              []string        `json:"sortfield,omitzero"`
	SortOrder              []string        `json:"sortorder,omitzero"`
	Limit                  int             `json:"limit,omitempty"`
	Editable               bool            `json:"editable,omitempty"`
	MaintenanceIDs         []MaintenanceID `json:"maintenanceids,omitzero"`
	GroupIDs               []HostGroupID   `json:"groupids,omitzero"`
	HostIDs                []HostID        `json:"hostids,omitzero"`
	SelectTimeperiods      Selection       `json:"selectTimeperiods,omitzero"`
	SelectTags             Selection       `json:"selectTags,omitzero"`
	SelectHostGroups       Selection       `json:"selectHostGroups,omitzero"`
	SelectHosts            Selection       `json:"selectHosts,omitzero"`
}

// Get retrieves maintenances matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/get
func (s MaintenanceAPI) Get(ctx context.Context, params MaintenanceGetParams) ([]Maintenance, error) {
	return getList[Maintenance](ctx, s.client, "maintenance.get", params)
}

// Count returns the number of objects matching params.
func (s MaintenanceAPI) Count(ctx context.Context, params MaintenanceCountParams) (uint64, error) {
	return getCount(ctx, s.client, "maintenance.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s MaintenanceAPI) GetMap(ctx context.Context, params MaintenanceGetParams) (map[MaintenanceID]Maintenance, error) {
	return getMap[MaintenanceID, Maintenance](ctx, s.client, "maintenance.get", "maintenanceid", params)
}

// Create creates maintenances and returns the new maintenance ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/create
func (s MaintenanceAPI) Create(ctx context.Context, items ...MaintenanceCreateParams) (IDReceipt[MaintenanceID], error) {
	return mutateIDs[MaintenanceID](ctx, s.client, "maintenance.create", "maintenanceids", items)
}

// Update updates maintenances and returns the affected maintenance ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/update
func (s MaintenanceAPI) Update(ctx context.Context, items ...MaintenanceUpdateParams) (IDReceipt[MaintenanceID], error) {
	return updateIDs[MaintenanceID](ctx, s.client, "maintenance.update", "maintenanceids", items)
}

// Delete deletes maintenances by id and returns the deleted maintenance ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/delete
func (s MaintenanceAPI) Delete(ctx context.Context, ids ...MaintenanceID) (IDReceipt[MaintenanceID], error) {
	return deleteIDs(ctx, s.client, "maintenance.delete", "maintenanceids", ids)
}
