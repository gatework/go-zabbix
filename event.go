package zabbix

import (
	"context"
	"encoding/json"
	"math"
)

// EventAPI wraps the "event" API namespace.
type EventAPI struct{ client *Client }

// Event returns the event service.
func (c *Client) Event() EventAPI { return EventAPI{c} }

// AckAction is a bitmask of operations on one or more problem events.
type AckAction int

// Event acknowledgement flags are derived by EventAcknowledgeParams.Action.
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
	CEPRuleID       CEPRuleID                                  `json:"cep_ruleid,omitempty"` // Zabbix 8.0
	Flags           string                                     `json:"flags,omitempty"`      // Zabbix 8.0
	CauseEventID    EventID                                    `json:"cause_eventid,omitempty"`
	URLs            []EventURL                                 `json:"urls,omitzero"`
	Alerts          []Alert                                    `json:"alerts,omitzero"`
	RelatedObject   SelectedObject[map[string]json.RawMessage] `json:"relatedObject,omitzero"`
	SuppressionData []SuppressionData                          `json:"suppression_data,omitzero"`

	EventID       EventID               `json:"eventid,omitempty"`
	Source        string                `json:"source,omitempty"`
	Object        string                `json:"object,omitempty"`
	ObjectID      EventObjectID         `json:"objectid,omitempty"`
	Acknowledged  string                `json:"acknowledged,omitempty"`
	Clock         string                `json:"clock,omitempty"`
	NS            string                `json:"ns,omitempty"`
	Name          string                `json:"name,omitempty"`
	Value         string                `json:"value,omitempty"`
	Severity      string                `json:"severity,omitempty"`
	REventID      EventID               `json:"r_eventid,omitempty"`
	CEventID      EventID               `json:"c_eventid,omitempty"`
	CorrelationID CorrelationID         `json:"correlationid,omitempty"`
	UserID        UserID                `json:"userid,omitempty"`
	Suppressed    string                `json:"suppressed,omitempty"`
	OpData        string                `json:"opdata,omitempty"`
	Tags          []Tag                 `json:"tags,omitzero"`
	Hosts         []Host                `json:"hosts,omitzero"`
	Acknowledges  Relation[EventUpdate] `json:"acknowledges,omitzero"`
}

// EventGetParams queries the list form of event.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
// ProblemTimeFrom and ProblemTimeTill together select an inclusive interval
// of problem activity for triggers (default) or services (source 4, object 6).
// TimeFrom and TimeTill independently filter the event's own timestamp.
type EventGetParams struct {
	Action                *int       `json:"action,omitempty"`
	ActionUserIDs         []UserID   `json:"action_userids,omitzero"`
	Symptom               *bool      `json:"symptom,omitempty"`
	TriggerSeverities     []Severity `json:"trigger_severities,omitzero"`
	EventIDFrom           EventID    `json:"eventid_from,omitempty"`
	EventIDTill           EventID    `json:"eventid_till,omitempty"`
	ProblemTimeFrom       *int64     `json:"problem_time_from,omitempty"`
	ProblemTimeTill       *int64     `json:"problem_time_till,omitempty"`
	SelectAlerts          Selection  `json:"selectAlerts,omitzero"`
	SelectRelatedObject   Selection  `json:"selectRelatedObject,omitzero"`
	SelectSuppressionData Selection  `json:"selectSuppressionData,omitzero"`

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
	Acknowledged           *bool             `json:"acknowledged,omitempty"`
	Suppressed             *bool             `json:"suppressed,omitempty"`
	Value                  []int             `json:"value,omitzero"`
	Tags                   []TagFilter       `json:"tags,omitzero"`
	EvalType               int               `json:"evaltype,omitempty"`
	TimeFrom               *int64            `json:"time_from,omitempty"`
	TimeTill               *int64            `json:"time_till,omitempty"`
	SelectHosts            Selection         `json:"selectHosts,omitzero"`
	SelectTags             Selection         `json:"selectTags,omitzero"`
	SelectAcknowledges     RelationSelection `json:"selectAcknowledges,omitempty"`
}

// The server silently skips the overlap predicate unless both bounds and a
// supported source/object pair are present. Omitted selectors default to zero.
func checkProblemWindow(from, till *int64, source *EventSource, object *int) error {
	if from == nil && till == nil {
		return nil
	}
	if from == nil || till == nil {
		return ValidationError("problem_time_from and problem_time_till must be supplied together")
	}
	if *from < 0 || *till > math.MaxInt32 || *from > *till {
		return ValidationError("problem time bounds must be ordered and within 0..2147483647")
	}
	trigger := (source == nil || *source == EventSourceTrigger) && (object == nil || *object == 0)
	service := source != nil && *source == EventSourceService && object != nil && *object == 6
	if !trigger && !service {
		return ValidationError("a problem time window requires trigger or service events")
	}
	return nil
}

