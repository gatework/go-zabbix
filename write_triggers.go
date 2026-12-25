package zabbix

// MaintenancePeriodInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/object
type MaintenancePeriodInput struct {
	TimeperiodType *int   `json:"timeperiod_type,omitempty"`
	Every          *int   `json:"every,omitempty"`
	Month          *int   `json:"month,omitempty"`
	DayOfWeek      *int   `json:"dayofweek,omitempty"`
	Day            *int   `json:"day,omitempty"`
	StartTime      *int   `json:"start_time,omitempty"`
	Period         *int   `json:"period,omitempty"`
	StartDate      *int64 `json:"start_date,omitempty"`
}

func (p MaintenancePeriodInput) validate() error {
	return nil
}

// MaintenanceTagInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/object
type MaintenanceTagInput struct {
	Tag      string  `json:"tag"`
	Operator *int    `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

func (p MaintenanceTagInput) validate() error {
	if p.Tag == "" {
		return ValidationError("maintenancetaginput.tag is required")
	}
	return nil
}

// TriggerPrototypeCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/object
type TriggerPrototypeCreateParams struct {
	Dependencies []TriggerRef `json:"dependencies,omitzero"`

	Description        string     `json:"description"`
	Expression         string     `json:"expression"`
	EventName          *string    `json:"event_name,omitempty"`
	OpData             *string    `json:"opdata,omitempty"`
	Comments           *string    `json:"comments,omitempty"`
	Priority           *Severity  `json:"priority,omitempty"`
	Status             *int       `json:"status,omitempty"`
	Type               *int       `json:"type,omitempty"`
	RecoveryMode       *int       `json:"recovery_mode,omitempty"`
	RecoveryExpression *string    `json:"recovery_expression,omitempty"`
	CorrelationMode    *int       `json:"correlation_mode,omitempty"`
	CorrelationTag     *string    `json:"correlation_tag,omitempty"`
	ManualClose        *int       `json:"manual_close,omitempty"`
	URL                *string    `json:"url,omitempty"`
	URLName            *string    `json:"url_name,omitempty"`
	UUID               *string    `json:"uuid,omitempty"`
	Discover           *int       `json:"discover,omitempty"`
	Tags               []TagInput `json:"tags,omitzero"`
}

func (p TriggerPrototypeCreateParams) validate() error {
	if p.Priority != nil {
		if err := p.Priority.validate(); err != nil {
			return err
		}
	}
	if p.Description == "" {
		return ValidationError("triggerprototypecreateparams.description is required")
	}
	if p.Expression == "" {
		return ValidationError("triggerprototypecreateparams.expression is required")
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// TriggerPrototypeUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/object
type TriggerPrototypeUpdateParams struct {
	Dependencies []TriggerRef `json:"dependencies,omitzero"`

	TriggerID          string     `json:"triggerid"`
	Description        *string    `json:"description,omitempty"`
	Expression         *string    `json:"expression,omitempty"`
	EventName          *string    `json:"event_name,omitempty"`
	OpData             *string    `json:"opdata,omitempty"`
	Comments           *string    `json:"comments,omitempty"`
	Priority           *Severity  `json:"priority,omitempty"`
	Status             *int       `json:"status,omitempty"`
	Type               *int       `json:"type,omitempty"`
	RecoveryMode       *int       `json:"recovery_mode,omitempty"`
	RecoveryExpression *string    `json:"recovery_expression,omitempty"`
	CorrelationMode    *int       `json:"correlation_mode,omitempty"`
	CorrelationTag     *string    `json:"correlation_tag,omitempty"`
	ManualClose        *int       `json:"manual_close,omitempty"`
	URL                *string    `json:"url,omitempty"`
	URLName            *string    `json:"url_name,omitempty"`
	UUID               *string    `json:"uuid,omitempty"`
	Discover           *int       `json:"discover,omitempty"`
	Tags               []TagInput `json:"tags,omitzero"`
}

func (p TriggerPrototypeUpdateParams) validate() error {
	if p.Priority != nil {
		if err := p.Priority.validate(); err != nil {
			return err
		}
	}
	if err := requireWriteID(p.TriggerID, "TriggerPrototypeUpdateParams.TriggerID"); err != nil {
		return err
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p TriggerPrototypeUpdateParams) writeID() string { return p.TriggerID }

// MaintenanceCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/object
type MaintenanceCreateParams struct {
	Triggers   []TriggerRef                `json:"triggers,omitzero"`
	EventNames []MaintenanceEventNameInput `json:"event_names,omitzero"`

	Name            string                   `json:"name"`
	ActiveSince     int64                    `json:"active_since"`
	ActiveTill      int64                    `json:"active_till"`
	Description     *string                  `json:"description,omitempty"`
	MaintenanceType *int                     `json:"maintenance_type,omitempty"`
	TagsEvalType    *int                     `json:"tags_evaltype,omitempty"`
	Timeperiods     []MaintenancePeriodInput `json:"timeperiods"`
	Tags            []MaintenanceTagInput    `json:"tags,omitzero"`
	Groups          []HostGroupRef           `json:"groups,omitzero"`
	Hosts           []HostRef                `json:"hosts,omitzero"`
}

func (p MaintenanceCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("maintenancecreateparams.name is required")
	}
	if len(p.Timeperiods) == 0 {
		return ValidationError("maintenancecreateparams.timeperiods must not be empty")
	}
	for _, value := range p.Timeperiods {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Groups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Hosts {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if len(p.Groups) == 0 && len(p.Hosts) == 0 {
		return ValidationError("maintenance requires a host or host group")
	}
	return nil
}

// MaintenanceUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/object
type MaintenanceUpdateParams struct {
	Triggers   []TriggerRef                `json:"triggers,omitzero"`
	EventNames []MaintenanceEventNameInput `json:"event_names,omitzero"`

	MaintenanceID   string                   `json:"maintenanceid"`
	Name            *string                  `json:"name,omitempty"`
	ActiveSince     *int64                   `json:"active_since,omitempty"`
	ActiveTill      *int64                   `json:"active_till,omitempty"`
	Description     *string                  `json:"description,omitempty"`
	MaintenanceType *int                     `json:"maintenance_type,omitempty"`
	TagsEvalType    *int                     `json:"tags_evaltype,omitempty"`
	Timeperiods     []MaintenancePeriodInput `json:"timeperiods,omitzero"`
	Tags            []MaintenanceTagInput    `json:"tags,omitzero"`
	Groups          []HostGroupRef           `json:"groups,omitzero"`
	Hosts           []HostRef                `json:"hosts,omitzero"`
}

func (p MaintenanceUpdateParams) validate() error {
	if err := requireWriteID(p.MaintenanceID, "MaintenanceUpdateParams.MaintenanceID"); err != nil {
		return err
	}
	for _, value := range p.Timeperiods {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Groups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Hosts {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p MaintenanceUpdateParams) writeID() string { return p.MaintenanceID }

// TriggerCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/object
type TriggerCreateParams struct {
	Dependencies []TriggerRef `json:"dependencies,omitzero"`

	Description        string     `json:"description"`
	Expression         string     `json:"expression"`
	EventName          *string    `json:"event_name,omitempty"`
	OpData             *string    `json:"opdata,omitempty"`
	Comments           *string    `json:"comments,omitempty"`
	Priority           *Severity  `json:"priority,omitempty"`
	Status             *int       `json:"status,omitempty"`
	Type               *int       `json:"type,omitempty"`
	RecoveryMode       *int       `json:"recovery_mode,omitempty"`
	RecoveryExpression *string    `json:"recovery_expression,omitempty"`
	CorrelationMode    *int       `json:"correlation_mode,omitempty"`
	CorrelationTag     *string    `json:"correlation_tag,omitempty"`
	ManualClose        *int       `json:"manual_close,omitempty"`
	URL                *string    `json:"url,omitempty"`
	URLName            *string    `json:"url_name,omitempty"`
	UUID               *string    `json:"uuid,omitempty"`
	Tags               []TagInput `json:"tags,omitzero"`
}

func (p TriggerCreateParams) validate() error {
	if p.Priority != nil {
		if err := p.Priority.validate(); err != nil {
			return err
		}
	}
	if p.Description == "" {
		return ValidationError("triggercreateparams.description is required")
	}
	if p.Expression == "" {
		return ValidationError("triggercreateparams.expression is required")
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// TriggerUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/object
type TriggerUpdateParams struct {
	Dependencies []TriggerRef `json:"dependencies,omitzero"`

	TriggerID          string     `json:"triggerid"`
	Description        *string    `json:"description,omitempty"`
	Expression         *string    `json:"expression,omitempty"`
	EventName          *string    `json:"event_name,omitempty"`
	OpData             *string    `json:"opdata,omitempty"`
	Comments           *string    `json:"comments,omitempty"`
	Priority           *Severity  `json:"priority,omitempty"`
	Status             *int       `json:"status,omitempty"`
	Type               *int       `json:"type,omitempty"`
	RecoveryMode       *int       `json:"recovery_mode,omitempty"`
	RecoveryExpression *string    `json:"recovery_expression,omitempty"`
	CorrelationMode    *int       `json:"correlation_mode,omitempty"`
	CorrelationTag     *string    `json:"correlation_tag,omitempty"`
	ManualClose        *int       `json:"manual_close,omitempty"`
	URL                *string    `json:"url,omitempty"`
	URLName            *string    `json:"url_name,omitempty"`
	UUID               *string    `json:"uuid,omitempty"`
	Tags               []TagInput `json:"tags,omitzero"`
}

func (p TriggerUpdateParams) validate() error {
	if p.Priority != nil {
		if err := p.Priority.validate(); err != nil {
			return err
		}
	}
	if err := requireWriteID(p.TriggerID, "TriggerUpdateParams.TriggerID"); err != nil {
		return err
	}
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p TriggerUpdateParams) writeID() string { return p.TriggerID }
