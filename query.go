package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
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
	for field, raw := range fields {
		allowCount, selector := querySelectors[method][field]
		if field == "output" || selector {
			if err := validateSelection(raw, allowCount); err != nil {
				return queryPayload{}, requestError(method, ErrorKindInvalidParams, fmt.Errorf("%s: %w", field, err))
			}
		}
		if field == "limit" {
			var limit int64
			if err := json.Unmarshal(raw, &limit); err != nil || limit <= 0 || limit > 2147483647 {
				return queryPayload{}, requestError(method, ErrorKindInvalidParams, ValidationError("limit must be between 1 and 2147483647"))
			}
		}
	}
	return queryPayload{body: encoded, fields: fields}, nil
}

func validateQueryValues(params any) error {
	var minimum *Severity
	var history *ItemValueType
	switch p := params.(type) {
	case UserGroupGetParams:
		if p.LimitSelects != 0 {
			return ValidationError("usergroup.get does not apply limitSelects")
		}
	case EventGetParams:
		return checkSeverities(p.Severities, p.TriggerSeverities)
	case EventCountParams:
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

func validateSelection(raw []byte, allowCount bool) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ValidationError("selection is empty")
	}
	if raw[0] == '"' {
		var selection string
		if err := json.Unmarshal(raw, &selection); err != nil {
			return err
		}
		if selection == "extend" || (allowCount && selection == "count") {
			return nil
		}
		return ValidationError("selection must be extend, an array of fields, or a supported count")
	}
	if raw[0] != '[' {
		return ValidationError("selection must be extend or an array of fields")
	}
	var fields []string
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if slices.Contains(fields, "") {
		return ValidationError("selected field must not be empty")
	}
	return nil
}

