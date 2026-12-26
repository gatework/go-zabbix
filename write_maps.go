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
	IconID        ImageID `json:"iconid"`
	InventoryLink int     `json:"inventory_link"`
	Expression    string  `json:"expression"`
}

func (p IconMappingInput) validate() error {
	if err := requireWriteID(p.IconID, "IconMappingInput.IconID"); err != nil {
		return err
	}
	if p.InventoryLink < 1 || p.InventoryLink > 70 {
		return ValidationError("invalid inventory link")
	}
	if p.Expression == "" {
		return ValidationError("iconmappinginput.expression is required")
	}
	return nil
}

// MapElementInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapElementInput struct {
	IconIDDisabled    *ImageID             `json:"iconid_disabled,omitempty"`
	IconIDMaintenance *ImageID             `json:"iconid_maintenance,omitempty"`
	ShowLabel         *int                 `json:"show_label,omitempty"`
	URLs              []MapElementURLInput `json:"urls,omitzero"`
	ZIndex            *int                 `json:"zindex,omitempty"`
	Tags              []MapElementTagInput `json:"tags,omitzero"`

	SelementID     *MapElementID    `json:"selementid,omitempty"`
	Target         MapElementTarget `json:"-"`
	IconIDOff      ImageID          `json:"iconid_off"`
	IconIDOn       *ImageID         `json:"iconid_on,omitempty"`
	Label          *string          `json:"label,omitempty"`
	LabelLocation  *int             `json:"label_location,omitempty"`
	X              *int             `json:"x,omitempty"`
	Y              *int             `json:"y,omitempty"`
	ElementSubtype *int             `json:"elementsubtype,omitempty"`
	AreaType       *int             `json:"areatype,omitempty"`
	Width          *int             `json:"width,omitempty"`
	Height         *int             `json:"height,omitempty"`
	ViewType       *int             `json:"viewtype,omitempty"`
	UseIconMap     *int             `json:"use_iconmap,omitempty"`
	EvalType       *int             `json:"evaltype,omitempty"`
}

// MapLinkInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapLinkInput struct {
	ShowLabel     *int                    `json:"show_label,omitempty"`
	IndicatorType *int                    `json:"indicator_type,omitempty"`
	LinkTriggers  []MapLinkTriggerInput   `json:"linktriggers,omitzero"`
	ItemID        *ItemID                 `json:"itemid,omitempty"`
	Highlights    []MapLinkIndicatorInput `json:"highlights,omitzero"`
	Thresholds    []MapLinkIndicatorInput `json:"thresholds,omitzero"`

	LinkID      *LinkID      `json:"linkid,omitempty"`
	SelementID1 MapElementID `json:"selementid1"`
	SelementID2 MapElementID `json:"selementid2"`
	DrawType    *int         `json:"drawtype,omitempty"`
	Color       *string      `json:"color,omitempty"`
	Label       *string      `json:"label,omitempty"`
}

func (p MapLinkInput) validate() error {
	if p.SelementID1 == "" {
		return ValidationError("maplinkinput.selementid1 is required")
	}
	if p.SelementID2 == "" {
		return ValidationError("maplinkinput.selementid2 is required")
	}
	if err := validateOptionalRef(p.LinkID, "linkid"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.ItemID, "itemid"); err != nil {
		return err
	}
	if outsideWriteRange(p.IndicatorType, 0, 2) {
		return ValidationError("invalid map link indicator type")
	}
	if p.IndicatorType != nil && *p.IndicatorType == 2 && (p.ItemID == nil || *p.ItemID == "0") && p.LinkID == nil {
		return ValidationError("new item map links require an item id")
	}
	for _, link := range p.LinkTriggers {
		if link.TriggerID == nil || !positiveDecimalID(*link.TriggerID) {
			return ValidationError("map link requires a valid trigger id")
		}
	}
	for _, threshold := range p.Thresholds {
		if threshold.Threshold == nil || *threshold.Threshold == "" {
			return ValidationError("map link threshold is required")
		}
	}
	for _, highlight := range p.Highlights {
		if highlight.Pattern == nil || *highlight.Pattern == "" || highlight.SortOrder == nil {
			return ValidationError("map link highlighting requires a pattern and sort order")
		}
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
	UserID     UserID     `json:"userid"`
	Permission Permission `json:"permission"`
}

func (p MapUserInput) validate() error {
	if err := requireWriteID(p.UserID, "MapUserInput.UserID"); err != nil {
		return err
	}
	return p.Permission.validateShare()
}

// MapUserGroupInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapUserGroupInput struct {
	UsrGrpID   UserGroupID `json:"usrgrpid"`
	Permission Permission  `json:"permission"`
}

