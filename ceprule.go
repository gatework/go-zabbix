package zabbix

import "context"

// CEPRuleAPI provides the ceprule methods.
type CEPRuleAPI struct{ client *Client }

// CEPRule returns the ceprule service.
func (c *Client) CEPRule() CEPRuleAPI { return CEPRuleAPI{c} }

// CEPFilter describes the CEPFilter object.
type CEPFilter struct {
	Conditions  []CEPCondition `json:"conditions,omitzero"`
	EvalType    string         `json:"evaltype,omitempty"`
	EvalFormula string         `json:"eval_formula,omitempty"`
	Formula     string         `json:"formula,omitempty"`
}

// CEPCondition describes the CEPCondition object.
type CEPCondition struct {
	Type          string `json:"type,omitempty"`
	Operator      string `json:"operator,omitempty"`
	EventName     string `json:"event_name,omitempty"`
	Severity      string `json:"severity,omitempty"`
	TimePeriod    string `json:"time_period,omitempty"`
	Tag           string `json:"tag,omitempty"`
	TagValue      string `json:"tag_value,omitempty"`
	HostName      string `json:"host_name,omitempty"`
	HostGroupName string `json:"host_group_name,omitempty"`
	FormulaID     string `json:"formulaid,omitempty"`
}

// CEPWindow describes the CEPWindow object.
type CEPWindow struct {
	Duration         string   `json:"duration,omitempty"`
	Capacity         string   `json:"capacity,omitempty"`
	GroupByHostGroup string   `json:"group_by_host_group,omitempty"`
	GroupByHost      string   `json:"group_by_host,omitempty"`
	GroupByTags      string   `json:"group_by_tags,omitempty"`
	Tags             []string `json:"tags,omitzero"`
	EventCountTag    string   `json:"event_count_tag,omitempty"`
	Script           string   `json:"script,omitempty"`
}

// CEPOperation describes the CEPOperation object.
type CEPOperation struct {
	SortOrder        string              `json:"sortorder,omitempty"`
	ExecuteWhen      string              `json:"execute_when,omitempty"`
	Scope            string              `json:"scope,omitempty"`
	Filter           *CEPOperationFilter `json:"filter,omitempty"`
	ScopeFilter      *CEPOperationFilter `json:"scope_filter,omitempty"`
	Type             string              `json:"type,omitempty"`
	EventName        string              `json:"event_name,omitempty"`
	Tag              string              `json:"tag,omitempty"`
	NewTag           string              `json:"new_tag,omitempty"`
	TagValue         string              `json:"tag_value,omitempty"`
	Severity         string              `json:"severity,omitempty"`
	SuppressDuration string              `json:"suppress_duration,omitempty"`
}

// CEPOperationFilter describes the CEPOperationFilter object.
type CEPOperationFilter struct {
	Conditions  []CEPOperationCondition `json:"conditions,omitzero"`
	EvalType    string                  `json:"evaltype,omitempty"`
	EvalFormula string                  `json:"eval_formula,omitempty"`
	Formula     string                  `json:"formula,omitempty"`
}

// CEPOperationCondition describes the CEPOperationCondition object.
type CEPOperationCondition struct {
	Type     string `json:"type,omitempty"`
	Operator string `json:"operator,omitempty"`
	Tag      string `json:"tag,omitempty"`
	TagValue string `json:"tag_value,omitempty"`
}

// CEPRule describes the CEPRule object.
type CEPRule struct {
	Filter      *CEPFilter     `json:"filter,omitempty"`
	Window      *CEPWindow     `json:"window,omitempty"`
	Operations  []CEPOperation `json:"operations,omitzero"`
	CEPRuleID   string         `json:"cep_ruleid,omitempty"`
	Name        string         `json:"name,omitempty"`
	WindowType  string         `json:"window_type,omitempty"`
	Stop        string         `json:"stop,omitempty"`
	SortOrder   string         `json:"sortorder,omitempty"`
	Description string         `json:"description,omitempty"`
	Status      string         `json:"status,omitempty"`
	Error       string         `json:"error,omitempty"`
}

