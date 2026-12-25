package zabbix

import (
	"cmp"
	"context"
	"slices"
	"strconv"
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

// ReplaceVerified checks the editable host's complete set of interface IDs,
// replaces its interfaces once, then reads them back. expectedIDs must be
// non-nil. An empty slice requires a host with no interfaces. Duplicate IDs
// in either the expected set or the replacement are invalid.
//
// Verification covers membership, type, main, useip, IP, DNS and port. It
// excludes SNMP details. The requests are not atomic with respect to other
// writers. On [InterfaceReplaceStageReadback] failure the receipt is returned
// alongside an [InterfaceReplaceError]. Reconcile before retrying a write.
func (s HostInterfaceAPI) ReplaceVerified(
	ctx context.Context, params HostInterfaceReplaceParams, expectedIDs []string,
) (IDReceipt, error) {
	const method = "hostinterface.replacehostinterfaces"
	if err := s.client.checkRequest(ctx, method); err != nil {
		return IDReceipt{}, &InterfaceReplaceError{Stage: InterfaceReplaceStagePreflight, Err: err}
	}
	if err := params.validateReplacement(expectedIDs); err != nil {
		return IDReceipt{}, &InterfaceReplaceError{
			Stage: InterfaceReplaceStagePreflight, Err: requestError(method, ErrorKindInvalidParams, err),
		}
	}

	ctx = s.client.bindCredentials(ctx)
	params.HostID = canonicalID(params.HostID)
	before, err := s.interfaceSnapshot(ctx, params.HostID)
	if err != nil {
		return IDReceipt{}, &InterfaceReplaceError{Stage: InterfaceReplaceStagePreflight, Err: err}
	}
	if err := before.prepare(&params, expectedIDs); err != nil {
		return IDReceipt{}, &InterfaceReplaceError{Stage: InterfaceReplaceStagePreflight, Err: err}
	}

	receipt, err := s.ReplaceHostInterfaces(ctx, params)
	if err != nil {
		return IDReceipt{}, &InterfaceReplaceError{Stage: InterfaceReplaceStageWrite, Err: err}
	}
	after, err := s.interfaceSnapshot(ctx, params.HostID)
	if err == nil {
		err = before.verify(after, params.Interfaces, receipt.ids)
	}
	if err != nil {
		return receipt, &InterfaceReplaceError{Stage: InterfaceReplaceStageReadback, Err: err}
	}
	return receipt, nil
}

func (p HostInterfaceReplaceParams) validateReplacement(expectedIDs []string) error {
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
	retained := make([]string, 0, len(p.Interfaces))
	for _, item := range p.Interfaces {
		if item.InterfaceID != nil {
			retained = append(retained, *item.InterfaceID)
		}
	}
	if uniqueIDs(expectedIDs) != nil || uniqueIDs(retained) != nil {
		return ValidationError("duplicate interface ids")
	}
	return nil
}

// Both address fields may legitimately be empty. A missing or null field
// cannot establish that the corresponding address was cleared.
type verifiedInterface struct {
	InterfaceID string  `json:"interfaceid"`
	HostID      string  `json:"hostid"`
	Main        string  `json:"main"`
	Type        string  `json:"type"`
	UseIP       string  `json:"useip"`
	IP          *string `json:"ip"`
	DNS         *string `json:"dns"`
	Port        string  `json:"port"`
}

type interfaceSnapshot map[string]verifiedInterface

func (s HostInterfaceAPI) interfaceSnapshot(ctx context.Context, hostID string) (interfaceSnapshot, error) {
	type host struct {
		HostID     string                      `json:"hostid"`
		Interfaces Relation[verifiedInterface] `json:"interfaces"`
	}
	hosts, err := getList[host](ctx, s.client, "host.get", HostGetParams{
		HostIDs: []string{hostID}, Editable: true, Output: []string{"hostid"},
		SelectInterfaces: []string{"interfaceid", "hostid", "main", "type", "useip", "ip", "dns", "port"},
	})
	if err != nil {
		return nil, err
	}
	if err := s.client.checkRequest(ctx, "host.get"); err != nil {
		return nil, err
	}
	if err := s.client.checkCredentials(ctx); err != nil {
		return nil, err
	}
	if len(hosts) != 1 || canonicalID(hosts[0].HostID) != hostID || hosts[0].Interfaces.Items == nil {
		return nil, InterfaceErrorMismatch
	}
	items := hosts[0].Interfaces.Items
	result := make(interfaceSnapshot, len(items))
	for _, item := range items {
		key := canonicalID(item.InterfaceID)
		if _, duplicate := result[key]; duplicate || !item.validFor(hostID) {
			return nil, InterfaceErrorMismatch
		}
		result[key] = item
	}
	return result, nil
}

func (v verifiedInterface) validFor(hostID string) bool {
	return canonicalID(v.HostID) == hostID && positiveDecimalID(v.InterfaceID) &&
		(v.Main == "0" || v.Main == "1") && (v.UseIP == "0" || v.UseIP == "1") &&
		len(v.Type) == 1 && v.Type >= "1" && v.Type <= "4" &&
		v.Port != "" && v.IP != nil && v.DNS != nil
}

func (before interfaceSnapshot) prepare(params *HostInterfaceReplaceParams, expectedIDs []string) error {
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
		params.Interfaces[i].InterfaceID = new(key)
	}
	return nil
}

func (before interfaceSnapshot) verify(after interfaceSnapshot, inputs []HostInterfaceUpdateInput, ids []string) error {
	// ReplaceHostInterfaces has already checked the receipt against input order.
	if len(after) != len(ids) {
		return InterfaceErrorMismatch
	}
	for i, input := range inputs {
		key := canonicalID(ids[i])
		original, existed := before[key]
		current, found := after[key]
		if !found || existed != (input.InterfaceID != nil) || !current.matches(original, input) {
			return InterfaceErrorMismatch
		}
	}
	return nil
}

func (v verifiedInterface) matches(want verifiedInterface, input HostInterfaceUpdateInput) bool {
	if input.Main != nil {
		want.Main = strconv.Itoa(*input.Main)
	}
	if input.Type != nil {
		want.Type = strconv.Itoa(int(*input.Type))
	}
	if input.UseIP != nil {
		want.UseIP = strconv.Itoa(*input.UseIP)
	}
	if input.Port != nil {
		want.Port = *input.Port
	}
	// New interfaces require both addresses. Retained interfaces inherit
	// each omitted address from the validated preflight snapshot.
	ip, dns := cmp.Or(input.IP, want.IP), cmp.Or(input.DNS, want.DNS)
	return v.Main == want.Main && v.Type == want.Type && v.UseIP == want.UseIP &&
		v.Port == want.Port && *v.IP == *ip && *v.DNS == *dns
}
