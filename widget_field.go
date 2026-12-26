package zabbix

import (
	"bytes"
	"encoding/json"
	"strconv"
)

// WidgetFieldType identifies the storage type of one dashboard widget setting.
type WidgetFieldType int

// Widget field types supported by both dashboard APIs.
const (
	WidgetFieldTypeInt32 WidgetFieldType = iota
	WidgetFieldTypeString
	WidgetFieldTypeHostGroup
	WidgetFieldTypeHost
	WidgetFieldTypeItem
	WidgetFieldTypeItemPrototype
	WidgetFieldTypeGraph
	WidgetFieldTypeGraphPrototype
	WidgetFieldTypeMap
	WidgetFieldTypeService
	WidgetFieldTypeSLA
	WidgetFieldTypeUser
	WidgetFieldTypeAction
	WidgetFieldTypeMediaType
)

// Valid reports whether the field type is supported.
func (t WidgetFieldType) Valid() bool {
	return t >= WidgetFieldTypeInt32 && t <= WidgetFieldTypeMediaType
}

// WidgetFieldInput preserves the original string or number token. The type
// determines whether the value is an int32, text or a resource ID.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/dashboard/object
type WidgetFieldInput struct {
	Type  WidgetFieldType `json:"type"`
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

func (p WidgetFieldInput) validate() error {
	v := bytes.TrimSpace(p.Value)
	if !p.Type.Valid() || !json.Valid(v) {
		return ValidationError("invalid widget field")
	}
	if p.Type == WidgetFieldTypeString {
		if v[0] != '"' {
			return ValidationError("widget text requires a string")
		}
		return nil
	}
	number, err := decimalMutationID(v)
	if err != nil {
		return ValidationError("invalid widget number")
	}
	if p.Type == WidgetFieldTypeInt32 {
		if _, err := strconv.ParseInt(number, 10, 32); err != nil {
			return ValidationError("invalid widget integer")
		}
		return nil
	}
	return requireWriteID(number, "widget field reference")
}

func validateWidgetBounds(x, y, width, height, mode *int) error {
	if !validWriteFlags(mode) || !fitsWidgetDimension(x, width, 72) || !fitsWidgetDimension(y, height, 64) {
		return ValidationError("invalid widget geometry or view mode")
	}
	return nil
}

func fitsWidgetDimension(offset, size *int, limit int) bool {
	if outsideWriteRange(offset, 0, limit-1) || outsideWriteRange(size, 1, limit) {
		return false
	}
	return offset == nil || size == nil || *size <= limit-*offset
}
