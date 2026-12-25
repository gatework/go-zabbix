package zabbix

import (
	"context"
)

// EventAPI wraps the "event" API namespace.
type EventAPI struct{ client *Client }

// Event returns the event service.
func (c *Client) Event() EventAPI { return EventAPI{c} }

// AckAction is a bitmask of operations on one or more problem events.
type AckAction int

// Event acknowledge action bit flags, combined into EventAcknowledgeParams.Action.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/event/acknowledge
const (
	AckActionNone            AckAction = 0
	AckActionClose           AckAction = 1 << 0 // close problem
	AckActionAcknowledge     AckAction = 1 << 1 // acknowledge event
	AckActionAddMessage      AckAction = 1 << 2 // add message
	AckActionChangeSeverity  AckAction = 1 << 3 // change severity
	AckActionUnacknowledge   AckAction = 1 << 4 // unacknowledge event
	AckActionSuppress        AckAction = 1 << 5 // suppress event
	AckActionUnsuppress      AckAction = 1 << 6 // unsuppress event
	AckActionChangeToCause   AckAction = 1 << 7 // change event rank to cause
	AckActionChangeToSymptom AckAction = 1 << 8 // change event rank to symptom
)

// Valid reports whether all action bits are known and mutually compatible.
// Additional fields such as severity are checked when acknowledging an event.
func (a AckAction) Valid() bool { return a.validate() == nil }

func (a AckAction) validate() error {
	const mask = AckActionClose | AckActionAcknowledge | AckActionAddMessage |
		AckActionChangeSeverity | AckActionUnacknowledge | AckActionSuppress |
		AckActionUnsuppress | AckActionChangeToCause | AckActionChangeToSymptom
	if a < 0 || a&^mask != 0 {
		return ValidationError("event.acknowledge action contains unsupported bits")
	}
	if a&AckActionAcknowledge != 0 && a&AckActionUnacknowledge != 0 {
		return ValidationError("cannot acknowledge and unacknowledge the same event")
	}
	if a&AckActionSuppress != 0 && a&AckActionUnsuppress != 0 {
		return ValidationError("cannot suppress and unsuppress the same event")
	}
	if a&AckActionClose != 0 && a&(AckActionSuppress|AckActionUnsuppress) != 0 {
		return ValidationError("cannot close an event while changing its suppression")
	}
	if a&AckActionChangeToCause != 0 && a&AckActionChangeToSymptom != 0 {
		return ValidationError("cannot change the same event to both cause and symptom")
	}
	return nil
}

// Event object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/event/object
type Event struct {
	CEPRuleID       string                         `json:"cep_ruleid,omitempty"` // Zabbix 8.0
	Flags           string                         `json:"flags,omitempty"`      // Zabbix 8.0
	CauseEventID    string                         `json:"cause_eventid,omitempty"`
	URLs            []EventURL                     `json:"urls,omitzero"`
	Alerts          []Alert                        `json:"alerts,omitzero"`
	RelatedObject   SelectedObject[map[string]any] `json:"relatedObject,omitzero"`
	SuppressionData []SuppressionData              `json:"suppression_data,omitzero"`

	EventID       string                `json:"eventid,omitempty"`
	Source        string                `json:"source,omitempty"`
	Object        string                `json:"object,omitempty"`
	ObjectID      string                `json:"objectid,omitempty"`
	Acknowledged  string                `json:"acknowledged,omitempty"`
	Clock         string                `json:"clock,omitempty"`
	NS            string                `json:"ns,omitempty"`
	Name          string                `json:"name,omitempty"`
	Value         string                `json:"value,omitempty"`
	Severity      string                `json:"severity,omitempty"`
	REventID      string                `json:"r_eventid,omitempty"`
	CEventID      string                `json:"c_eventid,omitempty"`
	CorrelationID string                `json:"correlationid,omitempty"`
	UserID        string                `json:"userid,omitempty"`
	Suppressed    string                `json:"suppressed,omitempty"`
	OpData        string                `json:"opdata,omitempty"`
	Tags          []Tag                 `json:"tags,omitempty"`
	Hosts         []Host                `json:"hosts,omitempty"`
	Acknowledges  Relation[EventUpdate] `json:"acknowledges,omitzero"`
}

