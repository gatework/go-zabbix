package zabbix

import "context"

// ActionAPI wraps the "action" API namespace.
type ActionAPI struct{ client *Client }

// Action returns the action service.
func (c *Client) Action() ActionAPI { return ActionAPI{c} }

// Action object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type Action struct {
	ActionID           ActionID                     `json:"actionid,omitempty"`
	Name               string                       `json:"name,omitempty"`
	EventSource        string                       `json:"eventsource,omitempty"`
	Status             string                       `json:"status,omitempty"`
	EscPeriod          string                       `json:"esc_period,omitempty"`
	PauseSuppressed    string                       `json:"pause_suppressed,omitempty"`
	PauseSymptoms      string                       `json:"pause_symptoms,omitempty"`
	NotifyIfCanceled   string                       `json:"notify_if_canceled,omitempty"`
	Operations         []ActionOperation            `json:"operations,omitzero"`
	RecoveryOperations []ActionRecoveryOperation    `json:"recovery_operations,omitzero"`
	UpdateOperations   []ActionUpdateOperation      `json:"update_operations,omitzero"`
	Filter             SelectedObject[ActionFilter] `json:"filter,omitzero"`
}

// ActionFilter is the condition filter of an action.
type ActionFilter struct {
	EvalType    string            `json:"evaltype,omitempty"`
	Formula     string            `json:"formula,omitempty"`
	EvalFormula string            `json:"eval_formula,omitempty"`
	Conditions  []ActionCondition `json:"conditions,omitzero"`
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
	OperationID   OperationID                     `json:"operationid,omitempty"`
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
	OpGroup       []ActionGroup                   `json:"opgroup,omitzero"`
	OpTemplate    []ActionTemplate                `json:"optemplate,omitzero"`
	OpInventory   SelectedObject[ActionInventory] `json:"opinventory,omitzero"`
	OpTag         []Tag                           `json:"optag,omitzero"`
}

// ActionGroup identifies a host group selected for a discovered host.
type ActionGroup struct {
	GroupID HostGroupID `json:"groupid,omitempty"`
}

// ActionTemplate identifies a template selected for a discovered host.
type ActionTemplate struct {
	TemplateID TemplateID `json:"templateid,omitempty"`
}

// ActionInventory records an action's inventory mode for a discovered host.
type ActionInventory struct {
	InventoryMode string `json:"inventory_mode,omitempty"`
}

// ActionMessageGroup is a user group selected for notification.
type ActionMessageGroup struct {
	OpMessageGroupID OpMessageGroupID `json:"opmessage_grpid,omitempty"`
	UsrGrpID         UserGroupID      `json:"usrgrpid,omitempty"`
}

// ActionMessageUser is a user selected for notification.
type ActionMessageUser struct {
	OpMessageUserID OpMessageUserID `json:"opmessage_usrid,omitempty"`
	UserID          UserID          `json:"userid,omitempty"`
}

// ActionCommand identifies the script selected for execution.
type ActionCommand struct {
	ScriptID ScriptID `json:"scriptid,omitempty"`
}

// ActionCommandGroup is a host group targeted by an action command.
type ActionCommandGroup struct {
	OpCommandGroupID OpCommandGroupID `json:"opcommand_grpid,omitempty"`
	GroupID          HostGroupID      `json:"groupid,omitempty"`
}

// ActionCommandHost is an execution target. A zero host ID denotes the current host.
type ActionCommandHost struct {
	OpCommandHostID OpCommandHostID `json:"opcommand_hstid,omitempty"`
	HostID          HostID          `json:"hostid,omitempty"`
}

// ActionOperationCondition describes when an action operation applies.
type ActionOperationCondition struct {
	OpConditionID OpConditionID `json:"opconditionid,omitempty"`
	ConditionType string        `json:"conditiontype,omitempty"`
	Operator      string        `json:"operator,omitempty"`
	Value         string        `json:"value,omitempty"`
}

// ActionOpMessage is the message settings of an action operation.
type ActionOpMessage struct {
	DefaultMsg  string      `json:"default_msg,omitempty"`
	MediaTypeID MediaTypeID `json:"mediatypeid,omitempty"`
	Subject     string      `json:"subject,omitempty"`
	Message     string      `json:"message,omitempty"`
}

// ActionRecoveryOperation is an operation performed on problem recovery.
type ActionRecoveryOperation struct {
	OperationID   OperationID                     `json:"operationid,omitempty"`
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
	OperationID   OperationID                     `json:"operationid,omitempty"`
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
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ActionGetParams struct {
	ScriptIDs []ScriptID `json:"scriptids,omitzero"`

	Output                   Selection     `json:"output,omitzero"`
	Filter                   Filter        `json:"filter,omitzero"`
	Search                   Search        `json:"search,omitzero"`
	SearchByAny              bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled   bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch              bool          `json:"startSearch,omitempty"`
	ExcludeSearch            bool          `json:"excludeSearch,omitempty"`
	SortField                []string      `json:"sortfield,omitzero"`
	SortOrder                []string      `json:"sortorder,omitzero"`
	Limit                    int           `json:"limit,omitempty"`
	ActionIDs                []ActionID    `json:"actionids,omitzero"`
	GroupIDs                 []HostGroupID `json:"groupids,omitzero"`
	HostIDs                  []HostID      `json:"hostids,omitzero"`
	TriggerIDs               []TriggerID   `json:"triggerids,omitzero"`
	MediaTypeIDs             []MediaTypeID `json:"mediatypeids,omitzero"`
	UserGroupIDs             []UserGroupID `json:"usrgrpids,omitzero"`
	UserIDs                  []UserID      `json:"userids,omitzero"`
	SelectOperations         Selection     `json:"selectOperations,omitzero"`
	SelectRecoveryOperations Selection     `json:"selectRecoveryOperations,omitzero"`
	SelectUpdateOperations   Selection     `json:"selectUpdateOperations,omitzero"`
	SelectFilter             Selection     `json:"selectFilter,omitzero"`
}

// Get retrieves actions matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/get
func (s ActionAPI) Get(ctx context.Context, params ActionGetParams) ([]Action, error) {
	return getList[Action](ctx, s.client, "action.get", params)
}

// Count returns the number of objects matching params.
func (s ActionAPI) Count(ctx context.Context, params ActionCountParams) (uint64, error) {
	return getCount(ctx, s.client, "action.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ActionAPI) GetMap(ctx context.Context, params ActionGetParams) (map[ActionID]Action, error) {
	return getMap[ActionID, Action](ctx, s.client, "action.get", "actionid", params)
}

// Create creates actions and returns the new action ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/create
func (s ActionAPI) Create(ctx context.Context, items ...ActionCreateParams) (IDReceipt[ActionID], error) {
	return mutateIDs[ActionID](ctx, s.client, "action.create", "actionids", items)
}

// Update updates actions and returns the affected action ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/update
func (s ActionAPI) Update(ctx context.Context, items ...ActionUpdateParams) (IDReceipt[ActionID], error) {
	return updateIDs[ActionID](ctx, s.client, "action.update", "actionids", items)
}

// Delete deletes actions by id and returns the deleted action ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/delete
func (s ActionAPI) Delete(ctx context.Context, ids ...ActionID) (IDReceipt[ActionID], error) {
	return deleteIDs(ctx, s.client, "action.delete", "actionids", ids)
}
