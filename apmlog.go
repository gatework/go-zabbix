package zabbix

import (
	"context"
	"encoding/json"
)

// APMLogAPI provides the apmlog methods.
type APMLogAPI struct{ client *Client }

// APMLog returns the apmlog service.
func (c *Client) APMLog() APMLogAPI { return APMLogAPI{c} }

// APMLog describes the APMLog object.
type APMLog struct {
	Timestamp          json.Number   `json:"timestamp,omitempty"`
	TraceID            string        `json:"traceid,omitempty"`
	SpanID             string        `json:"spanid,omitempty"`
	TraceFlags         json.Number   `json:"trace_flags,omitempty"`
	SeverityText       string        `json:"severity_text,omitempty"`
	SeverityNumber     json.Number   `json:"severity_number,omitempty"`
	ServiceName        string        `json:"service_name,omitempty"`
	Body               string        `json:"body,omitempty"`
	ResourceSchemaURL  string        `json:"resource_schema_url,omitempty"`
	ResourceAttributes APMAttributes `json:"resource_attributes,omitzero"`
	ScopeSchemaURL     string        `json:"scope_schema_url,omitempty"`
	ScopeName          string        `json:"scope_name,omitempty"`
	ScopeVersion       string        `json:"scope_version,omitempty"`
	ScopeAttributes    APMAttributes `json:"scope_attributes,omitzero"`
	LogAttributes      APMAttributes `json:"log_attributes,omitzero"`
	EventName          string        `json:"event_name,omitempty"`
}

// APMAttributes holds telemetry attributes. Zabbix uses [] for an empty map.
type APMAttributes map[string]string

// UnmarshalJSON accepts attributes as an object or the empty array.
func (a *APMAttributes) UnmarshalJSON(data []byte) error { return unmarshalStringMap(data, a) }

// APMAttributeFilter matches a resource, scope or signal attribute.
type APMAttributeFilter struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Operator *int   `json:"operator,omitempty"`
}

// APMLogGetParams selects records for apmlog.get.
type APMLogGetParams struct {
	TimeFrom                   *int64               `json:"time_from,omitempty"`
	TimeTill                   *int64               `json:"time_till,omitempty"`
	TraceIDs                   []string             `json:"traceids,omitzero"`
	SpanIDs                    []string             `json:"spanids,omitzero"`
	WithFlagsOn                *int                 `json:"with_flags_on,omitempty"`
	WithFlagsOff               *int                 `json:"with_flags_off,omitempty"`
	ResourceAttributes         []APMAttributeFilter `json:"resource_attributes,omitzero"`
	ResourceAttributesEvalType *int                 `json:"resource_attributes_evaltype,omitempty"`
	ScopeAttributes            []APMAttributeFilter `json:"scope_attributes,omitzero"`
	ScopeAttributesEvalType    *int                 `json:"scope_attributes_evaltype,omitempty"`
	LogAttributes              []APMAttributeFilter `json:"log_attributes,omitzero"`
	LogAttributesEvalType      *int                 `json:"log_attributes_evaltype,omitempty"`
	Filter                     map[string]any       `json:"filter,omitzero"`
	Search                     map[string]any       `json:"search,omitzero"`
	SearchByAny                *bool                `json:"searchByAny,omitempty"`
	ExcludeSearch              *bool                `json:"excludeSearch,omitempty"`
	SortField                  []string             `json:"sortfield,omitzero"`
	Offset                     *int                 `json:"offset,omitempty"`
	Limit                      int                  `json:"limit,omitempty"`
	Output                     any                  `json:"output,omitempty"`
	SearchWildcardsEnabled     *bool                `json:"searchWildcardsEnabled,omitempty"`
	SortOrder                  []string             `json:"sortorder,omitzero"`
	StartSearch                *bool                `json:"startSearch,omitempty"`
}

// Get queries apmlog.get.
func (s APMLogAPI) Get(ctx context.Context, params APMLogGetParams) ([]APMLog, error) {
	return getList[APMLog](ctx, s.client, "apmlog.get", params)
}

// APMLogCountParams selects records for apmlog.get.
type APMLogCountParams struct {
	TimeFrom                   *int64               `json:"time_from,omitempty"`
	TimeTill                   *int64               `json:"time_till,omitempty"`
	TraceIDs                   []string             `json:"traceids,omitzero"`
	SpanIDs                    []string             `json:"spanids,omitzero"`
	WithFlagsOn                *int                 `json:"with_flags_on,omitempty"`
	WithFlagsOff               *int                 `json:"with_flags_off,omitempty"`
	ResourceAttributes         []APMAttributeFilter `json:"resource_attributes,omitzero"`
	ResourceAttributesEvalType *int                 `json:"resource_attributes_evaltype,omitempty"`
	ScopeAttributes            []APMAttributeFilter `json:"scope_attributes,omitzero"`
	ScopeAttributesEvalType    *int                 `json:"scope_attributes_evaltype,omitempty"`
	LogAttributes              []APMAttributeFilter `json:"log_attributes,omitzero"`
	LogAttributesEvalType      *int                 `json:"log_attributes_evaltype,omitempty"`
	Filter                     map[string]any       `json:"filter,omitzero"`
	Search                     map[string]any       `json:"search,omitzero"`
	SearchByAny                *bool                `json:"searchByAny,omitempty"`
	ExcludeSearch              *bool                `json:"excludeSearch,omitempty"`
	SearchWildcardsEnabled     *bool                `json:"searchWildcardsEnabled,omitempty"`
	StartSearch                *bool                `json:"startSearch,omitempty"`
}

// Count queries apmlog.get.
func (s APMLogAPI) Count(ctx context.Context, params APMLogCountParams) (uint64, error) {
	return getCount(ctx, s.client, "apmlog.get", params)
}
