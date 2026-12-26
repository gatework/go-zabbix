package zabbix

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// SelectedObject represents a selector that returns one object or an empty array.
// Present is false when the selector was omitted from the response. When Present
// is true, a nil Value denotes the server's empty-array result.
type SelectedObject[T any] struct {
	Value   *T
	Present bool
}

// UnmarshalJSON leaves the receiver unchanged if the result cannot be decoded.
func (o *SelectedObject[T]) UnmarshalJSON(data []byte) error {
	raw := bytes.TrimSpace(data)
	var value *T
	switch {
	case len(raw) > 0 && raw[0] == '{':
		value = new(T)
		if err := json.Unmarshal(raw, value); err != nil {
			return err
		}
	case isEmptyArray(raw):
	default:
		return errors.New("selected object must be an object or an empty array")
	}
	*o = SelectedObject[T]{Value: value, Present: true}
	return nil
}

// MarshalJSON preserves whether the association was selected, empty or populated.
func (o SelectedObject[T]) MarshalJSON() ([]byte, error) {
	if o.Value != nil {
		if !o.Present {
			return nil, errors.New("unselected object contains a value")
		}
		return json.Marshal(o.Value)
	}
	if o.Present {
		return []byte("[]"), nil
	}
	return []byte("null"), nil
}

func isEmptyArray(raw []byte) bool {
	const space = " \t\n\r"
	raw = bytes.Trim(raw, space)
	return len(raw) >= 2 && raw[0] == '[' && raw[len(raw)-1] == ']' &&
		len(bytes.Trim(raw[1:len(raw)-1], space)) == 0
}

// Relation holds a selected collection or its count. An omitted selection has
// both fields nil; a selected empty collection has a non-nil empty Items slice;
// a count of zero has a non-nil Count pointing to zero. At most one field is set.
// Only selectors documented to accept "count" use this type.
type Relation[T any] struct {
	Items []T
	Count *uint64
}

// UnmarshalJSON accepts an object array or a non-negative decimal count and
// leaves the receiver unchanged if the complete value cannot be decoded.
func (r *Relation[T]) UnmarshalJSON(data []byte) error {
	raw := bytes.TrimSpace(data)
	var next Relation[T]
	if len(raw) > 0 && raw[0] == '[' {
		items, err := decodeObjectList[T](raw)
		if err != nil {
			return err
		}
		next.Items = items
	} else {
		count, err := decodeCount(raw)
		if err != nil {
			return err
		}
		next.Count = &count
	}
	*r = next
	return nil
}

// MarshalJSON preserves the Zabbix array/count representation. A zero Relation
// marshals as null; response model fields use omitzero to omit unselected data.
func (r Relation[T]) MarshalJSON() ([]byte, error) {
	if r.Count != nil {
		if r.Items != nil {
			return nil, errors.New("relation contains both items and count")
		}
		return json.Marshal(strconv.FormatUint(*r.Count, 10))
	}
	return json.Marshal(r.Items)
}

func decodeCount(raw []byte) (uint64, error) {
	raw = bytes.TrimSpace(raw)
	if !json.Valid(raw) {
		return 0, errors.New("invalid count json")
	}
	var digits string
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &digits); err != nil {
			return 0, err
		}
	} else {
		digits = string(raw)
	}
	if digits == "" {
		return 0, errors.New("empty count")
	}
	for _, digit := range digits {
		if digit < '0' || digit > '9' {
			return 0, errors.New("count must be a non-negative decimal integer")
		}
	}
	return strconv.ParseUint(digits, 10, 64)
}

func decodeObjectList[T any](raw []byte) ([]T, error) {
	return decodeObjectRows(raw, func(value []byte, dst *T) error { return json.Unmarshal(value, dst) })
}

func decodeObjectRows[T any](raw []byte, decode func([]byte, *T) error) ([]T, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '[' {
		return nil, errors.New("expected an object array")
	}
	var values []json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	// Reject malformed arrays before allocating potentially large read models.
	// RawMessage starts at the first byte of each JSON value.
	for i, value := range values {
		if len(value) == 0 || value[0] != '{' {
			return nil, fmt.Errorf("element %d must be an object", i)
		}
	}
	items := make([]T, len(values))
	for i, value := range values {
		if err := decode(value, &items[i]); err != nil {
			return nil, fmt.Errorf("element %d: %w", i, err)
		}
	}
	return items, nil
}

// For workflows returning full records, enforce unambiguous identity fields
// before letting the ordinary model decoder consume the remaining projection.
func decodeIdentifiedRow[T any](names ...string) func([]byte, *T) error {
	fields := make(map[string]any, len(names))
	for _, key := range names {
		fields[key] = new(ignoredExtension)
	}
	return func(raw []byte, dst *T) error {
		if err := decodeProtocolObject(raw, fields); err != nil {
			return err
		}
		return json.Unmarshal(raw, dst)
	}
}

// Keep the original key for the caller. Decimal aliases must not be able
// to refer to different objects. Audit records and HA nodes use opaque IDs.
func decodeObjectMap[I ~string, T any](raw []byte, idField string) (map[I]T, error) {
	items := make(map[I]T)
	decimal := idField != "auditid" && idField != "ha_nodeid"
	err := readKeyedResult(raw, decimal, func(key string, value json.RawMessage) error {
		var id json.RawMessage
		if err := decodeProtocolObject(value, map[string]any{idField: &id}); err != nil {
			return err
		}
		// A projection can legitimately omit the primary ID.
		if id != nil {
			var text string
			if err := json.Unmarshal(id, &text); err != nil {
				return err
			}
			if decimal {
				if !positiveDecimalID(text) || canonicalID(text) != canonicalID(key) {
					return errResultIdentity
				}
			} else if text != key {
				return errResultIdentity
			}
		}
		var item T
		if err := json.Unmarshal(value, &item); err != nil {
			return err
		}
		items[I(key)] = item
		return nil
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

func readKeyedResult(raw []byte, decimal bool, visit func(string, json.RawMessage) error) error {
	raw = bytes.TrimSpace(raw)
	if isEmptyArray(raw) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return errors.New("expected an object map or an empty array")
	}
	seen := make(map[string]bool)
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok || key == "" || decimal && !positiveDecimalID(key) {
			return errResultIdentity
		}
		identity := key
		if decimal {
			identity = canonicalID(key)
		}
		if seen[identity] {
			return errResultIdentity
		}
		seen[identity] = true
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		if err := visit(key, value); err != nil {
			return err
		}
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after object map")
	}
	return nil
}

func decodeObjectGroups[I ~string, T any](raw []byte, decode func([]byte, *T) error) (map[I][]T, error) {
	groups := make(map[I][]T)
	err := readKeyedResult(raw, true, func(key string, value json.RawMessage) error {
		items, err := decodeObjectRows(value, decode)
		if err != nil {
			return fmt.Errorf("group: %w", err)
		}
		groups[I(key)] = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return groups, nil
}
