package zabbix

import (
	"context"
	"encoding/json"
)

// APMMetricAPI provides the apmmetric methods.
type APMMetricAPI struct{ client *Client }

// APMMetric returns the apmmetric service.
func (c *Client) APMMetric() APMMetricAPI { return APMMetricAPI{c} }

// APMMetric describes the APMMetric object.
type APMMetric struct {
	Type                   json.Number   `json:"type,omitempty"`
	ResourceAttributes     APMAttributes `json:"resource_attributes,omitzero"`
	ResourceSchemaURL      string        `json:"resource_schema_url,omitempty"`
	ScopeName              string        `json:"scope_name,omitempty"`
	ScopeVersion           string        `json:"scope_version,omitempty"`
	ScopeAttributes        APMAttributes `json:"scope_attributes,omitzero"`
	ScopeSchemaURL         string        `json:"scope_schema_url,omitempty"`
	ServiceName            string        `json:"service_name,omitempty"`
	MetricName             string        `json:"metric_name,omitempty"`
	MetricDescription      string        `json:"metric_description,omitempty"`
	MetricUnit             string        `json:"metric_unit,omitempty"`
	Attributes             APMAttributes `json:"attributes,omitzero"`
	StartTimeUnix          json.Number   `json:"start_time_unix,omitempty"`
	TimeUnix               json.Number   `json:"time_unix,omitempty"`
	Value                  json.Number   `json:"value,omitempty"`
	Flags                  json.Number   `json:"flags,omitempty"`
	Exemplars              []APMExemplar `json:"exemplars,omitzero"`
	AggregationTemporality json.Number   `json:"aggregation_temporality,omitempty"`
	IsMonotonic            bool          `json:"is_monotonic,omitempty"`
	Count                  json.Number   `json:"count,omitempty"`
	Sum                    json.Number   `json:"sum,omitempty"`
	BucketCounts           []json.Number `json:"bucket_counts,omitzero"`
	ExplicitBounds         []json.Number `json:"explicit_bounds,omitzero"`
	Min                    json.Number   `json:"min,omitempty"`
	Max                    json.Number   `json:"max,omitempty"`
	Scale                  json.Number   `json:"scale,omitempty"`
	ZeroCount              json.Number   `json:"zero_count,omitempty"`
	PositiveBucketCounts   []json.Number `json:"positive_bucket_counts,omitzero"`
	PositiveOffset         json.Number   `json:"positive_offset,omitempty"`
	NegativeBucketCounts   []json.Number `json:"negative_bucket_counts,omitzero"`
	NegativeOffset         json.Number   `json:"negative_offset,omitempty"`
}

// APMExemplar describes the APMExemplar object.
type APMExemplar struct {
	TraceID            string        `json:"traceid,omitempty"`
	SpanID             string        `json:"spanid,omitempty"`
	Value              json.Number   `json:"value,omitempty"`
	TimeUnix           json.Number   `json:"time_unix,omitempty"`
	FilteredAttributes APMAttributes `json:"filtered_attributes,omitzero"`
}

// APMMetricGetParams selects records for apmmetric.get.
type APMMetricGetParams struct {
	TimeFrom                   *int64               `json:"time_from,omitempty"`
	TimeTill                   *int64               `json:"time_till,omitempty"`
	Types                      []int                `json:"types,omitzero"`
	WithFlagsOn                *int                 `json:"with_flags_on,omitempty"`
	WithFlagsOff               *int                 `json:"with_flags_off,omitempty"`
	ResourceAttributes         []APMAttributeFilter `json:"resource_attributes,omitzero"`
	ResourceAttributesEvalType *int                 `json:"resource_attributes_evaltype,omitempty"`
	ScopeAttributes            []APMAttributeFilter `json:"scope_attributes,omitzero"`
	ScopeAttributesEvalType    *int                 `json:"scope_attributes_evaltype,omitempty"`
	Attributes                 []APMAttributeFilter `json:"attributes,omitzero"`
	AttributesEvalType         *int                 `json:"attributes_evaltype,omitempty"`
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

// Get queries apmmetric.get.
func (s APMMetricAPI) Get(ctx context.Context, params APMMetricGetParams) ([]APMMetric, error) {
	return getList[APMMetric](ctx, s.client, "apmmetric.get", params)
}

// APMMetricCountParams selects records for apmmetric.get.
type APMMetricCountParams struct {
	TimeFrom                   *int64               `json:"time_from,omitempty"`
	TimeTill                   *int64               `json:"time_till,omitempty"`
	Types                      []int                `json:"types,omitzero"`
	WithFlagsOn                *int                 `json:"with_flags_on,omitempty"`
	WithFlagsOff               *int                 `json:"with_flags_off,omitempty"`
	ResourceAttributes         []APMAttributeFilter `json:"resource_attributes,omitzero"`
	ResourceAttributesEvalType *int                 `json:"resource_attributes_evaltype,omitempty"`
	ScopeAttributes            []APMAttributeFilter `json:"scope_attributes,omitzero"`
	ScopeAttributesEvalType    *int                 `json:"scope_attributes_evaltype,omitempty"`
	Attributes                 []APMAttributeFilter `json:"attributes,omitzero"`
	AttributesEvalType         *int                 `json:"attributes_evaltype,omitempty"`
	Filter                     map[string]any       `json:"filter,omitzero"`
	Search                     map[string]any       `json:"search,omitzero"`
	SearchByAny                *bool                `json:"searchByAny,omitempty"`
	ExcludeSearch              *bool                `json:"excludeSearch,omitempty"`
	SearchWildcardsEnabled     *bool                `json:"searchWildcardsEnabled,omitempty"`
	StartSearch                *bool                `json:"startSearch,omitempty"`
}

// Count queries apmmetric.get.
func (s APMMetricAPI) Count(ctx context.Context, params APMMetricCountParams) (uint64, error) {
	return getCount(ctx, s.client, "apmmetric.get", params)
}
