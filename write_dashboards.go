package zabbix

// DashboardPageInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardPageInput struct {
	Name          *string                `json:"name,omitempty"`
	DisplayPeriod *int                   `json:"display_period,omitempty"`
	Widgets       []DashboardWidgetInput `json:"widgets,omitzero"`
}

func (p DashboardPageInput) validate() error {
	if err := validateDisplayPeriod(p.DisplayPeriod, true); err != nil {
		return err
	}
	return checkLinks(p.Widgets)
}

// DashboardPageUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardPageUpdateInput struct {
	DashboardPageID *DashboardPageID             `json:"dashboard_pageid,omitempty"`
	Name            *string                      `json:"name,omitempty"`
	DisplayPeriod   *int                         `json:"display_period,omitempty"`
	Widgets         []DashboardWidgetUpdateInput `json:"widgets,omitzero"`
}

func (p DashboardPageUpdateInput) validate() error {
	if err := validateDisplayPeriod(p.DisplayPeriod, true); err != nil {
		return err
	}
	if err := validateOptionalRef(p.DashboardPageID, "dashboard_pageid"); err != nil {
		return err
	}
	return checkLinks(p.Widgets)
}

// DashboardWidgetInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardWidgetInput struct {
	Type     string             `json:"type"`
	Name     *string            `json:"name,omitempty"`
	X        *int               `json:"x,omitempty"`
	Y        *int               `json:"y,omitempty"`
	Width    *int               `json:"width,omitempty"`
	Height   *int               `json:"height,omitempty"`
	ViewMode *int               `json:"view_mode,omitempty"`
	Fields   []WidgetFieldInput `json:"fields,omitzero"`
}

func (p DashboardWidgetInput) validate() error {
	if p.Type == "" {
		return ValidationError("dashboardwidgetinput.type is required")
	}
	if err := validateWidgetBounds(p.X, p.Y, p.Width, p.Height, p.ViewMode); err != nil {
		return err
	}
	return checkLinks(p.Fields)
}

// DashboardWidgetUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardWidgetUpdateInput struct {
	WidgetID *WidgetID          `json:"widgetid,omitempty"`
	Type     *string            `json:"type,omitempty"`
	Name     *string            `json:"name,omitempty"`
	X        *int               `json:"x,omitempty"`
	Y        *int               `json:"y,omitempty"`
	Width    *int               `json:"width,omitempty"`
	Height   *int               `json:"height,omitempty"`
	ViewMode *int               `json:"view_mode,omitempty"`
	Fields   []WidgetFieldInput `json:"fields,omitzero"`
}

func (p DashboardWidgetUpdateInput) validate() error {
	if err := validateWidgetBounds(p.X, p.Y, p.Width, p.Height, p.ViewMode); err != nil {
		return err
	}
	if err := validateOptionalRef(p.WidgetID, "widgetid"); err != nil {
		return err
	}
	if p.WidgetID == nil && p.Type == nil || p.Type != nil && *p.Type == "" {
		return ValidationError("dashboard widget type is required")
	}
	return checkLinks(p.Fields)
}

// TemplateDashboardPageInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardPageInput struct {
	Name          *string                        `json:"name,omitempty"`
	DisplayPeriod *int                           `json:"display_period,omitempty"`
	Widgets       []TemplateDashboardWidgetInput `json:"widgets,omitzero"`
}

func (p TemplateDashboardPageInput) validate() error {
	if err := validateDisplayPeriod(p.DisplayPeriod, true); err != nil {
		return err
	}
	return checkLinks(p.Widgets)
}

// TemplateDashboardPageUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardPageUpdateInput struct {
	DashboardPageID *DashboardPageID                     `json:"dashboard_pageid,omitempty"`
	Name            *string                              `json:"name,omitempty"`
	DisplayPeriod   *int                                 `json:"display_period,omitempty"`
	Widgets         []TemplateDashboardWidgetUpdateInput `json:"widgets,omitzero"`
}

func (p TemplateDashboardPageUpdateInput) validate() error {
	if err := validateDisplayPeriod(p.DisplayPeriod, true); err != nil {
		return err
	}
	if err := validateOptionalRef(p.DashboardPageID, "dashboard_pageid"); err != nil {
		return err
	}
	return checkLinks(p.Widgets)
}

// TemplateDashboardWidgetInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardWidgetInput struct {
	Type     string             `json:"type"`
	Name     *string            `json:"name,omitempty"`
	X        *int               `json:"x,omitempty"`
	Y        *int               `json:"y,omitempty"`
	Width    *int               `json:"width,omitempty"`
	Height   *int               `json:"height,omitempty"`
	ViewMode *int               `json:"view_mode,omitempty"`
	Fields   []WidgetFieldInput `json:"fields,omitzero"`
}

func (p TemplateDashboardWidgetInput) validate() error {
	if p.Type == "" {
		return ValidationError("templatedashboardwidgetinput.type is required")
	}
	if err := validateWidgetBounds(p.X, p.Y, p.Width, p.Height, p.ViewMode); err != nil {
		return err
	}
	return checkLinks(p.Fields)
}

// TemplateDashboardWidgetUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardWidgetUpdateInput struct {
	WidgetID *WidgetID          `json:"widgetid,omitempty"`
	Type     *string            `json:"type,omitempty"`
	Name     *string            `json:"name,omitempty"`
	X        *int               `json:"x,omitempty"`
	Y        *int               `json:"y,omitempty"`
	Width    *int               `json:"width,omitempty"`
	Height   *int               `json:"height,omitempty"`
	ViewMode *int               `json:"view_mode,omitempty"`
	Fields   []WidgetFieldInput `json:"fields,omitzero"`
}

func (p TemplateDashboardWidgetUpdateInput) validate() error {
	if err := validateWidgetBounds(p.X, p.Y, p.Width, p.Height, p.ViewMode); err != nil {
		return err
	}
	if err := validateOptionalRef(p.WidgetID, "widgetid"); err != nil {
		return err
	}
	if p.WidgetID == nil && p.Type == nil || p.Type != nil && *p.Type == "" {
		return ValidationError("dashboard widget type is required")
	}
	return checkLinks(p.Fields)
}

// DashboardUserInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardUserInput struct {
	UserID     UserID     `json:"userid"`
	Permission Permission `json:"permission"`
}

func (p DashboardUserInput) validate() error {
	if err := requireWriteID(p.UserID, "DashboardUserInput.UserID"); err != nil {
		return err
	}
	return p.Permission.validateShare()
}

// DashboardUserGroupInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardUserGroupInput struct {
	UsrGrpID   UserGroupID `json:"usrgrpid"`
	Permission Permission  `json:"permission"`
}

func (p DashboardUserGroupInput) validate() error {
	if err := requireWriteID(p.UsrGrpID, "DashboardUserGroupInput.UsrGrpID"); err != nil {
		return err
	}
	return p.Permission.validateShare()
}

// TemplateDashboardCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardCreateParams struct {
	TemplateID    TemplateID                   `json:"templateid"`
	Name          string                       `json:"name"`
	DisplayPeriod *int                         `json:"display_period,omitempty"`
	AutoStart     *int                         `json:"auto_start,omitempty"`
	UUID          *string                      `json:"uuid,omitempty"`
	Pages         []TemplateDashboardPageInput `json:"pages"`
}

func (p TemplateDashboardCreateParams) validate() error {
	if err := requireWriteID(p.TemplateID, "TemplateDashboardCreateParams.TemplateID"); err != nil {
		return err
	}
	if p.Name == "" {
		return ValidationError("templatedashboardcreateparams.name is required")
	}
	if len(p.Pages) == 0 {
		return ValidationError("templatedashboardcreateparams.pages must not be empty")
	}
	if !validWriteFlags(p.AutoStart) || len(p.Pages) > 50 || p.Pages != nil && len(p.Pages) == 0 {
		return ValidationError("invalid dashboard auto start or page count")
	}
	if err := validateDisplayPeriod(p.DisplayPeriod, false); err != nil {
		return err
	}
	return checkLinks(p.Pages)
}

// TemplateDashboardUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardUpdateParams struct {
	DashboardID   TemplateDashboardID                `json:"dashboardid"`
	Name          *string                            `json:"name,omitempty"`
	DisplayPeriod *int                               `json:"display_period,omitempty"`
	AutoStart     *int                               `json:"auto_start,omitempty"`
	UUID          *string                            `json:"uuid,omitempty"`
	Pages         []TemplateDashboardPageUpdateInput `json:"pages,omitzero"`
}

