package zabbix

import (
	"context"
	"encoding/json"
	"errors"
)

// DeviceAPI provides the device methods.
type DeviceAPI struct{ client *Client }

// Device returns the device service.
func (c *Client) Device() DeviceAPI { return DeviceAPI{c} }

// Device describes the Device object.
type Device struct {
	DeviceID                 DeviceID   `json:"deviceid,omitempty"`
	UserID                   UserID     `json:"userid,omitempty"`
	UUID                     DeviceUUID `json:"uuid,omitempty"`
	Name                     string     `json:"name,omitempty"`
	Status                   string     `json:"status,omitempty"`
	ActivatedAt              string     `json:"activated_at,omitempty"`
	LastAccess               string     `json:"lastaccess,omitempty"`
	EnrollmentTokenExpiresAt string     `json:"enrollment_token_expires_at,omitempty"`
}

// DeviceOffboardParams identifies a linked device by UUID.
type DeviceOffboardParams struct {
	UUID  DeviceUUID `json:"uuid"`
	Force *bool      `json:"force,omitempty"`
}

// Offboard removes a linked device and verifies the UUID returned by Zabbix.
func (s DeviceAPI) Offboard(ctx context.Context, p DeviceOffboardParams) error {
	const method = "device.offboard"
	if p.UUID == "" {
		return requestError(method, ErrorKindInvalidParams, ValidationError("device uuid is required"))
	}
	var result json.RawMessage
	if err := s.client.call(ctx, method, p, &result); err != nil {
		return err
	}
	var uuid DeviceUUID
	if err := decodeProtocolObject(result, map[string]any{"uuid": &uuid}); err != nil {
		return resultError(method, err)
	}
	if uuid != p.UUID {
		return requestError(method, ErrorKindProtocol, errors.New("unexpected device uuid"))
	}
	return nil
}

// DeviceGetParams selects records for device.get.
type DeviceGetParams struct {
	DeviceIDs              []DeviceID    `json:"deviceids,omitzero"`
	UserIDs                []UserID      `json:"userids,omitzero"`
	RoleIDs                []RoleID      `json:"roleids,omitzero"`
	UserGroupIDs           []UserGroupID `json:"usrgrpids,omitzero"`
	SortField              []string      `json:"sortfield,omitzero"`
	ExcludeSearch          *bool         `json:"excludeSearch,omitempty"`
	Filter                 Filter        `json:"filter,omitzero"`
	Limit                  int           `json:"limit,omitempty"`
	Output                 Selection     `json:"output,omitzero"`
	Search                 Search        `json:"search,omitzero"`
	SearchByAny            *bool         `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool         `json:"searchWildcardsEnabled,omitempty"`
	SortOrder              []string      `json:"sortorder,omitzero"`
	StartSearch            *bool         `json:"startSearch,omitempty"`
}

// Get queries device.get.
func (s DeviceAPI) Get(ctx context.Context, params DeviceGetParams) ([]Device, error) {
	return getList[Device](ctx, s.client, "device.get", params)
}

// Count queries device.get.
func (s DeviceAPI) Count(ctx context.Context, params DeviceCountParams) (uint64, error) {
	return getCount(ctx, s.client, "device.get", params)
}

// GetMap returns records keyed by their IDs.
func (s DeviceAPI) GetMap(ctx context.Context, params DeviceGetParams) (map[DeviceID]Device, error) {
	return getMap[DeviceID, Device](ctx, s.client, "device.get", "deviceid", params)
}
