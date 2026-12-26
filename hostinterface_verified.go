package zabbix

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"
)

// InterfaceError identifies a failure to verify host interfaces.
type InterfaceError string

// Host interface verification failures.
//
//nolint:errname // Typed error constants follow their XxxError type prefix.
const (
	InterfaceErrorUnknown InterfaceError = ""
	// InterfaceErrorMismatch means the editable host, its interfaces or their
	// observed settings did not match the required state.
	InterfaceErrorMismatch InterfaceError = "host interface state mismatch"
)

func (e InterfaceError) Error() string { return "zabbix: " + cmp.Or(string(e), "host interface error") }

// InterfaceReplaceStage identifies where [HostInterfaceAPI.ReplaceVerified] failed.
type InterfaceReplaceStage uint8

// Stages of a verified interface replacement.
const (
	InterfaceReplaceStageUnknown InterfaceReplaceStage = iota
	// InterfaceReplaceStagePreflight means no write was attempted.
	InterfaceReplaceStagePreflight
	// InterfaceReplaceStageWrite means the write produced no valid receipt.
	// The server may have applied the change.
	InterfaceReplaceStageWrite
	// InterfaceReplaceStageReadback means the server acknowledged the write
	// but the SDK could not verify the resulting state.
	InterfaceReplaceStageReadback
)

// Valid reports whether s names a known operation stage.
func (s InterfaceReplaceStage) Valid() bool {
	return s >= InterfaceReplaceStagePreflight && s <= InterfaceReplaceStageReadback
}

func (s InterfaceReplaceStage) String() string {
	switch s {
	case InterfaceReplaceStagePreflight:
		return "preflight"
	case InterfaceReplaceStageWrite:
		return "write"
	case InterfaceReplaceStageReadback:
		return "readback"
	case InterfaceReplaceStageUnknown:
		return "unknown"
	}
	return "unknown"
}

// InterfaceReplaceError reports the failed stage and preserves the cause for
// errors.Is and errors.As. Its message omits request and response data.
type InterfaceReplaceError struct {
	Stage InterfaceReplaceStage
	Err   error
}

func (e *InterfaceReplaceError) Error() string {
	return "zabbix: host interface replacement failed during " + e.Stage.String()
}

func (e *InterfaceReplaceError) Unwrap() error { return e.Err }

// InterfaceReplacement separates the acknowledged write from the readback.
// InterfaceReceipt is set only for 7.4, HostReceipt only for 8.0.
type InterfaceReplacement struct {
	InterfaceReceipt IDReceipt[HostInterfaceID]
	HostReceipt      IDReceipt[HostID]
	observed         []HostInterfaceID
	unverified       []string
}

// ObservedIDs returns a sorted copy of the verified interface set. It is nil
// on failure and non-nil after a successful clear. Order does not imply ownership.
func (r InterfaceReplacement) ObservedIDs() []HostInterfaceID { return slices.Clone(r.observed) }

// UnverifiedFields lists the supplied secret field names excluded from
// readback. Values never appear in the receipt. The caller owns the slice.
func (r InterfaceReplacement) UnverifiedFields() []string { return slices.Clone(r.unverified) }

