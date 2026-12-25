package zabbix

import "context"

// ActionAPI wraps the "action" API namespace.
type ActionAPI struct{ client *Client }

// Action returns the action service.
func (c *Client) Action() ActionAPI { return ActionAPI{c} }

// Action object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type Action struct {
	ActionID           string                       `json:"actionid,omitempty"`
	Name               string                       `json:"name,omitempty"`
	EventSource        string                       `json:"eventsource,omitempty"`
	Status             string                       `json:"status,omitempty"`
	EscPeriod          string                       `json:"esc_period,omitempty"`
	PauseSuppressed    string                       `json:"pause_suppressed,omitempty"`
	PauseSymptoms      string                       `json:"pause_symptoms,omitempty"`
	NotifyIfCanceled   string                       `json:"notify_if_canceled,omitempty"`
	Operations         []ActionOperation            `json:"operations,omitempty"`
	RecoveryOperations []ActionRecoveryOperation    `json:"recovery_operations,omitempty"`
	UpdateOperations   []ActionUpdateOperation      `json:"update_operations,omitempty"`
	Filter             SelectedObject[ActionFilter] `json:"filter,omitzero"`
}

// ActionFilter is the condition filter of an action.
type ActionFilter struct {
	EvalType    string            `json:"evaltype,omitempty"`
	Formula     string            `json:"formula,omitempty"`
	EvalFormula string            `json:"eval_formula,omitempty"`
	Conditions  []ActionCondition `json:"conditions,omitempty"`
}

// ActionCondition is a single condition inside an ActionFilter.
type ActionCondition struct {
	ConditionType string `json:"conditiontype,omitempty"`
	Operator      string `json:"operator,omitempty"`
	Value         string `json:"value,omitempty"`
	Value2        string `json:"value2,omitempty"`
	FormulaID     string `json:"formulaid,omitempty"`
}

// ActionOperation is an operation performed when an action triggers.
type ActionOperation struct {
	OperationID   string                          `json:"operationid,omitempty"`
	OperationType string                          `json:"operationtype,omitempty"`
	EscPeriod     string                          `json:"esc_period,omitempty"`
	EscStepFrom   string                          `json:"esc_step_from,omitempty"`
	EscStepTo     string                          `json:"esc_step_to,omitempty"`
	EvalType      string                          `json:"evaltype,omitempty"`
	OpMessage     SelectedObject[ActionOpMessage] `json:"opmessage,omitzero"`
	OpMessageGrp  []ActionMessageGroup            `json:"opmessage_grp,omitzero"`
	OpMessageUsr  []ActionMessageUser             `json:"opmessage_usr,omitzero"`
	OpCommand     SelectedObject[ActionCommand]   `json:"opcommand,omitzero"`
	OpCommandGrp  []ActionCommandGroup            `json:"opcommand_grp,omitzero"`
	OpCommandHst  []ActionCommandHost             `json:"opcommand_hst,omitzero"`
	OpConditions  []ActionOperationCondition      `json:"opconditions,omitzero"`
}

// ActionMessageGroup is a user group selected for notification.
type ActionMessageGroup struct {
	OpMessageGroupID string `json:"opmessage_grpid,omitempty"`
	UsrGrpID         string `json:"usrgrpid,omitempty"`
}

// ActionMessageUser is a user selected for notification.
type ActionMessageUser struct {
	OpMessageUserID string `json:"opmessage_usrid,omitempty"`
	UserID          string `json:"userid,omitempty"`
}

// ActionCommand identifies the script selected for execution.
type ActionCommand struct {
	ScriptID string `json:"scriptid,omitempty"`
}

// ActionCommandGroup is a host group targeted by an action command.
type ActionCommandGroup struct {
	OpCommandGroupID string `json:"opcommand_grpid,omitempty"`
	GroupID          string `json:"groupid,omitempty"`
}

// ActionCommandHost is an execution target. A zero host ID denotes the current host.
type ActionCommandHost struct {
	OpCommandHostID string `json:"opcommand_hstid,omitempty"`
	HostID          string `json:"hostid,omitempty"`
}

// ActionOperationCondition describes when an action operation applies.
type ActionOperationCondition struct {
	OpConditionID string `json:"opconditionid,omitempty"`
	ConditionType string `json:"conditiontype,omitempty"`
	Operator      string `json:"operator,omitempty"`
	Value         string `json:"value,omitempty"`
}

// ActionOpMessage is the message settings of an action operation.
type ActionOpMessage struct {
	DefaultMsg  string `json:"default_msg,omitempty"`
	MediaTypeID string `json:"mediatypeid,omitempty"`
	Subject     string `json:"subject,omitempty"`
	Message     string `json:"message,omitempty"`
}

