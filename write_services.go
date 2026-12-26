package zabbix

import "math"

// ServiceAlgorithm selects how the status of a parent service is calculated.
type ServiceAlgorithm int

// Parent service status policies.
const (
	ServiceAlgorithmOK ServiceAlgorithm = iota
	ServiceAlgorithmMostCriticalAll
	ServiceAlgorithmMostCriticalOne
)

// Valid reports whether a service can use this status policy.
func (a ServiceAlgorithm) Valid() bool {
	return a >= ServiceAlgorithmOK && a <= ServiceAlgorithmMostCriticalOne
}

// SLAPeriod is the calendar interval for each SLA report.
type SLAPeriod int

// Reporting periods supported by SLA objects.
const (
	SLAPeriodDaily SLAPeriod = iota
	SLAPeriodWeekly
	SLAPeriodMonthly
	SLAPeriodQuarterly
	SLAPeriodAnnually
)

// Valid reports whether p is a supported reporting period.
func (p SLAPeriod) Valid() bool { return p >= SLAPeriodDaily && p <= SLAPeriodAnnually }

// ServiceStatusRuleInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type ServiceStatusRuleInput struct {
	Type        int      `json:"type"`
	LimitValue  int      `json:"limit_value"`
	LimitStatus int      `json:"limit_status"`
	NewStatus   Severity `json:"new_status"`
}

func (p ServiceStatusRuleInput) validate() error {
	if p.Type < 0 || p.Type > 7 || p.LimitStatus < -1 || p.LimitStatus > int(SeverityDisaster) || !p.NewStatus.Valid() {
		return ValidationError("invalid service status rule")
	}
	// Odd-numbered rules compare a percentage. Even rules compare an absolute
	// count or weight.
	maxValue := 1_000_000
	if p.Type%2 != 0 {
		maxValue = 100
	}
	if p.LimitValue < 1 || p.LimitValue > maxValue {
		return ValidationError("service status limit is out of range")
	}
	return nil
}

// ServiceProblemTagInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type ServiceProblemTagInput struct {
	Tag      string  `json:"tag"`
	Operator *int    `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

func (p ServiceProblemTagInput) validate() error {
	if p.Operator != nil && *p.Operator != 0 && *p.Operator != 2 {
		return ValidationError("unsupported service tag operator")
	}
	if p.Tag == "" {
		return ValidationError("serviceproblemtaginput.tag is required")
	}
	return nil
}

// SLATagInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLATagInput struct {
	Tag      string  `json:"tag"`
	Operator *int    `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

func (p SLATagInput) validate() error {
	if p.Operator != nil && *p.Operator != 0 && *p.Operator != 2 {
		return ValidationError("unsupported service tag operator")
	}
	if p.Tag == "" {
		return ValidationError("slataginput.tag is required")
	}
	return nil
}

// SLAScheduleInput selects an interval in seconds from the start of the week.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLAScheduleInput struct {
	PeriodFrom int `json:"period_from"`
	PeriodTo   int `json:"period_to"`
}

func (p SLAScheduleInput) validate() error {
	if p.PeriodFrom < 0 || p.PeriodTo <= p.PeriodFrom || p.PeriodTo > 7*86400 {
		return ValidationError("invalid weekly SLA schedule")
	}
	return nil
}

// SLAExcludedDowntimeInput specifies an absolute interval in Unix seconds.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLAExcludedDowntimeInput struct {
	Name       string `json:"name"`
	PeriodFrom int    `json:"period_from"`
	PeriodTo   int    `json:"period_to"`
}

func (p SLAExcludedDowntimeInput) validate() error {
	if p.PeriodFrom < 0 || p.PeriodTo <= p.PeriodFrom || p.PeriodTo > math.MaxInt32 {
		return ValidationError("invalid excluded downtime")
	}
	if p.Name == "" {
		return ValidationError("slaexcludeddowntimeinput.name is required")
	}
	return nil
}

func checkServicePolicy(algorithm *ServiceAlgorithm, order, weight, rule, value *int) error {
	if algorithm != nil && !algorithm.Valid() {
		return ValidationError("invalid service algorithm")
	}
	if order != nil && (*order < 0 || *order > 999) {
		return ValidationError("service sort order must be between 0 and 999")
	}
	if weight != nil && (*weight < 0 || *weight > 1_000_000) {
		return ValidationError("service weight must be between 0 and 1000000")
	}
	if value != nil && (*value < -1 || *value > int(SeverityDisaster)) {
		return ValidationError("invalid service propagation value")
	}
	// A value-only patch is interpreted using the stored propagation rule.
	if rule == nil {
		return nil
	}
	if value == nil {
		return ValidationError("propagation_value is required when propagation_rule is supplied")
	}
	switch *rule {
	case 0, 3:
		if *value != 0 {
			return ValidationError("unchanged or ignored propagation requires zero")
		}
	case 1, 2:
		if *value < 1 {
			return ValidationError("a severity adjustment must be positive")
		}
	case 4:
		// A fixed status can also be OK (-1).
	default:
		return ValidationError("invalid service propagation rule")
	}
	return nil
}

// ServiceCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type ServiceCreateParams struct {
	Name             string                   `json:"name"`
	Algorithm        ServiceAlgorithm         `json:"algorithm"`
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
	if len(p.ProblemTags) > 0 && len(p.Children) > 0 {
		return ValidationError("service children and problem tags are mutually exclusive")
	}
	if err := checkLinks(p.StatusRules); err != nil {
		return err
	}
	if err := checkLinks(p.Tags); err != nil {
		return err
	}
	if err := checkLinks(p.ProblemTags); err != nil {
		return err
	}
	if err := checkLinks(p.Parents); err != nil {
		return err
	}
	if err := checkLinks(p.Children); err != nil {
		return err
	}
	return checkServicePolicy(&p.Algorithm, &p.SortOrder, p.Weight, p.PropagationRule, p.PropagationValue)
}

// ServiceUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type ServiceUpdateParams struct {
	ServiceID        ServiceID                `json:"serviceid"`
	Name             *string                  `json:"name,omitempty"`
	Algorithm        *ServiceAlgorithm        `json:"algorithm,omitempty"`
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
	if len(p.ProblemTags) > 0 && len(p.Children) > 0 {
		return ValidationError("service children and problem tags are mutually exclusive")
	}
	if err := checkLinks(p.StatusRules); err != nil {
		return err
	}
	if err := checkLinks(p.Tags); err != nil {
		return err
	}
	if err := checkLinks(p.ProblemTags); err != nil {
		return err
	}
	if err := checkLinks(p.Parents); err != nil {
		return err
	}
	if err := checkLinks(p.Children); err != nil {
		return err
	}
	return checkServicePolicy(p.Algorithm, p.SortOrder, p.Weight, p.PropagationRule, p.PropagationValue)
}

func (p ServiceUpdateParams) writeID() ServiceID { return p.ServiceID }

func checkSLAPolicy(period *SLAPeriod, slo *float64, effective, status *int) error {
	if period != nil && !period.Valid() {
		return ValidationError("invalid SLA reporting period")
	}
	if slo != nil && (*slo < 0 || *slo > 100 || math.Round(*slo*10_000)/10_000 != *slo) {
		return ValidationError("SLO must be between 0 and 100 with at most four fractional digits")
	}
	if effective != nil && (*effective < 0 || *effective > math.MaxInt32) {
		return ValidationError("invalid SLA effective date")
	}
	if status != nil && *status != 0 && *status != 1 {
		return ValidationError("invalid SLA status")
	}
	return nil
}

func checkSLAPeriods(schedule []SLAScheduleInput, excluded []SLAExcludedDowntimeInput) error {
	periods := make(map[[2]int]bool)
	for _, p := range schedule {
		if err := p.validate(); err != nil {
			return err
		}
		key := [2]int{p.PeriodFrom, p.PeriodTo}
		if periods[key] {
			return ValidationError("duplicate SLA schedule")
		}
		periods[key] = true
	}
	clear(periods)
	for _, p := range excluded {
		if err := p.validate(); err != nil {
			return err
		}
		key := [2]int{p.PeriodFrom, p.PeriodTo}
		if periods[key] {
			return ValidationError("duplicate excluded downtime")
		}
		periods[key] = true
	}
	return nil
}

// SLACreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLACreateParams struct {
	Name              string                     `json:"name"`
	Period            SLAPeriod                  `json:"period"`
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
	if p.EffectiveDate == nil {
		return ValidationError("SLA effective date is required")
	}
	if err := checkSLAPolicy(&p.Period, &p.SLO, p.EffectiveDate, p.Status); err != nil {
		return err
	}
	if err := checkLinks(p.ServiceTags); err != nil {
		return err
	}
	return checkSLAPeriods(p.Schedule, p.ExcludedDowntimes)
}

// SLAUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLAUpdateParams struct {
	SLAID             SLAID                      `json:"slaid"`
	Name              *string                    `json:"name,omitempty"`
	Period            *SLAPeriod                 `json:"period,omitempty"`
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
	if p.ServiceTags != nil && len(p.ServiceTags) == 0 {
		return ValidationError("SLA service tags must not be empty")
	}
	if p.Timezone != nil && *p.Timezone == "" {
		return ValidationError("SLA timezone must not be empty")
	}
	if p.Name != nil && *p.Name == "" {
		return ValidationError("SLA name must not be empty")
	}
	if err := checkSLAPolicy(p.Period, p.SLO, p.EffectiveDate, p.Status); err != nil {
		return err
	}
	if err := checkLinks(p.ServiceTags); err != nil {
		return err
	}
	return checkSLAPeriods(p.Schedule, p.ExcludedDowntimes)
}

func (p SLAUpdateParams) writeID() SLAID { return p.SLAID }