// EventGetParams are the parameters for event.get.
// EventGetParams queries the list form of event.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type EventGetParams struct {
	GroupBy               []string   `json:"groupBy,omitzero"`
	Action                *int       `json:"action,omitempty"`
	ActionUserIDs         []string   `json:"action_userids,omitzero"`
	Symptom               *bool      `json:"symptom,omitempty"`
	TriggerSeverities     []Severity `json:"trigger_severities,omitzero"`
	EventIDFrom           string     `json:"eventid_from,omitempty"`
	EventIDTill           string     `json:"eventid_till,omitempty"`
	ProblemTimeFrom       *int64     `json:"problem_time_from,omitempty"`
	ProblemTimeTill       *int64     `json:"problem_time_till,omitempty"`
	SelectAlerts          any        `json:"selectAlerts,omitempty"`
	SelectRelatedObject   any        `json:"selectRelatedObject,omitempty"`
	SelectSuppressionData any        `json:"selectSuppressionData,omitempty"`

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
	Editable               bool           `json:"editable,omitempty"`
	EventIDs               []string       `json:"eventids,omitzero"`
	GroupIDs               []string       `json:"groupids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	ObjectIDs              []string       `json:"objectids,omitzero"`
	Source                 *int           `json:"source,omitempty"`
	Object                 *int           `json:"object,omitempty"`
	Severities             []Severity     `json:"severities,omitzero"`
	Acknowledged           *bool          `json:"acknowledged,omitempty"`
	Suppressed             *bool          `json:"suppressed,omitempty"`
	Value                  []int          `json:"value,omitzero"`
	Tags                   []TagFilter    `json:"tags,omitzero"`
	EvalType               int            `json:"evaltype,omitempty"`
	TimeFrom               *int64         `json:"time_from,omitempty"`
	TimeTill               *int64         `json:"time_till,omitempty"`
	SelectHosts            any            `json:"selectHosts,omitempty"`
	SelectTags             any            `json:"selectTags,omitempty"`
	SelectAcknowledges     any            `json:"selectAcknowledges,omitempty"`
}

// EventUpdate is an acknowledgement, message, severity change, suppression, or
// rank change selected by event.get or problem.get using selectAcknowledges.
type EventUpdate struct {
	CEPRuleID     string `json:"cep_ruleid,omitempty"` // Zabbix 8.0
	Details       string `json:"details,omitempty"`    // Zabbix 8.0
	MaintenanceID string `json:"maintenanceid,omitempty"`

	AcknowledgeID string `json:"acknowledgeid,omitempty"`
	UserID        string `json:"userid,omitempty"`
	EventID       string `json:"eventid,omitempty"`
	Clock         string `json:"clock,omitempty"`
	Message       string `json:"message,omitempty"`
	Action        string `json:"action,omitempty"`
	OldSeverity   string `json:"old_severity,omitempty"`
	NewSeverity   string `json:"new_severity,omitempty"`
	SuppressUntil string `json:"suppress_until,omitempty"`
	TaskID        string `json:"taskid,omitempty"`
	Username      string `json:"username,omitempty"`
	Name          string `json:"name,omitempty"`
	Surname       string `json:"surname,omitempty"`
}

// Get retrieves events matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/event/get
func (s EventAPI) Get(ctx context.Context, params EventGetParams) ([]Event, error) {
	return getList[Event](ctx, s.client, "event.get", params)
}

// EventCountParams contains the filters for event.get counts.
type EventCountParams struct {
	Action            *int       `json:"action,omitempty"`
	ActionUserIDs     []string   `json:"action_userids,omitzero"`
	Symptom           *bool      `json:"symptom,omitempty"`
	TriggerSeverities []Severity `json:"trigger_severities,omitzero"`
	EventIDFrom       string     `json:"eventid_from,omitempty"`
	EventIDTill       string     `json:"eventid_till,omitempty"`
	ProblemTimeFrom   *int64     `json:"problem_time_from,omitempty"`
	ProblemTimeTill   *int64     `json:"problem_time_till,omitempty"`

	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	EventIDs               []string       `json:"eventids,omitzero"`
	GroupIDs               []string       `json:"groupids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	ObjectIDs              []string       `json:"objectids,omitzero"`
	Source                 *int           `json:"source,omitempty"`
	Object                 *int           `json:"object,omitempty"`
	Severities             []Severity     `json:"severities,omitzero"`
	Acknowledged           *bool          `json:"acknowledged,omitempty"`
	Suppressed             *bool          `json:"suppressed,omitempty"`
	Value                  []int          `json:"value,omitzero"`
	Tags                   []TagFilter    `json:"tags,omitzero"`
	EvalType               int            `json:"evaltype,omitempty"`
	TimeFrom               *int64         `json:"time_from,omitempty"`
	TimeTill               *int64         `json:"time_till,omitempty"`
}

