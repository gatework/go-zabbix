package zabbix

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// Check the exact encoding sent to Zabbix. This keeps explicit empty lists,
// false, zero and null distinct from omission, including dynamic selectors.
var addedFields = map[string][]string{
	"event":                  {"cep_ruleid", "flags"},
	"problem":                {"cep_ruleid", "flags"},
	"item":                   {"query", "time_shift", "lookback_limit", "granularity"},
	"itemprototype":          {"query", "time_shift", "lookback_limit", "granularity"},
	"discoveryrule":          {"query", "time_shift", "lookback_limit", "granularity"},
	"discoveryruleprototype": {"query", "time_shift", "lookback_limit", "granularity"},
	"proxy":                  {"timeout_telemetry_query", "apm"},
	"regexp":                 {"description"},
	"user":                   {"default_maintenance_period"},
	"userdirectory":          {"idp_certificate", "idp_certificate_hash", "sp_certificate", "sp_certificate_hash", "sp_private_key", "sp_private_key_hash"},
	"settings":               {"timeout_telemetry_query", "apm_global_db", "device_link_timeout", "serverid"},
	"usergroup":              {"proxy_mode", "proxy_group_mode", "proxies", "proxy_groups", "apm_filters"},
	"maintenance":            {"triggers", "event_names"},
}

var addedArguments = map[string][]string{
	"history.get":                 {"maxValueSize"},
	"hostprototype.get":           {"selectInheritedTags"},
	"httptest.get":                {"inheritedTags", "selectInheritedTags"},
	"item.get":                    {"inheritedTags", "selectInheritedTags"},
	"itemprototype.get":           {"selectInheritedTags"},
	"maintenance.get":             {"triggerids", "selectTriggers", "selectEventNames"},
	"proxy.get":                   {"selectApm"},
	"role.get":                    {"current"},
	"template.get":                {"inheritedTags", "selectInheritedTags"},
	"trigger.get":                 {"maintenanceids", "inheritedTags", "selectInheritedTags"},
	"triggerprototype.get":        {"selectInheritedTags"},
	"usergroup.get":               {"proxy_groupids", "proxyids", "selectApmFilters", "selectProxies", "selectProxyGroups"},
	"configuration.import":        {"returnMissingObjects"},
	"configuration.importcompare": {"returnMissingObjects"},
}

func needsParameterCheck(v Version, method string) bool {
	if v == Version80 {
		return method == "history.get" || strings.HasPrefix(method, "apm")
	}
	ns, op, _ := strings.Cut(method, ".")
	switch op {
	case "get", "create", "update", "massadd", "massupdate", "replacehostinterfaces", "import", "importcompare", "export":
	default:
		return false
	}
	switch ns {
	case "dashboard", "templatedashboard", "host", "hostprototype", "hostinterface", "connector", "configuration", "event", "problem", "role", "mediatype", "action", "trigger":
		return true
	}
	for selector := range querySelectors[method] {
		if selectorTargets[selector] != "" {
			return true
		}
	}
	return addedArguments[method] != nil || addedFields[ns] != nil
}

func checkVersionedParams(v Version, method string, body []byte) error {
	var params any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&params); err != nil {
		return err
	}
	for _, obj := range paramObjects(params) {
		if strings.HasPrefix(method, "apm") {
			if obj["time_from"] == nil || obj["time_till"] == nil {
				return ValidationError("APM queries require time_from and time_till")
			}
		}
		if method == "history.get" && v == Version80 {
			if _, ok := obj["maxValueSize"]; ok && obj["history"] != json.Number("5") && obj["history"] != json.Number("6") {
				return ValidationError("maxValueSize requires binary or JSON history")
			}
		}
		if v == Version74 {
			if key := unsupportedField(method, obj); key != "" {
				return &CompatibilityError{Version: v, Method: method, Parameter: key, Err: ErrUnsupportedParameter}
			}
		}
	}
	return nil
}