func (p TemplateDashboardUpdateParams) validate() error {
	if err := requireWriteID(p.DashboardID, "TemplateDashboardUpdateParams.DashboardID"); err != nil {
		return err
	}
	if !validWriteFlags(p.AutoStart) || len(p.Pages) > 50 || p.Pages != nil && len(p.Pages) == 0 {
		return ValidationError("invalid dashboard auto start or page count")
	}
	if err := validateDisplayPeriod(p.DisplayPeriod, false); err != nil {
		return err
	}
	return checkLinks(p.Pages)
}

func (p TemplateDashboardUpdateParams) writeID() TemplateDashboardID { return p.DashboardID }

// DashboardCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardCreateParams struct {
	Name          string                    `json:"name"`
	UserID        *UserID                   `json:"userid,omitempty"`
	Private       *int                      `json:"private,omitempty"`
	DisplayPeriod *int                      `json:"display_period,omitempty"`
	AutoStart     *int                      `json:"auto_start,omitempty"`
	Pages         []DashboardPageInput      `json:"pages"`
	Users         []DashboardUserInput      `json:"users,omitzero"`
	UserGroups    []DashboardUserGroupInput `json:"userGroups,omitzero"`
}

func (p DashboardCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("dashboardcreateparams.name is required")
	}
	if len(p.Pages) == 0 {
		return ValidationError("dashboardcreateparams.pages must not be empty")
	}
	if !validWriteFlags(p.AutoStart) || len(p.Pages) > 50 || p.Pages != nil && len(p.Pages) == 0 {
		return ValidationError("invalid dashboard auto start or page count")
	}
	if err := validateDisplayPeriod(p.DisplayPeriod, false); err != nil {
		return err
	}
	if err := validateOptionalRef(p.UserID, "userid"); err != nil {
		return err
	}
	if !validWriteFlags(p.Private) {
		return ValidationError("invalid dashboard sharing setting")
	}
	if err := checkLinks(p.Pages); err != nil {
		return err
	}
	if err := checkLinks(p.Users); err != nil {
		return err
	}
	return checkLinks(p.UserGroups)
}

// DashboardUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardUpdateParams struct {
	DashboardID   DashboardID                `json:"dashboardid"`
	Name          *string                    `json:"name,omitempty"`
	UserID        *UserID                    `json:"userid,omitempty"`
	Private       *int                       `json:"private,omitempty"`
	DisplayPeriod *int                       `json:"display_period,omitempty"`
	AutoStart     *int                       `json:"auto_start,omitempty"`
	Pages         []DashboardPageUpdateInput `json:"pages,omitzero"`
	Users         []DashboardUserInput       `json:"users,omitzero"`
	UserGroups    []DashboardUserGroupInput  `json:"userGroups,omitzero"`
}

func (p DashboardUpdateParams) validate() error {
	if err := requireWriteID(p.DashboardID, "DashboardUpdateParams.DashboardID"); err != nil {
		return err
	}
	if !validWriteFlags(p.AutoStart) || len(p.Pages) > 50 || p.Pages != nil && len(p.Pages) == 0 {
		return ValidationError("invalid dashboard auto start or page count")
	}
	if err := validateDisplayPeriod(p.DisplayPeriod, false); err != nil {
		return err
	}
	if err := validateOptionalRef(p.UserID, "userid"); err != nil {
		return err
	}
	if !validWriteFlags(p.Private) {
		return ValidationError("invalid dashboard sharing setting")
	}
	if err := checkLinks(p.Pages); err != nil {
		return err
	}
	if err := checkLinks(p.Users); err != nil {
		return err
	}
	return checkLinks(p.UserGroups)
}

func (p DashboardUpdateParams) writeID() DashboardID { return p.DashboardID }

func validateDisplayPeriod(seconds *int, page bool) error {
	if seconds == nil || page && *seconds == 0 {
		return nil
	}
	switch *seconds {
	case 10, 30, 60, 120, 600, 1800, 3600:
		return nil
	}
	return ValidationError("invalid dashboard display period")
}
