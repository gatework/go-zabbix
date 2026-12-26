package zabbix

import "context"

// DCheckAPI wraps the "dcheck" API namespace.
type DCheckAPI struct{ client *Client }

// DCheck returns the dcheck service.
func (c *Client) DCheck() DCheckAPI { return DCheckAPI{c} }

// DCheck object (discovery check).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dcheck/object
type DCheck struct {
	DRules []DRule `json:"dRules,omitzero"`

	DCheckID             DCheckID `json:"dcheckid,omitempty"`
	DRuleID              DRuleID  `json:"druleid,omitempty"`
	Type                 string   `json:"type,omitempty"`
	Key                  string   `json:"key_,omitempty"`
	SNMPCommunity        string   `json:"snmp_community,omitempty"`
	Ports                string   `json:"ports,omitempty"`
	SNMPv3SecurityName   string   `json:"snmpv3_securityname,omitempty"`
	SNMPv3SecurityLevel  string   `json:"snmpv3_securitylevel,omitempty"`
	SNMPv3AuthPassphrase string   `json:"snmpv3_authpassphrase,omitempty"`
	SNMPv3PrivPassphrase string   `json:"snmpv3_privpassphrase,omitempty"`
	SNMPv3AuthProtocol   string   `json:"snmpv3_authprotocol,omitempty"`
	SNMPv3PrivProtocol   string   `json:"snmpv3_privprotocol,omitempty"`
	SNMPv3ContextName    string   `json:"snmpv3_contextname,omitempty"`
	Uniq                 string   `json:"uniq,omitempty"`
	HostSource           string   `json:"host_source,omitempty"`
	NameSource           string   `json:"name_source,omitempty"`
	AllowRedirect        string   `json:"allow_redirect,omitempty"`
}

// DCheckGetParams are the parameters for dcheck.get.
// DCheckGetParams queries the list form of dcheck.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type DCheckGetParams struct {
	DServiceIDs  []DServiceID `json:"dserviceids,omitzero"`
	SelectDRules Selection    `json:"selectDRules,omitzero"`

	Output                 Selection  `json:"output,omitzero"`
	Filter                 Filter     `json:"filter,omitzero"`
	Search                 Search     `json:"search,omitzero"`
	SearchByAny            bool       `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool       `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool       `json:"startSearch,omitempty"`
	ExcludeSearch          bool       `json:"excludeSearch,omitempty"`
	SortField              []string   `json:"sortfield,omitzero"`
	SortOrder              []string   `json:"sortorder,omitzero"`
	Limit                  int        `json:"limit,omitempty"`
	Editable               bool       `json:"editable,omitempty"`
	DCheckIDs              []DCheckID `json:"dcheckids,omitzero"`
	DRuleIDs               []DRuleID  `json:"druleids,omitzero"`
}

// Get retrieves discovery checks matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dcheck/get
func (s DCheckAPI) Get(ctx context.Context, params DCheckGetParams) ([]DCheck, error) {
	return getList[DCheck](ctx, s.client, "dcheck.get", params)
}

// Count returns the number of objects matching params.
func (s DCheckAPI) Count(ctx context.Context, params DCheckCountParams) (uint64, error) {
	return getCount(ctx, s.client, "dcheck.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s DCheckAPI) GetMap(ctx context.Context, params DCheckGetParams) (map[DCheckID]DCheck, error) {
	return getMap[DCheckID, DCheck](ctx, s.client, "dcheck.get", "dcheckid", params)
}
