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

	MFAID        string `json:"mfaid,omitempty"`
	Type         string `json:"type,omitempty"`
	Name         string `json:"name,omitempty"`
	HashFunction string `json:"hash_function,omitempty"`
	CodeLength   string `json:"code_length,omitempty"`
	APIHostname  string `json:"api_hostname,omitempty"`
	ClientID     string `json:"clientid,omitempty"`
}

// MFAGetParams are the parameters for mfa.get.
// MFAGetParams queries the list form of mfa.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type MFAGetParams struct {
	SelectUserGroups any `json:"selectUsrgrps,omitempty"`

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
	MFAIDs                 []string       `json:"mfaids,omitzero"`
}

// Get retrieves MFA methods matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/get
func (s MFAAPI) Get(ctx context.Context, params MFAGetParams) ([]MFA, error) {
	return getList[MFA](ctx, s.client, "mfa.get", params)
}

// MFACountParams contains the filters for mfa.get counts.
type MFACountParams struct {
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	MFAIDs                 []string       `json:"mfaids,omitzero"`
}

// Count returns the number of objects matching params.
func (s MFAAPI) Count(ctx context.Context, params MFACountParams) (uint64, error) {
	return getCount(ctx, s.client, "mfa.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s MFAAPI) GetMap(ctx context.Context, params MFAGetParams) (map[string]MFA, error) {
	return getMap[MFA](ctx, s.client, "mfa.get", params)
}

// Create creates MFA methods and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/create
func (s MFAAPI) Create(ctx context.Context, items ...MFACreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "mfa.create", "mfaids", items)
}

// Update updates MFA methods and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/update
func (s MFAAPI) Update(ctx context.Context, items ...MFAUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "mfa.update", "mfaids", items)
}

// Delete deletes MFA methods by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/delete
func (s MFAAPI) Delete(ctx context.Context, ids ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "mfa.delete", "mfaids", ids)
}
