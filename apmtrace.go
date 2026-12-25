package zabbix

import (
	"context"
	"encoding/json"
)

// APMTraceAPI provides the apmtrace methods.
type APMTraceAPI struct{ client *Client }

// APMTrace returns the apmtrace service.
func (c *Client) APMTrace() APMTraceAPI { return APMTraceAPI{c} }

// APMTrace describes the APMTrace object.
type APMTrace struct {
	Timestamp          json.Number   `json:"timestamp,omitempty"`
	TraceID            string        `json:"traceid,omitempty"`
	SpanID             string        `json:"spanid,omitempty"`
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
	SpanCount          json.Number   `json:"span_count,omitempty"`
	ErrorCount         json.Number   `json:"error_count,omitempty"`
	HasRootSpan        json.Number   `json:"has_root_span,omitempty"`
}

// APMEvent describes the APMEvent object.
type APMEvent struct {
	Timestamp  json.Number   `json:"timestamp,omitempty"`
	Name       string        `json:"name,omitempty"`
	Attributes APMAttributes `json:"attributes,omitzero"`
}

// APMLink describes the APMLink object.
type APMLink struct {
	TraceID    string        `json:"traceid,omitempty"`
	SpanID     string        `json:"spanid,omitempty"`
	TraceState string        `json:"trace_state,omitempty"`
	Attributes APMAttributes `json:"attributes,omitzero"`
}

// APMTraceGetParams selects records for apmtrace.get.
type APMTraceGetParams struct {
	TimeFrom                   *int64               `json:"time_from,omitempty"`
	TimeTill                   *int64               `json:"time_till,omitempty"`
	TraceIDs                   []string             `json:"traceids,omitzero"`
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

// Get queries apmtrace.get.
func (s APMTraceAPI) Get(ctx context.Context, params APMTraceGetParams) ([]APMTrace, error) {
	return getList[APMTrace](ctx, s.client, "apmtrace.get", params)
}

// APMTraceCountParams selects records for apmtrace.get.
type APMTraceCountParams struct {
	TimeFrom                   *int64               `json:"time_from,omitempty"`
	TimeTill                   *int64               `json:"time_till,omitempty"`
	TraceIDs                   []string             `json:"traceids,omitzero"`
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

// Count queries apmtrace.get.
func (s APMTraceAPI) Count(ctx context.Context, params APMTraceCountParams) (uint64, error) {
	return getCount(ctx, s.client, "apmtrace.get", params)
}
