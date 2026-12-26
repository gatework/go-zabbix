package zabbix

import (
	"context"
	"encoding/json"
	"errors"
)

// UserAPI wraps the "user" API namespace.
type UserAPI struct{ client *Client }

// User returns the user service.
func (c *Client) User() UserAPI { return UserAPI{c} }

// User object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/object
type User struct {
	Provisioned              string      `json:"provisioned,omitempty"`
	DefaultMaintenancePeriod string      `json:"default_maintenance_period,omitempty"`
	MediaTypes               []MediaType `json:"mediatypes,omitzero"`

	UserID          UserID               `json:"userid,omitempty"`
	Username        string               `json:"username,omitempty"`
	Passwd          string               `json:"passwd,omitempty"`
	RoleID          RoleID               `json:"roleid,omitempty"`
	AttemptClock    string               `json:"attempt_clock,omitempty"`
	AttemptFailed   string               `json:"attempt_failed,omitempty"`
	AttemptIP       string               `json:"attempt_ip,omitempty"`
	Autologin       string               `json:"autologin,omitempty"`
	Autologout      string               `json:"autologout,omitempty"`
	Lang            string               `json:"lang,omitempty"`
	Name            string               `json:"name,omitempty"`
	Refresh         string               `json:"refresh,omitempty"`
	RowsPerPage     string               `json:"rows_per_page,omitempty"`
	Surname         string               `json:"surname,omitempty"`
	Theme           string               `json:"theme,omitempty"`
	TSProvisioned   string               `json:"ts_provisioned,omitempty"`
	URL             string               `json:"url,omitempty"`
	UserDirectoryID UserDirectoryID      `json:"userdirectoryid,omitempty"`
	Timezone        string               `json:"timezone,omitempty"`
	UserGroups      []UserGroup          `json:"usrgrps,omitzero"`
	Medias          []Media              `json:"medias,omitzero"`
	Role            SelectedObject[Role] `json:"role,omitzero"`
	GUIAccess       json.Number          `json:"gui_access,omitempty"`
	DebugMode       json.Number          `json:"debug_mode,omitempty"`
	UsersStatus     json.Number          `json:"users_status,omitempty"`
}

// UsrGrp is a user-group reference used when creating or updating users.
type UsrGrp struct {
	UsrGrpID UserGroupID `json:"usrgrpid"`
}

// Media object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/object
type Media struct {
	Provisioned          string               `json:"provisioned,omitempty"`
	MediaTypeID          MediaTypeID          `json:"mediatypeid,omitempty"`
	SendTo               MediaRecipients      `json:"sendto,omitzero"`
	Active               string               `json:"active,omitempty"`
	Severity             string               `json:"severity,omitempty"`
	Period               string               `json:"period,omitempty"`
	UserDirectoryMediaID UserDirectoryMediaID `json:"userdirectory_mediaid,omitempty"`
	MediaID              MediaID              `json:"mediaid,omitempty"`
}

// UserGetParams are the parameters for user.get.
// UserGetParams queries the list form of user.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type UserGetParams struct {
	SelectMediaTypes Selection `json:"selectMediatypes,omitzero"`

	Output                 Selection     `json:"output,omitzero"`
	Filter                 Filter        `json:"filter,omitzero"`
	Search                 Search        `json:"search,omitzero"`
	SearchByAny            bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool          `json:"startSearch,omitempty"`
	ExcludeSearch          bool          `json:"excludeSearch,omitempty"`
	SortField              []string      `json:"sortfield,omitzero"`
	SortOrder              []string      `json:"sortorder,omitzero"`
	Limit                  int           `json:"limit,omitempty"`
	Editable               bool          `json:"editable,omitempty"`
	UserIDs                []UserID      `json:"userids,omitzero"`
	MediaIDs               []MediaID     `json:"mediaids,omitzero"`
	MediaTypeIDs           []MediaTypeID `json:"mediatypeids,omitzero"`
	UsrGrpIDs              []UserGroupID `json:"usrgrpids,omitzero"`
	SelectMedias           Selection     `json:"selectMedias,omitzero"`
	SelectUserGroups       Selection     `json:"selectUsrgrps,omitzero"`
	SelectRole             Selection     `json:"selectRole,omitzero"`
	GetAccess              *bool         `json:"getAccess,omitempty"`
}

