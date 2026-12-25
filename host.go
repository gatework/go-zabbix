package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
)

// HostAPI wraps the "host" API namespace.
type HostAPI struct{ client *Client }

// Host returns the host service.
func (c *Client) Host() HostAPI { return HostAPI{c} }

// Host object (Zabbix 7.x).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object
type Host struct {
	AssignedProxyID string                        `json:"assigned_proxyid,omitempty"`
	DiscoveryData   SelectedObject[DiscoveryData] `json:"discoveryData,omitzero"`
	DiscoveryRule   SelectedObject[DiscoveryRule] `json:"discoveryRule,omitzero"`
	DiscoveryRules  Relation[DiscoveryRule]       `json:"discoveryRules,omitzero"`
	Graphs          Relation[Graph]               `json:"graphs,omitzero"`
	HTTPTests       Relation[HTTPTest]            `json:"httpTests,omitzero"`
	Dashboards      Relation[HostDashboard]       `json:"dashboards,omitzero"`
	InheritedTags   []InheritedTag                `json:"inheritedTags,omitzero"`
	ValueMaps       []ValueMap                    `json:"valuemaps,omitzero"`
	Discoveries     Relation[DiscoveryRule]       `json:"discoveries,omitzero"`
	HostDiscovery   SelectedObject[DiscoveryData] `json:"hostDiscovery,omitzero"`

	HostID            string `json:"hostid,omitempty"`
	Host              string `json:"host,omitempty"`
	Name              string `json:"name,omitempty"`
	Description       string `json:"description,omitempty"`
	Status            string `json:"status,omitempty"`
	Flags             string `json:"flags,omitempty"`
	InventoryMode     string `json:"inventory_mode,omitempty"`
	MonitoredBy       string `json:"monitored_by,omitempty"` // 0 server, 1 proxy, 2 proxy group (7.0+)
	ProxyID           string `json:"proxyid,omitempty"`
	ProxyGroupID      string `json:"proxy_groupid,omitempty"`
	MaintenanceStatus string `json:"maintenance_status,omitempty"`
	MaintenanceID     string `json:"maintenanceid,omitempty"`
	MaintenanceType   string `json:"maintenance_type,omitempty"`
	MaintenanceFrom   string `json:"maintenance_from,omitempty"`
	ActiveAvailable   string `json:"active_available,omitempty"`
	TLSConnect        string `json:"tls_connect,omitempty"`
	TLSAccept         string `json:"tls_accept,omitempty"`
	TLSIssuer         string `json:"tls_issuer,omitempty"`
	TLSSubject        string `json:"tls_subject,omitempty"`
	IPMIAuthType      string `json:"ipmi_authtype,omitempty"`
	IPMIPrivilege     string `json:"ipmi_privilege,omitempty"`
	IPMIUsername      string `json:"ipmi_username,omitempty"`
	IPMIPassword      string `json:"ipmi_password,omitempty"`

	// Related objects are populated by the corresponding selectors.
	Interfaces Relation[HostInterface] `json:"interfaces,omitzero"`
	Tags       []Tag                   `json:"tags,omitempty"`
	Macros     []UserMacro             `json:"macros,omitempty"`

	// Populated by selectHostGroups and selectParentTemplates.
	HostGroups      []HostGroup        `json:"hostgroups,omitempty"`
	ParentTemplates Relation[Template] `json:"parentTemplates,omitzero"`
	Items           Relation[Item]     `json:"items,omitzero"`
	Triggers        Relation[Trigger]  `json:"triggers,omitzero"`
	Inventory       HostInventory      `json:"inventory,omitzero"`
}

