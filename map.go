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

	SysmapID           MapID     `json:"sysmapid,omitempty"`
	Name               string    `json:"name,omitempty"`
	Width              string    `json:"width,omitempty"`
	Height             string    `json:"height,omitempty"`
	BackgroundID       ImageID   `json:"backgroundid,omitempty"`
	LabelType          string    `json:"label_type,omitempty"`
	LabelLocation      string    `json:"label_location,omitempty"`
	Highlight          string    `json:"highlight,omitempty"`
	ExpandProblem      string    `json:"expandproblem,omitempty"`
	MarkElements       string    `json:"markelements,omitempty"`
	ShowUnack          string    `json:"show_unack,omitempty"`
	GridSize           string    `json:"grid_size,omitempty"`
	GridShow           string    `json:"grid_show,omitempty"`
	GridAlign          string    `json:"grid_align,omitempty"`
	LabelFormat        string    `json:"label_format,omitempty"`
	LabelTypeHost      string    `json:"label_type_host,omitempty"`
	LabelTypeHostGroup string    `json:"label_type_hostgroup,omitempty"`
	LabelTypeTrigger   string    `json:"label_type_trigger,omitempty"`
	LabelTypeMap       string    `json:"label_type_map,omitempty"`
	LabelTypeImage     string    `json:"label_type_image,omitempty"`
	LabelStringHost    string    `json:"label_string_host,omitempty"`
	IconMapID          IconMapID `json:"iconmapid,omitempty"`
	ExpandMacros       string    `json:"expand_macros,omitempty"`
	SeverityMin        string    `json:"severity_min,omitempty"`
	UserID             UserID    `json:"userid,omitempty"`
	Private            string    `json:"private,omitempty"`
	ShowSuppressed     string    `json:"show_suppressed,omitempty"`

	Selements  []MapSelement  `json:"selements,omitzero"`
	Links      []MapLink      `json:"links,omitzero"`
	URLs       []MapURL       `json:"urls,omitzero"`
	Users      []MapUser      `json:"users,omitzero"`
	UserGroups []MapUserGroup `json:"userGroups,omitzero"`
	Shapes     []MapShape     `json:"shapes,omitzero"`
	Lines      []MapLine      `json:"lines,omitzero"`
}

// MapSelement is a map element (icon) placed on a map.
type MapSelement struct {
	Elements          []MapObject     `json:"elements,omitzero"`
	IconIDDisabled    ImageID         `json:"iconid_disabled,omitempty"`
	IconIDMaintenance ImageID         `json:"iconid_maintenance,omitempty"`
	Permission        json.Number     `json:"permission,omitempty"`
	ShowLabel         string          `json:"show_label,omitempty"`
	SysmapID          MapID           `json:"sysmapid,omitempty"`
	URLs              []MapElementURL `json:"urls,omitzero"`
	ZIndex            string          `json:"zindex,omitempty"`
	Tags              []TagFilter     `json:"tags,omitzero"`

	SelementID     MapElementID `json:"selementid,omitempty"`
	ElementType    string       `json:"elementtype,omitempty"`
	IconIDOff      ImageID      `json:"iconid_off,omitempty"`
	IconIDOn       ImageID      `json:"iconid_on,omitempty"`
	Label          string       `json:"label,omitempty"`
	LabelLocation  string       `json:"label_location,omitempty"`
	X              string       `json:"x,omitempty"`
	Y              string       `json:"y,omitempty"`
	ElementSubtype string       `json:"elementsubtype,omitempty"`
	AreaType       string       `json:"areatype,omitempty"`
	Width          string       `json:"width,omitempty"`
	Height         string       `json:"height,omitempty"`
	ViewType       string       `json:"viewtype,omitempty"`
	UseIconMap     string       `json:"use_iconmap,omitempty"`
	EvalType       string       `json:"evaltype,omitempty"`
}

// MapLink is a connection between two map elements.
type MapLink struct {
	SysmapID      MapID              `json:"sysmapid,omitempty"`
	ShowLabel     string             `json:"show_label,omitempty"`
	IndicatorType string             `json:"indicator_type,omitempty"`
	LinkTriggers  []MapLinkTrigger   `json:"linktriggers,omitzero"`
	ItemID        ItemID             `json:"itemid,omitempty"`
	Highlights    []MapLinkIndicator `json:"highlights,omitzero"`
	Thresholds    []MapLinkIndicator `json:"thresholds,omitzero"`
	Permission    json.Number        `json:"permission,omitempty"`

	LinkID      LinkID       `json:"linkid,omitempty"`
	SelementID1 MapElementID `json:"selementid1,omitempty"`
	SelementID2 MapElementID `json:"selementid2,omitempty"`
	DrawType    string       `json:"drawtype,omitempty"`
	Color       string       `json:"color,omitempty"`
	Label       string       `json:"label,omitempty"`
}

// MapURL is a URL associated with a map.
type MapURL struct {
	SysmapID MapID `json:"sysmapid,omitempty"`

	SysmapURLID MapURLID `json:"sysmapurlid,omitempty"`
	Name        string   `json:"name,omitempty"`
	URL         string   `json:"url,omitempty"`
	ElementType string   `json:"elementtype,omitempty"`
}

