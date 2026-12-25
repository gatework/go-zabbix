package zabbix

// ServiceStatusRuleInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type ServiceStatusRuleInput struct {
	Type        int `json:"type"`
	LimitValue  int `json:"limit_value"`
	LimitStatus int `json:"limit_status"`
	NewStatus   int `json:"new_status"`
}

func (p ServiceStatusRuleInput) validate() error {
	return nil
}

// ServiceProblemTagInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type ServiceProblemTagInput struct {
	Tag      string  `json:"tag"`
	Operator *int    `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

func (p ServiceProblemTagInput) validate() error {
	if p.Tag == "" {
		return ValidationError("serviceproblemtaginput.tag is required")
	}
	return nil
}

// SLATagInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLATagInput struct {
	Tag      string  `json:"tag"`
	Operator *int    `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

func (p SLATagInput) validate() error {
	if p.Tag == "" {
		return ValidationError("slataginput.tag is required")
	}
	return nil
}

// SLAScheduleInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLAScheduleInput struct {
	PeriodFrom int `json:"period_from"`
	PeriodTo   int `json:"period_to"`
}

func (p SLAScheduleInput) validate() error {
	return nil
}

// SLAExcludedDowntimeInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLAExcludedDowntimeInput struct {
	Name       string `json:"name"`
	PeriodFrom int    `json:"period_from"`
	PeriodTo   int    `json:"period_to"`
}

func (p SLAExcludedDowntimeInput) validate() error {
	if p.Name == "" {
		return ValidationError("slaexcludeddowntimeinput.name is required")
	}
	return nil
}

// ServiceCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type ServiceCreateParams struct {
	Name             string                   `json:"name"`
	Algorithm        int                      `json:"algorithm"`
	SortOrder        int                      `json:"sortorder"`
	Weight           *int                     `json:"weight,omitempty"`
	PropagationRule  *int                     `json:"propagation_rule,omitempty"`
	PropagationValue *int                     `json:"propagation_value,omitempty"`
	Description      *string                  `json:"description,omitempty"`
	UUID             *string                  `json:"uuid,omitempty"`
	StatusRules      []ServiceStatusRuleInput `json:"status_rules,omitzero"`
	Tags             []TagInput               `json:"tags,omitzero"`
	ProblemTags      []ServiceProblemTagInput `json:"problem_tags,omitzero"`
	Parents          []ServiceRef             `json:"parents,omitzero"`
	Children         []ServiceRef             `json:"children,omitzero"`
}

func (p ServiceCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("servicecreateparams.name is required")
	}
	for _, value := range p.StatusRules {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.ProblemTags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Parents {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Children {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.PropagationRule != nil && p.PropagationValue == nil {
		return ValidationError("propagation_value is required when propagation_rule is supplied")
	}
	return nil
}

// ServiceUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type ServiceUpdateParams struct {
	ServiceID        string                   `json:"serviceid"`
	Name             *string                  `json:"name,omitempty"`
	Algorithm        *int                     `json:"algorithm,omitempty"`
	SortOrder        *int                     `json:"sortorder,omitempty"`
	Weight           *int                     `json:"weight,omitempty"`
	PropagationRule  *int                     `json:"propagation_rule,omitempty"`
	PropagationValue *int                     `json:"propagation_value,omitempty"`
	Description      *string                  `json:"description,omitempty"`
	UUID             *string                  `json:"uuid,omitempty"`
	StatusRules      []ServiceStatusRuleInput `json:"status_rules,omitzero"`
	Tags             []TagInput               `json:"tags,omitzero"`
	ProblemTags      []ServiceProblemTagInput `json:"problem_tags,omitzero"`
	Parents          []ServiceRef             `json:"parents,omitzero"`
	Children         []ServiceRef             `json:"children,omitzero"`
}

func (p ServiceUpdateParams) validate() error {
	if err := requireWriteID(p.ServiceID, "ServiceUpdateParams.ServiceID"); err != nil {
		return err
	}
	for _, value := range p.StatusRules {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.ProblemTags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Parents {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Children {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.PropagationRule != nil && p.PropagationValue == nil {
		return ValidationError("propagation_value is required when propagation_rule is supplied")
	}
	return nil
}

func (p ServiceUpdateParams) writeID() string { return p.ServiceID }

// SLACreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLACreateParams struct {
	Name              string                     `json:"name"`
	Period            int                        `json:"period"`
	SLO               float64                    `json:"slo"`
	EffectiveDate     *int                       `json:"effective_date,omitempty"`
	Timezone          string                     `json:"timezone"`
	Status            *int                       `json:"status,omitempty"`
	Description       *string                    `json:"description,omitempty"`
	ServiceTags       []SLATagInput              `json:"service_tags"`
	Schedule          []SLAScheduleInput         `json:"schedule,omitzero"`
	ExcludedDowntimes []SLAExcludedDowntimeInput `json:"excluded_downtimes,omitzero"`
}

func (p SLACreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("slacreateparams.name is required")
	}
	if p.Timezone == "" {
		return ValidationError("slacreateparams.timezone is required")
	}
	if len(p.ServiceTags) == 0 {
		return ValidationError("slacreateparams.servicetags must not be empty")
	}
	for _, value := range p.ServiceTags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Schedule {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.ExcludedDowntimes {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// SLAUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLAUpdateParams struct {
	SLAID             string                     `json:"slaid"`
	Name              *string                    `json:"name,omitempty"`
	Period            *int                       `json:"period,omitempty"`
	SLO               *float64                   `json:"slo,omitempty"`
	EffectiveDate     *int                       `json:"effective_date,omitempty"`
	Timezone          *string                    `json:"timezone,omitempty"`
	Status            *int                       `json:"status,omitempty"`
	Description       *string                    `json:"description,omitempty"`
	ServiceTags       []SLATagInput              `json:"service_tags,omitzero"`
	Schedule          []SLAScheduleInput         `json:"schedule,omitzero"`
	ExcludedDowntimes []SLAExcludedDowntimeInput `json:"excluded_downtimes,omitzero"`
}

func (p SLAUpdateParams) validate() error {
	if err := requireWriteID(p.SLAID, "SLAUpdateParams.SLAID"); err != nil {
		return err
	}
	for _, value := range p.ServiceTags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Schedule {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.ExcludedDowntimes {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p SLAUpdateParams) writeID() string { return p.SLAID }