// HostInterface object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type HostInterface struct {
	DisableUntil string `json:"disable_until,omitempty"`
	Error        string `json:"error,omitempty"`
	ErrorsFrom   string `json:"errors_from,omitempty"`

	InterfaceID string           `json:"interfaceid,omitempty"`
	HostID      string           `json:"hostid,omitempty"`
	Main        string           `json:"main,omitempty"`
	Type        string           `json:"type,omitempty"`
	UseIP       string           `json:"useip,omitempty"`
	IP          string           `json:"ip,omitempty"`
	DNS         string           `json:"dns,omitempty"`
	Port        string           `json:"port,omitempty"`
	Available   string           `json:"available,omitempty"`
	Details     *InterfaceDetail `json:"details,omitempty"`
	Items       Relation[Item]   `json:"items,omitzero"`
	Hosts       []Host           `json:"hosts,omitempty"`
}

// UnmarshalJSON handles Zabbix returning the "details" field as an empty array
// ([]) for non-SNMP interfaces and as an object for SNMP interfaces. In the
// array case Details is left nil.
func (h *HostInterface) UnmarshalJSON(data []byte) error {
	type alias HostInterface
	var next alias
	aux := struct {
		*alias
		Details json.RawMessage `json:"details"`
	}{alias: &next}
	if raw := bytes.TrimSpace(data); len(raw) == 0 || raw[0] != '{' {
		return errors.New("host interface must be an object")
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	raw := bytes.TrimSpace(aux.Details)
	switch {
	case len(raw) == 0 || isEmptyArray(raw):
	case raw[0] == '{':
		var d InterfaceDetail
		if err := json.Unmarshal(raw, &d); err != nil {
			return err
		}
		next.Details = &d
	default:
		return errors.New("interface details must be an object or an empty array")
	}
	*h = HostInterface(next)
	return nil
}

// HostInventory contains the fields requested with selectInventory. A nil map
// means inventory was not selected; an empty non-nil map is an empty result.
type HostInventory map[string]string

// UnmarshalJSON accepts the inventory object or the empty array used by disabled inventory.
func (h *HostInventory) UnmarshalJSON(data []byte) error {
	return unmarshalStringMap(data, h)
}

func unmarshalStringMap[M ~map[string]string](data []byte, h *M) error {
	raw := bytes.TrimSpace(data)
	next := make(M)
	if isEmptyArray(raw) {
		*h = next
		return nil
	}
	if len(raw) == 0 || raw[0] != '{' {
		return errors.New("expected an object or an empty array")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	for key, value := range fields {
		if raw := bytes.TrimSpace(value); len(raw) == 0 || raw[0] != '"' {
			return errors.New("object values must be strings")
		}
		var text string
		if err := json.Unmarshal(value, &text); err != nil {
			return err
		}
		next[key] = text
	}
	*h = next
	return nil
}

// InterfaceDetail holds SNMP-specific interface settings.
type InterfaceDetail struct {
	Retries string `json:"retries,omitempty"`

	Version        string `json:"version,omitempty"`
	Bulk           string `json:"bulk,omitempty"`
	Community      string `json:"community,omitempty"`
	SecurityName   string `json:"securityname,omitempty"`
	SecurityLevel  string `json:"securitylevel,omitempty"`
	AuthPassphrase string `json:"authpassphrase,omitempty"`
	PrivPassphrase string `json:"privpassphrase,omitempty"`
	AuthProtocol   string `json:"authprotocol,omitempty"`
	PrivProtocol   string `json:"privprotocol,omitempty"`
	ContextName    string `json:"contextname,omitempty"`
	MaxRepetitions string `json:"max_repetitions,omitempty"`
}

// UserMacro is a user-defined macro on a host or template.
type UserMacro struct {
	Config    SelectedObject[MacroConfig] `json:"config,omitzero"`
	Automatic string                      `json:"automatic,omitempty"`

	Hostgroups     []HostGroup     `json:"hostgroups,omitzero"`
	Hosts          []Host          `json:"hosts,omitzero"`
	Templategroups []TemplateGroup `json:"templategroups,omitzero"`
	Templates      []Template      `json:"templates,omitzero"`

	HostMacroID string `json:"hostmacroid,omitempty"`
	Macro       string `json:"macro,omitempty"`
	Value       string `json:"value,omitempty"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
	HostID      string `json:"hostid,omitempty"`
}

// HostGetParams are the parameters for host.get.
// HostGetParams queries the list form of host.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type HostGetParams struct {
	DServiceIDs                   []string       `json:"dserviceids,omitzero"`
	GraphIDs                      []string       `json:"graphids,omitzero"`
	HTTPTestIDs                   []string       `json:"httptestids,omitzero"`
	InterfaceIDs                  []string       `json:"interfaceids,omitzero"`
	ProxyGroupIDs                 []string       `json:"proxy_groupids,omitzero"`
	TemplatedHosts                *bool          `json:"templated_hosts,omitempty"`
	WithItemPrototypes            *bool          `json:"with_item_prototypes,omitempty"`
	WithSimpleGraphItemPrototypes *bool          `json:"with_simple_graph_item_prototypes,omitempty"`
	WithGraphs                    *bool          `json:"with_graphs,omitempty"`
	WithGraphPrototypes           *bool          `json:"with_graph_prototypes,omitempty"`
	WithHttptests                 *bool          `json:"with_httptests,omitempty"`
	WithMonitoredHttptests        *bool          `json:"with_monitored_httptests,omitempty"`
	WithMonitoredItems            *bool          `json:"with_monitored_items,omitempty"`
	WithMonitoredTriggers         *bool          `json:"with_monitored_triggers,omitempty"`
	WithSimpleGraphItems          *bool          `json:"with_simple_graph_items,omitempty"`
	WithProblemsSuppressed        *bool          `json:"withProblemsSuppressed,omitempty"`
	Severities                    []Severity     `json:"severities,omitzero"`
	InheritedTags                 *bool          `json:"inheritedTags,omitempty"`
	SelectDiscoveryData           any            `json:"selectDiscoveryData,omitempty"`
	SelectDiscoveryRule           any            `json:"selectDiscoveryRule,omitempty"`
	SelectDiscoveryRules          any            `json:"selectDiscoveryRules,omitempty"`
	SelectGraphs                  any            `json:"selectGraphs,omitempty"`
	SelectHTTPTests               any            `json:"selectHttpTests,omitempty"`
	SelectDashboards              any            `json:"selectDashboards,omitempty"`
	SelectInheritedTags           any            `json:"selectInheritedTags,omitempty"`
	SelectValueMaps               any            `json:"selectValueMaps,omitempty"`
	LimitSelects                  int            `json:"limitSelects,omitempty"`
	SearchInventory               map[string]any `json:"searchInventory,omitzero"`
	SelectDiscoveries             any            `json:"selectDiscoveries,omitempty"`
	SelectHostDiscovery           any            `json:"selectHostDiscovery,omitempty"`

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
	HostIDs                []string       `json:"hostids,omitzero"`
	GroupIDs               []string       `json:"groupids,omitzero"`
	TemplateIDs            []string       `json:"templateids,omitzero"`
	ItemIDs                []string       `json:"itemids,omitzero"`
	TriggerIDs             []string       `json:"triggerids,omitzero"`
	MaintenanceIDs         []string       `json:"maintenanceids,omitzero"`
	ProxyIDs               []string       `json:"proxyids,omitzero"`
	Tags                   []TagFilter    `json:"tags,omitzero"`
	EvalType               int            `json:"evaltype,omitempty"`
	WithItems              bool           `json:"with_items,omitempty"`
	WithTriggers           bool           `json:"with_triggers,omitempty"`
	MonitoredHosts         bool           `json:"monitored_hosts,omitempty"`
	SelectHostGroups       any            `json:"selectHostGroups,omitempty"`
	SelectInterfaces       any            `json:"selectInterfaces,omitempty"`
	SelectItems            any            `json:"selectItems,omitempty"`
	SelectTriggers         any            `json:"selectTriggers,omitempty"`
	SelectParentTemplates  any            `json:"selectParentTemplates,omitempty"`
	SelectTags             any            `json:"selectTags,omitempty"`
	SelectMacros           any            `json:"selectMacros,omitempty"`
	SelectInventory        any            `json:"selectInventory,omitempty"`
}

// Get retrieves hosts matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/get
func (s HostAPI) Get(ctx context.Context, params HostGetParams) ([]Host, error) {
	return getList[Host](ctx, s.client, "host.get", params)
}

// HostCountParams contains the filters for host.get counts.
type HostCountParams struct {
	DServiceIDs                   []string       `json:"dserviceids,omitzero"`
	GraphIDs                      []string       `json:"graphids,omitzero"`
	HTTPTestIDs                   []string       `json:"httptestids,omitzero"`
	InterfaceIDs                  []string       `json:"interfaceids,omitzero"`
	ProxyGroupIDs                 []string       `json:"proxy_groupids,omitzero"`
	TemplatedHosts                *bool          `json:"templated_hosts,omitempty"`
	WithItemPrototypes            *bool          `json:"with_item_prototypes,omitempty"`
	WithSimpleGraphItemPrototypes *bool          `json:"with_simple_graph_item_prototypes,omitempty"`
	WithGraphs                    *bool          `json:"with_graphs,omitempty"`
	WithGraphPrototypes           *bool          `json:"with_graph_prototypes,omitempty"`
	WithHttptests                 *bool          `json:"with_httptests,omitempty"`
	WithMonitoredHttptests        *bool          `json:"with_monitored_httptests,omitempty"`
	WithMonitoredItems            *bool          `json:"with_monitored_items,omitempty"`
	WithMonitoredTriggers         *bool          `json:"with_monitored_triggers,omitempty"`
	WithSimpleGraphItems          *bool          `json:"with_simple_graph_items,omitempty"`
	WithProblemsSuppressed        *bool          `json:"withProblemsSuppressed,omitempty"`
	Severities                    []Severity     `json:"severities,omitzero"`
	InheritedTags                 *bool          `json:"inheritedTags,omitempty"`
	SearchInventory               map[string]any `json:"searchInventory,omitzero"`

	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	HostIDs                []string       `json:"hostids,omitzero"`
	GroupIDs               []string       `json:"groupids,omitzero"`
	TemplateIDs            []string       `json:"templateids,omitzero"`
	ItemIDs                []string       `json:"itemids,omitzero"`
	TriggerIDs             []string       `json:"triggerids,omitzero"`
	MaintenanceIDs         []string       `json:"maintenanceids,omitzero"`
	ProxyIDs               []string       `json:"proxyids,omitzero"`
	Tags                   []TagFilter    `json:"tags,omitzero"`
	EvalType               int            `json:"evaltype,omitempty"`
	WithItems              bool           `json:"with_items,omitempty"`
	WithTriggers           bool           `json:"with_triggers,omitempty"`
	MonitoredHosts         bool           `json:"monitored_hosts,omitempty"`
}

// Count returns the number of objects matching params.
func (s HostAPI) Count(ctx context.Context, params HostCountParams) (uint64, error) {
	return getCount(ctx, s.client, "host.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s HostAPI) GetMap(ctx context.Context, params HostGetParams) (map[string]Host, error) {
	return getMap[Host](ctx, s.client, "host.get", params)
}

// Create creates hosts and returns the new host ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/create
func (s HostAPI) Create(ctx context.Context, hosts ...HostCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "host.create", "hostids", hosts)
}

// Update updates hosts and returns the affected host ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/update
func (s HostAPI) Update(ctx context.Context, hosts ...HostUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "host.update", "hostids", hosts)
}

// Delete deletes hosts by id and returns the deleted host ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/delete
func (s HostAPI) Delete(ctx context.Context, hostIDs ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "host.delete", "hostids", hostIDs)
}