// ReplaceVerified checks the editable host's complete set of interface IDs,
// replaces its interfaces once, then reads them back. expectedIDs must be
// non-nil. An empty slice requires a host with no interfaces. Duplicate IDs
// in either the expected set or the replacement are invalid.
//
// Verification covers membership, type, main, useip, IP, DNS and port. It
// also checks readable SNMP settings. See [InterfaceReplacement.UnverifiedFields]
// for supplied secrets. The requests are not atomic with respect to other
// writers. On [InterfaceReplaceStageReadback] failure the receipt is returned
// alongside an [InterfaceReplaceError]. Reconcile before retrying a write.
func (s HostInterfaceAPI) ReplaceVerified(
	ctx context.Context, params HostInterfaceReplaceParams, expectedIDs []HostInterfaceID,
) (InterfaceReplacement, error) {
	method := "hostinterface.replacehostinterfaces"
	version := s.client.Version()
	if version == Version80 {
		method = "host.update"
	}
	if err := s.client.checkRequest(ctx, method); err != nil {
		return InterfaceReplacement{}, &InterfaceReplaceError{Stage: InterfaceReplaceStagePreflight, Err: err}
	}
	if err := params.validateReplacement(expectedIDs, version, method); err != nil {
		return InterfaceReplacement{}, &InterfaceReplaceError{
			Stage: InterfaceReplaceStagePreflight, Err: requestError(method, ErrorKindInvalidParams, err),
		}
	}

	ctx = s.client.bindCredentials(ctx)
	params.HostID = HostID(canonicalID(params.HostID))
	before, err := s.interfaceSnapshot(ctx, params.HostID)
	if err != nil {
		return InterfaceReplacement{}, &InterfaceReplaceError{Stage: InterfaceReplaceStagePreflight, Err: err}
	}
	if err := before.prepare(&params, expectedIDs); err != nil {
		return InterfaceReplacement{}, &InterfaceReplaceError{Stage: InterfaceReplaceStagePreflight, Err: err}
	}

	desired, err := before.desired(params.Interfaces, version)
	if err != nil {
		return InterfaceReplacement{}, &InterfaceReplaceError{Stage: InterfaceReplaceStagePreflight, Err: requestError(method, ErrorKindInvalidParams, err)}
	}
	var receipt InterfaceReplacement
	if version == Version80 {
		receipt.HostReceipt, err = s.client.Host().Update(ctx, HostUpdateParams{HostID: params.HostID, Interfaces: params.Interfaces})
	} else {
		receipt.InterfaceReceipt, err = s.ReplaceHostInterfaces(ctx, params)
	}
	if err != nil {
		return InterfaceReplacement{}, &InterfaceReplaceError{Stage: InterfaceReplaceStageWrite, Err: err}
	}
	receipt.unverified = unverifiedSecrets(params.Interfaces)
	after, err := s.interfaceSnapshot(ctx, params.HostID)
	if err == nil {
		err = before.verify(after, params.Interfaces, desired, receipt.InterfaceReceipt.ids)
	}
	if err != nil {
		return receipt, &InterfaceReplaceError{Stage: InterfaceReplaceStageReadback, Err: err}
	}
	receipt.observed = make([]HostInterfaceID, 0, len(after))
	for _, v := range after {
		receipt.observed = append(receipt.observed, HostInterfaceID(v.InterfaceID))
	}
	slices.Sort(receipt.observed)
	return receipt, nil
}

func (p HostInterfaceReplaceParams) validateReplacement(expectedIDs []HostInterfaceID, version Version, method string) error {
	if err := p.validate(); err != nil {
		return err
	}
	if expectedIDs == nil {
		return ValidationError("expected interface ids are required")
	}
	for _, id := range expectedIDs {
		if err := requireWriteID(id, "expected interface id"); err != nil {
			return err
		}
	}
	retained := make([]HostInterfaceID, 0, len(p.Interfaces))
	for _, item := range p.Interfaces {
		if d := item.Details; version == Version74 && d != nil {
			var maxRepetitions string
			if d.MaxRepetitions != nil {
				maxRepetitions = *d.MaxRepetitions
			}
			if field := unsupportedSNMP(d.Retries != nil, maxRepetitions); field != "" {
				return &CompatibilityError{Version: version, Method: method, Parameter: field, Err: ErrUnsupportedParameter}
			}
		}
		if item.InterfaceID != nil {
			retained = append(retained, *item.InterfaceID)
		}
	}
	if uniqueIDs(expectedIDs) != nil || uniqueIDs(retained) != nil {
		return ValidationError("duplicate interface ids")
	}
	return nil
}