func getList[T any](ctx context.Context, client *Client, method string, params any) ([]T, error) {
	return getListWithDecoder(ctx, client, method, params, decodeObjectList[T])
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
		return nil, requestError(method, ErrorKindDecode, err)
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

func getMap[T any](ctx context.Context, client *Client, method string, params any) (map[string]T, error) {
	args, err := queryArguments(method, params)
	if err != nil {
		return nil, err
	}
	args.fields["preservekeys"] = json.RawMessage("true")
	var raw json.RawMessage
	if err := client.call(ctx, method, args.fields, &raw); err != nil {
		return nil, err
	}
	items, err := decodeObjectMap[T](raw)
	if err != nil {
		return nil, requestError(method, ErrorKindDecode, err)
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

func getSingleton[T any](ctx context.Context, client *Client, method string, output any) (*T, error) {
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

// querySelectors records the count capability of each exposed selector.
// Evidence and result fields are documented in docs/api-contracts.md.
var querySelectors = map[string]map[string]bool{
	"action.get": {
		"selectFilter":             false,
		"selectOperations":         false,
		"selectRecoveryOperations": false,
		"selectUpdateOperations":   false,
	},
	"alert.get": {
		"selectHosts":      false,
		"selectMediatypes": false,
		"selectUsers":      false,
	},
	"ceprule.get": {
		"selectFilter":     false,
		"selectOperations": false,
		"selectWindow":     false,
	},
	"connector.get": {
		"selectTags": true,
	},
	"correlation.get": {
		"selectFilter":     false,
		"selectOperations": false,
	},
	"dashboard.get": {
		"selectPages":      false,
		"selectUserGroups": false,
		"selectUsers":      false,
	},
	"dcheck.get": {
		"selectDRules": false,
	},
	"dhost.get": {
		"selectDRules":    false,
		"selectDServices": true,
	},
	"discoveryrule.get": {
		"selectDiscoveryData":           false,
		"selectDiscoveryRulePrototypes": true,
		"selectFilter":                  false,
		"selectGraphs":                  true,
		"selectHostPrototypes":          true,
		"selectHosts":                   false,
		"selectItems":                   true,
		"selectLLDMacroPaths":           false,
		"selectOverrides":               false,
		"selectPreprocessing":           false,
		"selectTriggers":                true,
	},
	"discoveryruleprototype.get": {
		"selectDiscoveryRule":           false,
		"selectDiscoveryRulePrototype":  false,
		"selectDiscoveryRulePrototypes": true,
		"selectFilter":                  false,
		"selectGraphs":                  true,
		"selectHostPrototypes":          true,
		"selectHosts":                   false,
		"selectItems":                   true,
		"selectLLDMacroPaths":           false,
		"selectOverrides":               false,
		"selectPreprocessing":           false,
		"selectTriggers":                true,
	},
	"drule.get": {
		"selectDChecks": true,
		"selectDHosts":  true,
	},
	"dservice.get": {
		"selectDHosts": false,
		"selectDRules": false,
		"selectHosts":  true,
	},
	"event.get": {
		"selectAcknowledges":    true,
		"selectAlerts":          false,
		"selectHosts":           false,
		"selectRelatedObject":   false,
		"selectSuppressionData": false,
		"selectTags":            false,
	},
	"graph.get": {
		"selectDiscoveryData":  false,
		"selectDiscoveryRule":  false,
		"selectGraphDiscovery": false,
		"selectGraphItems":     false,
		"selectHostGroups":     false,
		"selectHosts":          false,
		"selectItems":          false,
		"selectTemplateGroups": false,
		"selectTemplates":      false,
	},
	"graphitem.get": {
		"selectGraphs": false,
	},
	"graphprototype.get": {
		"selectDiscoveryData":          false,
		"selectDiscoveryRule":          false,
		"selectDiscoveryRulePrototype": false,
		"selectGraphItems":             false,
		"selectHostGroups":             false,
		"selectHosts":                  false,
		"selectItems":                  false,
		"selectTemplateGroups":         false,
		"selectTemplates":              false,
	},
	"host.get": {
		"selectDashboards":      true,
		"selectDiscoveries":     true,
		"selectDiscoveryData":   false,
		"selectDiscoveryRule":   false,
		"selectDiscoveryRules":  true,
		"selectGraphs":          true,
		"selectHostDiscovery":   false,
		"selectHostGroups":      false,
		"selectHttpTests":       true,
		"selectInheritedTags":   false,
		"selectInterfaces":      true,
		"selectInventory":       false,
		"selectItems":           true,
		"selectMacros":          false,
		"selectParentTemplates": true,
		"selectTags":            false,
		"selectTriggers":        true,
		"selectValueMaps":       false,
	},
	"hostdashboard.get": {
		"selectPages": false,
	},
	"hostgroup.get": {
		"selectDiscoveryData":    false,
		"selectDiscoveryRules":   false,
		"selectGroupDiscoveries": false,
		"selectHostPrototypes":   false,
		"selectHosts":            true,
	},
	"hostinterface.get": {
		"selectHosts": false,
		"selectItems": true,
	},
	"hostprototype.get": {
		"selectDiscoveryData":          false,
		"selectDiscoveryRule":          false,
		"selectDiscoveryRulePrototype": false,
		"selectGroupLinks":             false,
		"selectGroupPrototypes":        false,
		"selectInheritedTags":          false,
		"selectInterfaces":             false,
		"selectMacros":                 false,
		"selectParentHost":             false,
		"selectTags":                   false,
		"selectTemplates":              true,
	},
	"httptest.get": {
		"selectHosts":         false,
		"selectInheritedTags": false,
		"selectSteps":         true,
		"selectTags":          false,
	},
	"iconmap.get": {
		"selectMappings": false,
	},
	"item.get": {
		"selectDiscoveryData": false,
		"selectDiscoveryRule": false,
		"selectGraphs":        true,
		"selectHosts":         false,
		"selectInheritedTags": false,
		"selectInterfaces":    false,
		"selectItemDiscovery": false,
		"selectPreprocessing": false,
		"selectTags":          false,
		"selectTriggers":      true,
		"selectValueMap":      false,
	},
	"itemprototype.get": {
		"selectDiscoveryData":          false,
		"selectDiscoveryRule":          false,
		"selectDiscoveryRulePrototype": false,
		"selectGraphs":                 true,
		"selectHosts":                  false,
		"selectInheritedTags":          false,
		"selectPreprocessing":          false,
		"selectTags":                   false,
		"selectTriggers":               true,
		"selectValueMap":               false,
	},
	"maintenance.get": {
		"selectEventNames":  false,
		"selectHostGroups":  false,
		"selectHosts":       false,
		"selectTags":        false,
		"selectTimeperiods": false,
		"selectTriggers":    false,
	},
	"map.get": {
		"selectIconMap":    false,
		"selectLines":      false,
		"selectLinks":      false,
		"selectSelements":  false,
		"selectShapes":     false,
		"selectUrls":       false,
		"selectUserGroups": false,
		"selectUsers":      false,
	},
	"mediatype.get": {
		"selectActions":          false,
		"selectMessageTemplates": false,
		"selectUsers":            false,
	},
	"mfa.get": {
		"selectUsrgrps": true,
	},
	"problem.get": {
		"selectAcknowledges":    true,
		"selectSuppressionData": false,
		"selectTags":            false,
	},
	"proxy.get": {
		"selectApm":           false,
		"selectAssignedHosts": true,
		"selectHosts":         true,
		"selectProxyGroup":    false,
	},
	"proxygroup.get": {
		"selectProxies": true,
	},
	"regexp.get": {
		"selectExpressions": false,
	},
	"report.get": {
		"selectUserGroups": false,
		"selectUsers":      false,
	},
	"role.get": {
		"selectRules": false,
		"selectUsers": false,
	},
	"script.get": {
		"selectActions":    false,
		"selectHostGroups": false,
		"selectHosts":      false,
	},
	"service.get": {
		"selectChildren":      true,
		"selectParents":       true,
		"selectProblemEvents": true,
		"selectProblemTags":   true,
		"selectStatusRules":   true,
		"selectTags":          true,
	},
	"sla.get": {
		"selectExcludedDowntimes": true,
		"selectSchedule":          true,
		"selectServiceTags":       true,
	},
	"template.get": {
		"selectDashboards":      true,
		"selectDiscoveries":     true,
		"selectDiscoveryRules":  true,
		"selectGraphs":          true,
		"selectHosts":           true,
		"selectHttpTests":       true,
		"selectInheritedTags":   false,
		"selectItems":           true,
		"selectMacros":          false,
		"selectParentTemplates": true,
		"selectTags":            false,
		"selectTemplateGroups":  false,
		"selectTemplates":       true,
		"selectTriggers":        true,
		"selectValueMaps":       false,
	},
	"templatedashboard.get": {
		"selectPages": false,
	},
	"templategroup.get": {
		"selectTemplates": true,
	},
	"trigger.get": {
		"selectDependencies":     false,
		"selectDiscoveryData":    false,
		"selectDiscoveryRule":    false,
		"selectFunctions":        false,
		"selectHostGroups":       false,
		"selectHosts":            false,
		"selectInheritedTags":    false,
		"selectItems":            false,
		"selectLastEvent":        false,
		"selectTags":             false,
		"selectTemplateGroups":   false,
		"selectTriggerDiscovery": false,
	},
	"triggerprototype.get": {
		"selectDependencies":           false,
		"selectDiscoveryData":          false,
		"selectDiscoveryRule":          false,
		"selectDiscoveryRulePrototype": false,
		"selectFunctions":              false,
		"selectHostGroups":             false,
		"selectHosts":                  false,
		"selectInheritedTags":          false,
		"selectItems":                  false,
		"selectTags":                   false,
		"selectTemplateGroups":         false,
	},
	"user.get": {
		"selectMedias":     false,
		"selectMediatypes": false,
		"selectRole":       false,
		"selectUsrgrps":    false,
	},
	"userdirectory.get": {
		"selectProvisionGroups": false,
		"selectProvisionMedia":  false,
		"selectUsrgrps":         true,
	},
	"usergroup.get": {
		"selectApmFilters":          false,
		"selectHostGroupRights":     false,
		"selectProxies":             false,
		"selectProxyGroups":         false,
		"selectTagFilters":          false,
		"selectTemplateGroupRights": false,
		"selectUsers":               false,
	},
	"usermacro.get": {
		"selectHostGroups":     false,
		"selectHosts":          false,
		"selectTemplateGroups": false,
		"selectTemplates":      false,
	},
	"valuemap.get": {
		"selectMappings": true,
	},
}
