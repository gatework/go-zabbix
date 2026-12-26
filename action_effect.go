package zabbix

import "encoding/json"

// ActionEffect is a single action operation. Choose SendMessage, RunScript,
// HostOperation, ChangeHostGroups, ChangeTemplates, ChangeHostTags or
// ActionInventoryInput. Their payloads determine the operation type.
type ActionEffect interface{ actionEffect() }

// ActionNotification is a recovery or update operation. SendMessage and
// RunScript address explicit targets. NotifyParticipants addresses everyone
// involved in the problem, using the appropriate phase of the action.
type ActionNotification interface{ actionNotification() }

// SendMessage sends one message to the specified users and user groups.
type SendMessage struct {
	Message ActionMessageInput
	Users   []UserRef
	Groups  []UserGroupRef
}

// RunScript runs a global script. Service actions omit the targets. For
// other actions use HostID "0" to address the current host.
type RunScript struct {
	Script ScriptRef
	Groups []HostGroupRef
	Hosts  []ActionHostInput
}

// NotifyParticipants sends a recovery or update message to previous recipients.
type NotifyParticipants struct {
	Message ActionMessageInput
}

// HostOperation changes the discovered host without an additional payload.
type HostOperation int

// Available operations on a discovered host.
const (
	HostOperationUnset   HostOperation = 0
	HostOperationAdd     HostOperation = 2
	HostOperationRemove  HostOperation = 3
	HostOperationEnable  HostOperation = 8
	HostOperationDisable HostOperation = 9
)

// Valid reports whether op performs a supported host operation.
func (op HostOperation) Valid() bool {
	return op == HostOperationAdd || op == HostOperationRemove || op == HostOperationEnable || op == HostOperationDisable
}

// ChangeHostGroups adds the host to Groups or removes it when Remove is set.
type ChangeHostGroups struct {
	Groups []HostGroupRef
	Remove bool
}

// ChangeTemplates links Templates to the host or unlinks them when Unlink is set.
type ChangeTemplates struct {
	Templates []TemplateRef
	Unlink    bool
}

// ChangeHostTags adds Tags to the host or removes them when Remove is set.
type ChangeHostTags struct {
	Tags   []TagInput
	Remove bool
}

// ActionInventoryInput selects manual (0) or automatic (1) inventory.
type ActionInventoryInput struct {
	InventoryMode int `json:"inventory_mode"`
}

func (SendMessage) actionEffect()              {}
func (SendMessage) actionNotification()        {}
func (RunScript) actionEffect()                {}
func (RunScript) actionNotification()          {}
func (NotifyParticipants) actionNotification() {}
func (HostOperation) actionEffect()            {}
func (ChangeHostGroups) actionEffect()         {}
func (ChangeTemplates) actionEffect()          {}
func (ChangeHostTags) actionEffect()           {}
func (ActionInventoryInput) actionEffect()     {}

// ActionOperationInput configures a normal operation and optional escalation.
// A step range requires both bounds. Zero for EscStepTo means no upper limit.
type ActionOperationInput struct {
	Operation    ActionEffect                    `json:"-"`
	EscPeriod    *string                         `json:"esc_period,omitempty"`
	EscStepFrom  *int                            `json:"esc_step_from,omitempty"`
	EscStepTo    *int                            `json:"esc_step_to,omitempty"`
	EvalType     *int                            `json:"evaltype,omitempty"`
	OpConditions []ActionOperationConditionInput `json:"opconditions,omitzero"`
}

// ActionRecoveryOperationInput selects a notification sent on recovery.
type ActionRecoveryOperationInput struct {
	Operation ActionNotification `json:"-"`
}

// ActionUpdateOperationInput selects a notification sent on a problem update.
type ActionUpdateOperationInput struct {
	Operation ActionNotification `json:"-"`
}

type actionPayload struct {
	Kind          int                   `json:"operationtype"`
	Command       *ScriptRef            `json:"opcommand,omitempty"`
	CommandGroups []HostGroupRef        `json:"opcommand_grp,omitzero"`
	CommandHosts  []ActionHostInput     `json:"opcommand_hst,omitzero"`
	Groups        []HostGroupRef        `json:"opgroup,omitzero"`
	Message       *ActionMessageInput   `json:"opmessage,omitempty"`
	MessageGroups []UserGroupRef        `json:"opmessage_grp,omitzero"`
	Users         []UserRef             `json:"opmessage_usr,omitzero"`
	Templates     []TemplateRef         `json:"optemplate,omitzero"`
	Inventory     *ActionInventoryInput `json:"opinventory,omitempty"`
	Tags          []TagInput            `json:"optag,omitzero"`
}

