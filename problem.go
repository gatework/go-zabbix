package zabbix

import "context"

// ProblemAPI wraps the "problem" API namespace.
type ProblemAPI struct{ client *Client }

// Problem returns the problem service.
func (c *Client) Problem() ProblemAPI { return ProblemAPI{c} }

// Problem object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/problem/object
type Problem struct {
	CEPRuleID    CEPRuleID  `json:"cep_ruleid,omitempty"` // Zabbix 8.0
	Flags        string     `json:"flags,omitempty"`      // Zabbix 8.0
	CauseEventID EventID    `json:"cause_eventid,omitempty"`
	URLs         []EventURL `json:"urls,omitzero"`

	EventID         EventID               `json:"eventid,omitempty"`
	Source          string                `json:"source,omitempty"`
	Object          string                `json:"object,omitempty"`
	ObjectID        EventObjectID         `json:"objectid,omitempty"`
	Clock           string                `json:"clock,omitempty"`
	NS              string                `json:"ns,omitempty"`
	REventID        EventID               `json:"r_eventid,omitempty"`
	RClock          string                `json:"r_clock,omitempty"`
	RNS             string                `json:"r_ns,omitempty"`
	CorrelationID   CorrelationID         `json:"correlationid,omitempty"`
	UserID          UserID                `json:"userid,omitempty"`
	Name            string                `json:"name,omitempty"`
	Acknowledged    string                `json:"acknowledged,omitempty"`
	Severity        string                `json:"severity,omitempty"`
	Suppressed      string                `json:"suppressed,omitempty"`
	OpData          string                `json:"opdata,omitempty"`
	Tags            []Tag                 `json:"tags,omitzero"`
	Acknowledges    Relation[EventUpdate] `json:"acknowledges,omitzero"`
	SuppressionData []SuppressionData     `json:"suppression_data,omitzero"`
}

// ProblemGetParams are the parameters for problem.get.
// ProblemGetParams queries the list form of problem.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ProblemGetParams struct {
	Action        *int     `json:"action,omitempty"`
	ActionUserIDs []UserID `json:"action_userids,omitzero"`
	Symptom       *bool    `json:"symptom,omitempty"`
	EventIDFrom   EventID  `json:"eventid_from,omitempty"`
	EventIDTill   EventID  `json:"eventid_till,omitempty"`

	Output                 Selection         `json:"output,omitzero"`
	Filter                 Filter            `json:"filter,omitzero"`
	Search                 Search            `json:"search,omitzero"`
	SearchByAny            bool              `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool              `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool              `json:"startSearch,omitempty"`
	ExcludeSearch          bool              `json:"excludeSearch,omitempty"`
	SortField              []string          `json:"sortfield,omitzero"`
	SortOrder              []string          `json:"sortorder,omitzero"`
	Limit                  int               `json:"limit,omitempty"`
	Editable               bool              `json:"editable,omitempty"`
	EventIDs               []EventID         `json:"eventids,omitzero"`
	GroupIDs               []HostGroupID     `json:"groupids,omitzero"`
	HostIDs                []HostID          `json:"hostids,omitzero"`
	ObjectIDs              []EventObjectID   `json:"objectids,omitzero"`
	Source                 *EventSource      `json:"source,omitempty"`
	Object                 *int              `json:"object,omitempty"`
	Severities             []Severity        `json:"severities,omitzero"`
	Tags                   []TagFilter       `json:"tags,omitzero"`
	EvalType               int               `json:"evaltype,omitempty"`
	Recent                 *bool             `json:"recent,omitempty"`
	Acknowledged           *bool             `json:"acknowledged,omitempty"`
	Suppressed             *bool             `json:"suppressed,omitempty"`
	TimeFrom               *int64            `json:"time_from,omitempty"`
	TimeTill               *int64            `json:"time_till,omitempty"`
	SelectAcknowledges     RelationSelection `json:"selectAcknowledges,omitempty"`
	SelectTags             Selection         `json:"selectTags,omitzero"`
	SelectSuppressionData  Selection         `json:"selectSuppressionData,omitzero"`
}

// SuppressionData identifies a maintenance or manual suppression of a problem.
type SuppressionData struct {
	CEPRuleID     CEPRuleID     `json:"cep_ruleid,omitempty"` // Zabbix 8.0
	MaintenanceID MaintenanceID `json:"maintenanceid,omitempty"`
	UserID        UserID        `json:"userid,omitempty"`
	SuppressUntil string        `json:"suppress_until,omitempty"`
}

// Get retrieves problems matching params. Note the problem API is read-only.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/problem/get
func (s ProblemAPI) Get(ctx context.Context, params ProblemGetParams) ([]Problem, error) {
	return getList[Problem](ctx, s.client, "problem.get", params)
}

// Count returns the number of objects matching params.
func (s ProblemAPI) Count(ctx context.Context, params ProblemCountParams) (uint64, error) {
	return getCount(ctx, s.client, "problem.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ProblemAPI) GetMap(ctx context.Context, params ProblemGetParams) (map[EventID]Problem, error) {
	return getMap[EventID, Problem](ctx, s.client, "problem.get", "eventid", params)
}
