package zabbix

import (
	"context"
	"encoding/json"
	"errors"
)

// UserDirectoryAPI wraps the "userdirectory" API namespace.
type UserDirectoryAPI struct{ client *Client }

// UserDirectory returns the userdirectory service.
func (c *Client) UserDirectory() UserDirectoryAPI { return UserDirectoryAPI{c} }

// UserDirectory object (LDAP or SAML identity provider configuration).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/object
type UserDirectory struct {
	GroupName           string              `json:"group_name,omitempty"`
	GroupFilter         string              `json:"group_filter,omitempty"`
	GroupMember         string              `json:"group_member,omitempty"`
	GroupMembership     string              `json:"group_membership,omitempty"`
	UserRefAttr         string              `json:"user_ref_attr,omitempty"`
	EncryptNameID       string              `json:"encrypt_nameid,omitempty"`
	EncryptAssertions   string              `json:"encrypt_assertions,omitempty"`
	NameIDFormat        string              `json:"nameid_format,omitempty"`
	SCIMStatus          string              `json:"scim_status,omitempty"`
	SignAssertions      string              `json:"sign_assertions,omitempty"`
	SignAuthnRequests   string              `json:"sign_authn_requests,omitempty"`
	SignMessages        string              `json:"sign_messages,omitempty"`
	SignLogoutRequests  string              `json:"sign_logout_requests,omitempty"`
	SignLogoutResponses string              `json:"sign_logout_responses,omitempty"`
	IDPCertificate      string              `json:"idp_certificate,omitempty"`
	SPCertificate       string              `json:"sp_certificate,omitempty"`
	IDPCertificateHash  string              `json:"idp_certificate_hash,omitempty"`
	SPPrivateKeyHash    string              `json:"sp_private_key_hash,omitempty"`
	SPCertificateHash   string              `json:"sp_certificate_hash,omitempty"`
	UserGroups          Relation[UserGroup] `json:"usrgrps,omitzero"`
	ProvisionMedia      []ProvisionMedia    `json:"provision_media,omitzero"`
	ProvisionGroups     []ProvisionGroup    `json:"provision_groups,omitzero"`

	UserDirectoryID string `json:"userdirectoryid,omitempty"`
	Name            string `json:"name,omitempty"`
	IDPType         string `json:"idp_type,omitempty"`
	ProvisionStatus string `json:"provision_status,omitempty"`
	Description     string `json:"description,omitempty"`
	Host            string `json:"host,omitempty"`
	Port            string `json:"port,omitempty"`
	BaseDN          string `json:"base_dn,omitempty"`
	SearchAttribute string `json:"search_attribute,omitempty"`
	BindDN          string `json:"bind_dn,omitempty"`
	StartTLS        string `json:"start_tls,omitempty"`
	SearchFilter    string `json:"search_filter,omitempty"`
	GroupBaseDN     string `json:"group_basedn,omitempty"`
	UserUsername    string `json:"user_username,omitempty"`
	UserLastname    string `json:"user_lastname,omitempty"`

	// SAML-specific fields.
	IDPEntityID       string `json:"idp_entityid,omitempty"`
	SSOURL            string `json:"sso_url,omitempty"`
	SLOURL            string `json:"slo_url,omitempty"`
	UsernameAttribute string `json:"username_attribute,omitempty"`
	SPEntityID        string `json:"sp_entityid,omitempty"`
}

// UserDirectoryGetParams are the parameters for userdirectory.get.
// UserDirectoryGetParams queries the list form of userdirectory.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type UserDirectoryGetParams struct {
	SelectUserGroups      any `json:"selectUsrgrps,omitempty"`
	SelectProvisionMedia  any `json:"selectProvisionMedia,omitempty"`
	SelectProvisionGroups any `json:"selectProvisionGroups,omitempty"`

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
	UserDirectoryIDs       []string       `json:"userdirectoryids,omitzero"`
}

// Get retrieves user directories matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/get
func (s UserDirectoryAPI) Get(ctx context.Context, params UserDirectoryGetParams) ([]UserDirectory, error) {
	return getList[UserDirectory](ctx, s.client, "userdirectory.get", params)
}

// UserDirectoryCountParams contains the filters for userdirectory.get counts.
type UserDirectoryCountParams struct {
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	UserDirectoryIDs       []string       `json:"userdirectoryids,omitzero"`
}

