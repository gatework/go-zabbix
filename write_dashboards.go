package zabbix

import (
	"bytes"
	"encoding/json"
)

// GraphItemInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphitem/object
type GraphItemInput struct {
	ItemID    string `json:"itemid"`
	DrawType  *int   `json:"drawtype,omitempty"`
	SortOrder *int   `json:"sortorder,omitempty"`
	Color     string `json:"color"`
	YAxisSide *int   `json:"yaxisside,omitempty"`
	CalcFnc   *int   `json:"calc_fnc,omitempty"`
	Type      *int   `json:"type,omitempty"`
}

func (p GraphItemInput) validate() error {
	if err := requireWriteID(p.ItemID, "GraphItemInput.ItemID"); err != nil {
		return err
	}
	if p.Color == "" {
		return ValidationError("graphiteminput.color is required")
	}
	return nil
}

// GraphItemUpdateInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphitem/object
type GraphItemUpdateInput struct {
	GItemID   *string `json:"gitemid,omitempty"`
	ItemID    *string `json:"itemid,omitempty"`
	DrawType  *int    `json:"drawtype,omitempty"`
	SortOrder *int    `json:"sortorder,omitempty"`
	Color     *string `json:"color,omitempty"`
	YAxisSide *int    `json:"yaxisside,omitempty"`
	CalcFnc   *int    `json:"calc_fnc,omitempty"`
	Type      *int    `json:"type,omitempty"`
}

func (p GraphItemUpdateInput) validate() error {
	if p.GItemID == nil && (p.ItemID == nil || *p.ItemID == "" || p.Color == nil || *p.Color == "") {
		return ValidationError("new graph items require itemid and color")
	}
	return nil
}

// DashboardPageInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardPageInput struct {
	Name          *string                `json:"name,omitempty"`
	DisplayPeriod *int                   `json:"display_period,omitempty"`
	Widgets       []DashboardWidgetInput `json:"widgets,omitzero"`
}

