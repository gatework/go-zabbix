package zabbix

import "context"

// ServiceAPI wraps the "service" API namespace.
type ServiceAPI struct{ client *Client }

// Service provides access to the Zabbix service API.
func (c *Client) Service() ServiceAPI { return ServiceAPI{c} }

// Service object (Zabbix 7.x).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/object
type Service struct {
	ProblemEvents  Relation[Event]   `json:"problem_events,omitzero"`
	StatusTimeline []ServiceTimeline `json:"status_timeline,omitzero"`

	ServiceID        string                      `json:"serviceid,omitempty"`
	Name             string                      `json:"name,omitempty"`
	Status           string                      `json:"status,omitempty"`
	Algorithm        string                      `json:"algorithm,omitempty"`
	SortOrder        string                      `json:"sortorder,omitempty"`
	Weight           string                      `json:"weight,omitempty"`
	PropagationRule  string                      `json:"propagation_rule,omitempty"`
	PropagationValue string                      `json:"propagation_value,omitempty"`
	Description      string                      `json:"description,omitempty"`
	UUID             string                      `json:"uuid,omitempty"`
	CreatedAt        string                      `json:"created_at,omitempty"`
	ReadOnly         bool                        `json:"readonly,omitempty"`
	StatusRules      Relation[ServiceStatusRule] `json:"status_rules,omitzero"`
	Tags             Relation[Tag]               `json:"tags,omitzero"`
	ProblemTags      Relation[ServiceProblemTag] `json:"problem_tags,omitzero"`
	Parents          Relation[Service]           `json:"parents,omitzero"`
	Children         Relation[Service]           `json:"children,omitzero"`
}

// ServiceStatusRule is a status-calculation rule attached to a service.
type ServiceStatusRule struct {
	Type        string `json:"type,omitempty"`
	LimitValue  string `json:"limit_value,omitempty"`
	LimitStatus string `json:"limit_status,omitempty"`
	NewStatus   string `json:"new_status,omitempty"`
}

// ServiceProblemTag maps problems to a service by tag.
type ServiceProblemTag struct {
	Tag      string `json:"tag,omitempty"`
	Operator string `json:"operator,omitempty"`
	Value    string `json:"value,omitempty"`
}

// ServiceGetParams queries the list form of service.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type ServiceGetParams struct {
	DeepParentIDs        []string        `json:"deep_parentids,omitzero"`
	EvalType             *int            `json:"evaltype,omitempty"`
	WithoutProblemTags   *bool           `json:"without_problem_tags,omitempty"`
	SLAIDs               []string        `json:"slaids,omitzero"`
	SelectProblemEvents  any             `json:"selectProblemEvents,omitempty"`
	SelectStatusTimeline []ServicePeriod `json:"selectStatusTimeline,omitzero"`

	Output                 any                 `json:"output,omitempty"`
	Filter                 map[string]any      `json:"filter,omitzero"`
	Search                 map[string]any      `json:"search,omitzero"`
	SearchByAny            bool                `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool                `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool                `json:"startSearch,omitempty"`
	ExcludeSearch          bool                `json:"excludeSearch,omitempty"`
	SortField              []string            `json:"sortfield,omitzero"`
	SortOrder              []string            `json:"sortorder,omitzero"`
	Limit                  int                 `json:"limit,omitempty"`
	Editable               bool                `json:"editable,omitempty"`
	ServiceIDs             []string            `json:"serviceids,omitzero"`
	ParentIDs              []string            `json:"parentids,omitzero"`
	ChildIDs               []string            `json:"childids,omitzero"`
	Tags                   []TagFilter         `json:"tags,omitzero"`
	ProblemTags            []ServiceProblemTag `json:"problem_tags,omitzero"`
	SelectChildren         any                 `json:"selectChildren,omitempty"`
	SelectParents          any                 `json:"selectParents,omitempty"`
	SelectTags             any                 `json:"selectTags,omitempty"`
	SelectProblemTags      any                 `json:"selectProblemTags,omitempty"`
	SelectStatusRules      any                 `json:"selectStatusRules,omitempty"`
}

// Get retrieves services matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/service/get
func (s ServiceAPI) Get(ctx context.Context, params ServiceGetParams) ([]Service, error) {
	return getList[Service](ctx, s.client, "service.get", params)
}

// ServiceCountParams contains the filters for service.get counts.
type ServiceCountParams struct {
	DeepParentIDs      []string `json:"deep_parentids,omitzero"`
	EvalType           *int     `json:"evaltype,omitempty"`
	WithoutProblemTags *bool    `json:"without_problem_tags,omitempty"`
	SLAIDs             []string `json:"slaids,omitzero"`

	Filter                 map[string]any      `json:"filter,omitzero"`
	Search                 map[string]any      `json:"search,omitzero"`
	SearchByAny            bool                `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool                `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool                `json:"startSearch,omitempty"`
	ExcludeSearch          bool                `json:"excludeSearch,omitempty"`
	Editable               bool                `json:"editable,omitempty"`
	ServiceIDs             []string            `json:"serviceids,omitzero"`
	ParentIDs              []string            `json:"parentids,omitzero"`
	ChildIDs               []string            `json:"childids,omitzero"`
	Tags                   []TagFilter         `json:"tags,omitzero"`
	ProblemTags            []ServiceProblemTag `json:"problem_tags,omitzero"`
}

// Count returns the number of objects matching params.
func (s ServiceAPI) Count(ctx context.Context, params ServiceCountParams) (uint64, error) {
	return getCount(ctx, s.client, "service.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ServiceAPI) GetMap(ctx context.Context, params ServiceGetParams) (map[string]Service, error) {
	return getMap[Service](ctx, s.client, "service.get", params)
}

// Create creates services and returns the new service ids.
func (s ServiceAPI) Create(ctx context.Context, items ...ServiceCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "service.create", "serviceids", items)
}

// Update updates services and returns the affected service ids.
func (s ServiceAPI) Update(ctx context.Context, items ...ServiceUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "service.update", "serviceids", items)
}

// Delete deletes services by id and returns the deleted service ids.
func (s ServiceAPI) Delete(ctx context.Context, ids ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "service.delete", "serviceids", ids)
}
