package zabbix

// ScriptParameterInput contains writable Zabbix 7.4 fields.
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

// CorrelationFilterInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationFilterInput struct {
	EvalType   int                         `json:"evaltype"`
	Formula    *string                     `json:"formula,omitempty"`
	Conditions []CorrelationConditionInput `json:"conditions"`
}

func (p CorrelationFilterInput) validate() error {
	if len(p.Conditions) == 0 {
		return ValidationError("correlationfilterinput.conditions must not be empty")
	}
	for _, value := range p.Conditions {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// CorrelationConditionInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationConditionInput struct {
	Type      int     `json:"type"`
	Tag       *string `json:"tag,omitempty"`
	OldTag    *string `json:"oldtag,omitempty"`
	NewTag    *string `json:"newtag,omitempty"`
	Value     *string `json:"value,omitempty"`
	FormulaID *string `json:"formulaid,omitempty"`
	Operator  *int    `json:"operator,omitempty"`
	GroupID   *string `json:"groupid,omitempty"`
}

func (p CorrelationConditionInput) validate() error {
	return nil
}

// CorrelationOperationInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationOperationInput struct {
	Type int `json:"type"`
}

func (p CorrelationOperationInput) validate() error {
	return nil
}

// ActionFilterInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionFilterInput struct {
	EvalType   int                    `json:"evaltype"`
	Formula    *string                `json:"formula,omitempty"`
	Conditions []ActionConditionInput `json:"conditions"`
}

func (p ActionFilterInput) validate() error {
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

// ActionConditionInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionConditionInput struct {
	ConditionType int     `json:"conditiontype"`
	Operator      *int    `json:"operator,omitempty"`
	Value         string  `json:"value"`
	Value2        *string `json:"value2,omitempty"`
	FormulaID     *string `json:"formulaid,omitempty"`
}

func (p ActionConditionInput) validate() error {
	return nil
}

// ActionMessageInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionMessageInput struct {
	DefaultMsg  *int    `json:"default_msg,omitempty"`
	MediaTypeID *string `json:"mediatypeid,omitempty"`
	Subject     *string `json:"subject,omitempty"`
	Message     *string `json:"message,omitempty"`
}

func (p ActionMessageInput) validate() error {
	return nil
}

// ActionOperationConditionInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionOperationConditionInput struct {
	ConditionType int    `json:"conditiontype"`
	Value         string `json:"value"`
	Operator      *int   `json:"operator,omitempty"`
}

func (p ActionOperationConditionInput) validate() error {
	return nil
}

// ActionHostInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionHostInput struct {
	HostID string `json:"hostid"`
}

func (p ActionHostInput) validate() error {
	if p.HostID != "0" {
		if err := requireWriteID(p.HostID, "ActionHostInput.HostID"); err != nil {
			return err
		}
	}
	return nil
}

// ActionOperationInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionOperationInput struct {
	OperationType int                             `json:"operationtype"`
	EscPeriod     *string                         `json:"esc_period,omitempty"`
	EscStepFrom   *int                            `json:"esc_step_from,omitempty"`
	EscStepTo     *int                            `json:"esc_step_to,omitempty"`
	EvalType      *int                            `json:"evaltype,omitempty"`
	OpCommand     *ScriptRef                      `json:"opcommand,omitempty"`
	OpCommandGrp  []HostGroupRef                  `json:"opcommand_grp,omitzero"`
	OpCommandHst  []ActionHostInput               `json:"opcommand_hst,omitzero"`
	OpConditions  []ActionOperationConditionInput `json:"opconditions,omitzero"`
	OpGroup       []HostGroupRef                  `json:"opgroup,omitzero"`
	OpMessage     *ActionMessageInput             `json:"opmessage,omitempty"`
	OpMessageGrp  []UserGroupRef                  `json:"opmessage_grp,omitzero"`
	OpMessageUsr  []UserRef                       `json:"opmessage_usr,omitzero"`
	OpTemplate    []TemplateRef                   `json:"optemplate,omitzero"`
	OpInventory   *ActionInventoryInput           `json:"opinventory,omitempty"`
	OpTag         []TagInput                      `json:"optag,omitzero"`
}

