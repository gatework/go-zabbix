package zabbix

import (
	"context"
	"encoding/json"
	"errors"
)

// ScriptAPI wraps the "script" API namespace.
type ScriptAPI struct{ client *Client }

// Script returns the script service.
func (c *Client) Script() ScriptAPI { return ScriptAPI{c} }

// Script object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/object
type Script struct {
	Actions []Action `json:"actions,omitzero"`

	ScriptID                 string `json:"scriptid,omitempty"`
	Name                     string `json:"name,omitempty"`
	Command                  string `json:"command,omitempty"`
	HostAccess               string `json:"host_access,omitempty"`
	UsrGrpID                 string `json:"usrgrpid,omitempty"`
	GroupID                  string `json:"groupid,omitempty"`
	Description              string `json:"description,omitempty"`
	Confirmation             string `json:"confirmation,omitempty"`
	Type                     string `json:"type,omitempty"`
	ExecuteOn                string `json:"execute_on,omitempty"`
	Timeout                  string `json:"timeout,omitempty"`
	Scope                    string `json:"scope,omitempty"`
	Port                     string `json:"port,omitempty"`
	AuthType                 string `json:"authtype,omitempty"`
	Username                 string `json:"username,omitempty"`
	Password                 string `json:"password,omitempty"`
	PublicKey                string `json:"publickey,omitempty"`
	PrivateKey               string `json:"privatekey,omitempty"`
	MenuPath                 string `json:"menu_path,omitempty"`
	URL                      string `json:"url,omitempty"`
	NewWindow                string `json:"new_window,omitempty"`
	ManualInput              string `json:"manualinput,omitempty"`
	ManualInputPrompt        string `json:"manualinput_prompt,omitempty"`
	ManualInputValidator     string `json:"manualinput_validator,omitempty"`
	ManualInputValidatorType string `json:"manualinput_validator_type,omitempty"`
	ManualInputDefaultValue  string `json:"manualinput_default_value,omitempty"`

	Parameters []ScriptParameter `json:"parameters,omitempty"`
	Hosts      []Host            `json:"hosts,omitempty"`
	HostGroups []HostGroup       `json:"hostgroups,omitempty"`
}

// ScriptParameter is a user-defined parameter passed to a script.
type ScriptParameter struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

// ScriptGetParams are the parameters for script.get.
// ScriptGetParams queries the list form of script.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type ScriptGetParams struct {
	SelectActions any `json:"selectActions,omitempty"`

	Output                 any            `json:"output,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	SortField              []string       `json:"sortfield,omitzero"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	ScriptIDs              []string       `json:"scriptids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	GroupIDs               []string       `json:"groupids,omitzero"`
	UsrGrpIDs              []string       `json:"usrgrpids,omitzero"`
	SelectHosts            any            `json:"selectHosts,omitempty"`
	SelectHostGroups       any            `json:"selectHostGroups,omitempty"`
}

// Get retrieves scripts matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/get
func (s ScriptAPI) Get(ctx context.Context, params ScriptGetParams) ([]Script, error) {
	return getList[Script](ctx, s.client, "script.get", params)
}

// ScriptCountParams contains the filters for script.get counts.
type ScriptCountParams struct {
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	ScriptIDs              []string       `json:"scriptids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	GroupIDs               []string       `json:"groupids,omitzero"`
	UsrGrpIDs              []string       `json:"usrgrpids,omitzero"`
}

// Count returns the number of objects matching params.
func (s ScriptAPI) Count(ctx context.Context, params ScriptCountParams) (uint64, error) {
	return getCount(ctx, s.client, "script.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s ScriptAPI) GetMap(ctx context.Context, params ScriptGetParams) (map[string]Script, error) {
	return getMap[Script](ctx, s.client, "script.get", params)
}

// Create creates scripts and returns the new script ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/create
func (s ScriptAPI) Create(ctx context.Context, items ...ScriptCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "script.create", "scriptids", items)
}

// Update updates scripts and returns the affected script ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/update
func (s ScriptAPI) Update(ctx context.Context, items ...ScriptUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "script.update", "scriptids", items)
}

// Delete deletes scripts by id and returns the deleted script ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/delete
func (s ScriptAPI) Delete(ctx context.Context, ids ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "script.delete", "scriptids", ids)
}

// ScriptExecuteParams are the parameters for script.execute.
type ScriptExecuteParams struct {
	ScriptID    string  `json:"scriptid"`
	HostID      string  `json:"hostid,omitempty"`
	EventID     string  `json:"eventid,omitempty"`
	ManualInput *string `json:"manualinput,omitempty"`
}

// ScriptExecuteResult is the result of script.execute.
type ScriptExecuteResult struct {
	Response string          `json:"response,omitempty"`
	Value    string          `json:"value,omitempty"`
	Debug    json.RawMessage `json:"debug,omitempty"`
}

