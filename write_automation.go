package zabbix

import "strings"

// ScriptParameterInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/object
type ScriptParameterInput struct {
	Name  string  `json:"name"`
	Value *string `json:"value,omitempty"`
}

func (p ScriptParameterInput) validate() error {
	if p.Name == "" {
		return ValidationError("scriptparameterinput.name is required")
	}
	return nil
}

func validateEventFormula(eval int, formula *string) error {
	if eval < 0 || eval > 3 || (eval == 3) != (formula != nil && *formula != "") {
		return ValidationError("invalid event condition evaluation or formula")
	}
	return nil
}

// CorrelationFilterInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationFilterInput struct {
	EvalType   int                         `json:"evaltype"`
	Formula    *string                     `json:"formula,omitempty"`
	Conditions []CorrelationConditionInput `json:"conditions"`
}

func (p CorrelationFilterInput) validate() error {
	if err := validateEventFormula(p.EvalType, p.Formula); err != nil {
		return err
	}
	if len(p.Conditions) == 0 {
		return ValidationError("correlationfilterinput.conditions must not be empty")
	}
	if p.EvalType != 3 && p.Formula != nil {
		return ValidationError("correlation formula requires custom evaluation")
	}
	seen := make(map[string]bool)
	for _, cond := range p.Conditions {
		if err := cond.validate(); err != nil {
			return err
		}
		if (p.EvalType == 3) != (cond.FormulaID != nil) {
			return ValidationError("correlation formula ID requires custom evaluation")
		}
		if id := cond.FormulaID; id != nil {
			if *id == "" || strings.Trim(*id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" || seen[*id] {
				return ValidationError("correlation formula IDs must be distinct uppercase letters")
			}
			seen[*id] = true
		}
	}
	return nil
}

// CorrelationConditionType selects which events and properties to compare.
type CorrelationConditionType int

// Event correlation predicates.
const (
	CorrelationOldEventTag CorrelationConditionType = iota
	CorrelationNewEventTag
	CorrelationNewEventHostGroup
	CorrelationEventTagPair
	CorrelationOldEventTagValue
	CorrelationNewEventTagValue
)

// CorrelationConditionInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationConditionInput struct {
	Type      CorrelationConditionType `json:"type"`
	Tag       *string                  `json:"tag,omitempty"`
	OldTag    *string                  `json:"oldtag,omitempty"`
	NewTag    *string                  `json:"newtag,omitempty"`
	Value     *string                  `json:"value,omitempty"`
	FormulaID *string                  `json:"formulaid,omitempty"`
	Operator  *int                     `json:"operator,omitempty"`
	GroupID   *HostGroupID             `json:"groupid,omitempty"`
}

func (p CorrelationConditionInput) validate() error {
	maxOperator := 0
	switch p.Type {
	case CorrelationOldEventTag, CorrelationNewEventTag, CorrelationOldEventTagValue, CorrelationNewEventTagValue:
		if p.Tag == nil || *p.Tag == "" || p.GroupID != nil || p.OldTag != nil || p.NewTag != nil || (p.Value != nil) != (p.Type == CorrelationOldEventTagValue || p.Type == CorrelationNewEventTagValue) {
			return ValidationError("invalid correlation tag condition")
		}
		if p.Value != nil {
			maxOperator = 3
		}
	case CorrelationNewEventHostGroup:
		if p.GroupID == nil || p.Tag != nil || p.Value != nil || p.OldTag != nil || p.NewTag != nil {
			return ValidationError("correlation host group condition requires only a group")
		}
		if err := requireWriteID(*p.GroupID, "groupid"); err != nil {
			return err
		}
		maxOperator = 1
	case CorrelationEventTagPair:
		if p.OldTag == nil || *p.OldTag == "" || p.NewTag == nil || *p.NewTag == "" || p.Value != nil || p.Tag != nil || p.GroupID != nil {
			return ValidationError("correlation tag pair requires only old and new tags")
		}
	default:
		return ValidationError("invalid correlation condition type")
	}
	if p.Operator != nil && (*p.Operator < 0 || *p.Operator > maxOperator) {
		return ValidationError("invalid correlation operator")
	}
	return nil
}

// CorrelationOperationType identifies which side of a matched pair to close.
type CorrelationOperationType int

