package zabbix

import (
	"math"
	"strconv"
	"strings"
)

// CEPWindowType identifies the event grouping model in Zabbix 8.0.
type CEPWindowType int

// CEP grouping modes.
const (
	CEPWindowTypeNone CEPWindowType = iota
	CEPWindowTypeSimpleMultiple
	CEPWindowTypeCauseSymptom
	CEPWindowTypeSimpleOnce
	CEPWindowTypePatternMatch
)

// Valid reports whether the window type is known.
func (v CEPWindowType) Valid() bool { return v >= CEPWindowTypeNone && v <= CEPWindowTypePatternMatch }

// CEPWhen identifies the stage at which an operation runs.
type CEPWhen int

// Execution stages are subject to the selected window type.
const (
	CEPWhenEventOccurred CEPWhen = iota
	CEPWhenEventAdded
	CEPWhenEventEvicted
	CEPWhenWindowClosed
	CEPWhenPatternMatched
	CEPWhenEventClosed
)

// Valid reports whether the stage is known.
func (v CEPWhen) Valid() bool { return v >= CEPWhenEventOccurred && v <= CEPWhenEventClosed }

// CEPEffectType identifies the transformation applied by a CEP operation.
type CEPEffectType int

// CEP operation types.
const (
	CEPEffectTypeUnset CEPEffectType = iota
	CEPEffectTypeSetName
	CEPEffectTypeCloseEvent
	CEPEffectTypeDiscard
	CEPEffectTypeSetSeverity
	CEPEffectTypeIncreaseSeverity
	CEPEffectTypeDecreaseSeverity
	CEPEffectTypeSuppress
	CEPEffectTypeUnsuppress
	CEPEffectTypeCloneFirst
	CEPEffectTypeCloneLast
	CEPEffectTypeAddTag
	CEPEffectTypeSetTag
	CEPEffectTypeSetTagValue
	CEPEffectTypeIncreaseTagValue
	CEPEffectTypeDecreaseTagValue
	CEPEffectTypeRenameTag
	CEPEffectTypeRemoveTag
	CEPEffectTypeCloseWindow
)

// Valid reports whether the effect can be requested in Zabbix 8.0.
func (v CEPEffectType) Valid() bool {
	return v >= CEPEffectTypeSetName && v <= CEPEffectTypeCloseWindow
}

func cepFlag(v *int) bool    { return v == nil || *v == 0 || *v == 1 }
func cepText(s *string) bool { return s != nil && *s != "" }

func checkCEPSettings(order, status, stop *int, filter *CEPFilterInput) error {
	if order != nil && (*order < 0 || *order > math.MaxInt32) || !cepFlag(status) || !cepFlag(stop) {
		return ValidationError("invalid CEP sort order, status or stop flag")
	}
	if filter == nil {
		return nil
	}
	if filter.EvalType == nil || filter.Conditions == nil {
		return ValidationError("CEP filters require evaluation and conditions")
	}
	if err := validateEventFormula(*filter.EvalType, filter.Formula); err != nil {
		return err
	}
	for _, condition := range filter.Conditions {
		if (*filter.EvalType == 3) != cepText(condition.FormulaID) || !condition.valid() {
			return ValidationError("invalid CEP condition")
		}
	}
	return nil
}

func (c CEPConditionInput) valid() bool {
	if c.Type == nil || c.Operator == nil {
		return false
	}
	op := *c.Operator
	compare := op >= 0 && op <= 3
	switch *c.Type {
	case 3:
		return compare && cepText(c.EventName)
	case 4:
		return (op == 0 || op == 1 || op == 5 || op == 6) && c.Severity != nil && c.Severity.Valid()
	case 6:
		return (op == 4 || op == 7) && cepText(c.TimePeriod)
	case 25:
		return compare && cepText(c.Tag)
	case 26:
		return validCEPTagComparison(op, c.Tag, c.TagValue)
	case 36:
		return compare && cepText(c.HostName)
	case 37:
		return compare && cepText(c.HostGroupName)
	default:
		return false
	}
}

func validCEPTagComparison(op int, tag, value *string) bool {
	return cepText(tag) && value != nil && (op == 0 || op == 1 || (op == 2 || op == 3 || op == 5 || op == 6) && *value != "")
}

// Duration accepts a simple Zabbix interval or an unresolved user macro.
// Leave macro expansion and policy checks to the server.
func validCEPDuration(value string) bool {
	if strings.HasPrefix(value, "{$") && strings.HasSuffix(value, "}") {
		return true
	}
	if value == "" {
		return false
	}
	unit := 1
	switch value[len(value)-1] {
	case 's':
		value = value[:len(value)-1]
	case 'm':
		unit = 60
	case 'h':
		unit = 3600
	case 'd':
		unit = 86400
	case 'w':
		unit = 7 * 86400
	}
	if unit != 1 {
		value = value[:len(value)-1]
	}
	seconds, err := strconv.ParseUint(value, 10, 32)
	return err == nil && seconds > 0 && seconds <= uint64(31536000/unit)
}

func (w CEPWindowInput) validGrouping(create bool) bool {
	if !cepFlag(w.GroupByTags) || !cepFlag(w.GroupByHostGroup) || !cepFlag(w.GroupByHost) {
		return false
	}
	if w.GroupByTags == nil && !create {
		return true
	}
	if w.GroupByTags == nil || *w.GroupByTags == 0 {
		return len(w.Tags) == 0
	}
	return len(w.Tags) > 0 || (!create && w.Tags == nil)
}