// MarshalJSON derives operationtype and flattens the payload into the operation.
func (p ActionOperationInput) MarshalJSON() ([]byte, error) {
	payload, err := p.payload(nil)
	if err != nil {
		return nil, err
	}
	type escalation ActionOperationInput
	return json.Marshal(struct {
		actionPayload
		escalation
	}{payload, escalation(p)})
}

// MarshalJSON encodes a recovery notification.
func (p ActionRecoveryOperationInput) MarshalJSON() ([]byte, error) {
	payload, err := notificationPayload(p.Operation, 11, nil)
	if err != nil {
		return nil, err
	}
	return json.Marshal(payload)
}

// MarshalJSON encodes an update notification.
func (p ActionUpdateOperationInput) MarshalJSON() ([]byte, error) {
	payload, err := notificationPayload(p.Operation, 12, nil)
	if err != nil {
		return nil, err
	}
	return json.Marshal(payload)
}

func (p ActionOperationInput) validate() error {
	_, err := p.payload(nil)
	return err
}

func (p ActionOperationInput) payload(source *EventSource) (actionPayload, error) {
	if (p.EscStepFrom == nil) != (p.EscStepTo == nil) {
		return actionPayload{}, ValidationError("escalation requires both step bounds")
	}
	if p.EscStepFrom != nil {
		from, to := *p.EscStepFrom, *p.EscStepTo
		if from < 1 || from > 99999 || to < 0 || to > 99999 || to != 0 && from > to {
			return actionPayload{}, ValidationError("invalid escalation step range")
		}
	}
	if p.EvalType != nil && (*p.EvalType < 0 || *p.EvalType > 2) {
		return actionPayload{}, ValidationError("invalid operation condition evaluation")
	}
	if source != nil && (*source == EventSourceDiscovery || *source == EventSourceAutoregistration) && (p.EscPeriod != nil || p.EscStepFrom != nil) {
		return actionPayload{}, ValidationError("discovery and autoregistration cannot have escalation steps")
	}
	if source != nil && *source != EventSourceTrigger && (p.OpConditions != nil || p.EvalType != nil) {
		return actionPayload{}, ValidationError("operation conditions require a trigger action")
	}
	if err := checkLinks(p.OpConditions); err != nil {
		return actionPayload{}, err
	}
	if op, ok := p.Operation.(ActionNotification); ok {
		return notificationPayload(op, 0, source)
	}
	if source != nil && *source != EventSourceDiscovery && *source != EventSourceAutoregistration {
		return actionPayload{}, ValidationError("host operations require discovery or autoregistration")
	}
	return discoveredHostPayload(p.Operation)
}

func notificationPayload(op ActionNotification, phase int, source *EventSource) (actionPayload, error) {
	switch n := op.(type) {
	case SendMessage:
		if len(n.Users)+len(n.Groups) == 0 {
			return actionPayload{}, ValidationError("message operations require recipients")
		}
		if err := checkLinks(n.Groups); err != nil {
			return actionPayload{}, err
		}
		if err := checkLinks(n.Users); err != nil {
			return actionPayload{}, err
		}
		return actionPayload{Kind: 0, Message: &n.Message, MessageGroups: n.Groups, Users: n.Users}, n.Message.validate()
	case RunScript:
		return n.payload(source)
	case NotifyParticipants:
		if phase == 0 {
			return actionPayload{}, ValidationError("participant messages require recovery or update")
		}
		if phase == 11 && n.Message.MediaTypeID != nil {
			return actionPayload{}, ValidationError("recovery to participants cannot select media")
		}
		return actionPayload{Kind: phase, Message: &n.Message}, n.Message.validate()
	case *SendMessage:
		if n != nil {
			return notificationPayload(*n, phase, source)
		}
	case *RunScript:
		if n != nil {
			return notificationPayload(*n, phase, source)
		}
	case *NotifyParticipants:
		if n != nil {
			return notificationPayload(*n, phase, source)
		}
	}
	return actionPayload{}, ValidationError("a supported non-nil notification is required")
}

