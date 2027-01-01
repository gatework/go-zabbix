package zabbix

import (
	"context"
	"math"
	"slices"
	"strconv"
	"strings"
)

// InterfaceItemRole describes the IF-MIB object named by a template key.
type InterfaceItemRole string

// Standard and high-capacity octet counters share the same direction.
const (
	InterfaceItemInbound    InterfaceItemRole = "inbound"
	InterfaceItemOutbound   InterfaceItemRole = "outbound"
	InterfaceItemOperStatus InterfaceItemRole = "oper_status"
)

// String returns the role name.
func (r InterfaceItemRole) String() string { return string(r) }

// Valid reports whether the role identifies a supported IF-MIB object.
func (r InterfaceItemRole) Valid() bool {
	return r == InterfaceItemInbound || r == InterfaceItemOutbound || r == InterfaceItemOperStatus
}

// InterfaceItemKey identifies the IF-MIB object and interface named by a key.
// IfIndex is the device's SNMP interface index, distinct from a HostInterfaceID.
// HighCapacity identifies an ifHCInOctets or ifHCOutOctets counter.
type InterfaceItemKey struct {
	IfIndex      int64
	Role         InterfaceItemRole
	HighCapacity bool
}

type interfaceItemPattern struct {
	prefix       string
	role         InterfaceItemRole
	highCapacity bool
}

// Keep the parser and the exact item.get filter in lockstep.
func interfaceItemPatterns() [5]interfaceItemPattern {
	return [...]interfaceItemPattern{
		{"net.if.in[ifInOctets", InterfaceItemInbound, false},
		{"net.if.in[ifHCInOctets", InterfaceItemInbound, true},
		{"net.if.out[ifOutOctets", InterfaceItemOutbound, false},
		{"net.if.out[ifHCOutOctets", InterfaceItemOutbound, true},
		{"net.if.status[ifOperStatus", InterfaceItemOperStatus, false},
	}
}

// ParseInterfaceItemKey recognizes the five exact net.if.in, net.if.out and
// net.if.status IF-MIB keys with a canonical decimal ifIndex in 1..2147483647.
// The key alone cannot establish whether the stored values are rates.
func ParseInterfaceItemKey(key string) (InterfaceItemKey, bool) {
	body, ok := strings.CutSuffix(key, "]")
	if !ok {
		return InterfaceItemKey{}, false
	}
	prefix, index, ok := strings.CutLast(body, ".")
	if !ok || index == "" || index[0] == '0' {
		return InterfaceItemKey{}, false
	}
	n, err := strconv.ParseUint(index, 10, 31)
	if err != nil {
		return InterfaceItemKey{}, false
	}
	patterns := interfaceItemPatterns()
	i := slices.IndexFunc(patterns[:], func(p interfaceItemPattern) bool { return p.prefix == prefix })
	if i < 0 {
		return InterfaceItemKey{}, false
	}
	return InterfaceItemKey{IfIndex: int64(n), Role: patterns[i].role, HighCapacity: patterns[i].highCapacity}, true
}

// InterfaceItems groups visible items on one interface. When both counter
// widths exist, standard precedes high-capacity. The caller selects the item.
// A successful lookup returns a non-nil slice for each role, even if empty.
type InterfaceItems struct {
	Inbound    []MonitoredItem
	Outbound   []MonitoredItem
	OperStatus []MonitoredItem
}

// InterfaceItems looks up the five exact IF-MIB template keys in one item.get.
// Disabled and unsupported items retain their status and state. Rates must be
// numeric bps or Bps, and ifOperStatus must be unitless and unsigned. A raw
// octet count, conflicting identity or incompatible type invalidates the
// entire result with [MetricErrorInvalidData].
func (m Metrics) InterfaceItems(ctx context.Context, hostID HostID, ifIndex int64) (InterfaceItems, error) {
	if !metricIdentifier.MatchString(string(hostID)) || ifIndex < 1 || ifIndex > math.MaxInt32 {
		return InterfaceItems{}, MetricErrorInvalidQuery
	}
	if err := m.check(ctx); err != nil {
		return InterfaceItems{}, err
	}
	ctx = m.client.bindCredentials(ctx)
	patterns := interfaceItemPatterns()
	var keys [len(patterns)]string
	suffix := "." + strconv.FormatInt(ifIndex, 10) + "]"
	for i, pattern := range patterns {
		keys[i] = pattern.prefix + suffix
	}
	rows, err := m.query(ctx, func(ctx context.Context) ([]MonitoredItem, error) {
		return getProjection(ctx, m.client, "item.get", ItemGetParams{
			Output: metricItemOutput(), HostIDs: []HostID{hostID},
			Filter: Filter{"key_": Values(keys[:]...)}, Limit: len(keys) + 1,
		}, decodeMonitoredItem)
	})
	if err != nil {
		return InterfaceItems{}, err
	}
	if len(rows) > len(keys) {
		return InterfaceItems{}, MetricErrorInvalidData
	}
	seen := make(map[ItemID]bool, len(rows))
	var ordered [len(patterns)]MonitoredItem
	for _, item := range rows {
		i := slices.Index(keys[:], item.Key)
		if i < 0 || ordered[i].ID != "" || seen[item.ID] || item.HostID != hostID ||
			!validMonitoredItem(item) || !patterns[i].accepts(item) {
			return InterfaceItems{}, MetricErrorInvalidData
		}
		seen[item.ID] = true
		ordered[i] = item
	}
	out := InterfaceItems{Inbound: []MonitoredItem{}, Outbound: []MonitoredItem{}, OperStatus: []MonitoredItem{}}
	for i, item := range ordered {
		if item.ID == "" {
			continue
		}
		switch patterns[i].role {
		case InterfaceItemInbound:
			out.Inbound = append(out.Inbound, item)
		case InterfaceItemOutbound:
			out.Outbound = append(out.Outbound, item)
		case InterfaceItemOperStatus:
			out.OperStatus = append(out.OperStatus, item)
		}
	}
	return out, nil
}

func (p interfaceItemPattern) accepts(item MonitoredItem) bool {
	if p.role == InterfaceItemOperStatus {
		return item.ValueType == MetricValueUnsigned && item.Units == ""
	}
	return item.ValueType.Numeric() && item.Units.Valid()
}
