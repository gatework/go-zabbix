package zabbix

import "context"

// ImageAPI wraps the "image" API namespace.
type ImageAPI struct{ client *Client }

// Image returns the image service.
func (c *Client) Image() ImageAPI { return ImageAPI{c} }

// Image object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/image/object
type Image struct {
	ImageID   ImageID `json:"imageid,omitempty"`
	ImageType string  `json:"imagetype,omitempty"`
	Name      string  `json:"name,omitempty"`
	Image     string  `json:"image,omitempty"` // base64-encoded image data
}

// ImageGetParams are the parameters for image.get.
// ImageGetParams queries the list form of image.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ImageGetParams struct {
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
	ImageIDs               []ImageID `json:"imageids,omitzero"`
	SysmapIDs              []MapID   `json:"sysmapids,omitzero"`
	SelectImage            bool      `json:"select_image,omitempty"`
}

// Get retrieves images matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/image/get
func (s ImageAPI) Get(ctx context.Context, params ImageGetParams) ([]Image, error) {
	return getList[Image](ctx, s.client, "image.get", params)
}

// Count returns the number of objects matching params.
func (s ImageAPI) Count(ctx context.Context, params ImageCountParams) (uint64, error) {
	return getCount(ctx, s.client, "image.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ImageAPI) GetMap(ctx context.Context, params ImageGetParams) (map[ImageID]Image, error) {
	return getMap[ImageID, Image](ctx, s.client, "image.get", "imageid", params)
}

// Create creates images and returns the new image ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/image/create
func (s ImageAPI) Create(ctx context.Context, images ...ImageCreateParams) (IDReceipt[ImageID], error) {
	return mutateIDs[ImageID](ctx, s.client, "image.create", "imageids", images)
}

// Update updates images and returns the affected image ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/image/update
func (s ImageAPI) Update(ctx context.Context, images ...ImageUpdateParams) (IDReceipt[ImageID], error) {
	return updateIDs[ImageID](ctx, s.client, "image.update", "imageids", images)
}

// Delete deletes images by id and returns the deleted image ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/image/delete
func (s ImageAPI) Delete(ctx context.Context, imageIDs ...ImageID) (IDReceipt[ImageID], error) {
	return deleteIDs(ctx, s.client, "image.delete", "imageids", imageIDs)
}