func checkCEPWindow(kind *CEPWindowType, w *CEPWindowInput, create bool) error {
	if kind != nil && !kind.Valid() {
		return ValidationError("unknown CEP window type")
	}
	if w == nil {
		if create && kind != nil && (*kind == CEPWindowTypeCauseSymptom || *kind == CEPWindowTypePatternMatch) {
			return ValidationError("CEP window is required")
		}
		return nil
	}
	if !w.validGrouping(create) {
		return ValidationError("invalid CEP grouping or tag list")
	}
	if w.Capacity != nil && (*w.Capacity < 0 || *w.Capacity > math.MaxInt32) || w.Duration != nil && !validCEPDuration(*w.Duration) {
		return ValidationError("invalid CEP window capacity or duration")
	}
	if kind != nil {
		if create && *kind == CEPWindowTypePatternMatch && !cepText(w.Script) {
			return ValidationError("pattern matching requires a CEP script")
		}
		if *kind != CEPWindowTypePatternMatch && cepText(w.Script) || *kind != CEPWindowTypeCauseSymptom && cepText(w.EventCountTag) {
			return ValidationError("CEP fields do not match the window type")
		}
	}
	return nil
}

func checkCEPOperations(kind *CEPWindowType, ops []CEPOperationInput, create bool) error {
	if !create && ops == nil {
		return nil
	}
	if kind != nil && *kind != CEPWindowTypeCauseSymptom && len(ops) == 0 {
		return ValidationError("CEP rule requires operations")
	}
	seen := make(map[int]bool, len(ops))
	matched := false
	for _, op := range ops {
		if op.SortOrder == nil || *op.SortOrder < 0 || *op.SortOrder > math.MaxInt32 || seen[*op.SortOrder] {
			return ValidationError("missing, invalid or duplicate CEP operation sort order")
		}
		seen[*op.SortOrder] = true
		if op.ExecuteWhen == nil || !op.ExecuteWhen.Valid() || op.Type == nil || !op.Type.Valid() {
			return ValidationError("invalid CEP operation or stage")
		}
		stage := *op.ExecuteWhen
		if kind != nil && (*kind == CEPWindowTypeNone && stage != CEPWhenEventOccurred || *kind != CEPWindowTypePatternMatch && stage == CEPWhenPatternMatched) {
			return ValidationError("CEP operation does not match the window type")
		}
		matched = matched || stage == CEPWhenPatternMatched
		if !op.validEffect() || !op.validScope() {
			return ValidationError("invalid CEP operation payload or scope")
		}
		if err := checkCEPOperationFilter(op.Filter); err != nil {
			return err
		}
		if err := checkCEPOperationFilter(op.ScopeFilter); err != nil {
			return err
		}
	}
	if kind != nil && *kind == CEPWindowTypePatternMatch && !matched {
		return ValidationError("a CEP pattern rule requires an operation on match")
	}
	return nil
}

func (p CEPOperationInput) validScope() bool {
	if p.Scope == nil {
		return true
	}
	switch *p.ExecuteWhen {
	case CEPWhenEventOccurred:
		return *p.Scope == 0
	case CEPWhenWindowClosed, CEPWhenPatternMatched:
		return *p.Scope == 2
	case CEPWhenEventAdded, CEPWhenEventEvicted, CEPWhenEventClosed:
		return *p.Scope >= 0 && *p.Scope <= 2
	}
	return false
}

func (p CEPOperationInput) validEffect() bool {
	when := *p.ExecuteWhen
	switch *p.Type {
	case CEPEffectTypeSetName:
		return cepText(p.EventName)
	case CEPEffectTypeSetSeverity:
		return p.Severity != nil && p.Severity.Valid()
	case CEPEffectTypeSuppress:
		return cepText(p.SuppressDuration)
	case CEPEffectTypeAddTag, CEPEffectTypeSetTag, CEPEffectTypeSetTagValue:
		return cepText(p.Tag) && p.TagValue != nil
	case CEPEffectTypeRenameTag:
		return cepText(p.Tag) && cepText(p.NewTag)
	case CEPEffectTypeIncreaseTagValue, CEPEffectTypeDecreaseTagValue, CEPEffectTypeRemoveTag:
		return cepText(p.Tag)
	case CEPEffectTypeCloseEvent:
		return when != CEPWhenEventClosed
	case CEPEffectTypeDiscard:
		return when == CEPWhenEventOccurred || when == CEPWhenPatternMatched
	case CEPEffectTypeCloseWindow:
		return when != CEPWhenEventOccurred && when != CEPWhenWindowClosed
	case CEPEffectTypeCloneFirst, CEPEffectTypeCloneLast:
		return when != CEPWhenEventOccurred && when != CEPWhenEventAdded
	case CEPEffectTypeIncreaseSeverity, CEPEffectTypeDecreaseSeverity, CEPEffectTypeUnsuppress:
		return true
	case CEPEffectTypeUnset:
		return false
	}
	return false
}

func checkCEPOperationFilter(f *CEPOperationFilterInput) error {
	if f == nil {
		return nil
	}
	if f.EvalType == nil || f.Conditions == nil {
		return ValidationError("CEP operation filters require evaluation and conditions")
	}
	if err := validateEventFormula(*f.EvalType, f.Formula); err != nil {
		return err
	}
	for _, c := range f.Conditions {
		if c.Type == nil || c.Operator == nil || (*f.EvalType == 3) != cepText(c.FormulaID) {
			return ValidationError("incomplete CEP operation condition")
		}
		op := *c.Operator
		switch *c.Type {
		case 25:
			if op < 0 || op > 3 || !cepText(c.Tag) {
				return ValidationError("invalid CEP operation tag")
			}
		case 26:
			if !validCEPTagComparison(op, c.Tag, c.TagValue) {
				return ValidationError("invalid CEP operation tag value")
			}
		default:
			if *c.Type < 30 || *c.Type > 35 || (op != 10 && op != 11) {
				return ValidationError("invalid CEP operation condition")
			}
		}
	}
	return nil
}
