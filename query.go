package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// A list query sends the original, validated encoding. Count and GetMap
// need the fields to add their one protocol flag. Neither path invokes
// custom parameter marshalers a second time.
type queryPayload struct {
	body   json.RawMessage
	fields map[string]json.RawMessage
}

// queryArguments keeps protocol validation at the typed namespace boundary.
// Call deliberately remains available for untyped or newer server operations.
func queryArguments(method string, params any) (queryPayload, error) {
	if err := validateQueryValues(params); err != nil {
		return queryPayload{}, requestError(method, ErrorKindInvalidParams, err)
	}
	encoded, err := json.Marshal(params)
	if err != nil {
		return queryPayload{}, requestError(method, ErrorKindInvalidParams, err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil || fields == nil {
		return queryPayload{}, requestError(method, ErrorKindInvalidParams, ValidationError("query parameters must be an object"))
	}
	if err := checkQueryFields(method, fields); err != nil {
		return queryPayload{}, requestError(method, ErrorKindInvalidParams, err)
	}
	return queryPayload{body: encoded, fields: fields}, nil
}

func validateQueryValues(params any) error {
	var minimum *Severity
	var history *ItemValueType
	switch p := params.(type) {
	case EventGetParams:
		if err := checkProblemWindow(p.ProblemTimeFrom, p.ProblemTimeTill, p.Source, p.Object); err != nil {
			return err
		}
		return checkSeverities(p.Severities, p.TriggerSeverities)
	case EventCountParams:
		if err := checkProblemWindow(p.ProblemTimeFrom, p.ProblemTimeTill, p.Source, p.Object); err != nil {
			return err
		}
		return checkSeverities(p.Severities, p.TriggerSeverities)
	case HostGetParams:
		return checkSeverities(p.Severities)
	case HostCountParams:
		return checkSeverities(p.Severities)
	case ProblemGetParams:
		return checkSeverities(p.Severities)
	case ProblemCountParams:
		return checkSeverities(p.Severities)
	case TriggerGetParams:
		minimum = p.MinSeverity
	case TriggerCountParams:
		minimum = p.MinSeverity
	case TriggerPrototypeGetParams:
		minimum = p.MinSeverity
	case TriggerPrototypeCountParams:
		minimum = p.MinSeverity
	case HistoryGetParams:
		history = p.History
	case HistoryCountParams:
		history = p.History
	}
	if history != nil {
		return history.validate()
	}
	if minimum != nil {
		return minimum.validate()
	}
	return nil
}

func checkSeverities(groups ...[]Severity) error {
	for _, group := range groups {
		for _, v := range group {
			if err := v.validate(); err != nil {
				return err
			}
		}
	}
	return nil
}

// Validate only wire values whose legal range depends on the field or
// method. Projection and filter constructors own their representation.
func checkQueryFields(method string, fields map[string]json.RawMessage) error {
	for field, raw := range fields {
		switch {
		case bytes.Equal(raw, []byte("null")) && querySelectors[method][field]:
			// A typed nil pointer in RelationSelection bypasses MarshalJSON.
			// Other parameters, such as maxValueSize, can legitimately be null.
			return ValidationError("a relation selector cannot be null")
		case field == "limit":
			var limit int64
			if err := json.Unmarshal(raw, &limit); err != nil || limit <= 0 || limit > 2147483647 {
				return ValidationError("limit must be between 1 and 2147483647")
			}
		case strings.HasSuffix(field, "ids"):
			if err := checkQueryIDs(field, raw); err != nil {
				return err
			}
		case field == "eventid_from" || field == "eventid_till":
			var id string
			if err := json.Unmarshal(raw, &id); err != nil || !positiveDecimalID(id) {
				return ValidationError("invalid event id bound")
			}
		case field == "source" || field == "eventsource":
			if method == "event.get" || method == "problem.get" || method == "alert.get" {
				var source EventSource
				if err := json.Unmarshal(raw, &source); err != nil || !source.Valid() {
					return ValidationError("invalid event source")
				}
			}
		}
	}
	return checkQueryWindow(fields["time_from"], fields["time_till"])
}

func checkQueryWindow(from, till json.RawMessage) error {
	if from == nil || till == nil {
		return nil
	}
	var start, end int64
	if json.Unmarshal(from, &start) != nil || json.Unmarshal(till, &end) != nil || start > end {
		return ValidationError("invalid query time range")
	}
	return nil
}

func checkQueryIDs(field string, raw []byte) error {
	var ids []string
	if err := json.Unmarshal(raw, &ids); err != nil {
		return ValidationError("invalid id list")
	}
	for _, id := range ids {
		if !validQueryID(field, id) {
			return ValidationError("invalid identifier in " + field)
		}
	}
	return nil
}

func validQueryID(field, id string) bool {
	switch field {
	case "ha_nodeids", "auditids":
		return id != ""
	case "traceids":
		return len(id) == 32 && strings.Trim(id, "0123456789abcdefABCDEF") == ""
	case "spanids", "parent_spanids":
		return len(id) == 16 && strings.Trim(id, "0123456789abcdefABCDEF") == ""
	case "parentids", "deep_parentids", "childids", "proxyids", "proxy_groupids", "mfaids", "userdirectoryids":
		// A zero filter can explicitly select an unassigned association.
		return id == "0" || positiveDecimalID(id)
	default:
		return positiveDecimalID(id)
	}
}

func getList[T any](ctx context.Context, client *Client, method string, params any) ([]T, error) {
	return getListWithDecoder(ctx, client, method, params, decodeObjectList[T])
}

// A scoped read uses its own projection when fields of one row determine
// the next request. It shares query validation with ordinary list reads.
func getProjection[T any](ctx context.Context, client *Client, method string, params any, decode func([]byte, *T) error) ([]T, error) {
	return getListWithDecoder(ctx, client, method, params, func(raw []byte) ([]T, error) {
		return decodeObjectRows(raw, decode)
	})
}

func getListWithDecoder[T any](ctx context.Context, client *Client, method string, params any, decode func([]byte) ([]T, error)) ([]T, error) {
	args, err := queryArguments(method, params)
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := client.call(ctx, method, args.body, &raw); err != nil {
		return nil, err
	}
	if strings.HasPrefix(method, "apm") && isEmptyArray(args.fields["output"]) {
		decode = decodeEmptyAPMList[T]
	}
	items, err := decode(raw)
	if err != nil {
		return nil, resultError(method, err)
	}
	return items, nil
}

// ClickHouse returns one empty PHP array per matching record for output: [].
// Only accept this shape for an explicitly empty APM projection.
func decodeEmptyAPMList[T any](raw []byte) ([]T, error) {
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if !isEmptyArray(row) {
			return nil, errors.New("expected empty APM row")
		}
	}
	return make([]T, len(rows)), nil
}

func getMap[I ~string, T any](ctx context.Context, client *Client, method, key string, params any) (map[I]T, error) {
	args, err := queryArguments(method, params)
	if err != nil {
		return nil, err
	}
	args.fields["preservekeys"] = json.RawMessage("true")
	var raw json.RawMessage
	if err := client.call(ctx, method, args.fields, &raw); err != nil {
		return nil, err
	}
	items, err := decodeObjectMap[I, T](raw, key)
	if err != nil {
		return nil, resultError(method, err)
	}
	return items, nil
}

func getCount(ctx context.Context, client *Client, method string, params any) (uint64, error) {
	args, err := queryArguments(method, params)
	if err != nil {
		return 0, err
	}
	args.fields["countOutput"] = json.RawMessage("true")
	var raw json.RawMessage
	if err := client.call(ctx, method, args.fields, &raw); err != nil {
		return 0, err
	}
	count, err := decodeCount(raw)
	if err != nil {
		return 0, requestError(method, ErrorKindDecode, err)
	}
	return count, nil
}

func getSingleton[T any](ctx context.Context, client *Client, method string, output Selection) (*T, error) {
	args, err := queryArguments(method, map[string]any{"output": output})
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := client.call(ctx, method, args.body, &raw); err != nil {
		return nil, err
	}
	return decodeSingleton[T](method, args, raw)
}

func decodeSingleton[T any](method string, args queryPayload, raw []byte) (*T, error) {
	raw = bytes.TrimSpace(raw)
	if isEmptyArray(args.fields["output"]) && isEmptyArray(raw) {
		return new(T), nil
	}
	if len(raw) == 0 || raw[0] != '{' {
		return nil, requestError(method, ErrorKindDecode, errors.New("expected an object"))
	}
	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, requestError(method, ErrorKindDecode, err)
	}
	return &result, nil
}