// Get retrieves users matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/get
func (s UserAPI) Get(ctx context.Context, params UserGetParams) ([]User, error) {
	return getList[User](ctx, s.client, "user.get", params)
}

// Count returns the number of objects matching params.
func (s UserAPI) Count(ctx context.Context, params UserCountParams) (uint64, error) {
	return getCount(ctx, s.client, "user.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s UserAPI) GetMap(ctx context.Context, params UserGetParams) (map[UserID]User, error) {
	return getMap[UserID, User](ctx, s.client, "user.get", "userid", params)
}

// Create creates one or more users and returns the new user ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/create
func (s UserAPI) Create(ctx context.Context, users ...UserCreateParams) (IDReceipt[UserID], error) {
	return mutateIDs[UserID](ctx, s.client, "user.create", "userids", users)
}

// Update updates one or more users and returns the affected user ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/update
func (s UserAPI) Update(ctx context.Context, users ...UserUpdateParams) (IDReceipt[UserID], error) {
	return updateIDs[UserID](ctx, s.client, "user.update", "userids", users)
}

// Delete deletes users by id and returns the deleted user ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/delete
func (s UserAPI) Delete(ctx context.Context, userIDs ...UserID) (IDReceipt[UserID], error) {
	return deleteIDs(ctx, s.client, "user.delete", "userids", userIDs)
}

// UserCheckAuthenticationParams accepts exactly one credential. A session may
// be extended by Zabbix unless Extend is explicitly false.
type UserCheckAuthenticationParams struct {
	Token     string `json:"token,omitempty"`
	SessionID string `json:"sessionid,omitempty"`
	Extend    *bool  `json:"extend,omitempty"`
}

// CheckAuthentication validates the supplied credential without sending or
// replacing the credentials installed on this client.
func (s UserAPI) CheckAuthentication(ctx context.Context, p UserCheckAuthenticationParams) (*Session, error) {
	const method = "user.checkauthentication"
	if (p.Token == "") == (p.SessionID == "") || (p.Token != "" && p.Extend != nil) {
		return nil, requestError(method, ErrorKindInvalidParams, ValidationError("expected one session or API token"))
	}
	var session Session
	if err := s.client.do(ctx, method, p, &session, false); err != nil {
		return nil, err
	}
	if !positiveDecimalID(session.UserID) {
		return nil, requestError(method, ErrorKindProtocol, errors.New("expected a user identity"))
	}
	return &session, nil
}

// Unblock clears failed-login blocks for the specified users.
func (s UserAPI) Unblock(ctx context.Context, ids ...UserID) (IDReceipt[UserID], error) {
	return massIDs(ctx, s.client, "user.unblock", "userids", ids, ids)
}

// ResetTOTP resets the specified users' TOTP secrets.
func (s UserAPI) ResetTOTP(ctx context.Context, ids ...UserID) (IDReceipt[UserID], error) {
	return massIDs(ctx, s.client, "user.resettotp", "userids", ids, ids)
}

// Provision synchronizes users from their directories. Only users actually
// provisioned appear in the receipt.
func (s UserAPI) Provision(ctx context.Context, ids ...UserID) (IDReceipt[UserID], error) {
	const method = "user.provision"
	if err := checkIDs(ids); err != nil {
		return IDReceipt[UserID]{}, requestError(method, ErrorKindInvalidParams, err)
	}
	if err := uniqueIDs(ids); err != nil {
		return IDReceipt[UserID]{}, requestError(method, ErrorKindInvalidParams, err)
	}
	got, err := mutationIDs(ctx, s.client, method, "userids", ids, true)
	if err != nil {
		return IDReceipt[UserID]{}, err
	}
	expected := make(map[string]bool, len(ids))
	for _, id := range ids {
		expected[canonicalID(id)] = true
	}
	for _, id := range got {
		if !expected[canonicalID(id)] {
			return IDReceipt[UserID]{}, requestError(method, ErrorKindProtocol, errors.New("unexpected provisioned user"))
		}
		delete(expected, canonicalID(id))
	}
	return IDReceipt[UserID]{got}, nil
}