// These fields authorize a full replacement and later verify its outcome.
// Reject ambiguous keys at each level before using either snapshot.
type verifiedHost struct {
	HostID     string
	Interfaces Relation[verifiedInterface]
}

func (h *verifiedHost) UnmarshalJSON(data []byte) error {
	var next verifiedHost
	if err := decodeProtocolObject(data, map[string]any{
		"hostid": &next.HostID, "interfaces": &next.Interfaces,
	}); err != nil {
		return err
	}
	*h = next
	return nil
}

// Both address fields may legitimately be empty. A missing or null field
// cannot establish that the corresponding address was cleared.
type verifiedInterface struct {
	InterfaceID string
	HostID      string
	Main        string
	Type        string
	UseIP       string
	IP          *string
	DNS         *string
	Port        string
	Details     SelectedObject[snmpReadback]
}

func (v *verifiedInterface) UnmarshalJSON(data []byte) error {
	var next verifiedInterface
	if err := decodeProtocolObject(data, map[string]any{
		"interfaceid": &next.InterfaceID, "hostid": &next.HostID,
		"main": &next.Main, "type": &next.Type, "useip": &next.UseIP,
		"ip": &next.IP, "dns": &next.DNS, "port": &next.Port, "details": &next.Details,
	}); err != nil {
		return err
	}
	*v = next
	return nil
}

type interfaceSnapshot map[string]verifiedInterface

func (s HostInterfaceAPI) interfaceSnapshot(ctx context.Context, hostID HostID) (interfaceSnapshot, error) {
	hosts, err := getList[verifiedHost](ctx, s.client, "host.get", HostGetParams{
		HostIDs: []HostID{hostID}, Editable: true, Output: Fields("hostid"),
		SelectInterfaces: Fields("interfaceid", "hostid", "main", "type", "useip", "ip", "dns", "port", "details"),
	})
	if err != nil {
		return nil, err
	}
	if err := s.client.checkRead(ctx, "host.get"); err != nil {
		return nil, err
	}
	if len(hosts) != 1 || canonicalID(hosts[0].HostID) != string(hostID) || hosts[0].Interfaces.Items == nil {
		return nil, InterfaceErrorMismatch
	}
	items := hosts[0].Interfaces.Items
	result := make(interfaceSnapshot, len(items))
	endpoints := make([]interfaceConfig, 0, len(items))
	for _, item := range items {
		key := canonicalID(item.InterfaceID)
		if _, duplicate := result[key]; duplicate || !item.validFor(string(hostID), s.client.version) {
			return nil, InterfaceErrorMismatch
		}
		result[key] = item
		endpoints = append(endpoints, item.config())
	}
	if err := validateEndpoints(endpoints); err != nil {
		return nil, InterfaceErrorMismatch
	}
	return result, nil
}

func (v verifiedInterface) validFor(hostID string, version Version) bool {
	if v.Type == "2" && !v.Details.Value.valid(version) {
		return false
	}
	return canonicalID(v.HostID) == hostID && positiveDecimalID(v.InterfaceID) &&
		(v.Main == "0" || v.Main == "1") && (v.UseIP == "0" || v.UseIP == "1") &&
		len(v.Type) == 1 && v.Type >= "1" && v.Type <= "4" &&
		v.Port != "" && v.IP != nil && v.DNS != nil
}

func (before interfaceSnapshot) prepare(params *HostInterfaceReplaceParams, expectedIDs []HostInterfaceID) error {
	if len(before) != len(expectedIDs) {
		return InterfaceErrorMismatch
	}
	for _, id := range expectedIDs {
		if _, ok := before[canonicalID(id)]; !ok {
			return InterfaceErrorMismatch
		}
	}
	// Zabbix uses PHP array keys when looking up existing interfaces.
	// A zero-padded ID can miss its target. Normalize only the private copy.
	params.Interfaces = slices.Clone(params.Interfaces)
	for i, item := range params.Interfaces {
		if item.InterfaceID == nil {
			continue
		}
		key := canonicalID(*item.InterfaceID)
		if _, ok := before[key]; !ok {
			return InterfaceErrorMismatch
		}
		params.Interfaces[i].InterfaceID = new(HostInterfaceID(key))
	}
	return nil
}

