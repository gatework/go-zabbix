package zabbix

import (
	"context"
	"encoding/json"
)

// MapAPI wraps the "map" API namespace.
type MapAPI struct{ client *Client }

// Map returns the map service.
func (c *Client) Map() MapAPI { return MapAPI{c} }

// Map object (network map / sysmap).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/object
type Map struct {
	BackgroundScale      string                  `json:"background_scale,omitempty"`
	LabelStringHostGroup string                  `json:"label_string_hostgroup,omitempty"`
	LabelStringImage     string                  `json:"label_string_image,omitempty"`
	LabelStringMap       string                  `json:"label_string_map,omitempty"`
	LabelStringTrigger   string                  `json:"label_string_trigger,omitempty"`
	ShowElementLabel     string                  `json:"show_element_label,omitempty"`
	ShowLinkLabel        string                  `json:"show_link_label,omitempty"`
	IconMap              SelectedObject[IconMap] `json:"iconmap,omitzero"`

	SysmapID           string `json:"sysmapid,omitempty"`
	Name               string `json:"name,omitempty"`
	Width              string `json:"width,omitempty"`
	Height             string `json:"height,omitempty"`
	BackgroundID       string `json:"backgroundid,omitempty"`
	LabelType          string `json:"label_type,omitempty"`
	LabelLocation      string `json:"label_location,omitempty"`
	Highlight          string `json:"highlight,omitempty"`
	ExpandProblem      string `json:"expandproblem,omitempty"`
	MarkElements       string `json:"markelements,omitempty"`
	ShowUnack          string `json:"show_unack,omitempty"`
	GridSize           string `json:"grid_size,omitempty"`
	GridShow           string `json:"grid_show,omitempty"`
	GridAlign          string `json:"grid_align,omitempty"`
	LabelFormat        string `json:"label_format,omitempty"`
	LabelTypeHost      string `json:"label_type_host,omitempty"`
	LabelTypeHostGroup string `json:"label_type_hostgroup,omitempty"`
	LabelTypeTrigger   string `json:"label_type_trigger,omitempty"`
	LabelTypeMap       string `json:"label_type_map,omitempty"`
	LabelTypeImage     string `json:"label_type_image,omitempty"`
	LabelStringHost    string `json:"label_string_host,omitempty"`
	IconMapID          string `json:"iconmapid,omitempty"`
	ExpandMacros       string `json:"expand_macros,omitempty"`
	SeverityMin        string `json:"severity_min,omitempty"`
	UserID             string `json:"userid,omitempty"`
	Private            string `json:"private,omitempty"`
	ShowSuppressed     string `json:"show_suppressed,omitempty"`

	Selements  []MapSelement  `json:"selements,omitempty"`
	Links      []MapLink      `json:"links,omitempty"`
	URLs       []MapURL       `json:"urls,omitempty"`
	Users      []MapUser      `json:"users,omitempty"`
	UserGroups []MapUserGroup `json:"userGroups,omitempty"`
	Shapes     []MapShape     `json:"shapes,omitempty"`
	Lines      []MapLine      `json:"lines,omitempty"`
}

// MapSelement is a map element (icon) placed on a map.
type MapSelement struct {
	Elements          []MapObject     `json:"elements,omitzero"`
	IconIDDisabled    string          `json:"iconid_disabled,omitempty"`
	IconIDMaintenance string          `json:"iconid_maintenance,omitempty"`
	Permission        json.Number     `json:"permission,omitempty"`
	ShowLabel         string          `json:"show_label,omitempty"`
	SysmapID          string          `json:"sysmapid,omitempty"`
	URLs              []MapElementURL `json:"urls,omitzero"`
	ZIndex            string          `json:"zindex,omitempty"`
	Tags              []TagFilter     `json:"tags,omitzero"`

	SelementID     string `json:"selementid,omitempty"`
	ElementType    string `json:"elementtype,omitempty"`
	IconIDOff      string `json:"iconid_off,omitempty"`
	IconIDOn       string `json:"iconid_on,omitempty"`
	Label          string `json:"label,omitempty"`
	LabelLocation  string `json:"label_location,omitempty"`
	X              string `json:"x,omitempty"`
	Y              string `json:"y,omitempty"`
	ElementSubtype string `json:"elementsubtype,omitempty"`
	AreaType       string `json:"areatype,omitempty"`
	Width          string `json:"width,omitempty"`
	Height         string `json:"height,omitempty"`
	ViewType       string `json:"viewtype,omitempty"`
	UseIconMap     string `json:"use_iconmap,omitempty"`
	EvalType       string `json:"evaltype,omitempty"`
}

// MapLink is a connection between two map elements.
type MapLink struct {
	SysmapID      string             `json:"sysmapid,omitempty"`
	ShowLabel     string             `json:"show_label,omitempty"`
	IndicatorType string             `json:"indicator_type,omitempty"`
	LinkTriggers  []MapLinkTrigger   `json:"linktriggers,omitzero"`
	ItemID        string             `json:"itemid,omitempty"`
	Highlights    []MapLinkIndicator `json:"highlights,omitzero"`
	Thresholds    []MapLinkIndicator `json:"thresholds,omitzero"`
	Permission    json.Number        `json:"permission,omitempty"`

	LinkID      string `json:"linkid,omitempty"`
	SelementID1 string `json:"selementid1,omitempty"`
	SelementID2 string `json:"selementid2,omitempty"`
	DrawType    string `json:"drawtype,omitempty"`
	Color       string `json:"color,omitempty"`
	Label       string `json:"label,omitempty"`
}

