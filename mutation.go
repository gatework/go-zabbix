package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type writeParams interface {
	validate() error
}

type identifiedWriteParams[I ~string] interface {
	writeParams
	writeID() I
}

type objectWriteParams interface {
	writeParams
	validateResult(ids []string) error
}

func mutateIDs[I ~string, T writeParams](
	ctx context.Context, client *Client, method, key string, params []T,
) (IDReceipt[I], error) {
	if err := validateWriteList(method, params); err != nil {
		return IDReceipt[I]{}, err
	}
	ids, err := mutationIDs(ctx, client, method, key, params, false)
	if err != nil {
		return IDReceipt[I]{}, err
	}
	if len(ids) != len(params) {
		return IDReceipt[I]{}, requestError(method, ErrorKindProtocol, errors.New("created id count does not match object count"))
	}
	// Task creation may reuse pending tasks, including several entries referring
	// to the same item or to dependent items sharing a master item.
	if method != "task.create" {
		if err := uniqueIDs(ids); err != nil {
			return IDReceipt[I]{}, requestError(method, ErrorKindProtocol, err)
		}
	}
	return IDReceipt[I]{ids}, nil
}

func updateIDs[I ~string, T identifiedWriteParams[I]](
	ctx context.Context, client *Client, method, key string, params []T,
) (IDReceipt[I], error) {
	if err := validateWriteList(method, params); err != nil {
		return IDReceipt[I]{}, err
	}
	expected := make([]I, len(params))
	for i, param := range params {
		expected[i] = param.writeID()
	}
	ids, err := mutationIDs(ctx, client, method, key, params, false)
	if err != nil {
		return IDReceipt[I]{}, err
	}
	if err := correspondingIDs(ids, expected); err != nil {
		return IDReceipt[I]{}, requestError(method, ErrorKindProtocol, err)
	}
	return IDReceipt[I]{ids}, nil
}

func validateWriteList[T writeParams](method string, params []T) error {
	if len(params) == 0 {
		return requestError(method, ErrorKindInvalidParams, ValidationError("at least one object is required"))
	}
	for i, param := range params {
		if err := param.validate(); err != nil {
			return requestError(method, ErrorKindInvalidParams, fmt.Errorf("object %d: %w", i, err))
		}
	}
	return nil
}

func deleteIDs[I ~string](ctx context.Context, client *Client, method, key string, ids []I) (IDReceipt[I], error) {
	if err := checkIDs(ids); err != nil {
		return IDReceipt[I]{}, requestError(method, ErrorKindInvalidParams, err)
	}
	result, err := mutationIDs(ctx, client, method, key, ids, false)
	if err != nil {
		return IDReceipt[I]{}, err
	}
	if err := correspondingIDs(result, ids); err != nil {
		return IDReceipt[I]{}, requestError(method, ErrorKindProtocol, err)
	}
	return IDReceipt[I]{result}, nil
}

func mutateObjectIDs[I ~string, T objectWriteParams](
	ctx context.Context, client *Client, method, key string, params T, allowEmpty bool,
) (IDReceipt[I], error) {
	if err := params.validate(); err != nil {
		return IDReceipt[I]{}, requestError(method, ErrorKindInvalidParams, err)
	}
	ids, err := mutationIDs(ctx, client, method, key, params, allowEmpty)
	if err != nil {
		return IDReceipt[I]{}, err
	}
	if err := params.validateResult(ids); err != nil {
		return IDReceipt[I]{}, requestError(method, ErrorKindProtocol, err)
	}
	return IDReceipt[I]{ids}, nil
}

// Compare decimal identities without changing their wire representation or
// passing through a floating-point or machine-sized integer representation.
func canonicalID[I ~string](id I) string { return strings.TrimLeft(string(id), "0") }

func correspondingIDs[I ~string](actual []string, expected []I) error {
	if len(actual) != len(expected) {
		return errors.New("affected id count does not match request")
	}
	remaining := make(map[string]int, len(expected))
	for _, id := range expected {
		remaining[canonicalID(id)]++
	}
	for _, id := range actual {
		key := canonicalID(id)
		if remaining[key] == 0 {
			return errors.New("affected ids do not match request")
		}
		remaining[key]--
	}
	return nil
}

func uniqueIDs[I ~string](ids []I) error {
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		key := canonicalID(id)
		if _, exists := seen[key]; exists {
			return errors.New("result contains duplicate ids")
		}
		seen[key] = struct{}{}
	}
	return nil
}

func checkIDs[I ~string](ids []I) error {
	if len(ids) == 0 {
		return errors.New("at least one id is required")
	}
	for _, id := range ids {
		if !positiveDecimalID(id) {
			return errors.New("expected positive decimal ids")
		}
	}
	return nil
}