// An endpoint is comparable so that host.update can acknowledge a set of
// new interfaces without specifying their IDs or a readback order.
type interfaceConfig struct {
	main, kind, useIP, ip, dns, port string
	snmp                             snmpConfig
}

func (v verifiedInterface) config() interfaceConfig {
	c := interfaceConfig{main: v.Main, kind: v.Type, useIP: v.UseIP, ip: *v.IP, dns: *v.DNS, port: v.Port}
	if v.Type == "2" {
		c.snmp = v.Details.Value.config()
	}
	return c
}

func (before interfaceSnapshot) desired(inputs []HostInterfaceUpdateInput, version Version) ([]interfaceConfig, error) {
	want := make([]interfaceConfig, len(inputs))
	for i, p := range inputs {
		var c interfaceConfig
		if p.InterfaceID != nil {
			c = before[string(*p.InterfaceID)].config()
		}
		if p.Type != nil {
			c.kind = strconv.Itoa(int(*p.Type))
		}
		if p.Main != nil {
			c.main = strconv.Itoa(*p.Main)
		}
		if p.UseIP != nil {
			c.useIP = strconv.Itoa(*p.UseIP)
		}
		if p.IP != nil {
			c.ip = *p.IP
		}
		if p.DNS != nil {
			c.dns = *p.DNS
		}
		if p.Port != nil {
			c.port = *p.Port
		}
		if c.kind == "2" {
			if err := c.snmp.apply(p.Details, version); err != nil {
				return nil, err
			}
		} else {
			if p.Details != nil {
				return nil, ValidationError("snmp details require an snmp interface")
			}
			c.snmp = snmpConfig{}
		}
		want[i] = c
	}
	return want, validateEndpoints(want)
}

func (before interfaceSnapshot) verify(after interfaceSnapshot, inputs []HostInterfaceUpdateInput, want []interfaceConfig, ids []string) error {
	if len(after) != len(inputs) {
		return InterfaceErrorMismatch
	}
	// Only 8.0 omits the per-interface receipt. Never allow an old ID to
	// satisfy a new interface, even if every setting matches.
	var added map[interfaceConfig]int
	if ids == nil {
		added = make(map[interfaceConfig]int)
		for id, v := range after {
			if _, old := before[id]; !old {
				added[v.config()]++
			}
		}
	}
	for i, input := range inputs {
		var id string
		switch {
		case ids != nil:
			id = canonicalID(ids[i])
		case input.InterfaceID != nil:
			id = string(*input.InterfaceID)
		default:
			if added[want[i]] == 0 {
				return InterfaceErrorMismatch
			}
			added[want[i]]--
			continue
		}
		_, existed := before[id]
		v, found := after[id]
		if !found || existed != (input.InterfaceID != nil) || v.config() != want[i] {
			return InterfaceErrorMismatch
		}
	}
	return nil
}

// validateEndpoints checks the complete effective set. A patch can change
// the address selector without supplying a new address, or retain the old
// primary while promoting a second interface of the same type.
func validateEndpoints(endpoints []interfaceConfig) error {
	primary := make(map[string]int)
	for _, endpoint := range endpoints {
		address := endpoint.ip
		if endpoint.useIP == "0" {
			address = endpoint.dns
		}
		if strings.TrimSpace(address) == "" {
			return ValidationError("the selected interface address must not be empty")
		}
		count := primary[endpoint.kind]
		if endpoint.main == "1" {
			count++
		}
		primary[endpoint.kind] = count
	}
	for _, count := range primary {
		if count != 1 {
			return ValidationError("each interface type requires exactly one default")
		}
	}
	return nil
}