// MapURL is a URL associated with a map.
type MapURL struct {
	SysmapID string `json:"sysmapid,omitempty"`

	SysmapURLID string `json:"sysmapurlid,omitempty"`
	Name        string `json:"name,omitempty"`
	URL         string `json:"url,omitempty"`
	ElementType string `json:"elementtype,omitempty"`
}

// MapUser is a user share of a map.
type MapUser struct {
	SysmapUserID string      `json:"sysmapuserid,omitempty"`
	UserID       string      `json:"userid,omitempty"`
	Permission   json.Number `json:"permission,omitempty"`
}

// MapUserGroup is a user-group share of a map.
type MapUserGroup struct {
	SysmapUsrGrpID string      `json:"sysmapusrgrpid,omitempty"`
	UsrGrpID       string      `json:"usrgrpid,omitempty"`
	Permission     json.Number `json:"permission,omitempty"`
}

// MapGetParams are the parameters for map.get.
// MapGetParams queries the list form of map.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type MapGetParams struct {
	ExpandURLs    *bool `json:"expandUrls,omitempty"`
	SelectIconMap any   `json:"selectIconMap,omitempty"`

	Output                 any            `json:"output,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	SortField              []string       `json:"sortfield,omitzero"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	SysmapIDs              []string       `json:"sysmapids,omitzero"`
	UserIDs                []string       `json:"userids,omitzero"`
	SelectSelements        any            `json:"selectSelements,omitempty"`
	SelectLinks            any            `json:"selectLinks,omitempty"`
	SelectURLs             any            `json:"selectUrls,omitempty"`
	SelectUsers            any            `json:"selectUsers,omitempty"`
	SelectUserGroups       any            `json:"selectUserGroups,omitempty"`
	SelectShapes           any            `json:"selectShapes,omitempty"`
	SelectLines            any            `json:"selectLines,omitempty"`
}

// Get retrieves maps matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/get
func (s MapAPI) Get(ctx context.Context, params MapGetParams) ([]Map, error) {
	return getList[Map](ctx, s.client, "map.get", params)
}

// MapCountParams contains the filters for map.get counts.
type MapCountParams struct {
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	SysmapIDs              []string       `json:"sysmapids,omitzero"`
	UserIDs                []string       `json:"userids,omitzero"`
}

// Count returns the number of objects matching params.
func (s MapAPI) Count(ctx context.Context, params MapCountParams) (uint64, error) {
	return getCount(ctx, s.client, "map.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s MapAPI) GetMap(ctx context.Context, params MapGetParams) (map[string]Map, error) {
	return getMap[Map](ctx, s.client, "map.get", params)
}

// Create creates maps and returns the new map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/create
func (s MapAPI) Create(ctx context.Context, maps ...MapCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "map.create", "sysmapids", maps)
}

// Update updates maps and returns the affected map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/update
func (s MapAPI) Update(ctx context.Context, maps ...MapUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "map.update", "sysmapids", maps)
}

// Delete deletes maps by id and returns the deleted map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/delete
func (s MapAPI) Delete(ctx context.Context, sysmapIDs ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "map.delete", "sysmapids", sysmapIDs)
}

// MapShape is a shape selected by selectShapes.
type MapShape struct {
	SysmapShapeID   string `json:"sysmap_shapeid,omitempty"`
	Type            string `json:"type,omitempty"`
	X               string `json:"x,omitempty"`
	Y               string `json:"y,omitempty"`
	Width           string `json:"width,omitempty"`
	Height          string `json:"height,omitempty"`
	Text            string `json:"text,omitempty"`
	Font            string `json:"font,omitempty"`
	FontSize        string `json:"font_size,omitempty"`
	FontColor       string `json:"font_color,omitempty"`
	TextHAlign      string `json:"text_halign,omitempty"`
	TextVAlign      string `json:"text_valign,omitempty"`
	BorderType      string `json:"border_type,omitempty"`
	BorderWidth     string `json:"border_width,omitempty"`
	BorderColor     string `json:"border_color,omitempty"`
	BackgroundColor string `json:"background_color,omitempty"`
	ZIndex          string `json:"zindex,omitempty"`
}

// MapLine is a line selected by selectLines.
type MapLine struct {
	SysmapShapeID string `json:"sysmap_shapeid,omitempty"`
	X1            string `json:"x1,omitempty"`
	Y1            string `json:"y1,omitempty"`
	X2            string `json:"x2,omitempty"`
	Y2            string `json:"y2,omitempty"`
	LineType      string `json:"line_type,omitempty"`
	LineWidth     string `json:"line_width,omitempty"`
	LineColor     string `json:"line_color,omitempty"`
	ZIndex        string `json:"zindex,omitempty"`
}
