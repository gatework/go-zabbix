package zabbix

import (
	"context"
	"encoding/json"
)

// APMSpanAPI provides the apmspan methods.
type APMSpanAPI struct{ client *Client }

// APMSpan returns the apmspan service.
func (c *Client) APMSpan() APMSpanAPI { return APMSpanAPI{c} }

// APMSpan describes the APMSpan object.
type APMSpan struct {
	Timestamp          json.Number   `json:"timestamp,omitempty"`
	TraceID            string        `json:"traceid,omitempty"`
	SpanID             string        `json:"spanid,omitempty"`
	ParentSpanID       string        `json:"parent_spanid,omitempty"`
	TraceState         string        `json:"trace_state,omitempty"`
	SpanName           string        `json:"span_name,omitempty"`
	SpanKind           string        `json:"span_kind,omitempty"`
	ServiceName        string        `json:"service_name,omitempty"`
	ResourceAttributes APMAttributes `json:"resource_attributes,omitzero"`
	ScopeName          string        `json:"scope_name,omitempty"`
	ScopeVersion       string        `json:"scope_version,omitempty"`
	SpanAttributes     APMAttributes `json:"span_attributes,omitzero"`
	Duration           json.Number   `json:"duration,omitempty"`
	StatusCode         string        `json:"status_code,omitempty"`
	StatusMessage      string        `json:"status_message,omitempty"`
	Events             []APMEvent    `json:"events,omitzero"`
	Links              []APMLink     `json:"links,omitzero"`
}

// APMSpanGetParams selects records for apmspan.get.
type APMSpanGetParams struct {
	TimeFrom                   *int64               `json:"time_from,omitempty"`
	TimeTill                   *int64               `json:"time_till,omitempty"`
	TraceIDs                   []string             `json:"traceids,omitzero"`
	SpanIDs                    []string             `json:"spanids,omitzero"`
	ParentSpanIDs              []string             `json:"parent_spanids,omitzero"`
	ResourceAttributes         []APMAttributeFilter `json:"resource_attributes,omitzero"`
	ResourceAttributesEvalType *int                 `json:"resource_attributes_evaltype,omitempty"`
	SpanAttributes             []APMAttributeFilter `json:"span_attributes,omitzero"`
	SpanAttributesEvalType     *int                 `json:"span_attributes_evaltype,omitempty"`
	MinDuration                *int                 `json:"min_duration,omitempty"`
	MaxDuration                *int                 `json:"max_duration,omitempty"`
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

// Get queries apmspan.get.
func (s APMSpanAPI) Get(ctx context.Context, params APMSpanGetParams) ([]APMSpan, error) {
	return getList[APMSpan](ctx, s.client, "apmspan.get", params)
}

// APMSpanCountParams selects records for apmspan.get.
type APMSpanCountParams struct {
	TimeFrom                   *int64               `json:"time_from,omitempty"`
	TimeTill                   *int64               `json:"time_till,omitempty"`
	TraceIDs                   []string             `json:"traceids,omitzero"`
	SpanIDs                    []string             `json:"spanids,omitzero"`
	ParentSpanIDs              []string             `json:"parent_spanids,omitzero"`
	ResourceAttributes         []APMAttributeFilter `json:"resource_attributes,omitzero"`
	ResourceAttributesEvalType *int                 `json:"resource_attributes_evaltype,omitempty"`
	SpanAttributes             []APMAttributeFilter `json:"span_attributes,omitzero"`
	SpanAttributesEvalType     *int                 `json:"span_attributes_evaltype,omitempty"`
	MinDuration                *int                 `json:"min_duration,omitempty"`
	MaxDuration                *int                 `json:"max_duration,omitempty"`
	Filter                     map[string]any       `json:"filter,omitzero"`
	Search                     map[string]any       `json:"search,omitzero"`
	SearchByAny                *bool                `json:"searchByAny,omitempty"`
	ExcludeSearch              *bool                `json:"excludeSearch,omitempty"`
	SearchWildcardsEnabled     *bool                `json:"searchWildcardsEnabled,omitempty"`
	StartSearch                *bool                `json:"startSearch,omitempty"`
}

// Count queries apmspan.get.
func (s APMSpanAPI) Count(ctx context.Context, params APMSpanCountParams) (uint64, error) {
	return getCount(ctx, s.client, "apmspan.get", params)
}