// CEPFilterInput describes the CEPFilterInput object.
type CEPFilterInput struct {
	Conditions []CEPConditionInput `json:"conditions,omitzero"`
	EvalType   *int                `json:"evaltype,omitempty"`
	Formula    *string             `json:"formula,omitempty"`
}

// CEPConditionInput describes the CEPConditionInput object.
type CEPConditionInput struct {
	Type          *int    `json:"type,omitempty"`
	Operator      *int    `json:"operator,omitempty"`
	EventName     *string `json:"event_name,omitempty"`
	Severity      *int    `json:"severity,omitempty"`
	TimePeriod    *string `json:"time_period,omitempty"`
	Tag           *string `json:"tag,omitempty"`
	TagValue      *string `json:"tag_value,omitempty"`
	HostName      *string `json:"host_name,omitempty"`
	HostGroupName *string `json:"host_group_name,omitempty"`
	FormulaID     *string `json:"formulaid,omitempty"`
}

// CEPWindowInput describes the CEPWindowInput object.
type CEPWindowInput struct {
	Duration         *string  `json:"duration,omitempty"`
	Capacity         *int     `json:"capacity,omitempty"`
	GroupByHostGroup *int     `json:"group_by_host_group,omitempty"`
	GroupByHost      *int     `json:"group_by_host,omitempty"`
	GroupByTags      *int     `json:"group_by_tags,omitempty"`
	Tags             []string `json:"tags,omitzero"`
	EventCountTag    *string  `json:"event_count_tag,omitempty"`
	Script           *string  `json:"script,omitempty"`
}

// CEPOperationInput describes the CEPOperationInput object.
type CEPOperationInput struct {
	SortOrder        *int                     `json:"sortorder,omitempty"`
	ExecuteWhen      *int                     `json:"execute_when,omitempty"`
	Scope            *int                     `json:"scope,omitempty"`
	Filter           *CEPOperationFilterInput `json:"filter,omitempty"`
	ScopeFilter      *CEPOperationFilterInput `json:"scope_filter,omitempty"`
	Type             *int                     `json:"type,omitempty"`
	EventName        *string                  `json:"event_name,omitempty"`
	Tag              *string                  `json:"tag,omitempty"`
	NewTag           *string                  `json:"new_tag,omitempty"`
	TagValue         *string                  `json:"tag_value,omitempty"`
	Severity         *int                     `json:"severity,omitempty"`
	SuppressDuration *string                  `json:"suppress_duration,omitempty"`
}

// CEPOperationFilterInput describes the CEPOperationFilterInput object.
type CEPOperationFilterInput struct {
	Conditions []CEPOperationConditionInput `json:"conditions,omitzero"`
	EvalType   *int                         `json:"evaltype,omitempty"`
	Formula    *string                      `json:"formula,omitempty"`
}

// CEPOperationConditionInput describes the CEPOperationConditionInput object.
type CEPOperationConditionInput struct {
	Type     *int    `json:"type,omitempty"`
	Operator *int    `json:"operator,omitempty"`
	Tag      *string `json:"tag,omitempty"`
	TagValue *string `json:"tag_value,omitempty"`
}

// CEPRuleCreateParams describes the CEPRuleCreateParams object.
type CEPRuleCreateParams struct {
	Filter      *CEPFilterInput     `json:"filter,omitempty"`
	Window      *CEPWindowInput     `json:"window,omitempty"`
	Operations  []CEPOperationInput `json:"operations,omitzero"`
	Name        string              `json:"name"`
	WindowType  *int                `json:"window_type,omitempty"`
	Stop        *int                `json:"stop,omitempty"`
	SortOrder   *int                `json:"sortorder,omitempty"`
	Description *string             `json:"description,omitempty"`
	Status      *int                `json:"status,omitempty"`
}