// A correlation can close each side at most once.
const (
	CorrelationCloseOldEvent CorrelationOperationType = iota
	CorrelationCloseNewEvent
)

// CorrelationOperationInput selects an event to close.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationOperationInput struct {
	Type CorrelationOperationType `json:"type"`
}

func (p CorrelationOperationInput) validate() error {
	if p.Type != CorrelationCloseOldEvent && p.Type != CorrelationCloseNewEvent {
		return ValidationError("correlation operation must close an old or new event")
	}
	return nil
}

// ActionFilterInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionFilterInput struct {
	EvalType   int                    `json:"evaltype"`
	Formula    *string                `json:"formula,omitempty"`
	Conditions []ActionConditionInput `json:"conditions"`
}

func (p ActionFilterInput) validate() error {
	if err := validateEventFormula(p.EvalType, p.Formula); err != nil {
		return err
	}
	if p.Conditions == nil {
		return ValidationError("actionfilterinput.conditions is required")
	}
	for _, value := range p.Conditions {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// ActionConditionInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionConditionInput struct {
	ConditionType int     `json:"conditiontype"`
	Operator      *int    `json:"operator,omitempty"`
	Value         string  `json:"value"`
	Value2        *string `json:"value2,omitempty"`
	FormulaID     *string `json:"formulaid,omitempty"`
}

func (p ActionConditionInput) validate() error {
	if p.ConditionType < 0 || p.Operator != nil && (*p.Operator < 0 || *p.Operator > 13) {
		return ValidationError("invalid action condition")
	}
	if p.ConditionType == 26 && (p.Value2 == nil || *p.Value2 == "") {
		return ValidationError("a tag value condition requires the tag name")
	}
	return nil
}

// ActionMessageInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionMessageInput struct {
	DefaultMsg  *int         `json:"default_msg,omitempty"`
	MediaTypeID *MediaTypeID `json:"mediatypeid,omitempty"`
	Subject     *string      `json:"subject,omitempty"`
	Message     *string      `json:"message,omitempty"`
}

func (p ActionMessageInput) validate() error {
	if p.MediaTypeID != nil && *p.MediaTypeID != "0" {
		if err := requireWriteID(*p.MediaTypeID, "mediatypeid"); err != nil {
			return err
		}
	}
	if p.DefaultMsg != nil && *p.DefaultMsg != 0 && *p.DefaultMsg != 1 {
		return ValidationError("invalid message mode")
	}
	if (p.Message != nil || p.Subject != nil) && (p.DefaultMsg == nil || *p.DefaultMsg != 0) {
		return ValidationError("custom message fields require default_msg zero")
	}
	return nil
}

// ActionOperationConditionInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionOperationConditionInput struct {
	ConditionType int    `json:"conditiontype"`
	Value         string `json:"value"`
	Operator      *int   `json:"operator,omitempty"`
}

func (p ActionOperationConditionInput) validate() error {
	if p.ConditionType != 14 || (p.Value != "0" && p.Value != "1") || (p.Operator != nil && *p.Operator != 0) {
		return ValidationError("invalid event acknowledgement condition")
	}
	return nil
}

// ActionHostInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionHostInput struct {
	HostID HostID `json:"hostid"`
}

func (p ActionHostInput) validate() error {
	if p.HostID != "0" {
		if err := requireWriteID(p.HostID, "ActionHostInput.HostID"); err != nil {
			return err
		}
	}
	return nil
}

// EventSource describes the origin of events that an action handles.
type EventSource int

// Event sources supported by Zabbix actions.
const (
	EventSourceTrigger EventSource = iota
	EventSourceDiscovery
	EventSourceAutoregistration
	EventSourceInternal
	EventSourceService
)

// Valid reports whether the event source is recognized.
func (s EventSource) Valid() bool { return s >= EventSourceTrigger && s <= EventSourceService }

// ActionCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionCreateParams struct {
	Name               string                         `json:"name"`
	EventSource        EventSource                    `json:"eventsource"`
	Status             *int                           `json:"status,omitempty"`
	EscPeriod          *string                        `json:"esc_period,omitempty"`
	PauseSuppressed    *int                           `json:"pause_suppressed,omitempty"`
	PauseSymptoms      *int                           `json:"pause_symptoms,omitempty"`
	NotifyIfCanceled   *int                           `json:"notify_if_canceled,omitempty"`
	Operations         []ActionOperationInput         `json:"operations,omitzero"`
	RecoveryOperations []ActionRecoveryOperationInput `json:"recovery_operations,omitzero"`
	UpdateOperations   []ActionUpdateOperationInput   `json:"update_operations,omitzero"`
	Filter             *ActionFilterInput             `json:"filter,omitempty"`
}

