package zabbix

import (
	"context"
	"net/netip"
)

// SNMPMatch partitions a host's visible SNMP interfaces by address. Matching
// holds every direct IP match. Other includes different addresses and all
// DNS-based interfaces. Both slices are non-nil on success.
type SNMPMatch struct {
	Matching []HostInterfaceID
	Other    []HostInterfaceID
}

const snmpEndpointLimit = 64

// MatchSNMP checks one host's SNMP endpoints without resolving DNS names or
// looking up other hosts. It compares unzoned addresses after IPv4 unmapping.
// More than 64 endpoints returns [MetricErrorInvalidData] so a truncated set
// cannot appear to establish uniqueness.
func (s HostInterfaceAPI) MatchSNMP(ctx context.Context, hostID HostID, address netip.Addr) (SNMPMatch, error) {
	if !metricIdentifier.MatchString(string(hostID)) || !validSNMPAddress(address) {
		return SNMPMatch{}, MetricErrorInvalidQuery
	}
	m := s.client.Metrics()
	if err := m.check(ctx); err != nil {
		return SNMPMatch{}, err
	}
	ctx = s.client.bindCredentials(ctx)
	rows, err := m.query(ctx, func(ctx context.Context) ([]HostInterface, error) {
		return getProjection(ctx, s.client, "hostinterface.get", HostInterfaceGetParams{
			HostIDs: []HostID{hostID}, Filter: Filter{"type": Scalar(InterfaceTypeSNMP)},
			Output: Fields("hostid", "interfaceid", "type", "useip", "ip"), Limit: snmpEndpointLimit + 1,
		}, decodeSNMPEndpoint)
	})
	if err != nil {
		return SNMPMatch{}, err
	}
	if len(rows) > snmpEndpointLimit {
		return SNMPMatch{}, MetricErrorInvalidData
	}
	seen := make(map[HostInterfaceID]bool, len(rows))
	match := SNMPMatch{Matching: []HostInterfaceID{}, Other: []HostInterfaceID{}}
	for _, row := range rows {
		id := row.InterfaceID
		if row.HostID != hostID || row.Type != "2" || !validBinaryFlag(row.UseIP) ||
			!metricIdentifier.MatchString(string(id)) || seen[id] {
			return SNMPMatch{}, MetricErrorInvalidData
		}
		seen[id] = true
		if row.UseIP == "1" {
			addr, err := netip.ParseAddr(row.IP)
			if err != nil || !validSNMPAddress(addr) {
				return SNMPMatch{}, MetricErrorInvalidData
			}
			if addr.Unmap() == address.Unmap() {
				match.Matching = append(match.Matching, id)
				continue
			}
		}
		match.Other = append(match.Other, id)
	}
	return match, nil
}

func validSNMPAddress(a netip.Addr) bool {
	return a.IsValid() && a.Zone() == "" && !a.Unmap().IsUnspecified() && !a.Unmap().IsMulticast()
}

func decodeSNMPEndpoint(raw []byte, row *HostInterface) error {
	return decodeProtocolObject(raw, map[string]any{
		"hostid": &row.HostID, "interfaceid": &row.InterfaceID, "type": &row.Type, "useip": &row.UseIP, "ip": &row.IP,
	})
}