// CEPRuleUpdateParams describes the CEPRuleUpdateParams object.
type CEPRuleUpdateParams struct {
	Filter      *CEPFilterInput     `json:"filter,omitempty"`
	Window      *CEPWindowInput     `json:"window,omitempty"`
	Operations  []CEPOperationInput `json:"operations,omitzero"`
	CEPRuleID   string              `json:"cep_ruleid"`
	Name        *string             `json:"name,omitempty"`
	WindowType  *int                `json:"window_type,omitempty"`
	Stop        *int                `json:"stop,omitempty"`
	SortOrder   *int                `json:"sortorder,omitempty"`
	Description *string             `json:"description,omitempty"`
	Status      *int                `json:"status,omitempty"`
}

// ResetTimeWindows clears the accumulated state of one rule.
func (s CEPRuleAPI) ResetTimeWindows(ctx context.Context, id string) (IDReceipt, error) {
	const method = "ceprule.resettimewindows"
	if err := requireWriteID(id, "cep_ruleid"); err != nil {
		return IDReceipt{}, requestError(method, ErrorKindInvalidParams, err)
	}
	var result struct {
		ID string `json:"cep_ruleid"`
	}
	if err := s.client.call(ctx, method, map[string]string{"cep_ruleid": id}, &result); err != nil {
		return IDReceipt{}, err
	}
	if canonicalID(result.ID) != canonicalID(id) {
		return IDReceipt{}, requestError(method, ErrorKindProtocol, ValidationError("unexpected rule id"))
	}
	return IDReceipt{[]string{result.ID}}, nil
}

// CEPRuleGetParams selects records for ceprule.get.
type CEPRuleGetParams struct {
	CEPRuleIDs             []string       `json:"cep_ruleids,omitzero"`
	SelectFilter           any            `json:"selectFilter,omitempty"`
	SelectOperations       any            `json:"selectOperations,omitempty"`
	SelectWindow           any            `json:"selectWindow,omitempty"`
	SortField              []string       `json:"sortfield,omitzero"`
	ExcludeSearch          *bool          `json:"excludeSearch,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	Output                 any            `json:"output,omitempty"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            *bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool          `json:"searchWildcardsEnabled,omitempty"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	StartSearch            *bool          `json:"startSearch,omitempty"`
}

// Get queries ceprule.get.
func (s CEPRuleAPI) Get(ctx context.Context, params CEPRuleGetParams) ([]CEPRule, error) {
	return getList[CEPRule](ctx, s.client, "ceprule.get", params)
}

// CEPRuleCountParams selects records for ceprule.get.
type CEPRuleCountParams struct {
	CEPRuleIDs             []string       `json:"cep_ruleids,omitzero"`
	ExcludeSearch          *bool          `json:"excludeSearch,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            *bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            *bool          `json:"startSearch,omitempty"`
}

// Count queries ceprule.get.
func (s CEPRuleAPI) Count(ctx context.Context, params CEPRuleCountParams) (uint64, error) {
	return getCount(ctx, s.client, "ceprule.get", params)
}

// GetMap returns records keyed by their IDs.
func (s CEPRuleAPI) GetMap(ctx context.Context, params CEPRuleGetParams) (map[string]CEPRule, error) {
	return getMap[CEPRule](ctx, s.client, "ceprule.get", params)
}

func (p CEPRuleCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("rule name is required")
	}
	return nil
}
func (p CEPRuleUpdateParams) validate() error { return requireWriteID(p.CEPRuleID, "cep_ruleid") }
func (p CEPRuleUpdateParams) writeID() string { return p.CEPRuleID }

// Create invokes ceprule.create.
func (s CEPRuleAPI) Create(ctx context.Context, params ...CEPRuleCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "ceprule.create", "cep_ruleids", params)
}

// Update invokes ceprule.update.
func (s CEPRuleAPI) Update(ctx context.Context, params ...CEPRuleUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "ceprule.update", "cep_ruleids", params)
}

// Delete invokes ceprule.delete.
func (s CEPRuleAPI) Delete(ctx context.Context, params ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "ceprule.delete", "cep_ruleids", params)
}