func paramObjects(v any) []map[string]any {
	switch x := v.(type) {
	case map[string]any:
		return []map[string]any{x}
	case []any:
		result := make([]map[string]any, 0, len(x))
		for _, value := range x {
			if row, ok := value.(map[string]any); ok {
				result = append(result, row)
			}
		}
		return result
	}
	return nil
}

func selects(v any, k string) bool {
	switch v := v.(type) {
	case []any:
		for _, field := range v {
			if field == k {
				return true
			}
		}
	case map[string]any:
		_, ok := v[k]
		return ok
	}
	return false
}

func unsupportedField(method string, p map[string]any) string {
	ns, _, _ := strings.Cut(method, ".")
	for _, key := range addedArguments[method] {
		if _, ok := p[key]; ok {
			return key
		}
	}
	for _, key := range addedFields[ns] {
		if _, ok := p[key]; ok {
			return key
		}
		for _, field := range []string{"output", "filter", "search", "sortfield"} {
			if selects(p[field], key) {
				return field + "." + key
			}
		}
	}
	for key, value := range p {
		if !strings.HasPrefix(key, "select") {
			continue
		}
		for _, field := range addedFields[selectorTargets[key]] {
			if selects(value, field) {
				return key + "." + field
			}
		}
	}
	return unsupportedValue(ns, p)
}

var selectorTargets = map[string]string{
	"selectLastEvent": "event", "selectProblemEvents": "event",
	"selectItems": "item", "selectItemPrototypes": "itemprototype",
	"selectDiscoveryRule": "discoveryrule", "selectDiscoveryRules": "discoveryrule",
	"selectDiscoveryRulePrototype": "discoveryruleprototype", "selectDiscoveryRulePrototypes": "discoveryruleprototype",
	"selectProxies": "proxy", "selectUsers": "user", "selectUserGroups": "usergroup", "selectUsrgrps": "usergroup",
}

// filter accepts numeric values, decimal strings, or arrays of either.
func filterIncludes(v any, enum int) bool {
	switch value := v.(type) {
	case []any:
		for _, item := range value {
			if filterIncludes(item, enum) {
				return true
			}
		}
	case string:
		return value == strconv.Itoa(enum)
	case json.Number:
		return value.String() == strconv.Itoa(enum)
	}
	return false
}

func newTheme(value any) bool {
	if values, ok := value.([]any); ok {
		return slices.ContainsFunc(values, newTheme)
	}
	switch value {
	case "dark-blue-theme", "blue-classic-theme", "dark-classic-theme":
		return true
	}
	return false
}

func hasJSONValueType(value any) bool {
	switch v := value.(type) {
	case []any:
		return slices.ContainsFunc(v, hasJSONValueType)
	case json.Number:
		return hasJSONValueType(v.String())
	case string:
		mask, err := strconv.ParseUint(v, 10, 32)
		return err == nil && mask&ConnectorValueTypeJSON != 0
	}
	return false
}

func unsupportedValue(ns string, p map[string]any) string {
	switch ns {
	case "user":
		if filter, ok := p["filter"].(map[string]any); ok && newTheme(filter["theme"]) {
			return "filter.theme"
		}
		if newTheme(p["theme"]) {
			return "theme"
		}
	case "settings":
		if newTheme(p["default_theme"]) {
			return "default_theme"
		}
	case "history":
		if filterIncludes(p["history"], int(ItemValueTypeJSON)) {
			return "history"
		}
	case "item", "itemprototype", "discoveryrule", "discoveryruleprototype":
		return unsupportedItem(p)
	case "configuration":
		if selects(p["options"], "global_regexes") || selects(p["rules"], "global_regexes") {
			return "global_regexes"
		}
		if selects(p["rules"], "dashboards") {
			return "rules.dashboards"
		}
	case "host", "hostinterface", "hostprototype":
		return unsupportedInterfaceFields(p)
	case "role":
		return unsupportedRole(p)
	case "dashboard", "templatedashboard":
		return unsupportedWidget(p)
	case "event", "problem", "trigger", "action", "maintenance":
		return unsupportedEventField(ns, p)
	case "connector":
		if hasJSONValueType(p["item_value_type"]) {
			return "item_value_type"
		}
		if filter, ok := p["filter"].(map[string]any); ok && hasJSONValueType(filter["item_value_type"]) {
			return "filter.item_value_type"
		}
	case "mediatype":
		if filter, ok := p["filter"].(map[string]any); ok && filterIncludes(filter["type"], 5) {
			return "filter.type"
		}
		if p["type"] == json.Number("5") {
			return "type"
		}
	}
	return ""
}

