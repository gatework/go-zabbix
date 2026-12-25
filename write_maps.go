package zabbix

// MapElementTagInput selects problems for a network map element.
type MapElementTagInput struct {
	Tag      string  `json:"tag"`
	Value    *string `json:"value,omitempty"`
	Operator *int    `json:"operator,omitempty"`
}

// IconMappingInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/object
type IconMappingInput struct {
	IconID        string `json:"iconid"`
	InventoryLink int    `json:"inventory_link"`
	Expression    string `json:"expression"`
}

func (p IconMappingInput) validate() error {
	if err := requireWriteID(p.IconID, "IconMappingInput.IconID"); err != nil {
		return err
	}
	if p.Expression == "" {
		return ValidationError("iconmappinginput.expression is required")
	}
	return nil
}

// MapElementInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapElementInput struct {
	IconIDDisabled    *string              `json:"iconid_disabled,omitempty"`
	IconIDMaintenance *string              `json:"iconid_maintenance,omitempty"`
	ShowLabel         *int                 `json:"show_label,omitempty"`
	URLs              []MapElementURLInput `json:"urls,omitzero"`
	ZIndex            *int                 `json:"zindex,omitempty"`
	Tags              []MapElementTagInput `json:"tags,omitzero"`

	SelementID     *string         `json:"selementid,omitempty"`
	ElementType    int             `json:"elementtype"`
	IconIDOff      string          `json:"iconid_off"`
	IconIDOn       *string         `json:"iconid_on,omitempty"`
	Label          *string         `json:"label,omitempty"`
	LabelLocation  *int            `json:"label_location,omitempty"`
	X              *int            `json:"x,omitempty"`
	Y              *int            `json:"y,omitempty"`
	ElementSubtype *int            `json:"elementsubtype,omitempty"`
	AreaType       *int            `json:"areatype,omitempty"`
	Width          *int            `json:"width,omitempty"`
	Height         *int            `json:"height,omitempty"`
	ViewType       *int            `json:"viewtype,omitempty"`
	UseIconMap     *int            `json:"use_iconmap,omitempty"`
	EvalType       *int            `json:"evaltype,omitempty"`
	Elements       []MapElementRef `json:"elements,omitzero"`
}

func (p MapElementInput) validate() error {
	if err := requireWriteID(p.IconIDOff, "MapElementInput.IconIDOff"); err != nil {
		return err
	}
	for _, value := range p.Elements {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// MapLinkInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapLinkInput struct {
	ShowLabel     *int                    `json:"show_label,omitempty"`
	IndicatorType *int                    `json:"indicator_type,omitempty"`
	LinkTriggers  []MapLinkTriggerInput   `json:"linktriggers,omitzero"`
	ItemID        *string                 `json:"itemid,omitempty"`
	Highlights    []MapLinkIndicatorInput `json:"highlights,omitzero"`
	Thresholds    []MapLinkIndicatorInput `json:"thresholds,omitzero"`

	LinkID      *string `json:"linkid,omitempty"`
	SelementID1 string  `json:"selementid1"`
	SelementID2 string  `json:"selementid2"`
	DrawType    *int    `json:"drawtype,omitempty"`
	Color       *string `json:"color,omitempty"`
	Label       *string `json:"label,omitempty"`
}

func (p MapLinkInput) validate() error {
	if p.SelementID1 == "" {
		return ValidationError("maplinkinput.selementid1 is required")
	}
	if p.SelementID2 == "" {
		return ValidationError("maplinkinput.selementid2 is required")
	}
	return nil
}

// MapURLInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapURLInput struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	ElementType *int   `json:"elementtype,omitempty"`
}

func (p MapURLInput) validate() error {
	if p.Name == "" {
		return ValidationError("mapurlinput.name is required")
	}
	if p.URL == "" {
		return ValidationError("mapurlinput.url is required")
	}
	return nil
}

// MapUserInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapUserInput struct {
	UserID     string `json:"userid"`
	Permission int    `json:"permission"`
}

func (p MapUserInput) validate() error {
	if err := requireWriteID(p.UserID, "MapUserInput.UserID"); err != nil {
		return err
	}
	return nil
}

// MapUserGroupInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapUserGroupInput struct {
	UsrGrpID   string `json:"usrgrpid"`
	Permission int    `json:"permission"`
}

func (p MapUserGroupInput) validate() error {
	if err := requireWriteID(p.UsrGrpID, "MapUserGroupInput.UsrGrpID"); err != nil {
		return err
	}
	return nil
}

// MapShapeInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapShapeInput struct {
	Type            int     `json:"type"`
	X               *int    `json:"x,omitempty"`
	Y               *int    `json:"y,omitempty"`
	Width           *int    `json:"width,omitempty"`
	Height          *int    `json:"height,omitempty"`
	Text            *string `json:"text,omitempty"`
	Font            *int    `json:"font,omitempty"`
	FontSize        *int    `json:"font_size,omitempty"`
	FontColor       *string `json:"font_color,omitempty"`
	TextHalign      *int    `json:"text_halign,omitempty"`
	TextValign      *int    `json:"text_valign,omitempty"`
	BorderType      *int    `json:"border_type,omitempty"`
	BorderWidth     *int    `json:"border_width,omitempty"`
	BorderColor     *string `json:"border_color,omitempty"`
	BackgroundColor *string `json:"background_color,omitempty"`
	ZIndex          *int    `json:"zindex,omitempty"`
}

func (p MapShapeInput) validate() error {
	return nil
}

// MapLineInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapLineInput struct {
	X1        *int    `json:"x1,omitempty"`
	Y1        *int    `json:"y1,omitempty"`
	X2        *int    `json:"x2,omitempty"`
	Y2        *int    `json:"y2,omitempty"`
	LineType  *int    `json:"line_type,omitempty"`
	LineWidth *int    `json:"line_width,omitempty"`
	LineColor *string `json:"line_color,omitempty"`
	ZIndex    *int    `json:"zindex,omitempty"`
}

func (p MapLineInput) validate() error {
	return nil
}

// MapShapeUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapShapeUpdateInput struct {
	SysmapShapeID   *string `json:"sysmap_shapeid,omitempty"`
	Type            *int    `json:"type,omitempty"`
	X               *int    `json:"x,omitempty"`
	Y               *int    `json:"y,omitempty"`
	Width           *int    `json:"width,omitempty"`
	Height          *int    `json:"height,omitempty"`
	Text            *string `json:"text,omitempty"`
	Font            *int    `json:"font,omitempty"`
	FontSize        *int    `json:"font_size,omitempty"`
	FontColor       *string `json:"font_color,omitempty"`
	TextHalign      *int    `json:"text_halign,omitempty"`
	TextValign      *int    `json:"text_valign,omitempty"`
	BorderType      *int    `json:"border_type,omitempty"`
	BorderWidth     *int    `json:"border_width,omitempty"`
	BorderColor     *string `json:"border_color,omitempty"`
	BackgroundColor *string `json:"background_color,omitempty"`
	ZIndex          *int    `json:"zindex,omitempty"`
}

func (p MapShapeUpdateInput) validate() error {
	return nil
}

// MapLineUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapLineUpdateInput struct {
	SysmapShapeID *string `json:"sysmap_shapeid,omitempty"`
	X1            *int    `json:"x1,omitempty"`
	Y1            *int    `json:"y1,omitempty"`
	X2            *int    `json:"x2,omitempty"`
	Y2            *int    `json:"y2,omitempty"`
	LineType      *int    `json:"line_type,omitempty"`
	LineWidth     *int    `json:"line_width,omitempty"`
	LineColor     *string `json:"line_color,omitempty"`
	ZIndex        *int    `json:"zindex,omitempty"`
}

func (p MapLineUpdateInput) validate() error {
	return nil
}

// MapElementRef contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapElementRef struct {
	HostID    *string `json:"hostid,omitempty"`
	GroupID   *string `json:"groupid,omitempty"`
	SysmapID  *string `json:"sysmapid,omitempty"`
	TriggerID *string `json:"triggerid,omitempty"`
}

func (p MapElementRef) validate() error {
	return nil
}

// MapCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapCreateParams struct {
	BackgroundScale      *int    `json:"background_scale,omitempty"`
	LabelStringHostGroup *string `json:"label_string_hostgroup,omitempty"`
	LabelStringImage     *string `json:"label_string_image,omitempty"`
	LabelStringMap       *string `json:"label_string_map,omitempty"`
	LabelStringTrigger   *string `json:"label_string_trigger,omitempty"`
	ShowElementLabel     *int    `json:"show_element_label,omitempty"`
	ShowLinkLabel        *int    `json:"show_link_label,omitempty"`

	Name               string              `json:"name"`
	Width              int                 `json:"width"`
	Height             int                 `json:"height"`
	BackgroundID       *string             `json:"backgroundid,omitempty"`
	LabelType          *int                `json:"label_type,omitempty"`
	LabelLocation      *int                `json:"label_location,omitempty"`
	Highlight          *int                `json:"highlight,omitempty"`
	ExpandProblem      *int                `json:"expandproblem,omitempty"`
	MarkElements       *int                `json:"markelements,omitempty"`
	ShowUnack          *int                `json:"show_unack,omitempty"`
	GridSize           *int                `json:"grid_size,omitempty"`
	GridShow           *int                `json:"grid_show,omitempty"`
	GridAlign          *int                `json:"grid_align,omitempty"`
	LabelFormat        *int                `json:"label_format,omitempty"`
	LabelTypeHost      *int                `json:"label_type_host,omitempty"`
	LabelTypeHostGroup *int                `json:"label_type_hostgroup,omitempty"`
	LabelTypeTrigger   *int                `json:"label_type_trigger,omitempty"`
	LabelTypeMap       *int                `json:"label_type_map,omitempty"`
	LabelTypeImage     *int                `json:"label_type_image,omitempty"`
	LabelStringHost    *string             `json:"label_string_host,omitempty"`
	IconMapID          *string             `json:"iconmapid,omitempty"`
	ExpandMacros       *int                `json:"expand_macros,omitempty"`
	SeverityMin        *int                `json:"severity_min,omitempty"`
	UserID             *string             `json:"userid,omitempty"`
	Private            *int                `json:"private,omitempty"`
	ShowSuppressed     *int                `json:"show_suppressed,omitempty"`
	Selements          []MapElementInput   `json:"selements,omitzero"`
	Links              []MapLinkInput      `json:"links,omitzero"`
	URLs               []MapURLInput       `json:"urls,omitzero"`
	Users              []MapUserInput      `json:"users,omitzero"`
	UserGroups         []MapUserGroupInput `json:"userGroups,omitzero"`
	Shapes             []MapShapeInput     `json:"shapes,omitzero"`
	Lines              []MapLineInput      `json:"lines,omitzero"`
}