func (p MapUserGroupInput) validate() error {
	if err := requireWriteID(p.UsrGrpID, "MapUserGroupInput.UsrGrpID"); err != nil {
		return err
	}
	return p.Permission.validateShare()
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
	return validateShape(&p.Type, p.Font, p.FontSize, p.BorderType, p.BorderWidth)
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
	return validateLine(p.LineType, p.LineWidth)
}

// MapShapeUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapShapeUpdateInput struct {
	SysmapShapeID   *MapShapeID `json:"sysmap_shapeid,omitempty"`
	Type            *int        `json:"type,omitempty"`
	X               *int        `json:"x,omitempty"`
	Y               *int        `json:"y,omitempty"`
	Width           *int        `json:"width,omitempty"`
	Height          *int        `json:"height,omitempty"`
	Text            *string     `json:"text,omitempty"`
	Font            *int        `json:"font,omitempty"`
	FontSize        *int        `json:"font_size,omitempty"`
	FontColor       *string     `json:"font_color,omitempty"`
	TextHalign      *int        `json:"text_halign,omitempty"`
	TextValign      *int        `json:"text_valign,omitempty"`
	BorderType      *int        `json:"border_type,omitempty"`
	BorderWidth     *int        `json:"border_width,omitempty"`
	BorderColor     *string     `json:"border_color,omitempty"`
	BackgroundColor *string     `json:"background_color,omitempty"`
	ZIndex          *int        `json:"zindex,omitempty"`
}

func (p MapShapeUpdateInput) validate() error {
	if err := validateOptionalRef(p.SysmapShapeID, "sysmap_shapeid"); err != nil {
		return err
	}
	return validateShape(p.Type, p.Font, p.FontSize, p.BorderType, p.BorderWidth)
}

// MapLineUpdateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type MapLineUpdateInput struct {
	SysmapShapeID *MapShapeID `json:"sysmap_shapeid,omitempty"`
	X1            *int        `json:"x1,omitempty"`
	Y1            *int        `json:"y1,omitempty"`
	X2            *int        `json:"x2,omitempty"`
	Y2            *int        `json:"y2,omitempty"`
	LineType      *int        `json:"line_type,omitempty"`
	LineWidth     *int        `json:"line_width,omitempty"`
	LineColor     *string     `json:"line_color,omitempty"`
	ZIndex        *int        `json:"zindex,omitempty"`
}