func unsupportedItem(p map[string]any) string {
	filter, _ := p["filter"].(map[string]any)
	if filterIncludes(filter["value_type"], int(ItemValueTypeJSON)) {
		return "filter.value_type"
	}
	if filterIncludes(filter["type"], ItemTypeTelemetryQuery) {
		return "filter.type"
	}
	if filterIncludes(p["type"], ItemTypeTelemetryQuery) {
		return "type"
	}
	if filterIncludes(p["value_type"], int(ItemValueTypeJSON)) {
		return "value_type"
	}
	return ""
}

func unsupportedRole(p map[string]any) string {
	for _, key := range []string{"devices.access", "devices.actions", "devices.actions.default_access", "profile.redirect.enforce", "profile.redirect.url"} {
		if selects(p["rules"], key) || selects(p["selectRules"], key) {
			return "rules." + key
		}
	}
	rules, _ := p["rules"].(map[string]any)
	for _, entry := range paramObjects(rules["ui"]) {
		if entry["name"] == "administration.linked_devices" {
			return "rules.ui.name"
		}
	}
	for _, action := range paramObjects(rules["actions"]) {
		if action["name"] == "select_server_for_monitoring" {
			return "rules.actions.name"
		}
	}
	return ""
}

func unsupportedWidget(p map[string]any) string {
	for _, page := range paramObjects(p["pages"]) {
		for _, widget := range paramObjects(page["widgets"]) {
			if widget["type"] == "scatterplot" {
				return "pages.widgets.type"
			}
		}
	}
	return ""
}

func unsupportedEventField(ns string, p map[string]any) string {
	switch ns {
	case "event", "problem":
		for _, field := range []string{"maintenanceid", "details", "cep_ruleid"} {
			if selects(p["selectAcknowledges"], field) {
				return "selectAcknowledges." + field
			}
		}
		if selects(p["selectSuppressionData"], "cep_ruleid") {
			return "selectSuppressionData.cep_ruleid"
		}
	case "trigger":
		if selects(p["selectTags"], "automatic") {
			return "selectTags.automatic"
		}
	case "maintenance":
		for _, tag := range paramObjects(p["tags"]) {
			if tag["operator"] == json.Number("1") || tag["operator"] == json.Number("3") {
				return "tags.operator"
			}
		}
	case "action":
		filter, _ := p["filter"].(map[string]any)
		for _, cond := range paramObjects(filter["conditions"]) {
			if cond["conditiontype"] == json.Number("29") {
				return "filter.conditions.conditiontype"
			}
		}
	}
	return ""
}

// Keep preflight for verified replacements consistent with ordinary writes.
func unsupportedSNMP(retries bool, maxRepetitions string) string {
	switch {
	case retries:
		return "details.retries"
	case strings.Contains(maxRepetitions, "{"):
		return "details.max_repetitions"
	}
	return ""
}

func unsupportedInterfaceFields(p map[string]any) string {
	for _, iface := range append(paramObjects(p["interfaces"]), p) {
		details, _ := iface["details"].(map[string]any)
		maxRepetitions, _ := details["max_repetitions"].(string)
		if field := unsupportedSNMP(selects(iface["details"], "retries"), maxRepetitions); field != "" {
			return field
		}
	}
	return ""
}