func (p DashboardPageInput) validate() error {
	for _, value := range p.Widgets {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// DashboardPageUpdateInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardPageUpdateInput struct {
	DashboardPageID *string                      `json:"dashboard_pageid,omitempty"`
	Name            *string                      `json:"name,omitempty"`
	DisplayPeriod   *int                         `json:"display_period,omitempty"`
	Widgets         []DashboardWidgetUpdateInput `json:"widgets,omitzero"`
}

func (p DashboardPageUpdateInput) validate() error {
	for _, value := range p.Widgets {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// DashboardWidgetInput contains writable Zabbix 7.4 fields.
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
	for _, value := range p.Fields {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// DashboardWidgetUpdateInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardWidgetUpdateInput struct {
	WidgetID *string            `json:"widgetid,omitempty"`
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
	for _, value := range p.Fields {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.WidgetID == nil && (p.Type == nil || *p.Type == "") {
		return ValidationError("new widgets require type")
	}
	return nil
}

// TemplateDashboardPageInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardPageInput struct {
	Name          *string                        `json:"name,omitempty"`
	DisplayPeriod *int                           `json:"display_period,omitempty"`
	Widgets       []TemplateDashboardWidgetInput `json:"widgets,omitzero"`
}

func (p TemplateDashboardPageInput) validate() error {
	for _, value := range p.Widgets {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// TemplateDashboardPageUpdateInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardPageUpdateInput struct {
	DashboardPageID *string                              `json:"dashboard_pageid,omitempty"`
	Name            *string                              `json:"name,omitempty"`
	DisplayPeriod   *int                                 `json:"display_period,omitempty"`
	Widgets         []TemplateDashboardWidgetUpdateInput `json:"widgets,omitzero"`
}

func (p TemplateDashboardPageUpdateInput) validate() error {
	for _, value := range p.Widgets {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// TemplateDashboardWidgetInput contains writable Zabbix 7.4 fields.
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
	for _, value := range p.Fields {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// TemplateDashboardWidgetUpdateInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardWidgetUpdateInput struct {
	WidgetID *string            `json:"widgetid,omitempty"`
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
	for _, value := range p.Fields {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.WidgetID == nil && (p.Type == nil || *p.Type == "") {
		return ValidationError("new widgets require type")
	}
	return nil
}

// WidgetFieldInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type WidgetFieldInput struct {
	Type  int             `json:"type"`
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

func (p WidgetFieldInput) validate() error {
	if p.Name == "" {
		return ValidationError("widgetfieldinput.name is required")
	}
	v := bytes.TrimSpace(p.Value)
	if len(v) == 0 || !json.Valid(v) || (v[0] != '"' && v[0] != '-' && (v[0] < '0' || v[0] > '9')) {
		return ValidationError("widget field value must be a string or number")
	}
	return nil
}

// DashboardUserInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardUserInput struct {
	UserID     string `json:"userid"`
	Permission int    `json:"permission"`
}

func (p DashboardUserInput) validate() error {
	if err := requireWriteID(p.UserID, "DashboardUserInput.UserID"); err != nil {
		return err
	}
	return nil
}

// DashboardUserGroupInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardUserGroupInput struct {
	UsrGrpID   string `json:"usrgrpid"`
	Permission int    `json:"permission"`
}

func (p DashboardUserGroupInput) validate() error {
	if err := requireWriteID(p.UsrGrpID, "DashboardUserGroupInput.UsrGrpID"); err != nil {
		return err
	}
	return nil
}

// TemplateDashboardCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardCreateParams struct {
	TemplateID    string                       `json:"templateid"`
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
	for _, value := range p.Pages {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// TemplateDashboardUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type TemplateDashboardUpdateParams struct {
	DashboardID   string                             `json:"dashboardid"`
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
	for _, value := range p.Pages {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p TemplateDashboardUpdateParams) writeID() string { return p.DashboardID }

// GraphPrototypeCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/object
type GraphPrototypeCreateParams struct {
	Name           string           `json:"name"`
	Width          int              `json:"width"`
	Height         int              `json:"height"`
	YAxisMin       *float64         `json:"yaxismin,omitempty"`
	YAxisMax       *float64         `json:"yaxismax,omitempty"`
	ShowWorkPeriod *int             `json:"show_work_period,omitempty"`
	ShowTriggers   *int             `json:"show_triggers,omitempty"`
	GraphType      *int             `json:"graphtype,omitempty"`
	ShowLegend     *int             `json:"show_legend,omitempty"`
	Show3D         *int             `json:"show_3d,omitempty"`
	PercentLeft    *float64         `json:"percent_left,omitempty"`
	PercentRight   *float64         `json:"percent_right,omitempty"`
	YMinType       *int             `json:"ymin_type,omitempty"`
	YMaxType       *int             `json:"ymax_type,omitempty"`
	YMinItemID     *string          `json:"ymin_itemid,omitempty"`
	YMaxItemID     *string          `json:"ymax_itemid,omitempty"`
	Discover       *int             `json:"discover,omitempty"`
	UUID           *string          `json:"uuid,omitempty"`
	GItems         []GraphItemInput `json:"gitems"`
}

func (p GraphPrototypeCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("graphprototypecreateparams.name is required")
	}
	if len(p.GItems) == 0 {
		return ValidationError("graphprototypecreateparams.gitems must not be empty")
	}
	for _, value := range p.GItems {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// GraphPrototypeUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/object
type GraphPrototypeUpdateParams struct {
	GraphID        string                 `json:"graphid"`
	Name           *string                `json:"name,omitempty"`
	Width          *int                   `json:"width,omitempty"`
	Height         *int                   `json:"height,omitempty"`
	YAxisMin       *float64               `json:"yaxismin,omitempty"`
	YAxisMax       *float64               `json:"yaxismax,omitempty"`
	ShowWorkPeriod *int                   `json:"show_work_period,omitempty"`
	ShowTriggers   *int                   `json:"show_triggers,omitempty"`
	GraphType      *int                   `json:"graphtype,omitempty"`
	ShowLegend     *int                   `json:"show_legend,omitempty"`
	Show3D         *int                   `json:"show_3d,omitempty"`
	PercentLeft    *float64               `json:"percent_left,omitempty"`
	PercentRight   *float64               `json:"percent_right,omitempty"`
	YMinType       *int                   `json:"ymin_type,omitempty"`
	YMaxType       *int                   `json:"ymax_type,omitempty"`
	YMinItemID     *string                `json:"ymin_itemid,omitempty"`
	YMaxItemID     *string                `json:"ymax_itemid,omitempty"`
	Discover       *int                   `json:"discover,omitempty"`
	UUID           *string                `json:"uuid,omitempty"`
	GItems         []GraphItemUpdateInput `json:"gitems,omitzero"`
}

func (p GraphPrototypeUpdateParams) validate() error {
	if err := requireWriteID(p.GraphID, "GraphPrototypeUpdateParams.GraphID"); err != nil {
		return err
	}
	for _, value := range p.GItems {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p GraphPrototypeUpdateParams) writeID() string { return p.GraphID }

// GraphCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/object
type GraphCreateParams struct {
	Name           string           `json:"name"`
	Width          int              `json:"width"`
	Height         int              `json:"height"`
	YAxisMin       *float64         `json:"yaxismin,omitempty"`
	YAxisMax       *float64         `json:"yaxismax,omitempty"`
	ShowWorkPeriod *int             `json:"show_work_period,omitempty"`
	ShowTriggers   *int             `json:"show_triggers,omitempty"`
	GraphType      *int             `json:"graphtype,omitempty"`
	ShowLegend     *int             `json:"show_legend,omitempty"`
	Show3D         *int             `json:"show_3d,omitempty"`
	PercentLeft    *float64         `json:"percent_left,omitempty"`
	PercentRight   *float64         `json:"percent_right,omitempty"`
	YMinType       *int             `json:"ymin_type,omitempty"`
	YMaxType       *int             `json:"ymax_type,omitempty"`
	YMinItemID     *string          `json:"ymin_itemid,omitempty"`
	YMaxItemID     *string          `json:"ymax_itemid,omitempty"`
	UUID           *string          `json:"uuid,omitempty"`
	GItems         []GraphItemInput `json:"gitems"`
}

func (p GraphCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("graphcreateparams.name is required")
	}
	if len(p.GItems) == 0 {
		return ValidationError("graphcreateparams.gitems must not be empty")
	}
	for _, value := range p.GItems {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// GraphUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/object
type GraphUpdateParams struct {
	GraphID        string                 `json:"graphid"`
	Name           *string                `json:"name,omitempty"`
	Width          *int                   `json:"width,omitempty"`
	Height         *int                   `json:"height,omitempty"`
	YAxisMin       *float64               `json:"yaxismin,omitempty"`
	YAxisMax       *float64               `json:"yaxismax,omitempty"`
	ShowWorkPeriod *int                   `json:"show_work_period,omitempty"`
	ShowTriggers   *int                   `json:"show_triggers,omitempty"`
	GraphType      *int                   `json:"graphtype,omitempty"`
	ShowLegend     *int                   `json:"show_legend,omitempty"`
	Show3D         *int                   `json:"show_3d,omitempty"`
	PercentLeft    *float64               `json:"percent_left,omitempty"`
	PercentRight   *float64               `json:"percent_right,omitempty"`
	YMinType       *int                   `json:"ymin_type,omitempty"`
	YMaxType       *int                   `json:"ymax_type,omitempty"`
	YMinItemID     *string                `json:"ymin_itemid,omitempty"`
	YMaxItemID     *string                `json:"ymax_itemid,omitempty"`
	UUID           *string                `json:"uuid,omitempty"`
	GItems         []GraphItemUpdateInput `json:"gitems,omitzero"`
}

func (p GraphUpdateParams) validate() error {
	if err := requireWriteID(p.GraphID, "GraphUpdateParams.GraphID"); err != nil {
		return err
	}
	for _, value := range p.GItems {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p GraphUpdateParams) writeID() string { return p.GraphID }

// DashboardCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardCreateParams struct {
	Name          string                    `json:"name"`
	UserID        *string                   `json:"userid,omitempty"`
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
	for _, value := range p.Pages {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Users {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.UserGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// DashboardUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type DashboardUpdateParams struct {
	DashboardID   string                     `json:"dashboardid"`
	Name          *string                    `json:"name,omitempty"`
	UserID        *string                    `json:"userid,omitempty"`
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
	for _, value := range p.Pages {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Users {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.UserGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p DashboardUpdateParams) writeID() string { return p.DashboardID }