// mutationIDs validates the operation-specific result key. A successful RPC
// envelope alone does not prove that the server returned the affected IDs.
func mutationIDs(
	ctx context.Context, client *Client, method, key string, params any, allowEmpty bool,
) ([]string, error) {
	var result json.RawMessage
	if err := client.call(ctx, method, params, &result); err != nil {
		return nil, err
	}
	raw, err := receiptField(result, key)
	if err != nil {
		return nil, requestError(method, ErrorKindProtocol, err)
	}
	// Only hostinterface.massadd wraps create's interfaceids a second time.
	if method == "hostinterface.massadd" && bytes.HasPrefix(raw, []byte("{")) {
		raw, err = receiptField(raw, key)
		if err != nil {
			return nil, requestError(method, ErrorKindProtocol, err)
		}
	}
	var ids []string
	switch method {
	case "event.acknowledge", "hostinterface.massremove", "mfa.delete":
		// These operations return PHP array keys, which may be JSON integers.
		ids, err = decimalMutationIDs(raw)
	default:
		err = json.Unmarshal(raw, &ids)
	}
	if err != nil {
		return nil, requestError(method, ErrorKindDecode, err)
	}
	if len(ids) == 0 && allowEmpty {
		return ids, nil
	}
	if err := checkIDs(ids); err != nil {
		return nil, requestError(method, ErrorKindProtocol, err)
	}
	return ids, nil
}

func receiptField(result json.RawMessage, key string) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := decodeProtocolObject(result, map[string]any{key: &raw}); err != nil {
		return nil, err
	}
	if raw == nil || bytes.Equal(raw, []byte("null")) {
		return nil, fmt.Errorf("missing %s result", key)
	}
	return raw, nil
}

func decimalMutationIDs(raw json.RawMessage) ([]string, error) {
	var values []json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	ids := make([]string, len(values))
	for i, value := range values {
		id, err := decimalMutationID(value)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

// Decode quoted and numeric IDs without converting through floating point.
// Callers validate the decimal text, including the distinction between an
// omitted ID (empty input) and an explicit null.
func decimalMutationID(value json.RawMessage) (string, error) {
	value = bytes.TrimSpace(value)
	if len(value) == 0 || value[0] != '"' {
		return string(value), nil
	}
	var id string
	if err := json.Unmarshal(value, &id); err != nil {
		return "", err
	}
	return id, nil
}

func mutateFields[T writeParams](
	ctx context.Context, client *Client, method string, params T,
) (FieldReceipt, error) {
	body, expected, err := settingArguments(method, params)
	if err != nil {
		return FieldReceipt{}, err
	}
	if method == "settings.update" {
		var provider string
		if raw, ok := expected["geomaps_tile_provider"]; ok {
			if err := json.Unmarshal(raw, &provider); err != nil {
				return FieldReceipt{}, requestError(method, ErrorKindInvalidParams, err)
			}
		}
		if provider != "" {
			for _, field := range []string{"geomaps_tile_url", "geomaps_max_zoom", "geomaps_attribution"} {
				expected[field] = nil
			}
		}
	}
	var fields []string
	if err := client.call(ctx, method, body, &fields); err != nil {
		return FieldReceipt{}, err
	}
	if len(fields) != len(expected) {
		return FieldReceipt{}, requestError(method, ErrorKindProtocol, errors.New("updated fields do not match request"))
	}
	for _, field := range fields {
		if _, ok := expected[field]; !ok {
			return FieldReceipt{}, requestError(method, ErrorKindProtocol, errors.New("unexpected or duplicate updated field"))
		}
		delete(expected, field)
	}
	return FieldReceipt{fields}, nil
}

func mutateSetting[T writeParams](ctx context.Context, client *Client, method string, params T) error {
	body, _, err := settingArguments(method, params)
	if err != nil {
		return err
	}
	return requireSuccess(ctx, client, method, body)
}

func requireSuccess(ctx context.Context, client *Client, method string, body any) error {
	var success bool
	if err := client.call(ctx, method, body, &success); err != nil {
		return err
	}
	if !success {
		return requestError(method, ErrorKindProtocol, errors.New("operation result is not true"))
	}
	return nil
}

func settingArguments[T writeParams](method string, params T) (json.RawMessage, map[string]json.RawMessage, error) {
	if err := params.validate(); err != nil {
		return nil, nil, requestError(method, ErrorKindInvalidParams, err)
	}
	body, err := json.Marshal(params)
	if err != nil {
		return nil, nil, requestError(method, ErrorKindInvalidParams, err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, nil, requestError(method, ErrorKindInvalidParams, err)
	}
	if len(fields) == 0 {
		return nil, nil, requestError(method, ErrorKindInvalidParams, ValidationError("at least one setting is required"))
	}
	return body, fields, nil
}
