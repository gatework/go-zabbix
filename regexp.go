package zabbix

import "context"

// RegexpAPI wraps the "regexp" API namespace (global regular expressions).
type RegexpAPI struct{ client *Client }

// Regexp returns the regexp service.
func (c *Client) Regexp() RegexpAPI { return RegexpAPI{c} }

// Regexp is a global regular expression (Zabbix 7.0+).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/object
type Regexp struct {
	Description string `json:"description,omitempty"`

	RegexpID   RegexpID `json:"regexpid,omitempty"`
	Name       string   `json:"name,omitempty"`
	TestString string   `json:"test_string,omitempty"`

	Expressions []RegexpExpression `json:"expressions,omitzero"`
}

// RegexpExpression is one expression that makes up a global regular expression.
type RegexpExpression struct {
	ExpressionID   ExpressionID `json:"expressionid,omitempty"`
	RegexpID       RegexpID     `json:"regexpid,omitempty"`
	Expression     string       `json:"expression,omitempty"`
	ExpressionType string       `json:"expression_type,omitempty"`
	ExpDelimiter   string       `json:"exp_delimiter,omitempty"`
	CaseSensitive  string       `json:"case_sensitive,omitempty"`
}

// RegexpGetParams are the parameters for regexp.get.
// RegexpGetParams queries the list form of regexp.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type RegexpGetParams struct {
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
	RegexpIDs              []RegexpID `json:"regexpids,omitzero"`
	SelectExpressions      Selection  `json:"selectExpressions,omitzero"`
}

// Get retrieves global regular expressions matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/get
func (s RegexpAPI) Get(ctx context.Context, params RegexpGetParams) ([]Regexp, error) {
	return getList[Regexp](ctx, s.client, "regexp.get", params)
}

// Count returns the number of objects matching params.
func (s RegexpAPI) Count(ctx context.Context, params RegexpCountParams) (uint64, error) {
	return getCount(ctx, s.client, "regexp.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s RegexpAPI) GetMap(ctx context.Context, params RegexpGetParams) (map[RegexpID]Regexp, error) {
	return getMap[RegexpID, Regexp](ctx, s.client, "regexp.get", "regexpid", params)
}

// Create creates global regular expressions and returns the new ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/create
func (s RegexpAPI) Create(ctx context.Context, regexps ...RegexpCreateParams) (IDReceipt[RegexpID], error) {
	return mutateIDs[RegexpID](ctx, s.client, "regexp.create", "regexpids", regexps)
}

// Update updates global regular expressions and returns the affected ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/update
func (s RegexpAPI) Update(ctx context.Context, regexps ...RegexpUpdateParams) (IDReceipt[RegexpID], error) {
	return updateIDs[RegexpID](ctx, s.client, "regexp.update", "regexpids", regexps)
}

// Delete deletes global regular expressions by id and returns the deleted ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/delete
func (s RegexpAPI) Delete(ctx context.Context, ids ...RegexpID) (IDReceipt[RegexpID], error) {
	return deleteIDs(ctx, s.client, "regexp.delete", "regexpids", ids)
}