// ActionRecoveryOperation is an operation performed on problem recovery.
type ActionRecoveryOperation struct {
	OperationID   string                          `json:"operationid,omitempty"`
	OperationType string                          `json:"operationtype,omitempty"`
	OpMessage     SelectedObject[ActionOpMessage] `json:"opmessage,omitzero"`
	OpMessageGrp  []ActionMessageGroup            `json:"opmessage_grp,omitzero"`
	OpMessageUsr  []ActionMessageUser             `json:"opmessage_usr,omitzero"`
	OpCommand     SelectedObject[ActionCommand]   `json:"opcommand,omitzero"`
	OpCommandGrp  []ActionCommandGroup            `json:"opcommand_grp,omitzero"`
	OpCommandHst  []ActionCommandHost             `json:"opcommand_hst,omitzero"`
}

// ActionUpdateOperation is an operation performed on problem update.
type ActionUpdateOperation struct {
	OperationID   string                          `json:"operationid,omitempty"`
	OperationType string                          `json:"operationtype,omitempty"`
	OpMessage     SelectedObject[ActionOpMessage] `json:"opmessage,omitzero"`
	OpMessageGrp  []ActionMessageGroup            `json:"opmessage_grp,omitzero"`
	OpMessageUsr  []ActionMessageUser             `json:"opmessage_usr,omitzero"`
	OpCommand     SelectedObject[ActionCommand]   `json:"opcommand,omitzero"`
	OpCommandGrp  []ActionCommandGroup            `json:"opcommand_grp,omitzero"`
	OpCommandHst  []ActionCommandHost             `json:"opcommand_hst,omitzero"`
}

// ActionGetParams are the parameters for action.get.
// ActionGetParams queries the list form of action.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type ActionGetParams struct {
	ScriptIDs []string `json:"scriptids,omitzero"`

	Output                   any            `json:"output,omitempty"`
	Filter                   map[string]any `json:"filter,omitzero"`
	Search                   map[string]any `json:"search,omitzero"`
	SearchByAny              bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled   bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch              bool           `json:"startSearch,omitempty"`
	ExcludeSearch            bool           `json:"excludeSearch,omitempty"`
	SortField                []string       `json:"sortfield,omitzero"`
	SortOrder                []string       `json:"sortorder,omitzero"`
	Limit                    int            `json:"limit,omitempty"`
	ActionIDs                []string       `json:"actionids,omitzero"`
	GroupIDs                 []string       `json:"groupids,omitzero"`
	HostIDs                  []string       `json:"hostids,omitzero"`
	TriggerIDs               []string       `json:"triggerids,omitzero"`
	MediaTypeIDs             []string       `json:"mediatypeids,omitzero"`
	UserGroupIDs             []string       `json:"usrgrpids,omitzero"`
	UserIDs                  []string       `json:"userids,omitzero"`
	SelectOperations         any            `json:"selectOperations,omitempty"`
	SelectRecoveryOperations any            `json:"selectRecoveryOperations,omitempty"`
	SelectUpdateOperations   any            `json:"selectUpdateOperations,omitempty"`
	SelectFilter             any            `json:"selectFilter,omitempty"`
}

// Get retrieves actions matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/get
func (s ActionAPI) Get(ctx context.Context, params ActionGetParams) ([]Action, error) {
	return getList[Action](ctx, s.client, "action.get", params)
}

// ActionCountParams contains the filters for action.get counts.
type ActionCountParams struct {
	ScriptIDs []string `json:"scriptids,omitzero"`

	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	ActionIDs              []string       `json:"actionids,omitzero"`
	GroupIDs               []string       `json:"groupids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	TriggerIDs             []string       `json:"triggerids,omitzero"`
	MediaTypeIDs           []string       `json:"mediatypeids,omitzero"`
	UserGroupIDs           []string       `json:"usrgrpids,omitzero"`
	UserIDs                []string       `json:"userids,omitzero"`
}

// Count returns the number of objects matching params.
func (s ActionAPI) Count(ctx context.Context, params ActionCountParams) (uint64, error) {
	return getCount(ctx, s.client, "action.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ActionAPI) GetMap(ctx context.Context, params ActionGetParams) (map[string]Action, error) {
	return getMap[Action](ctx, s.client, "action.get", params)
}

// Create creates actions and returns the new action ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/create
func (s ActionAPI) Create(ctx context.Context, items ...ActionCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "action.create", "actionids", items)
}

// Update updates actions and returns the affected action ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/update
func (s ActionAPI) Update(ctx context.Context, items ...ActionUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "action.update", "actionids", items)
}

// Delete deletes actions by id and returns the deleted action ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/delete
func (s ActionAPI) Delete(ctx context.Context, ids ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "action.delete", "actionids", ids)
}