func (p MapCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("mapcreateparams.name is required")
	}
	for _, value := range p.Selements {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Links {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.URLs {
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
	for _, value := range p.Shapes {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Lines {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// MapUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapUpdateParams struct {
	BackgroundScale      *int    `json:"background_scale,omitempty"`
	LabelStringHostGroup *string `json:"label_string_hostgroup,omitempty"`
	LabelStringImage     *string `json:"label_string_image,omitempty"`
	LabelStringMap       *string `json:"label_string_map,omitempty"`
	LabelStringTrigger   *string `json:"label_string_trigger,omitempty"`
	ShowElementLabel     *int    `json:"show_element_label,omitempty"`
	ShowLinkLabel        *int    `json:"show_link_label,omitempty"`

	SysmapID           string                `json:"sysmapid"`
	Name               *string               `json:"name,omitempty"`
	Width              *int                  `json:"width,omitempty"`
	Height             *int                  `json:"height,omitempty"`
	BackgroundID       *string               `json:"backgroundid,omitempty"`
	LabelType          *int                  `json:"label_type,omitempty"`
	LabelLocation      *int                  `json:"label_location,omitempty"`
	Highlight          *int                  `json:"highlight,omitempty"`
	ExpandProblem      *int                  `json:"expandproblem,omitempty"`
	MarkElements       *int                  `json:"markelements,omitempty"`
	ShowUnack          *int                  `json:"show_unack,omitempty"`
	GridSize           *int                  `json:"grid_size,omitempty"`
	GridShow           *int                  `json:"grid_show,omitempty"`
	GridAlign          *int                  `json:"grid_align,omitempty"`
	LabelFormat        *int                  `json:"label_format,omitempty"`
	LabelTypeHost      *int                  `json:"label_type_host,omitempty"`
	LabelTypeHostGroup *int                  `json:"label_type_hostgroup,omitempty"`
	LabelTypeTrigger   *int                  `json:"label_type_trigger,omitempty"`
	LabelTypeMap       *int                  `json:"label_type_map,omitempty"`
	LabelTypeImage     *int                  `json:"label_type_image,omitempty"`
	LabelStringHost    *string               `json:"label_string_host,omitempty"`
	IconMapID          *string               `json:"iconmapid,omitempty"`
	ExpandMacros       *int                  `json:"expand_macros,omitempty"`
	SeverityMin        *int                  `json:"severity_min,omitempty"`
	UserID             *string               `json:"userid,omitempty"`
	Private            *int                  `json:"private,omitempty"`
	ShowSuppressed     *int                  `json:"show_suppressed,omitempty"`
	Selements          []MapElementInput     `json:"selements,omitzero"`
	Links              []MapLinkInput        `json:"links,omitzero"`
	URLs               []MapURLInput         `json:"urls,omitzero"`
	Users              []MapUserInput        `json:"users,omitzero"`
	UserGroups         []MapUserGroupInput   `json:"userGroups,omitzero"`
	Shapes             []MapShapeUpdateInput `json:"shapes,omitzero"`
	Lines              []MapLineUpdateInput  `json:"lines,omitzero"`
}

func (p MapUpdateParams) validate() error {
	if err := requireWriteID(p.SysmapID, "MapUpdateParams.SysmapID"); err != nil {
		return err
	}
	for _, value := range p.Selements {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Links {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.URLs {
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
	for _, value := range p.Shapes {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Lines {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p MapUpdateParams) writeID() string { return p.SysmapID }

// ImageCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/image/object
type ImageCreateParams struct {
	ImageType int    `json:"imagetype"`
	Name      string `json:"name"`
	Image     string `json:"image"`
}

func (p ImageCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("imagecreateparams.name is required")
	}
	if p.Image == "" {
		return ValidationError("imagecreateparams.image is required")
	}
	return nil
}

// ImageUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/image/object
type ImageUpdateParams struct {
	ImageID string  `json:"imageid"`
	Name    *string `json:"name,omitempty"`
	Image   *string `json:"image,omitempty"`
}

func (p ImageUpdateParams) validate() error {
	if err := requireWriteID(p.ImageID, "ImageUpdateParams.ImageID"); err != nil {
		return err
	}
	return nil
}

func (p ImageUpdateParams) writeID() string { return p.ImageID }

// IconMapCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/object
type IconMapCreateParams struct {
	Name          string             `json:"name"`
	DefaultIconID string             `json:"default_iconid"`
	Mappings      []IconMappingInput `json:"mappings"`
}

func (p IconMapCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("iconmapcreateparams.name is required")
	}
	if err := requireWriteID(p.DefaultIconID, "IconMapCreateParams.DefaultIconID"); err != nil {
		return err
	}
	if len(p.Mappings) == 0 {
		return ValidationError("iconmapcreateparams.mappings must not be empty")
	}
	for _, value := range p.Mappings {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// IconMapUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/object
type IconMapUpdateParams struct {
	IconMapID     string             `json:"iconmapid"`
	Name          *string            `json:"name,omitempty"`
	DefaultIconID *string            `json:"default_iconid,omitempty"`
	Mappings      []IconMappingInput `json:"mappings,omitzero"`
}

func (p IconMapUpdateParams) validate() error {
	if err := requireWriteID(p.IconMapID, "IconMapUpdateParams.IconMapID"); err != nil {
		return err
	}
	for _, value := range p.Mappings {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p IconMapUpdateParams) writeID() string { return p.IconMapID }