func (p ActionOperationInput) validate() error {
	if p.OpCommand != nil {
		if err := p.OpCommand.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpCommandGrp {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpCommandHst {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpConditions {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpGroup {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if err := p.validateMessageTargets(); err != nil {
		return err
	}
	for _, value := range p.OpTemplate {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.OpInventory != nil {
		if err := p.OpInventory.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpTag {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return p.validateOperationType()
}

// ActionRecoveryOperationInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionRecoveryOperationInput struct {
	OperationType int                 `json:"operationtype"`
	OpCommand     *ScriptRef          `json:"opcommand,omitempty"`
	OpCommandGrp  []HostGroupRef      `json:"opcommand_grp,omitzero"`
	OpCommandHst  []ActionHostInput   `json:"opcommand_hst,omitzero"`
	OpMessage     *ActionMessageInput `json:"opmessage,omitempty"`
	OpMessageGrp  []UserGroupRef      `json:"opmessage_grp,omitzero"`
	OpMessageUsr  []UserRef           `json:"opmessage_usr,omitzero"`
}

func (p ActionRecoveryOperationInput) validate() error {
	if p.OpCommand != nil {
		if err := p.OpCommand.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpCommandGrp {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpCommandHst {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.OpMessage != nil {
		if err := p.OpMessage.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpMessageGrp {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpMessageUsr {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.OperationType == 0 && (p.OpMessage == nil || len(p.OpMessageGrp)+len(p.OpMessageUsr) == 0) {
		return ValidationError("message operations require message settings and recipients")
	}
	if p.OperationType == 1 && p.OpCommand == nil {
		return ValidationError("script operations require a script")
	}
	if p.OperationType != 0 && p.OperationType != 1 && p.OperationType != 11 {
		return ValidationError("unsupported recovery operation type")
	}
	return nil
}

// ActionUpdateOperationInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionUpdateOperationInput struct {
	OperationType int                 `json:"operationtype"`
	OpCommand     *ScriptRef          `json:"opcommand,omitempty"`
	OpCommandGrp  []HostGroupRef      `json:"opcommand_grp,omitzero"`
	OpCommandHst  []ActionHostInput   `json:"opcommand_hst,omitzero"`
	OpMessage     *ActionMessageInput `json:"opmessage,omitempty"`
	OpMessageGrp  []UserGroupRef      `json:"opmessage_grp,omitzero"`
	OpMessageUsr  []UserRef           `json:"opmessage_usr,omitzero"`
}

func (p ActionUpdateOperationInput) validate() error {
	if p.OpCommand != nil {
		if err := p.OpCommand.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpCommandGrp {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpCommandHst {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.OpMessage != nil {
		if err := p.OpMessage.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpMessageGrp {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpMessageUsr {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.OperationType == 0 && (p.OpMessage == nil || len(p.OpMessageGrp)+len(p.OpMessageUsr) == 0) {
		return ValidationError("message operations require message settings and recipients")
	}
	if p.OperationType == 1 && p.OpCommand == nil {
		return ValidationError("script operations require a script")
	}
	if p.OperationType != 0 && p.OperationType != 1 && p.OperationType != 12 {
		return ValidationError("unsupported update operation type")
	}
	return nil
}

// ActionInventoryInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object
type ActionInventoryInput struct {
	InventoryMode int `json:"inventory_mode"`
}

func (p ActionInventoryInput) validate() error {
	return nil
}

func (p ActionOperationInput) validateOperationType() error {
	if p.OperationType == 0 && (p.OpMessage == nil || len(p.OpMessageGrp)+len(p.OpMessageUsr) == 0) {
		return ValidationError("message operations require message settings and recipients")
	}
	if p.OperationType == 1 && p.OpCommand == nil {
		return ValidationError("script operations require a script")
	}
	if (p.OperationType == 4 || p.OperationType == 5) && len(p.OpGroup) == 0 {
		return ValidationError("host group operations require groups")
	}
	if (p.OperationType == 6 || p.OperationType == 7) && len(p.OpTemplate) == 0 {
		return ValidationError("template operations require templates")
	}
	if p.OperationType == 10 && p.OpInventory == nil {
		return ValidationError("inventory operations require inventory mode")
	}
	if p.OperationType < 0 || p.OperationType == 11 || p.OperationType == 12 || p.OperationType > 14 {
		return ValidationError("unsupported action operation type")
	}
	return nil
}

func (p ActionOperationInput) validateMessageTargets() error {
	if p.OpMessage != nil {
		if err := p.OpMessage.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpMessageGrp {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.OpMessageUsr {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// ActionCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionCreateParams struct {
	Name               string                         `json:"name"`
	EventSource        int                            `json:"eventsource"`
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
	for _, value := range p.Operations {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.RecoveryOperations {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.UpdateOperations {
		if err := value.validate(); err != nil {
			return err
		}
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

// ActionUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ActionUpdateParams struct {
	ActionID           string                         `json:"actionid"`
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
	for _, value := range p.Operations {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.RecoveryOperations {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.UpdateOperations {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.Filter != nil {
		if err := p.Filter.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ActionUpdateParams) writeID() string { return p.ActionID }

// CorrelationCreateParams contains writable Zabbix 7.4 fields.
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
	if p.Filter != nil {
		if err := p.Filter.validate(); err != nil {
			return err
		}
	}
	if len(p.Operations) == 0 {
		return ValidationError("correlationcreateparams.operations must not be empty")
	}
	for _, value := range p.Operations {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// CorrelationUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type CorrelationUpdateParams struct {
	CorrelationID string                      `json:"correlationid"`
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
	if p.Filter != nil {
		if err := p.Filter.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Operations {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p CorrelationUpdateParams) writeID() string { return p.CorrelationID }

// ScriptCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/object
type ScriptCreateParams struct {
	Name                     string                 `json:"name"`
	Command                  *string                `json:"command,omitempty"`
	HostAccess               *int                   `json:"host_access,omitempty"`
	UsrGrpID                 *string                `json:"usrgrpid,omitempty"`
	GroupID                  *string                `json:"groupid,omitempty"`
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
	for _, value := range p.Parameters {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// ScriptUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/object
type ScriptUpdateParams struct {
	ScriptID                 string                 `json:"scriptid"`
	Name                     *string                `json:"name,omitempty"`
	Command                  *string                `json:"command,omitempty"`
	HostAccess               *int                   `json:"host_access,omitempty"`
	UsrGrpID                 *string                `json:"usrgrpid,omitempty"`
	GroupID                  *string                `json:"groupid,omitempty"`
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
	for _, value := range p.Parameters {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ScriptUpdateParams) writeID() string { return p.ScriptID }