func (p MapLineUpdateInput) validate() error {
	if err := validateOptionalRef(p.SysmapShapeID, "sysmap_shapeid"); err != nil {
		return err
	}
	return validateLine(p.LineType, p.LineWidth)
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
	BackgroundID       *ImageID            `json:"backgroundid,omitempty"`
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
	IconMapID          *IconMapID          `json:"iconmapid,omitempty"`
	ExpandMacros       *int                `json:"expand_macros,omitempty"`
	SeverityMin        *int                `json:"severity_min,omitempty"`
	UserID             *UserID             `json:"userid,omitempty"`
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
	if outsideWriteRange(&p.Width, 1, 65535) || outsideWriteRange(&p.Height, 1, 65535) {
		return ValidationError("map dimensions must be between 1 and 65535")
	}
	if err := validateOptionalRef(p.UserID, "userid"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.IconMapID, "iconmapid"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.BackgroundID, "backgroundid"); err != nil {
		return err
	}
	if outsideWriteRange(p.SeverityMin, 0, 5) || !validWriteFlags(p.Private) {
		return ValidationError("invalid map severity or sharing setting")
	}

	if p.Name == "" {
		return ValidationError("mapcreateparams.name is required")
	}
	if err := validateMapTopology(p.Selements, p.Links, true); err != nil {
		return err
	}
	if err := checkLinks(p.URLs); err != nil {
		return err
	}
	if err := checkLinks(p.Users); err != nil {
		return err
	}
	if err := checkLinks(p.UserGroups); err != nil {
		return err
	}
	if err := checkLinks(p.Shapes); err != nil {
		return err
	}
	return checkLinks(p.Lines)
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

	SysmapID           MapID                 `json:"sysmapid"`
	Name               *string               `json:"name,omitempty"`
	Width              *int                  `json:"width,omitempty"`
	Height             *int                  `json:"height,omitempty"`
	BackgroundID       *ImageID              `json:"backgroundid,omitempty"`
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
	IconMapID          *IconMapID            `json:"iconmapid,omitempty"`
	ExpandMacros       *int                  `json:"expand_macros,omitempty"`
	SeverityMin        *int                  `json:"severity_min,omitempty"`
	UserID             *UserID               `json:"userid,omitempty"`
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
	if outsideWriteRange(p.Width, 1, 65535) || outsideWriteRange(p.Height, 1, 65535) {
		return ValidationError("map dimensions must be between 1 and 65535")
	}
	if err := validateOptionalRef(p.UserID, "userid"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.IconMapID, "iconmapid"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.BackgroundID, "backgroundid"); err != nil {
		return err
	}
	if outsideWriteRange(p.SeverityMin, 0, 5) || !validWriteFlags(p.Private) {
		return ValidationError("invalid map severity or sharing setting")
	}

	if err := requireWriteID(p.SysmapID, "MapUpdateParams.SysmapID"); err != nil {
		return err
	}
	if err := validateMapTopology(p.Selements, p.Links, false); err != nil {
		return err
	}
	if err := checkLinks(p.URLs); err != nil {
		return err
	}
	if err := checkLinks(p.Users); err != nil {
		return err
	}
	if err := checkLinks(p.UserGroups); err != nil {
		return err
	}
	if err := checkLinks(p.Shapes); err != nil {
		return err
	}
	return checkLinks(p.Lines)
}

func (p MapUpdateParams) writeID() MapID { return p.SysmapID }

// ImageCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/image/object
type ImageCreateParams struct {
	ImageType int    `json:"imagetype"`
	Name      string `json:"name"`
	Image     string `json:"image"`
}

func (p ImageCreateParams) validate() error {
	if p.ImageType != 1 && p.ImageType != 2 {
		return ValidationError("image type must be icon or background")
	}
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
	ImageID ImageID `json:"imageid"`
	Name    *string `json:"name,omitempty"`
	Image   *string `json:"image,omitempty"`
}

func (p ImageUpdateParams) validate() error {
	if err := requireWriteID(p.ImageID, "ImageUpdateParams.ImageID"); err != nil {
		return err
	}
	return nil
}

func (p ImageUpdateParams) writeID() ImageID { return p.ImageID }

// IconMapCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/iconmap/object
type IconMapCreateParams struct {
	Name          string             `json:"name"`
	DefaultIconID ImageID            `json:"default_iconid"`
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
	IconMapID     IconMapID          `json:"iconmapid"`
	Name          *string            `json:"name,omitempty"`
	DefaultIconID *ImageID           `json:"default_iconid,omitempty"`
	Mappings      []IconMappingInput `json:"mappings,omitzero"`
}

func (p IconMapUpdateParams) validate() error {
	if err := validateOptionalRef(p.DefaultIconID, "default_iconid"); err != nil {
		return err
	}
	if p.Mappings != nil && len(p.Mappings) == 0 {
		return ValidationError("icon map mappings must not be empty")
	}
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

func (p IconMapUpdateParams) writeID() IconMapID { return p.IconMapID }

func validateShape(kind, font, size, style, width *int) error {
	if outsideWriteRange(kind, 0, 1) || outsideWriteRange(font, 0, 12) || outsideWriteRange(size, 1, 250) {
		return ValidationError("invalid map shape or font")
	}
	return validateLine(style, width)
}

func validateLine(style, width *int) error {
	if outsideWriteRange(style, 0, 3) || outsideWriteRange(width, 0, 50) {
		return ValidationError("invalid map line style or width")
	}
	return nil
}
