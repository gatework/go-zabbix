package zabbix

import "context"

// MFAAPI wraps the "mfa" API namespace.
type MFAAPI struct{ client *Client }

// MFA returns the mfa service.
func (c *Client) MFA() MFAAPI { return MFAAPI{c} }

// MFA object (multi-factor authentication method).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/object
type MFA struct {
	UserGroups Relation[UserGroup] `json:"usrgrps,omitzero"`

	MFAID        MFAID  `json:"mfaid,omitempty"`
	Type         string `json:"type,omitempty"`
	Name         string `json:"name,omitempty"`
	HashFunction string `json:"hash_function,omitempty"`
	CodeLength   string `json:"code_length,omitempty"`
	APIHostname  string `json:"api_hostname,omitempty"`
	ClientID     string `json:"clientid,omitempty"`
}

// MFAGetParams are the parameters for mfa.get.
// MFAGetParams queries the list form of mfa.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type MFAGetParams struct {
	SelectUserGroups RelationSelection `json:"selectUsrgrps,omitempty"`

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
	MFAIDs                 []MFAID   `json:"mfaids,omitzero"`
}

// Get retrieves MFA methods matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/get
func (s MFAAPI) Get(ctx context.Context, params MFAGetParams) ([]MFA, error) {
	return getList[MFA](ctx, s.client, "mfa.get", params)
}

// Count returns the number of objects matching params.
func (s MFAAPI) Count(ctx context.Context, params MFACountParams) (uint64, error) {
	return getCount(ctx, s.client, "mfa.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s MFAAPI) GetMap(ctx context.Context, params MFAGetParams) (map[MFAID]MFA, error) {
	return getMap[MFAID, MFA](ctx, s.client, "mfa.get", "mfaid", params)
}

// Create creates MFA methods and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/create
func (s MFAAPI) Create(ctx context.Context, items ...MFACreateParams) (IDReceipt[MFAID], error) {
	return mutateIDs[MFAID](ctx, s.client, "mfa.create", "mfaids", items)
}

// Update updates MFA methods and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/update
func (s MFAAPI) Update(ctx context.Context, items ...MFAUpdateParams) (IDReceipt[MFAID], error) {
	return updateIDs[MFAID](ctx, s.client, "mfa.update", "mfaids", items)
}

// Delete deletes MFA methods by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/delete
func (s MFAAPI) Delete(ctx context.Context, ids ...MFAID) (IDReceipt[MFAID], error) {
	return deleteIDs(ctx, s.client, "mfa.delete", "mfaids", ids)
}
