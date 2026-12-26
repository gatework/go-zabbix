package zabbix

import "encoding/json"

// HostMonitoringInput selects how a host is monitored. Its zero value leaves
// the assignment out of the request. Use MonitorByServer for an explicit zero.
type HostMonitoringInput struct {
	selection collectorFields
}

// MonitorByServer assigns the host to the Zabbix server.
func MonitorByServer() HostMonitoringInput {
	return HostMonitoringInput{collectorFields{MonitoredBy: new(MonitoredByServer)}}
}

// MonitorByProxy assigns the host to an individual proxy.
func MonitorByProxy(id ProxyID) HostMonitoringInput {
	return HostMonitoringInput{collectorFields{MonitoredBy: new(MonitoredByProxy), ProxyID: &id}}
}

// MonitorByProxyGroup assigns the host to a proxy group.
func MonitorByProxyGroup(id ProxyGroupID) HostMonitoringInput {
	return HostMonitoringInput{collectorFields{MonitoredBy: new(MonitoredByProxyGroup), ProxyGroupID: &id}}
}

// KeepCollector selects a monitoring mode while relying on the stored ID.
// A new host must supply the ID for a proxy or proxy group.
func KeepCollector(mode MonitoredBy) HostMonitoringInput {
	return HostMonitoringInput{collectorFields{MonitoredBy: &mode}}
}

// RetargetProxy updates only proxyid. "0" explicitly clears the association.
func RetargetProxy(id ProxyID) HostMonitoringInput {
	return HostMonitoringInput{collectorFields{ProxyID: &id}}
}

// RetargetProxyGroup updates only proxy_groupid. "0" explicitly clears the association.
func RetargetProxyGroup(id ProxyGroupID) HostMonitoringInput {
	return HostMonitoringInput{collectorFields{ProxyGroupID: &id}}
}

// Clearing an inactive association is distinct from omitting its ID.
type collectorFields struct {
	MonitoredBy  *MonitoredBy  `json:"monitored_by,omitempty"`
	ProxyID      *ProxyID      `json:"proxyid,omitempty"`
	ProxyGroupID *ProxyGroupID `json:"proxy_groupid,omitempty"`
}

func (m HostMonitoringInput) validate(create bool) error {
	a := m.selection
	if a.MonitoredBy != nil && !a.MonitoredBy.Valid() {
		return ValidationError("unknown monitoring assignment")
	}
	if err := validateCollectorID(a.MonitoredBy, MonitoredByProxy, a.ProxyID, "proxyid", create); err != nil {
		return err
	}
	return validateCollectorID(a.MonitoredBy, MonitoredByProxyGroup, a.ProxyGroupID, "proxy_groupid", create)
}

func validateCollectorID[I ~string](by *MonitoredBy, kind MonitoredBy, id *I, field string, create bool) error {
	selected := by != nil && *by == kind
	if id == nil {
		if selected && create {
			return ValidationError(field + " is required for the selected collector")
		}
		return nil
	}
	if *id == "0" && !selected {
		return nil
	}
	if !selected && (create || by != nil) {
		return ValidationError(field + " does not match the selected collector")
	}
	return requireWriteID(*id, field)
}

// MarshalJSON flattens the collector into the host object.
func (p HostCreateParams) MarshalJSON() ([]byte, error) {
	type fields HostCreateParams
	return json.Marshal(struct {
		fields
		collectorFields
	}{fields(p), p.Monitoring.selection})
}

// MarshalJSON flattens the collector into the host patch.
func (p HostUpdateParams) MarshalJSON() ([]byte, error) {
	type fields HostUpdateParams
	return json.Marshal(struct {
		fields
		collectorFields
	}{fields(p), p.Monitoring.selection})
}

// MarshalJSON uses the same collector fields as an individual update.
func (p HostMassUpdateParams) MarshalJSON() ([]byte, error) {
	type fields HostMassUpdateParams
	return json.Marshal(struct {
		fields
		collectorFields
	}{fields(p), p.Monitoring.selection})
}
