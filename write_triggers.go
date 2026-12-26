package zabbix

// MaintenanceTagInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/object
type MaintenanceTagInput struct {
	Tag      string  `json:"tag"`
	Operator *int    `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

func (p MaintenanceTagInput) validate() error {
	if p.Operator != nil && (*p.Operator < 0 || *p.Operator > 3) {
		return ValidationError("invalid maintenance tag operator")
	}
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
	if err := checkLinks(p.Dependencies); err != nil {
		return err
	}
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

	TriggerID          TriggerPrototypeID `json:"triggerid"`
	Description        *string            `json:"description,omitempty"`
	Expression         *string            `json:"expression,omitempty"`
	EventName          *string            `json:"event_name,omitempty"`
	OpData             *string            `json:"opdata,omitempty"`
	Comments           *string            `json:"comments,omitempty"`
	Priority           *Severity          `json:"priority,omitempty"`
	Status             *int               `json:"status,omitempty"`
	Type               *int               `json:"type,omitempty"`
	RecoveryMode       *int               `json:"recovery_mode,omitempty"`
	RecoveryExpression *string            `json:"recovery_expression,omitempty"`
	CorrelationMode    *int               `json:"correlation_mode,omitempty"`
	CorrelationTag     *string            `json:"correlation_tag,omitempty"`
	ManualClose        *int               `json:"manual_close,omitempty"`
	URL                *string            `json:"url,omitempty"`
	URLName            *string            `json:"url_name,omitempty"`
	UUID               *string            `json:"uuid,omitempty"`
	Discover           *int               `json:"discover,omitempty"`
	Tags               []TagInput         `json:"tags,omitzero"`
}

func (p TriggerPrototypeUpdateParams) validate() error {
	if err := checkLinks(p.Dependencies); err != nil {
		return err
	}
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

func (p TriggerPrototypeUpdateParams) writeID() TriggerPrototypeID { return p.TriggerID }

func validateMaintenanceTargets(kind *int, triggers []TriggerRef, names []MaintenanceEventNameInput, tags []MaintenanceTagInput) error {
	if kind != nil {
		if *kind != 0 && *kind != 1 {
			return ValidationError("invalid maintenance type")
		}
		if *kind == 1 && len(triggers)+len(names)+len(tags) > 0 {
			return ValidationError("event filters and triggers require data collection")
		}
	}
	if err := checkLinks(triggers); err != nil {
		return err
	}
	for _, name := range names {
		if name.Value == nil || *name.Value == "" {
			return ValidationError("maintenance event name requires a value")
		}
		if name.Operator != nil && *name.Operator != 2 && *name.Operator != 3 {
			return ValidationError("invalid maintenance event name operator")
		}
	}
	return nil
}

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
	if p.ActiveSince < 0 || p.ActiveTill <= p.ActiveSince {
		return ValidationError("invalid maintenance bounds")
	}
	if len(p.Timeperiods) == 0 {
		return ValidationError("maintenancecreateparams.timeperiods must not be empty")
	}
	if err := validateMaintenanceTargets(p.MaintenanceType, p.Triggers, p.EventNames, p.Tags); err != nil {
		return err
	}
	if err := checkLinks(p.Timeperiods); err != nil {
		return err
	}
	if err := checkLinks(p.Tags); err != nil {
		return err
	}
	if err := checkLinks(p.Groups); err != nil {
		return err
	}
	if err := checkLinks(p.Hosts); err != nil {
		return err
	}
	if len(p.Groups) == 0 && len(p.Hosts) == 0 && len(p.Triggers) == 0 {
		return ValidationError("maintenance requires a host, host group or trigger")
	}
	return nil
}

// MaintenanceUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/maintenance/object
type MaintenanceUpdateParams struct {
	Triggers   []TriggerRef                `json:"triggers,omitzero"`
	EventNames []MaintenanceEventNameInput `json:"event_names,omitzero"`

	MaintenanceID   MaintenanceID            `json:"maintenanceid"`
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
	if p.Timeperiods != nil && len(p.Timeperiods) == 0 {
		return ValidationError("maintenance requires a non-empty schedule")
	}
	if p.ActiveSince != nil && *p.ActiveSince < 0 || p.ActiveTill != nil && *p.ActiveTill < 0 || p.ActiveSince != nil && p.ActiveTill != nil && *p.ActiveTill <= *p.ActiveSince {
		return ValidationError("invalid maintenance bounds")
	}
	if err := validateMaintenanceTargets(p.MaintenanceType, p.Triggers, p.EventNames, p.Tags); err != nil {
		return err
	}
	if err := checkLinks(p.Timeperiods); err != nil {
		return err
	}
	if err := checkLinks(p.Tags); err != nil {
		return err
	}
	if err := checkLinks(p.Groups); err != nil {
		return err
	}
	if err := checkLinks(p.Hosts); err != nil {
		return err
	}
	return nil
}

func (p MaintenanceUpdateParams) writeID() MaintenanceID { return p.MaintenanceID }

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
	if err := checkLinks(p.Dependencies); err != nil {
		return err
	}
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

	TriggerID          TriggerID  `json:"triggerid"`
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
	if err := checkLinks(p.Dependencies); err != nil {
		return err
	}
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

func (p TriggerUpdateParams) writeID() TriggerID { return p.TriggerID }
