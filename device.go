package zabbix

import "context"

// DeviceAPI provides the device methods.
type DeviceAPI struct{ client *Client }

// Device returns the device service.
func (c *Client) Device() DeviceAPI { return DeviceAPI{c} }

// Device describes the Device object.
type Device struct {
	DeviceID                 string `json:"deviceid,omitempty"`
	UserID                   string `json:"userid,omitempty"`
	UUID                     string `json:"uuid,omitempty"`
	Name                     string `json:"name,omitempty"`
	Status                   string `json:"status,omitempty"`
	ActivatedAt              string `json:"activated_at,omitempty"`
	LastAccess               string `json:"lastaccess,omitempty"`
	EnrollmentTokenExpiresAt string `json:"enrollment_token_expires_at,omitempty"`
}

// DeviceOffboardParams identifies a linked device by UUID.
type DeviceOffboardParams struct {
	UUID  string `json:"uuid"`
	Force *bool  `json:"force,omitempty"`
}

// Offboard removes a linked device and verifies the UUID returned by Zabbix.
func (s DeviceAPI) Offboard(ctx context.Context, p DeviceOffboardParams) error {
	const method = "device.offboard"
	if p.UUID == "" {
		return requestError(method, ErrorKindInvalidParams, ValidationError("device uuid is required"))
	}
	var result struct {
		UUID string `json:"uuid"`
	}
	if err := s.client.call(ctx, method, p, &result); err != nil {
		return err
	}
	if result.UUID != p.UUID {
		return requestError(method, ErrorKindProtocol, ValidationError("unexpected device uuid"))
	}
	return nil
}

// DeviceGetParams selects records for device.get.
type DeviceGetParams struct {
	DeviceIDs              []string       `json:"deviceids,omitzero"`
	UserIDs                []string       `json:"userids,omitzero"`
	RoleIDs                []string       `json:"roleids,omitzero"`
	UserGroupIDs           []string       `json:"usrgrpids,omitzero"`
	SortField              []string       `json:"sortfield,omitzero"`
	ExcludeSearch          *bool          `json:"excludeSearch,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	Output                 any            `json:"output,omitempty"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            *bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool          `json:"searchWildcardsEnabled,omitempty"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	StartSearch            *bool          `json:"startSearch,omitempty"`
}

// Get queries device.get.
func (s DeviceAPI) Get(ctx context.Context, params DeviceGetParams) ([]Device, error) {
	return getList[Device](ctx, s.client, "device.get", params)
}

// DeviceCountParams selects records for device.get.
type DeviceCountParams struct {
	DeviceIDs              []string       `json:"deviceids,omitzero"`
	UserIDs                []string       `json:"userids,omitzero"`
	RoleIDs                []string       `json:"roleids,omitzero"`
	UserGroupIDs           []string       `json:"usrgrpids,omitzero"`
	ExcludeSearch          *bool          `json:"excludeSearch,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            *bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            *bool          `json:"startSearch,omitempty"`
}

// Count queries device.get.
func (s DeviceAPI) Count(ctx context.Context, params DeviceCountParams) (uint64, error) {
	return getCount(ctx, s.client, "device.get", params)
}

// GetMap returns records keyed by their IDs.
func (s DeviceAPI) GetMap(ctx context.Context, params DeviceGetParams) (map[string]Device, error) {
	return getMap[Device](ctx, s.client, "device.get", params)
}
