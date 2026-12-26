package zabbix

// GraphItemInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphitem/object
type GraphItemInput struct {
	ItemID    ItemID `json:"itemid"`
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

// GraphItemUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphitem/object
type GraphItemUpdateInput struct {
	GItemID   *GraphItemID `json:"gitemid,omitempty"`
	ItemID    *ItemID      `json:"itemid,omitempty"`
	DrawType  *int         `json:"drawtype,omitempty"`
	SortOrder *int         `json:"sortorder,omitempty"`
	Color     *string      `json:"color,omitempty"`
	YAxisSide *int         `json:"yaxisside,omitempty"`
	CalcFnc   *int         `json:"calc_fnc,omitempty"`
	Type      *int         `json:"type,omitempty"`
}

func (p GraphItemUpdateInput) validate() error {
	if err := validateOptionalRef(p.GItemID, "gitemid"); err != nil {
		return err
	}
	if err := validateOptionalRef(p.ItemID, "itemid"); err != nil {
		return err
	}
	if p.Color != nil && *p.Color == "" {
		return ValidationError("graph color cannot be empty")
	}
	if p.GItemID == nil && (p.ItemID == nil || *p.ItemID == "" || p.Color == nil || *p.Color == "") {
		return ValidationError("new graph items require itemid and color")
	}
	return nil
}

// GraphPrototypeCreateParams contains writable Zabbix fields.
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
	YMinItemID     *ItemID          `json:"ymin_itemid,omitempty"`
	YMaxItemID     *ItemID          `json:"ymax_itemid,omitempty"`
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
	if err := validateGraphAxis(p.YMinType, p.YMinItemID, true); err != nil {
		return err
	}
	if err := validateGraphAxis(p.YMaxType, p.YMaxItemID, true); err != nil {
		return err
	}
	return checkLinks(p.GItems)
}

// GraphPrototypeUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/object
type GraphPrototypeUpdateParams struct {
	GraphID        GraphPrototypeID       `json:"graphid"`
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
	YMinItemID     *ItemID                `json:"ymin_itemid,omitempty"`
	YMaxItemID     *ItemID                `json:"ymax_itemid,omitempty"`
	Discover       *int                   `json:"discover,omitempty"`
	UUID           *string                `json:"uuid,omitempty"`
	GItems         []GraphItemUpdateInput `json:"gitems,omitzero"`
}

func (p GraphPrototypeUpdateParams) validate() error {
	if err := requireWriteID(p.GraphID, "GraphPrototypeUpdateParams.GraphID"); err != nil {
		return err
	}
	if err := validateGraphAxis(p.YMinType, p.YMinItemID, false); err != nil {
		return err
	}
	if err := validateGraphAxis(p.YMaxType, p.YMaxItemID, false); err != nil {
		return err
	}
	if p.GItems != nil && len(p.GItems) == 0 {
		return ValidationError("graph items must not be empty")
	}
	return checkLinks(p.GItems)
}

func (p GraphPrototypeUpdateParams) writeID() GraphPrototypeID { return p.GraphID }

// GraphCreateParams contains writable Zabbix fields.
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
	YMinItemID     *ItemID          `json:"ymin_itemid,omitempty"`
	YMaxItemID     *ItemID          `json:"ymax_itemid,omitempty"`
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
	if err := validateGraphAxis(p.YMinType, p.YMinItemID, true); err != nil {
		return err
	}
	if err := validateGraphAxis(p.YMaxType, p.YMaxItemID, true); err != nil {
		return err
	}
	return checkLinks(p.GItems)
}

// GraphUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/object
type GraphUpdateParams struct {
	GraphID        GraphID                `json:"graphid"`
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
	YMinItemID     *ItemID                `json:"ymin_itemid,omitempty"`
	YMaxItemID     *ItemID                `json:"ymax_itemid,omitempty"`
	UUID           *string                `json:"uuid,omitempty"`
	GItems         []GraphItemUpdateInput `json:"gitems,omitzero"`
}

func (p GraphUpdateParams) validate() error {
	if err := requireWriteID(p.GraphID, "GraphUpdateParams.GraphID"); err != nil {
		return err
	}
	if err := validateGraphAxis(p.YMinType, p.YMinItemID, false); err != nil {
		return err
	}
	if err := validateGraphAxis(p.YMaxType, p.YMaxItemID, false); err != nil {
		return err
	}
	if p.GItems != nil && len(p.GItems) == 0 {
		return ValidationError("graph items must not be empty")
	}
	return checkLinks(p.GItems)
}

func (p GraphUpdateParams) writeID() GraphID { return p.GraphID }

// An update with no supplied item can refer to the current axis item.
func validateGraphAxis[I ~string](mode *int, id *I, creating bool) error {
	if outsideWriteRange(mode, 0, 2) {
		return ValidationError("invalid graph axis mode")
	}
	if mode != nil && *mode == 2 {
		if creating && id == nil {
			return ValidationError("item axis requires an item id")
		}
		return validateOptionalRef(id, "axis itemid")
	}
	return validateDefaultRef(id, "axis itemid")
}
