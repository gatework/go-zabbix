package zabbix

import (
	"encoding/json"
	"slices"
)

// RelationSelection selects records or, where supported, their count.
// A nil interface omits the selector. Use Fields, Extend or Count for a value.
// Keep JSON marshaling on the concrete types so the encoder handles nil
// pointers before attempting to invoke a method on them.
type RelationSelection interface{ relationSelection() }

// Selection projects fields of an object. Leave the field unset to omit it.
type Selection struct {
	fields []string
	extend bool
}

// Fields selects the named properties. Fields() explicitly requests an empty
// projection. Subsequent changes to names cannot change a request.
func Fields(names ...string) Selection {
	return Selection{fields: append([]string{}, names...)}
}

// Extend requests the full set of readable properties.
func Extend() Selection { return Selection{extend: true} }

// MarshalJSON encodes the explicit projection. A zero value has no selection.
func (p Selection) MarshalJSON() ([]byte, error) {
	if p.extend {
		return []byte(`"extend"`), nil
	}
	if p.fields == nil || slices.Contains(p.fields, "") {
		return nil, ValidationError("invalid field selection")
	}
	return json.Marshal(p.fields)
}

func (Selection) relationSelection() {}

// CountSelection requests a relationship count.
type CountSelection struct{}

// Count selects the number of related objects.
func Count() CountSelection { return CountSelection{} }

// MarshalJSON encodes the Zabbix association count switch.
func (CountSelection) MarshalJSON() ([]byte, error) { return []byte(`"count"`), nil }

func (CountSelection) relationSelection() {}

// Filter matches exact property values. Use Scalar or Values for each key.
type Filter map[string]FilterValue

// FilterValue holds a scalar or a homogeneous list of scalar values.
type FilterValue struct{ value any }

type filterScalar interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64 | ~bool
}

// Scalar matches one value, including a zero or false value.
func Scalar[T filterScalar](value T) FilterValue { return FilterValue{value} }

// Values matches any member of an owned list. No arguments produce [].
func Values[T filterScalar](values ...T) FilterValue {
	// Encoding []uint8 directly would produce a base64 string.
	list := make([]any, len(values))
	for i, v := range values {
		list[i] = v
	}
	return FilterValue{list}
}

// MarshalJSON retains the JSON type of the supplied scalar or list.
func (v FilterValue) MarshalJSON() ([]byte, error) {
	if v.value == nil {
		return nil, ValidationError("filter value is unset")
	}
	return json.Marshal(v.value)
}

// Search matches text patterns by property name.
type Search map[string]SearchValue

// SearchValue is one text pattern or a list of patterns.
type SearchValue struct {
	text     string
	patterns []string
}

// Text matches one search pattern, including an explicit empty string.
func Text(pattern string) SearchValue { return SearchValue{text: pattern} }

// Texts matches a list of search patterns, preserving an explicit empty list.
func Texts(patterns ...string) SearchValue {
	return SearchValue{patterns: append([]string{}, patterns...)}
}

// MarshalJSON preserves single-pattern and list searches.
func (s SearchValue) MarshalJSON() ([]byte, error) {
	if s.patterns != nil {
		return json.Marshal(s.patterns)
	}
	return json.Marshal(s.text)
}