// EventUpdate is an acknowledgement, message, severity change, suppression, or
// rank change selected by event.get or problem.get using selectAcknowledges.
type EventUpdate struct {
	CEPRuleID     CEPRuleID     `json:"cep_ruleid,omitempty"` // Zabbix 8.0
	Details       string        `json:"details,omitempty"`    // Zabbix 8.0
	MaintenanceID MaintenanceID `json:"maintenanceid,omitempty"`

	AcknowledgeID AcknowledgeID `json:"acknowledgeid,omitempty"`
	UserID        UserID        `json:"userid,omitempty"`
	EventID       EventID       `json:"eventid,omitempty"`
	Clock         string        `json:"clock,omitempty"`
	Message       string        `json:"message,omitempty"`
	Action        string        `json:"action,omitempty"`
	OldSeverity   string        `json:"old_severity,omitempty"`
	NewSeverity   string        `json:"new_severity,omitempty"`
	SuppressUntil string        `json:"suppress_until,omitempty"`
	TaskID        TaskID        `json:"taskid,omitempty"`
	Username      string        `json:"username,omitempty"`
	Name          string        `json:"name,omitempty"`
	Surname       string        `json:"surname,omitempty"`
}

// Get retrieves events matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/event/get
func (s EventAPI) Get(ctx context.Context, params EventGetParams) ([]Event, error) {
	return getList[Event](ctx, s.client, "event.get", params)
}