// Count returns the number of objects matching params.
func (s UserDirectoryAPI) Count(ctx context.Context, params UserDirectoryCountParams) (uint64, error) {
	return getCount(ctx, s.client, "userdirectory.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s UserDirectoryAPI) GetMap(ctx context.Context, params UserDirectoryGetParams) (map[string]UserDirectory, error) {
	return getMap[UserDirectory](ctx, s.client, "userdirectory.get", params)
}

// Create creates user directories and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/create
func (s UserDirectoryAPI) Create(ctx context.Context, items ...UserDirectoryCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "userdirectory.create", "userdirectoryids", items)
}

// Update updates user directories and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/update
func (s UserDirectoryAPI) Update(ctx context.Context, items ...UserDirectoryUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "userdirectory.update", "userdirectoryids", items)
}

// Delete deletes user directories by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/delete
func (s UserDirectoryAPI) Delete(ctx context.Context, ids ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "userdirectory.delete", "userdirectoryids", ids)
}

// UserDirectoryTestParams supplies LDAP connection settings or overrides
// stored settings selected by UserDirectoryID. Test credentials are required.
type UserDirectoryTestParams struct {
	UserDirectoryID *string                  `json:"userdirectoryid,omitempty"`
	TestUsername    string                   `json:"test_username"`
	TestPassword    string                   `json:"test_password"`
	Host            *string                  `json:"host,omitempty"`
	Port            *int                     `json:"port,omitempty"`
	BaseDN          *string                  `json:"base_dn,omitempty"`
	BindDN          *string                  `json:"bind_dn,omitempty"`
	BindPassword    *string                  `json:"bind_password,omitempty"`
	SearchAttribute *string                  `json:"search_attribute,omitempty"`
	StartTLS        *int                     `json:"start_tls,omitempty"`
	SearchFilter    *string                  `json:"search_filter,omitempty"`
	ProvisionStatus *int                     `json:"provision_status,omitempty"`
	GroupBaseDN     *string                  `json:"group_basedn,omitempty"`
	GroupName       *string                  `json:"group_name,omitempty"`
	GroupMember     *string                  `json:"group_member,omitempty"`
	UserRefAttr     *string                  `json:"user_ref_attr,omitempty"`
	GroupFilter     *string                  `json:"group_filter,omitempty"`
	GroupMembership *string                  `json:"group_membership,omitempty"`
	UserUsername    *string                  `json:"user_username,omitempty"`
	UserLastname    *string                  `json:"user_lastname,omitempty"`
	ProvisionGroups []ProvisioningGroupInput `json:"provision_groups,omitzero"`
	ProvisionMedia  []ProvisioningMediaInput `json:"provision_media,omitzero"`
}

func (p UserDirectoryTestParams) validate() error {
	if p.TestUsername == "" || p.TestPassword == "" {
		return ValidationError("directory test credentials are required")
	}
	if p.UserDirectoryID != nil && *p.UserDirectoryID != "0" {
		if err := requireWriteID(*p.UserDirectoryID, "userdirectoryid"); err != nil {
			return err
		}
	} else if p.Host == nil || *p.Host == "" || p.Port == nil || p.BaseDN == nil || *p.BaseDN == "" || p.SearchAttribute == nil || *p.SearchAttribute == "" {
		return ValidationError("directory test requires a directory id or ldap connection settings")
	}
	if p.Port != nil && (*p.Port <= 0 || *p.Port > 65535) {
		return ValidationError("invalid ldap port")
	}
	for _, group := range p.ProvisionGroups {
		if err := group.validate(); err != nil {
			return err
		}
	}
	for _, media := range p.ProvisionMedia {
		if err := media.validate(); err != nil {
			return err
		}
	}
	return nil
}

// Test verifies LDAP access and returns the user and optional provisioning
// data as raw JSON. Treat the result as sensitive.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/test
func (s UserDirectoryAPI) Test(ctx context.Context, params UserDirectoryTestParams) (json.RawMessage, error) {
	const method = "userdirectory.test"
	if err := params.validate(); err != nil {
		return nil, requestError(method, ErrorKindInvalidParams, err)
	}
	var raw json.RawMessage
	if err := s.client.call(ctx, method, params, &raw); err != nil {
		return nil, err
	}
	var username string
	if err := decodeProtocolObject(raw, map[string]any{"username": &username}); err != nil || username == "" {
		return nil, requestError(method, ErrorKindProtocol, errors.New("directory result requires a username"))
	}
	return raw, nil
}