func (s RunScript) payload(source *EventSource) (actionPayload, error) {
	if err := s.Script.validate(); err != nil {
		return actionPayload{}, err
	}
	if err := checkLinks(s.Hosts); err != nil {
		return actionPayload{}, err
	}
	if err := checkLinks(s.Groups); err != nil {
		return actionPayload{}, err
	}
	if source != nil {
		if *source == EventSourceInternal {
			return actionPayload{}, ValidationError("internal events do not support scripts")
		}
		if *source == EventSourceService && (s.Hosts != nil || s.Groups != nil) {
			return actionPayload{}, ValidationError("service scripts cannot select hosts or groups")
		}
		if *source != EventSourceService && len(s.Hosts)+len(s.Groups) == 0 {
			return actionPayload{}, ValidationError("script operations require targets")
		}
	}
	return actionPayload{Kind: 1, Command: &s.Script, CommandHosts: s.Hosts, CommandGroups: s.Groups}, nil
}

func discoveredHostPayload(op ActionEffect) (actionPayload, error) {
	switch h := op.(type) {
	case HostOperation:
		if !h.Valid() {
			return actionPayload{}, ValidationError("invalid host operation")
		}
		return actionPayload{Kind: int(h)}, nil
	case ChangeHostGroups:
		if len(h.Groups) == 0 {
			return actionPayload{}, ValidationError("host group operations require groups")
		}
		kind := 4
		if h.Remove {
			kind = 5
		}
		return actionPayload{Kind: kind, Groups: h.Groups}, checkLinks(h.Groups)
	case ChangeTemplates:
		if len(h.Templates) == 0 {
			return actionPayload{}, ValidationError("template operations require templates")
		}
		kind := 6
		if h.Unlink {
			kind = 7
		}
		return actionPayload{Kind: kind, Templates: h.Templates}, checkLinks(h.Templates)
	case ActionInventoryInput:
		if h.InventoryMode != 0 && h.InventoryMode != 1 {
			return actionPayload{}, ValidationError("invalid inventory mode")
		}
		return actionPayload{Kind: 10, Inventory: &h}, nil
	case ChangeHostTags:
		if len(h.Tags) == 0 {
			return actionPayload{}, ValidationError("host tag operations require tags")
		}
		kind := 13
		if h.Remove {
			kind = 14
		}
		return actionPayload{Kind: kind, Tags: h.Tags}, checkLinks(h.Tags)
	case *HostOperation:
		if h != nil {
			return discoveredHostPayload(*h)
		}
	case *ChangeHostGroups:
		if h != nil {
			return discoveredHostPayload(*h)
		}
	case *ChangeTemplates:
		if h != nil {
			return discoveredHostPayload(*h)
		}
	case *ActionInventoryInput:
		if h != nil {
			return discoveredHostPayload(*h)
		}
	case *ChangeHostTags:
		if h != nil {
			return discoveredHostPayload(*h)
		}
	}
	return actionPayload{}, ValidationError("a supported non-nil action operation is required")
}

func checkActionOperations(source *EventSource, operations []ActionOperationInput, recovery []ActionRecoveryOperationInput, updates []ActionUpdateOperationInput) error {
	if source != nil {
		if !source.Valid() {
			return ValidationError("invalid action event source")
		}
		if (*source == EventSourceDiscovery || *source == EventSourceAutoregistration) && (len(recovery) > 0 || len(updates) > 0) {
			return ValidationError("discovery and autoregistration support normal operations only")
		}
		if *source == EventSourceInternal && len(updates) > 0 {
			return ValidationError("internal events do not support update operations")
		}
	}
	seen := make(map[int]bool)
	for _, op := range operations {
		payload, err := op.payload(source)
		if err != nil {
			return err
		}
		// Host lifecycle and inventory changes occur once per action.
		if HostOperation(payload.Kind).Valid() || payload.Kind == 10 {
			if seen[payload.Kind] {
				return ValidationError("duplicate host operation")
			}
			seen[payload.Kind] = true
		}
	}
	for _, op := range recovery {
		if _, err := notificationPayload(op.Operation, 11, source); err != nil {
			return err
		}
	}
	for _, op := range updates {
		if _, err := notificationPayload(op.Operation, 12, source); err != nil {
			return err
		}
	}
	return nil
}