// Count returns the number of objects matching params.
func (s EventAPI) Count(ctx context.Context, params EventCountParams) (uint64, error) {
	return getCount(ctx, s.client, "event.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s EventAPI) GetMap(ctx context.Context, params EventGetParams) (map[EventID]Event, error) {
	return getMap[EventID, Event](ctx, s.client, "event.get", "eventid", params)
}

// EventAcknowledgeParams specifies effects on one or more problem events.
// A nil Acknowledged leaves the acknowledgement unchanged. False removes it.
// A SuppressUntil of zero suppresses indefinitely. CauseEventID makes each
// selected event a symptom of that cause. The cause must be outside EventIDs.
type EventAcknowledgeParams struct {
	EventIDs      []EventID `json:"eventids"`
	Acknowledged  *bool     `json:"-"`
	Close         bool      `json:"-"`
	Message       *string   `json:"message,omitempty"`
	Severity      *Severity `json:"severity,omitempty"`
	SuppressUntil *int64    `json:"suppress_until,omitempty"`
	Unsuppress    bool      `json:"-"`
	MakeCause     bool      `json:"-"`
	CauseEventID  *EventID  `json:"cause_eventid,omitempty"`
}

// Action returns the wire mask implied by the requested changes.
func (p EventAcknowledgeParams) Action() AckAction {
	var action AckAction
	if p.Acknowledged != nil {
		if *p.Acknowledged {
			action |= AckActionAcknowledge
		} else {
			action |= AckActionUnacknowledge
		}
	}
	if p.Close {
		action |= AckActionClose
	}
	if p.Message != nil {
		action |= AckActionAddMessage
	}
	if p.Severity != nil {
		action |= AckActionChangeSeverity
	}
	if p.SuppressUntil != nil {
		action |= AckActionSuppress
	}
	if p.Unsuppress {
		action |= AckActionUnsuppress
	}
	if p.MakeCause {
		action |= AckActionChangeToCause
	}
	if p.CauseEventID != nil {
		action |= AckActionChangeToSymptom
	}
	return action
}

// MarshalJSON derives the action mask and includes only supplied values.
func (p EventAcknowledgeParams) MarshalJSON() ([]byte, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	type effects EventAcknowledgeParams
	return json.Marshal(struct {
		effects
		Action AckAction `json:"action"`
	}{effects(p), p.Action()})
}

func (p EventAcknowledgeParams) validate() error {
	if len(p.EventIDs) == 0 {
		return ValidationError("event.acknowledge requires event ids")
	}
	var cause string
	if p.CauseEventID != nil {
		if err := requireWriteID(*p.CauseEventID, "EventAcknowledgeParams.CauseEventID"); err != nil {
			return err
		}
		cause = canonicalID(*p.CauseEventID)
	}
	for _, id := range p.EventIDs {
		if err := requireWriteID(id, "EventAcknowledgeParams.EventIDs"); err != nil {
			return err
		}
		if cause != "" && canonicalID(id) == cause {
			return ValidationError("an event cannot be its own cause")
		}
	}
	if p.Message != nil && *p.Message == "" {
		return ValidationError("adding an event message requires a nonempty message")
	}
	if p.Severity != nil {
		if err := p.Severity.validate(); err != nil {
			return err
		}
	}
	if p.SuppressUntil != nil && *p.SuppressUntil < 0 {
		return ValidationError("suppress_until must not be negative")
	}
	return p.Action().validate()
}

// Acknowledge updates problem events (acknowledge, close, add message, change
// severity, suppress, ...) and returns the affected event ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/event/acknowledge
func (s EventAPI) Acknowledge(ctx context.Context, params EventAcknowledgeParams) (IDReceipt[EventID], error) {
	return mutateObjectIDs[EventID](ctx, s.client, "event.acknowledge", "eventids", params, false)
}

// EventObject identifies the source object represented by an event group.
type EventObject struct {
	ObjectID EventObjectID `json:"objectid"`
}

// GroupByObject returns source object IDs matching the supplied filters.
// Grouped rows have no event IDs and cannot be used as individual events.
func (s EventAPI) GroupByObject(ctx context.Context, p EventCountParams) ([]EventObject, error) {
	if err := validateQueryValues(p); err != nil {
		return nil, requestError("event.get", ErrorKindInvalidParams, err)
	}
	return getList[EventObject](ctx, s.client, "event.get", struct {
		EventCountParams
		GroupBy []string `json:"groupBy"`
	}{p, []string{"objectid"}})
}

// EventGroupCount is a grouped event.get count, keyed by the source object.
type EventGroupCount struct {
	ObjectID  EventObjectID `json:"objectid"`
	RowsCount string        `json:"rowscount"`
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

// TriggerItemsResult identifies the source trigger and all its selected items.
// Each item includes its ID, host ID, name and key.
type TriggerItemsResult struct {
	EventID   EventID
	TriggerID TriggerID
	Items     []Item
}

// TriggerItems resolves a visible trigger event and its items in two reads.
// ErrTriggerUnavailable covers inaccessible events, other event sources and
// inaccessible triggers. No item is chosen on behalf of the caller.
func (s EventAPI) TriggerItems(ctx context.Context, id EventID) (TriggerItemsResult, error) {
	const method = "event.get"
	if err := s.client.checkRequest(ctx, method); err != nil {
		return TriggerItemsResult{}, err
	}
	if err := requireWriteID(id, "eventid"); err != nil {
		return TriggerItemsResult{}, requestError(method, ErrorKindInvalidParams, err)
	}
	ctx = s.client.bindCredentials(ctx)
	events, err := getProjection(ctx, s.client, method, EventGetParams{
		EventIDs: []EventID{id}, Output: Fields("eventid", "source", "object", "objectid"),
	}, decodeTriggerEvent)
	if err != nil {
		return TriggerItemsResult{}, err
	}
	if err := s.client.checkRead(ctx, method); err != nil {
		return TriggerItemsResult{}, err
	}
	trigger, err := sourceTrigger(events, id)
	if err != nil {
		return TriggerItemsResult{}, err
	}
	rows, err := getProjection(ctx, s.client, "trigger.get", TriggerGetParams{
		TriggerIDs: []TriggerID{trigger}, Output: Fields("triggerid"), SelectItems: Fields("itemid", "hostid", "name", "key_"),
	}, decodeTriggerItems)
	if err != nil {
		return TriggerItemsResult{}, err
	}
	if err := s.client.checkRead(ctx, "trigger.get"); err != nil {
		return TriggerItemsResult{}, err
	}
	if len(rows) == 0 {
		return TriggerItemsResult{}, ErrTriggerUnavailable
	}
	if len(rows) != 1 || canonicalID(rows[0].TriggerID) != canonicalID(trigger) || rows[0].Items == nil {
		return TriggerItemsResult{}, requestError("trigger.get", ErrorKindProtocol, errResultIdentity)
	}
	seen := make(map[string]bool, len(rows[0].Items))
	for _, item := range rows[0].Items {
		key := canonicalID(item.ItemID)
		if !positiveDecimalID(item.ItemID) || !positiveDecimalID(item.HostID) || seen[key] {
			return TriggerItemsResult{}, requestError("trigger.get", ErrorKindProtocol, errResultIdentity)
		}
		seen[key] = true
	}
	return TriggerItemsResult{EventID: events[0].EventID, TriggerID: rows[0].TriggerID, Items: rows[0].Items}, nil
}

func decodeTriggerEvent(raw []byte, row *Event) error {
	return decodeProtocolObject(raw, map[string]any{
		"eventid": &row.EventID, "source": &row.Source, "object": &row.Object, "objectid": &row.ObjectID,
	})
}

func decodeTriggerItems(raw []byte, row *Trigger) error {
	var items json.RawMessage
	if err := decodeProtocolObject(raw, map[string]any{"triggerid": &row.TriggerID, "items": &items}); err != nil {
		return err
	}
	if items == nil {
		return errResultIdentity
	}
	selected, err := decodeObjectRows(items, func(raw []byte, item *Item) error {
		return decodeProtocolObject(raw, map[string]any{
			"itemid": &item.ItemID, "hostid": &item.HostID, "name": &item.Name, "key_": &item.Key,
		})
	})
	if err != nil {
		return err
	}
	row.Items = selected
	return nil
}

func sourceTrigger(events []Event, id EventID) (TriggerID, error) {
	if len(events) == 0 {
		return "", ErrTriggerUnavailable
	}
	event := events[0]
	if len(events) != 1 || canonicalID(event.EventID) != canonicalID(id) || event.Source == "" || event.Object == "" || !positiveDecimalID(event.ObjectID) {
		return "", requestError("event.get", ErrorKindProtocol, errResultIdentity)
	}
	if event.Source != "0" || event.Object != "0" {
		return "", ErrTriggerUnavailable
	}
	return TriggerID(event.ObjectID), nil
}
