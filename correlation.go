package zabbix

import "context"

// CorrelationAPI wraps the "correlation" API namespace.
type CorrelationAPI struct{ client *Client }

// Correlation returns the correlation service.
func (c *Client) Correlation() CorrelationAPI { return CorrelationAPI{c} }

// Correlation object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/object
type Correlation struct {
	CorrelationID CorrelationID                     `json:"correlationid,omitempty"`
	Name          string                            `json:"name,omitempty"`
	Description   string                            `json:"description,omitempty"`
	Status        string                            `json:"status,omitempty"`
	Filter        SelectedObject[CorrelationFilter] `json:"filter,omitzero"`
	Operations    []CorrelationOperation            `json:"operations,omitzero"`
}

// CorrelationFilter is the condition filter of a correlation.
type CorrelationFilter struct {
	EvalType    string                 `json:"evaltype,omitempty"`
	Formula     string                 `json:"formula,omitempty"`
	Conditions  []CorrelationCondition `json:"conditions,omitzero"`
	EvalFormula string                 `json:"eval_formula,omitempty"`
}

// CorrelationCondition is a single condition inside a CorrelationFilter.
type CorrelationCondition struct {
	GroupID   HostGroupID `json:"groupid,omitempty"`
	Type      string      `json:"type,omitempty"`
	Tag       string      `json:"tag,omitempty"`
	OldTag    string      `json:"oldtag,omitempty"`
	NewTag    string      `json:"newtag,omitempty"`
	Value     string      `json:"value,omitempty"`
	FormulaID string      `json:"formulaid,omitempty"`
	Operator  string      `json:"operator,omitempty"`
}

// CorrelationOperation is an operation performed when a correlation matches.
type CorrelationOperation struct {
	Type string `json:"type,omitempty"`
}

// CorrelationGetParams are the parameters for correlation.get.
// CorrelationGetParams queries the list form of correlation.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type CorrelationGetParams struct {
	Output                 Selection       `json:"output,omitzero"`
	Filter                 Filter          `json:"filter,omitzero"`
	Search                 Search          `json:"search,omitzero"`
	SearchByAny            bool            `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool            `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool            `json:"startSearch,omitempty"`
	ExcludeSearch          bool            `json:"excludeSearch,omitempty"`
	SortField              []string        `json:"sortfield,omitzero"`
	SortOrder              []string        `json:"sortorder,omitzero"`
	Limit                  int             `json:"limit,omitempty"`
	Editable               bool            `json:"editable,omitempty"`
	CorrelationIDs         []CorrelationID `json:"correlationids,omitzero"`
	SelectFilter           Selection       `json:"selectFilter,omitzero"`
	SelectOperations       Selection       `json:"selectOperations,omitzero"`
}

// Get retrieves correlations matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/get
func (s CorrelationAPI) Get(ctx context.Context, params CorrelationGetParams) ([]Correlation, error) {
	return getList[Correlation](ctx, s.client, "correlation.get", params)
}

// Count returns the number of objects matching params.
func (s CorrelationAPI) Count(ctx context.Context, params CorrelationCountParams) (uint64, error) {
	return getCount(ctx, s.client, "correlation.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s CorrelationAPI) GetMap(ctx context.Context, params CorrelationGetParams) (map[CorrelationID]Correlation, error) {
	return getMap[CorrelationID, Correlation](ctx, s.client, "correlation.get", "correlationid", params)
}

// Create creates correlations and returns the new correlation ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/create
func (s CorrelationAPI) Create(ctx context.Context, items ...CorrelationCreateParams) (IDReceipt[CorrelationID], error) {
	return mutateIDs[CorrelationID](ctx, s.client, "correlation.create", "correlationids", items)
}

// Update updates correlations and returns the affected correlation ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/update
func (s CorrelationAPI) Update(ctx context.Context, items ...CorrelationUpdateParams) (IDReceipt[CorrelationID], error) {
	return updateIDs[CorrelationID](ctx, s.client, "correlation.update", "correlationids", items)
}

// Delete deletes correlations by id and returns the deleted correlation ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/correlation/delete
func (s CorrelationAPI) Delete(ctx context.Context, ids ...CorrelationID) (IDReceipt[CorrelationID], error) {
	return deleteIDs(ctx, s.client, "correlation.delete", "correlationids", ids)
}
