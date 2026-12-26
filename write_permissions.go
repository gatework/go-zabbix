package zabbix

// Permission controls access to a group or sharing of a map or dashboard.
// Explicit denial applies only to host and template group rights.
type Permission int

// Access levels shared by group rights, dashboards and network maps.
const (
	PermissionDeny      Permission = 0
	PermissionRead      Permission = 2
	PermissionReadWrite Permission = 3
)

// Valid reports whether p is a supported user group permission.
func (p Permission) Valid() bool {
	return p == PermissionDeny || p == PermissionRead || p == PermissionReadWrite
}

func (p Permission) validateShare() error {
	if p != PermissionRead && p != PermissionReadWrite {
		return ValidationError("sharing requires read or read-write permission")
	}
	return nil
}

// User group updates can replace any subset of the access lists. No list
// obliges the caller to resupply the other lists or existing access modes.
type groupAccess struct {
	proxyMode, proxyGroupMode *int
	proxies                   []ProxyRef
	proxyGroups               []ProxyGroupRef
	apm                       []APMFilterInput
}

func (g groupAccess) validate() error {
	if !validWriteFlags(g.proxyMode, g.proxyGroupMode) {
		return ValidationError("proxy access mode must be deny or allow")
	}
	if err := validateAccessIDs(g.proxies, func(r ProxyRef) string { return canonicalID(r.ProxyID) }); err != nil {
		return err
	}
	if err := validateAccessIDs(g.proxyGroups, func(r ProxyGroupRef) string { return canonicalID(r.ProxyGroupID) }); err != nil {
		return err
	}
	for _, filter := range g.apm {
		if filter.Key == nil || *filter.Key == "" || outsideWriteRange(filter.SignalType, -1, 2) {
			return ValidationError("APM access requires an attribute key and a supported signal type")
		}
	}
	return nil
}

func validateAccessIDs[T any](rows []T, idFor func(T) string) error {
	seen := make(map[string]bool, len(rows))
	for _, row := range rows {
		id := idFor(row)
		if !positiveDecimalID(id) || seen[id] {
			return ValidationError("access references must be distinct positive decimal ids")
		}
		seen[id] = true
	}
	return nil
}

func validateMediaDelivery(active, severity *int) error {
	if !validWriteFlags(active) || outsideWriteRange(severity, 0, 63) {
		return ValidationError("invalid media status or severity mask")
	}
	return nil
}

func validWriteFlags(flags ...*int) bool {
	for _, flag := range flags {
		if outsideWriteRange(flag, 0, 1) {
			return false
		}
	}
	return true
}

func outsideWriteRange(value *int, lower, upper int) bool {
	return value != nil && (*value < lower || *value > upper)
}

func validateOptionalRef[I ~string](id *I, field string) error {
	if id == nil {
		return nil
	}
	return requireWriteID(string(*id), field)
}

// Some optional associations use "0" for a default selection or removal.
func validateDefaultRef[I ~string](id *I, field string) error {
	if id != nil && *id == "0" {
		return nil
	}
	return validateOptionalRef(id, field)
}