// Execute runs a script on a host or event and returns its result.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/execute
func (s ScriptAPI) Execute(ctx context.Context, params ScriptExecuteParams) (*ScriptExecuteResult, error) {
	if !positiveDecimalID(params.ScriptID) || (params.EventID == "") == (params.HostID == "") ||
		(params.EventID != "" && !positiveDecimalID(params.EventID)) || (params.HostID != "" && !positiveDecimalID(params.HostID)) {
		return nil, requestError("script.execute", ErrorKindInvalidParams, ValidationError("script execution requires a script id and exactly one host or event id"))
	}
	// CScript::execute always returns response=success and a string value. An
	// empty output is valid, so pointers distinguish it from a missing field.
	var out struct {
		Response *string         `json:"response"`
		Value    *string         `json:"value"`
		Debug    json.RawMessage `json:"debug"`
	}
	if err := s.client.call(ctx, "script.execute", params, &out); err != nil {
		return nil, err
	}
	if out.Response == nil || *out.Response != "success" || out.Value == nil {
		return nil, requestError("script.execute", ErrorKindProtocol, errors.New("script result requires success response and string value"))
	}
	return &ScriptExecuteResult{Response: *out.Response, Value: *out.Value, Debug: out.Debug}, nil
}

// ScriptHostParams identifies a host and optional script/manual input to resolve.
type ScriptHostParams struct {
	HostID      string  `json:"hostid"`
	ScriptID    string  `json:"scriptid,omitempty"`
	ManualInput *string `json:"manualinput,omitempty"`
}

// ScriptEventParams identifies an event and optional script/manual input to resolve.
type ScriptEventParams struct {
	EventID     string  `json:"eventid"`
	ScriptID    string  `json:"scriptid,omitempty"`
	ManualInput *string `json:"manualinput,omitempty"`
}

// GetScriptsByHosts returns available scripts keyed by the requested host IDs.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/getscriptsbyhosts
func (s ScriptAPI) GetScriptsByHosts(ctx context.Context, params []ScriptHostParams) (map[string][]Script, error) {
	if params == nil {
		params = []ScriptHostParams{}
	}
	return lookupScripts(ctx, s.client, "script.getscriptsbyhosts", params, func(p ScriptHostParams) (string, string) { return p.HostID, p.ScriptID })
}

// GetScriptsByEvents returns available scripts keyed by the requested event IDs.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/getscriptsbyevents
func (s ScriptAPI) GetScriptsByEvents(ctx context.Context, params []ScriptEventParams) (map[string][]Script, error) {
	if params == nil {
		params = []ScriptEventParams{}
	}
	return lookupScripts(ctx, s.client, "script.getscriptsbyevents", params, func(p ScriptEventParams) (string, string) { return p.EventID, p.ScriptID })
}

// Zabbix creates one group per requested identity, including groups with
// no visible scripts. Match decimal identities without changing returned keys.
func lookupScripts[T any](ctx context.Context, client *Client, method string, params []T, identity func(T) (string, string)) (map[string][]Script, error) {
	expected := make(map[string]string, len(params))
	for _, param := range params {
		id, filter := identity(param)
		if !positiveDecimalID(id) || (filter != "" && !positiveDecimalID(filter)) {
			return nil, requestError(method, ErrorKindInvalidParams, ValidationError("script lookup requires decimal ids"))
		}
		key := canonicalID(id)
		if _, exists := expected[key]; exists {
			return nil, requestError(method, ErrorKindInvalidParams, ValidationError("duplicate script lookup identity"))
		}
		expected[key] = canonicalID(filter)
	}
	var raw json.RawMessage
	if err := client.call(ctx, method, params, &raw); err != nil {
		return nil, err
	}
	groups, err := decodeObjectGroups[Script](raw)
	if err != nil {
		return nil, requestError(method, ErrorKindDecode, err)
	}
	for id, scripts := range groups {
		key := canonicalID(id)
		filter, ok := expected[key]
		if !ok || !validScriptGroup(scripts, filter) {
			return nil, requestError(method, ErrorKindProtocol, errors.New("unrequested script or group identity"))
		}
		delete(expected, key)
	}
	if len(expected) != 0 {
		return nil, requestError(method, ErrorKindProtocol, errors.New("missing script group"))
	}
	return groups, nil
}

func validScriptGroup(scripts []Script, filter string) bool {
	seen := make(map[string]struct{}, len(scripts))
	for _, script := range scripts {
		id := canonicalID(script.ScriptID)
		if !positiveDecimalID(script.ScriptID) || (filter != "" && id != filter) {
			return false
		}
		if _, exists := seen[id]; exists {
			return false
		}
		seen[id] = struct{}{}
	}
	return true
}
