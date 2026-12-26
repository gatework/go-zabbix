package zabbix

import "context"

// ConnectorAPI wraps the "connector" API namespace.
type ConnectorAPI struct{ client *Client }

// Connector returns the connector service.
func (c *Client) Connector() ConnectorAPI { return ConnectorAPI{c} }

// Connector object (Zabbix 7.0+).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/object
type Connector struct {
	ConnectorID     ConnectorID            `json:"connectorid,omitempty"`
	Name            string                 `json:"name,omitempty"`
	Protocol        string                 `json:"protocol,omitempty"`
	DataType        string                 `json:"data_type,omitempty"`
	URL             string                 `json:"url,omitempty"`
	MaxRecords      string                 `json:"max_records,omitempty"`
	MaxSenders      string                 `json:"max_senders,omitempty"`
	MaxAttempts     string                 `json:"max_attempts,omitempty"`
	AttemptInterval string                 `json:"attempt_interval,omitempty"`
	Timeout         string                 `json:"timeout,omitempty"`
	HTTPProxy       string                 `json:"http_proxy,omitempty"`
	AuthType        string                 `json:"authtype,omitempty"`
	Username        string                 `json:"username,omitempty"`
	Password        string                 `json:"password,omitempty"`
	Token           string                 `json:"token,omitempty"`
	VerifyPeer      string                 `json:"verify_peer,omitempty"`
	VerifyHost      string                 `json:"verify_host,omitempty"`
	SSLCertFile     string                 `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      string                 `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  string                 `json:"ssl_key_password,omitempty"`
	Description     string                 `json:"description,omitempty"`
	Status          string                 `json:"status,omitempty"`
	TagsEvalType    string                 `json:"tags_evaltype,omitempty"`
	ItemValueType   string                 `json:"item_value_type,omitempty"`
	Tags            Relation[ConnectorTag] `json:"tags,omitzero"`
}

// ConnectorTag is a tag filter attached to a connector.
type ConnectorTag struct {
	Tag      string `json:"tag,omitempty"`
	Operator string `json:"operator,omitempty"`
	Value    string `json:"value,omitempty"`
}

// ConnectorGetParams are the parameters for connector.get.
// ConnectorGetParams queries the list form of connector.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type ConnectorGetParams struct {
	Output                 Selection         `json:"output,omitzero"`
	Filter                 Filter            `json:"filter,omitzero"`
	Search                 Search            `json:"search,omitzero"`
	SearchByAny            bool              `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool              `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool              `json:"startSearch,omitempty"`
	ExcludeSearch          bool              `json:"excludeSearch,omitempty"`
	SortField              []string          `json:"sortfield,omitzero"`
	SortOrder              []string          `json:"sortorder,omitzero"`
	Limit                  int               `json:"limit,omitempty"`
	ConnectorIDs           []ConnectorID     `json:"connectorids,omitzero"`
	SelectTags             RelationSelection `json:"selectTags,omitempty"`
}

// Get retrieves connectors matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/get
func (s ConnectorAPI) Get(ctx context.Context, params ConnectorGetParams) ([]Connector, error) {
	return getList[Connector](ctx, s.client, "connector.get", params)
}

// Count returns the number of objects matching params.
func (s ConnectorAPI) Count(ctx context.Context, params ConnectorCountParams) (uint64, error) {
	return getCount(ctx, s.client, "connector.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ConnectorAPI) GetMap(ctx context.Context, params ConnectorGetParams) (map[ConnectorID]Connector, error) {
	return getMap[ConnectorID, Connector](ctx, s.client, "connector.get", "connectorid", params)
}

// Create creates connectors and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/create
func (s ConnectorAPI) Create(ctx context.Context, connectors ...ConnectorCreateParams) (IDReceipt[ConnectorID], error) {
	return mutateIDs[ConnectorID](ctx, s.client, "connector.create", "connectorids", connectors)
}

// Update updates connectors and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/update
func (s ConnectorAPI) Update(ctx context.Context, connectors ...ConnectorUpdateParams) (IDReceipt[ConnectorID], error) {
	return updateIDs[ConnectorID](ctx, s.client, "connector.update", "connectorids", connectors)
}

// Delete deletes connectors by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/delete
func (s ConnectorAPI) Delete(ctx context.Context, ids ...ConnectorID) (IDReceipt[ConnectorID], error) {
	return deleteIDs(ctx, s.client, "connector.delete", "connectorids", ids)
}
