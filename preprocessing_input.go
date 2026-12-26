package zabbix

import (
	"encoding/json"
	"strings"
)

// PreprocessingType selects a complete transformation on a collected value.
type PreprocessingType int

// Zabbix preprocessing options. Low-level discovery supports a subset.
const (
	PreprocessingTypeUnset PreprocessingType = iota
	PreprocessingTypeMultiplier
	PreprocessingTypeRightTrim
	PreprocessingTypeLeftTrim
	PreprocessingTypeTrim
	PreprocessingTypeRegexp
	PreprocessingTypeBooleanToDecimal
	PreprocessingTypeOctalToDecimal
	PreprocessingTypeHexToDecimal
	PreprocessingTypeChange
	PreprocessingTypeChangePerSecond
	PreprocessingTypeXPath
	PreprocessingTypeJSONPath
	PreprocessingTypeRange
	PreprocessingTypeMatches
	PreprocessingTypeNotMatches
	PreprocessingTypeJSONError
	PreprocessingTypeXMLError
	PreprocessingTypeRegexpError
	PreprocessingTypeDiscardUnchanged
	PreprocessingTypeHeartbeat
	PreprocessingTypeJavaScript
	PreprocessingTypePrometheusPattern
	PreprocessingTypePrometheusToJSON
	PreprocessingTypeCSVToJSON
	PreprocessingTypeReplace
	PreprocessingTypeCheckUnsupported
	PreprocessingTypeXMLToJSON
	PreprocessingTypeSNMPWalkValue
	PreprocessingTypeSNMPWalkToJSON
	PreprocessingTypeSNMPGetValue
)

// Valid reports whether t is a supported item preprocessing option.
func (t PreprocessingType) Valid() bool {
	return t >= PreprocessingTypeMultiplier && t <= PreprocessingTypeSNMPGetValue
}

// ValidForDiscovery reports whether t applies to LLD rules and their prototypes.
func (t PreprocessingType) ValidForDiscovery() bool {
	return t == PreprocessingTypeRegexp || t == PreprocessingTypeXPath || t == PreprocessingTypeJSONPath ||
		t >= PreprocessingTypeMatches && t <= PreprocessingTypeXMLError ||
		t == PreprocessingTypeHeartbeat || t == PreprocessingTypeJavaScript ||
		t >= PreprocessingTypePrometheusToJSON && t <= PreprocessingTypeReplace ||
		t >= PreprocessingTypeXMLToJSON && t <= PreprocessingTypeSNMPGetValue
}

// PreprocessingFailureInput specifies what to do when a step fails.
// The zero value omits the handler for steps that do not support one.
type PreprocessingFailureInput struct {
	action *int
	value  *string
}

// PreprocessingServerError requests the server's default error message.
func PreprocessingServerError() PreprocessingFailureInput {
	return PreprocessingFailureInput{action: new(0)}
}

// PreprocessingDiscard drops a value when the step fails.
func PreprocessingDiscard() PreprocessingFailureInput {
	return PreprocessingFailureInput{action: new(1)}
}

// PreprocessingFallback substitutes value on failure, including an empty string.
func PreprocessingFallback(value string) PreprocessingFailureInput {
	return PreprocessingFailureInput{action: new(2), value: &value}
}

// PreprocessingError requests a custom, nonempty failure message.
func PreprocessingError(message string) PreprocessingFailureInput {
	return PreprocessingFailureInput{action: new(3), value: &message}
}

// ItemPreprocessingInput replaces one complete item preprocessing step.
// Params contains the ordered, newline-separated Zabbix parameters.
type ItemPreprocessingInput struct {
	Type      PreprocessingType         `json:"type"`
	Params    *string                   `json:"params,omitempty"`
	OnFailure PreprocessingFailureInput `json:"-"`
}

// MarshalJSON couples the handler discriminator to its optional replacement.
func (p ItemPreprocessingInput) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type               PreprocessingType `json:"type"`
		Params             *string           `json:"params,omitempty"`
		ErrorHandler       *int              `json:"error_handler,omitempty"`
		ErrorHandlerParams *string           `json:"error_handler_params,omitempty"`
	}{p.Type, p.Params, p.OnFailure.action, p.OnFailure.value})
}

func (p ItemPreprocessingInput) validate() error {
	if !p.Type.Valid() {
		return ValidationError("unknown preprocessing type")
	}
	if err := p.validateParams(); err != nil {
		return err
	}
	// A supplied list replaces every step, so a required handler cannot be inherited.
	needsHandler := !(p.Type >= PreprocessingTypeRightTrim && p.Type <= PreprocessingTypeTrim ||
		p.Type >= PreprocessingTypeDiscardUnchanged && p.Type <= PreprocessingTypeJavaScript ||
		p.Type == PreprocessingTypeReplace)
	action := p.OnFailure.action
	if needsHandler != (action != nil) {
		return ValidationError("missing or inapplicable preprocessing error handler")
	}
	if action == nil {
		return nil
	}
	if *action < 0 || *action > 3 || p.Type == PreprocessingTypeCheckUnsupported && *action == 0 {
		return ValidationError("invalid preprocessing error handler")
	}
	if *action >= 2 && (p.OnFailure.value == nil || *action == 3 && *p.OnFailure.value == "") {
		return ValidationError("missing preprocessing fallback value or error message")
	}
	return nil
}

func (p ItemPreprocessingInput) validateParams() error {
	if p.Type >= PreprocessingTypeBooleanToDecimal && p.Type <= PreprocessingTypeChangePerSecond ||
		p.Type == PreprocessingTypeDiscardUnchanged || p.Type == PreprocessingTypeXMLToJSON {
		if p.Params != nil && *p.Params != "" {
			return ValidationError("this preprocessing step does not accept parameters")
		}
		return nil
	}
	if p.Params == nil {
		return ValidationError("preprocessing parameters are required")
	}
	params := *p.Params
	// Preserve macros and script source. Only validate the documented argument
	// boundaries and discriminators, leaving expression parsing to Zabbix.
	if p.Type == PreprocessingTypeCheckUnsupported && params != "-1" {
		scope, pattern, ok := strings.Cut(params, "\n")
		if !ok || pattern == "" || scope != "0" && scope != "1" {
			return ValidationError("invalid unsupported-value match scope or pattern")
		}
	}
	if (p.Type == PreprocessingTypeReplace || p.Type == PreprocessingTypeRegexp || p.Type == PreprocessingTypeRegexpError ||
		p.Type == PreprocessingTypeRange || p.Type == PreprocessingTypeSNMPWalkValue) && !strings.Contains(params, "\n") {
		return ValidationError("this preprocessing step requires two parameters")
	}
	if (p.Type == PreprocessingTypeCSVToJSON || p.Type == PreprocessingTypePrometheusPattern || p.Type == PreprocessingTypeSNMPWalkToJSON) && strings.Count(params, "\n") < 2 {
		return ValidationError("this preprocessing step requires at least three parameters")
	}
	return nil
}

// DiscoveryPreprocessingInput is a complete preprocessing step for an LLD rule
// or rule prototype. Item-only transformations are rejected before the request.
type DiscoveryPreprocessingInput ItemPreprocessingInput

// MarshalJSON preserves the same handler and parameter wire form as items.
func (p DiscoveryPreprocessingInput) MarshalJSON() ([]byte, error) {
	return ItemPreprocessingInput(p).MarshalJSON()
}

func (p DiscoveryPreprocessingInput) validate() error {
	if !p.Type.ValidForDiscovery() {
		return ValidationError("preprocessing type is unsupported for low-level discovery")
	}
	return ItemPreprocessingInput(p).validate()
}
