package zabbix

import "context"

// AlertAPI wraps the "alert" API namespace.
type AlertAPI struct{ client *Client }

// Alert returns the alert service.
func (c *Client) Alert() AlertAPI { return AlertAPI{c} }

// Alert object. The alert API is read-only.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/alert/object
type Alert struct {
	AlertID       AlertID       `json:"alertid,omitempty"`
	ActionID      ActionID      `json:"actionid,omitempty"`
	EventID       EventID       `json:"eventid,omitempty"`
	UserID        UserID        `json:"userid,omitempty"`
	Clock         string        `json:"clock,omitempty"`
	MediaTypeID   MediaTypeID   `json:"mediatypeid,omitempty"`
	SendTo        string        `json:"sendto,omitempty"`
	Subject       string        `json:"subject,omitempty"`
	Message       string        `json:"message,omitempty"`
	Status        string        `json:"status,omitempty"`
	Retries       string        `json:"retries,omitempty"`
	Error         string        `json:"error,omitempty"`
	EscStep       string        `json:"esc_step,omitempty"`
	AlertType     string        `json:"alerttype,omitempty"`
	PEventID      EventID       `json:"p_eventid,omitempty"`
	AcknowledgeID AcknowledgeID `json:"acknowledgeid,omitempty"`
	Hosts         []Host        `json:"hosts,omitzero"`
	MediaTypes    []MediaType   `json:"mediatypes,omitzero"`
	Users         []User        `json:"users,omitzero"`
}

// AlertGetParams are the parameters for alert.get.
// AlertGetParams queries the list form of alert.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type AlertGetParams struct {
	ObjectIDs   []EventObjectID `json:"objectids,omitzero"`
	Eventobject *int            `json:"eventobject,omitempty"`
	EventSource *EventSource    `json:"eventsource,omitempty"`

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
	AlertIDs               []AlertID     `json:"alertids,omitzero"`
	ActionIDs              []ActionID    `json:"actionids,omitzero"`
	EventIDs               []EventID     `json:"eventids,omitzero"`
	GroupIDs               []HostGroupID `json:"groupids,omitzero"`
	HostIDs                []HostID      `json:"hostids,omitzero"`
	MediaTypeIDs           []MediaTypeID `json:"mediatypeids,omitzero"`
	UserIDs                []UserID      `json:"userids,omitzero"`
	TimeFrom               *int64        `json:"time_from,omitempty"`
	TimeTill               *int64        `json:"time_till,omitempty"`
	SelectHosts            Selection     `json:"selectHosts,omitzero"`
	SelectMediatypes       Selection     `json:"selectMediatypes,omitzero"`
	SelectUsers            Selection     `json:"selectUsers,omitzero"`
}

// Get retrieves alerts matching params. Note the alert API is read-only.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/alert/get
func (s AlertAPI) Get(ctx context.Context, params AlertGetParams) ([]Alert, error) {
	return getList[Alert](ctx, s.client, "alert.get", params)
}

// Count returns the number of objects matching params.
func (s AlertAPI) Count(ctx context.Context, params AlertCountParams) (uint64, error) {
	return getCount(ctx, s.client, "alert.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s AlertAPI) GetMap(ctx context.Context, params AlertGetParams) (map[AlertID]Alert, error) {
	return getMap[AlertID, Alert](ctx, s.client, "alert.get", "alertid", params)
}