func (p ActionCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("actioncreateparams.name is required")
	}
	if err := checkActionOperations(&p.EventSource, p.Operations, p.RecoveryOperations, p.UpdateOperations); err != nil {
		return err
	}
	if p.Filter != nil {
		if err := p.Filter.validate(); err != nil {
			return err
		}
	}
	if len(p.Operations) == 0 && len(p.RecoveryOperations) == 0 && len(p.UpdateOperations) == 0 {
		return ValidationError("action requires at least one operation")
	}
	return nil
}

// ActionUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionUpdateParams struct {
	ActionID           ActionID                       `json:"actionid"`
	Name               *string                        `json:"name,omitempty"`
	Status             *int                           `json:"status,omitempty"`
	EscPeriod          *string                        `json:"esc_period,omitempty"`
	PauseSuppressed    *int                           `json:"pause_suppressed,omitempty"`
	PauseSymptoms      *int                           `json:"pause_symptoms,omitempty"`
	NotifyIfCanceled   *int                           `json:"notify_if_canceled,omitempty"`
	Operations         []ActionOperationInput         `json:"operations,omitzero"`
	RecoveryOperations []ActionRecoveryOperationInput `json:"recovery_operations,omitzero"`
	UpdateOperations   []ActionUpdateOperationInput   `json:"update_operations,omitzero"`
	Filter             *ActionFilterInput             `json:"filter,omitempty"`
}

func (p ActionUpdateParams) validate() error {
	if err := requireWriteID(p.ActionID, "ActionUpdateParams.ActionID"); err != nil {
		return err
	}
	if err := checkActionOperations(nil, p.Operations, p.RecoveryOperations, p.UpdateOperations); err != nil {
		return err
	}
	if p.Filter != nil {
		if err := p.Filter.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ActionUpdateParams) writeID() ActionID { return p.ActionID }

// CorrelationCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationCreateParams struct {
	Name        string                      `json:"name"`
	Description *string                     `json:"description,omitempty"`
	Status      *int                        `json:"status,omitempty"`
	Filter      *CorrelationFilterInput     `json:"filter"`
	Operations  []CorrelationOperationInput `json:"operations"`
}

func (p CorrelationCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("correlationcreateparams.name is required")
	}
	if p.Filter == nil {
		return ValidationError("correlationcreateparams.filter is required")
	}
	return validateCorrelation(p.Status, p.Filter, p.Operations, true)
}

// CorrelationUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationUpdateParams struct {
	CorrelationID CorrelationID               `json:"correlationid"`
	Name          *string                     `json:"name,omitempty"`
	Description   *string                     `json:"description,omitempty"`
	Status        *int                        `json:"status,omitempty"`
	Filter        *CorrelationFilterInput     `json:"filter,omitempty"`
	Operations    []CorrelationOperationInput `json:"operations,omitzero"`
}

func (p CorrelationUpdateParams) validate() error {
	if err := requireWriteID(p.CorrelationID, "CorrelationUpdateParams.CorrelationID"); err != nil {
		return err
	}
	return validateCorrelation(p.Status, p.Filter, p.Operations, false)
}

func validateCorrelation(status *int, filter *CorrelationFilterInput, operations []CorrelationOperationInput, create bool) error {
	if !validWriteFlags(status) {
		return ValidationError("invalid correlation status")
	}
	if filter != nil {
		if err := filter.validate(); err != nil {
			return err
		}
	}
	if operations == nil && !create {
		return nil
	}
	if len(operations) == 0 {
		return ValidationError("correlation requires at least one operation")
	}
	var seen [2]bool
	for _, operation := range operations {
		if err := operation.validate(); err != nil {
			return err
		}
		if seen[operation.Type] {
			return ValidationError("duplicate correlation operation")
		}
		seen[operation.Type] = true
	}
	return nil
}

func (p CorrelationUpdateParams) writeID() CorrelationID { return p.CorrelationID }

// ScriptCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/object
type ScriptCreateParams struct {
	Name                     string                 `json:"name"`
	Command                  *string                `json:"command,omitempty"`
	HostAccess               *int                   `json:"host_access,omitempty"`
	UsrGrpID                 *UserGroupID           `json:"usrgrpid,omitempty"`
	GroupID                  *HostGroupID           `json:"groupid,omitempty"`
	Description              *string                `json:"description,omitempty"`
	Confirmation             *string                `json:"confirmation,omitempty"`
	Type                     int                    `json:"type"`
	ExecuteOn                *int                   `json:"execute_on,omitempty"`
	Timeout                  *string                `json:"timeout,omitempty"`
	Scope                    int                    `json:"scope"`
	Port                     *string                `json:"port,omitempty"`
	AuthType                 *int                   `json:"authtype,omitempty"`
	Username                 *string                `json:"username,omitempty"`
	Password                 *string                `json:"password,omitempty"`
	PublicKey                *string                `json:"publickey,omitempty"`
	PrivateKey               *string                `json:"privatekey,omitempty"`
	MenuPath                 *string                `json:"menu_path,omitempty"`
	URL                      *string                `json:"url,omitempty"`
	NewWindow                *int                   `json:"new_window,omitempty"`
	ManualInput              *int                   `json:"manualinput,omitempty"`
	ManualInputPrompt        *string                `json:"manualinput_prompt,omitempty"`
	ManualInputValidator     *string                `json:"manualinput_validator,omitempty"`
	ManualInputValidatorType *int                   `json:"manualinput_validator_type,omitempty"`
	ManualInputDefaultValue  *string                `json:"manualinput_default_value,omitempty"`
	Parameters               []ScriptParameterInput `json:"parameters,omitzero"`
}

func (p ScriptCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("scriptcreateparams.name is required")
	}
	return validateScriptPermissions(&p.Scope, &p.Type, p.HostAccess, p.GroupID, p.UsrGrpID, p.Parameters)
}

// ScriptUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/object
type ScriptUpdateParams struct {
	ScriptID                 ScriptID               `json:"scriptid"`
	Name                     *string                `json:"name,omitempty"`
	Command                  *string                `json:"command,omitempty"`
	HostAccess               *int                   `json:"host_access,omitempty"`
	UsrGrpID                 *UserGroupID           `json:"usrgrpid,omitempty"`
	GroupID                  *HostGroupID           `json:"groupid,omitempty"`
	Description              *string                `json:"description,omitempty"`
	Confirmation             *string                `json:"confirmation,omitempty"`
	Type                     *int                   `json:"type,omitempty"`
	ExecuteOn                *int                   `json:"execute_on,omitempty"`
	Timeout                  *string                `json:"timeout,omitempty"`
	Scope                    *int                   `json:"scope,omitempty"`
	Port                     *string                `json:"port,omitempty"`
	AuthType                 *int                   `json:"authtype,omitempty"`
	Username                 *string                `json:"username,omitempty"`
	Password                 *string                `json:"password,omitempty"`
	PublicKey                *string                `json:"publickey,omitempty"`
	PrivateKey               *string                `json:"privatekey,omitempty"`
	MenuPath                 *string                `json:"menu_path,omitempty"`
	URL                      *string                `json:"url,omitempty"`
	NewWindow                *int                   `json:"new_window,omitempty"`
	ManualInput              *int                   `json:"manualinput,omitempty"`
	ManualInputPrompt        *string                `json:"manualinput_prompt,omitempty"`
	ManualInputValidator     *string                `json:"manualinput_validator,omitempty"`
	ManualInputValidatorType *int                   `json:"manualinput_validator_type,omitempty"`
	ManualInputDefaultValue  *string                `json:"manualinput_default_value,omitempty"`
	Parameters               []ScriptParameterInput `json:"parameters,omitzero"`
}

func (p ScriptUpdateParams) validate() error {
	if err := requireWriteID(p.ScriptID, "ScriptUpdateParams.ScriptID"); err != nil {
		return err
	}
	return validateScriptPermissions(p.Scope, p.Type, p.HostAccess, p.GroupID, p.UsrGrpID, p.Parameters)
}

func (p ScriptUpdateParams) writeID() ScriptID { return p.ScriptID }