// Count returns the number of objects matching params.
func (s EventAPI) Count(ctx context.Context, params EventCountParams) (uint64, error) {
	return getCount(ctx, s.client, "event.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s EventAPI) GetMap(ctx context.Context, params EventGetParams) (map[string]Event, error) {
	if len(params.GroupBy) > 0 {
		return nil, requestError("event.get", ErrorKindInvalidParams, ValidationError("grouped events have no event keys"))
	}
	return getMap[Event](ctx, s.client, "event.get", params)
}

// EventAcknowledgeParams are the parameters for event.acknowledge. Action is a
// bitmask of the AckAction* constants.
type EventAcknowledgeParams struct {
	EventIDs      []string  `json:"eventids"`
	Action        AckAction `json:"action"`
	Message       *string   `json:"message,omitempty"`
	Severity      *Severity `json:"severity,omitempty"`
	SuppressUntil *int64    `json:"suppress_until,omitempty"`
	CauseEventID  *string   `json:"cause_eventid,omitempty"`
}

func (p EventAcknowledgeParams) validate() error {
	if len(p.EventIDs) == 0 {
		return ValidationError("event.acknowledge requires event ids")
	}
	for _, id := range p.EventIDs {
		if err := requireWriteID(id, "EventAcknowledgeParams.EventIDs"); err != nil {
			return err
		}
	}
	if err := p.Action.validate(); err != nil {
		return err
	}
	return p.validateEffects()
}

// Acknowledge updates problem events (acknowledge, close, add message, change
// severity, suppress, ...) and returns the affected event ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/event/acknowledge
func (s EventAPI) Acknowledge(ctx context.Context, params EventAcknowledgeParams) (IDReceipt, error) {
	return mutateObjectIDs(ctx, s.client, "event.acknowledge", "eventids", params, false)
}

func (p EventAcknowledgeParams) validateEffects() error {
	if p.Action&AckActionAddMessage != 0 && (p.Message == nil || *p.Message == "") {
		return ValidationError("adding an event message requires a nonempty message")
	}
	if p.Action&AckActionChangeSeverity != 0 && p.Severity == nil {
		return ValidationError("changing event severity requires severity")
	}
	if p.Severity != nil {
		if err := p.Severity.validate(); err != nil {
			return err
		}
	}
	if p.Action&AckActionSuppress != 0 && p.SuppressUntil == nil {
		return ValidationError("suppressing an event requires suppress_until")
	}
	if p.SuppressUntil != nil && *p.SuppressUntil < 0 {
		return ValidationError("suppress_until must not be negative")
	}
	if p.Action&AckActionChangeToSymptom != 0 {
		if p.CauseEventID == nil {
			return ValidationError("changing an event to a symptom requires cause_eventid")
		}
		if err := requireWriteID(*p.CauseEventID, "EventAcknowledgeParams.CauseEventID"); err != nil {
			return err
		}
	} else if p.CauseEventID != nil {
		return ValidationError("cause_eventid is only accepted when changing an event to a symptom")
	}
	return nil
}

// EventGroupCount is a grouped event.get count, keyed by the source object.
type EventGroupCount struct {
	ObjectID  string `json:"objectid"`
	RowsCount string `json:"rowscount"`
}

// CountByObject returns one count per object rather than a single total.
func (s EventAPI) CountByObject(ctx context.Context, p EventCountParams) ([]EventGroupCount, error) {
	if err := validateQueryValues(p); err != nil {
		return nil, requestError("event.get", ErrorKindInvalidParams, err)
	}
	return getList[EventGroupCount](ctx, s.client, "event.get", struct {
		EventCountParams
		GroupBy     []string `json:"groupBy"`
		CountOutput bool     `json:"countOutput"`
	}{p, []string{"objectid"}, true})
}