// MapUser is a user share of a map.
type MapUser struct {
	SysmapUserID MapUserID   `json:"sysmapuserid,omitempty"`
	UserID       UserID      `json:"userid,omitempty"`
	Permission   json.Number `json:"permission,omitempty"`
}

// MapUserGroup is a user-group share of a map.
type MapUserGroup struct {
	SysmapUsrGrpID MapUserGroupID `json:"sysmapusrgrpid,omitempty"`
	UsrGrpID       UserGroupID    `json:"usrgrpid,omitempty"`
	Permission     json.Number    `json:"permission,omitempty"`
}

// MapGetParams are the parameters for map.get.
// MapGetParams queries the list form of map.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type MapGetParams struct {
	ExpandURLs    *bool     `json:"expandUrls,omitempty"`
	SelectIconMap Selection `json:"selectIconMap,omitzero"`

	Output                 Selection `json:"output,omitzero"`
	Filter                 Filter    `json:"filter,omitzero"`
	Search                 Search    `json:"search,omitzero"`
	SearchByAny            bool      `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool      `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool      `json:"startSearch,omitempty"`
	ExcludeSearch          bool      `json:"excludeSearch,omitempty"`
	SortField              []string  `json:"sortfield,omitzero"`
	SortOrder              []string  `json:"sortorder,omitzero"`
	Limit                  int       `json:"limit,omitempty"`
	Editable               bool      `json:"editable,omitempty"`
	SysmapIDs              []MapID   `json:"sysmapids,omitzero"`
	UserIDs                []UserID  `json:"userids,omitzero"`
	SelectSelements        Selection `json:"selectSelements,omitzero"`
	SelectLinks            Selection `json:"selectLinks,omitzero"`
	SelectURLs             Selection `json:"selectUrls,omitzero"`
	SelectUsers            Selection `json:"selectUsers,omitzero"`
	SelectUserGroups       Selection `json:"selectUserGroups,omitzero"`
	SelectShapes           Selection `json:"selectShapes,omitzero"`
	SelectLines            Selection `json:"selectLines,omitzero"`
}

// Get retrieves maps matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/get
func (s MapAPI) Get(ctx context.Context, params MapGetParams) ([]Map, error) {
	return getList[Map](ctx, s.client, "map.get", params)
}

// Count returns the number of objects matching params.
func (s MapAPI) Count(ctx context.Context, params MapCountParams) (uint64, error) {
	return getCount(ctx, s.client, "map.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s MapAPI) GetMap(ctx context.Context, params MapGetParams) (map[MapID]Map, error) {
	return getMap[MapID, Map](ctx, s.client, "map.get", "sysmapid", params)
}

// Create creates maps and returns the new map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/create
func (s MapAPI) Create(ctx context.Context, maps ...MapCreateParams) (IDReceipt[MapID], error) {
	return mutateIDs[MapID](ctx, s.client, "map.create", "sysmapids", maps)
}

// Update updates maps and returns the affected map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/update
func (s MapAPI) Update(ctx context.Context, maps ...MapUpdateParams) (IDReceipt[MapID], error) {
	return updateIDs[MapID](ctx, s.client, "map.update", "sysmapids", maps)
}

// Delete deletes maps by id and returns the deleted map ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/map/delete
func (s MapAPI) Delete(ctx context.Context, sysmapIDs ...MapID) (IDReceipt[MapID], error) {
	return deleteIDs(ctx, s.client, "map.delete", "sysmapids", sysmapIDs)
}

// MapShape is a shape selected by selectShapes.
type MapShape struct {
	SysmapShapeID   MapShapeID `json:"sysmap_shapeid,omitempty"`
	Type            string     `json:"type,omitempty"`
	X               string     `json:"x,omitempty"`
	Y               string     `json:"y,omitempty"`
	Width           string     `json:"width,omitempty"`
	Height          string     `json:"height,omitempty"`
	Text            string     `json:"text,omitempty"`
	Font            string     `json:"font,omitempty"`
	FontSize        string     `json:"font_size,omitempty"`
	FontColor       string     `json:"font_color,omitempty"`
	TextHAlign      string     `json:"text_halign,omitempty"`
	TextVAlign      string     `json:"text_valign,omitempty"`
	BorderType      string     `json:"border_type,omitempty"`
	BorderWidth     string     `json:"border_width,omitempty"`
	BorderColor     string     `json:"border_color,omitempty"`
	BackgroundColor string     `json:"background_color,omitempty"`
	ZIndex          string     `json:"zindex,omitempty"`
}

// MapLine is a line selected by selectLines.
type MapLine struct {
	SysmapShapeID MapShapeID `json:"sysmap_shapeid,omitempty"`
	X1            string     `json:"x1,omitempty"`
	Y1            string     `json:"y1,omitempty"`
	X2            string     `json:"x2,omitempty"`
	Y2            string     `json:"y2,omitempty"`
	LineType      string     `json:"line_type,omitempty"`
	LineWidth     string     `json:"line_width,omitempty"`
	LineColor     string     `json:"line_color,omitempty"`
	ZIndex        string     `json:"zindex,omitempty"`
}
