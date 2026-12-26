package zabbix

import "context"

func checkLinks[T writeParams](items []T) error {
	for _, item := range items {
		if err := item.validate(); err != nil {
			return err
		}
	}
	return nil
}

func checkLinkIDs[I ~string](ids []I) error {
	if len(ids) == 0 {
		return nil
	}
	if err := checkIDs(ids); err != nil {
		return ValidationError("invalid linked object id")
	}
	return nil
}

// Mass operations return the targeted hosts, templates or groups. Their
// cardinality is unrelated to the number of changed links.
func massIDs[I ~string](ctx context.Context, client *Client, method, key string, p any, expected []I, checks ...error) (IDReceipt[I], error) {
	for _, err := range checks {
		if err != nil {
			return IDReceipt[I]{}, requestError(method, ErrorKindInvalidParams, err)
		}
	}
	if err := checkIDs(expected); err != nil {
		return IDReceipt[I]{}, requestError(method, ErrorKindInvalidParams, err)
	}
	if err := uniqueIDs(expected); err != nil {
		return IDReceipt[I]{}, requestError(method, ErrorKindInvalidParams, err)
	}
	ids, err := mutationIDs(ctx, client, method, key, p, false)
	if err != nil {
		return IDReceipt[I]{}, err
	}
	if err := correspondingIDs(ids, expected); err != nil {
		return IDReceipt[I]{}, requestError(method, ErrorKindProtocol, err)
	}
	return IDReceipt[I]{ids}, nil
}

// HostMassAddParams specifies the targets and links for host.massadd.
type HostMassAddParams struct {
	Hosts      []HostRef            `json:"hosts"`
	Groups     []HostGroupRef       `json:"groups,omitzero"`
	Interfaces []HostInterfaceInput `json:"interfaces,omitzero"`
	Macros     []HostMacroInput     `json:"macros,omitzero"`
	Templates  []TemplateRef        `json:"templates,omitzero"`
}

// MassAdd invokes host.massadd.
func (s HostAPI) MassAdd(ctx context.Context, p HostMassAddParams) (IDReceipt[HostID], error) {
	ids := make([]HostID, len(p.Hosts))
	for i, ref := range p.Hosts {
		ids[i] = ref.HostID
	}
	return massIDs(ctx, s.client, "host.massadd", "hostids", p, ids,
		checkLinks(p.Groups), checkLinks(p.Interfaces), checkLinks(p.Macros), checkLinks(p.Templates))
}

// HostMassRemoveParams specifies the targets and links for host.massremove.
type HostMassRemoveParams struct {
	HostIDs          []HostID                  `json:"hostids"`
	GroupIDs         []HostGroupID             `json:"groupids,omitzero"`
	Interfaces       []HostInterfaceMatchInput `json:"interfaces,omitzero"`
	Macros           []string                  `json:"macros,omitzero"`
	TemplateIDs      []TemplateID              `json:"templateids,omitzero"`
	TemplateIDsClear []TemplateID              `json:"templateids_clear,omitzero"`
}

// MassRemove invokes host.massremove.
func (s HostAPI) MassRemove(ctx context.Context, p HostMassRemoveParams) (IDReceipt[HostID], error) {
	ids := p.HostIDs
	return massIDs(ctx, s.client, "host.massremove", "hostids", p, ids,
		checkLinks(p.Interfaces), checkLinkIDs(p.GroupIDs), checkLinkIDs(p.TemplateIDs), checkLinkIDs(p.TemplateIDsClear))
}

// HostMassUpdateParams specifies the targets and links for host.massupdate.
type HostMassUpdateParams struct {
	Host           *string              `json:"host,omitempty"`
	Name           *string              `json:"name,omitempty"`
	Description    *string              `json:"description,omitempty"`
	Status         *int                 `json:"status,omitempty"`
	InventoryMode  *int                 `json:"inventory_mode,omitempty"`
	Monitoring     HostMonitoringInput  `json:"-"`
	TLSConnect     *int                 `json:"tls_connect,omitempty"`
	TLSAccept      *int                 `json:"tls_accept,omitempty"`
	TLSIssuer      *string              `json:"tls_issuer,omitempty"`
	TLSSubject     *string              `json:"tls_subject,omitempty"`
	IPMIAuthType   *int                 `json:"ipmi_authtype,omitempty"`
	IPMIPrivilege  *int                 `json:"ipmi_privilege,omitempty"`
	IPMIUsername   *string              `json:"ipmi_username,omitempty"`
	IPMIPassword   *string              `json:"ipmi_password,omitempty"`
	TLSPSKIdentity *string              `json:"tls_psk_identity,omitempty"`
	TLSPSK         *string              `json:"tls_psk,omitempty"`
	Hosts          []HostRef            `json:"hosts"`
	Groups         []HostGroupRef       `json:"groups,omitzero"`
	Interfaces     []HostInterfaceInput `json:"interfaces,omitzero"`
	Inventory      map[string]string    `json:"inventory,omitzero"`
	Macros         []HostMacroInput     `json:"macros,omitzero"`
	Templates      []TemplateRef        `json:"templates,omitzero"`
	TemplatesClear []TemplateRef        `json:"templates_clear,omitzero"`
}

// MassUpdate invokes host.massupdate (7.4 only).
func (s HostAPI) MassUpdate(ctx context.Context, p HostMassUpdateParams) (IDReceipt[HostID], error) {
	ids := make([]HostID, len(p.Hosts))
	for i, ref := range p.Hosts {
		ids[i] = ref.HostID
	}
	return massIDs(ctx, s.client, "host.massupdate", "hostids", p, ids, p.Monitoring.validate(false),
		checkLinks(p.Groups), checkLinks(p.Interfaces), checkLinks(p.Macros), checkLinks(p.Templates), checkLinks(p.TemplatesClear))
}

// HostGroupMassAddParams specifies the targets and links for hostgroup.massadd.
type HostGroupMassAddParams struct {
	Groups []HostGroupRef `json:"groups"`
	Hosts  []HostRef      `json:"hosts,omitzero"`
}

// MassAdd invokes hostgroup.massadd.
func (s HostGroupAPI) MassAdd(ctx context.Context, p HostGroupMassAddParams) (IDReceipt[HostGroupID], error) {
	ids := make([]HostGroupID, len(p.Groups))
	for i, ref := range p.Groups {
		ids[i] = ref.GroupID
	}
	return massIDs(ctx, s.client, "hostgroup.massadd", "groupids", p, ids,
		checkLinks(p.Hosts))
}

// HostGroupMassRemoveParams specifies the targets and links for hostgroup.massremove.
type HostGroupMassRemoveParams struct {
	GroupIDs []HostGroupID `json:"groupids"`
	HostIDs  []HostID      `json:"hostids,omitzero"`
}

// MassRemove invokes hostgroup.massremove.
func (s HostGroupAPI) MassRemove(ctx context.Context, p HostGroupMassRemoveParams) (IDReceipt[HostGroupID], error) {
	ids := p.GroupIDs
	return massIDs(ctx, s.client, "hostgroup.massremove", "groupids", p, ids,
		checkLinkIDs(p.HostIDs))
}

// HostGroupMassUpdateParams specifies the targets and links for hostgroup.massupdate.
type HostGroupMassUpdateParams struct {
	Groups []HostGroupRef `json:"groups"`
	Hosts  []HostRef      `json:"hosts,omitzero"`
}

// MassUpdate invokes hostgroup.massupdate (7.4 only).
func (s HostGroupAPI) MassUpdate(ctx context.Context, p HostGroupMassUpdateParams) (IDReceipt[HostGroupID], error) {
	ids := make([]HostGroupID, len(p.Groups))
	for i, ref := range p.Groups {
		ids[i] = ref.GroupID
	}
	return massIDs(ctx, s.client, "hostgroup.massupdate", "groupids", p, ids,
		checkLinks(p.Hosts))
}

// HostGroupPropagateParams specifies the targets and links for hostgroup.propagate.
type HostGroupPropagateParams struct {
	Groups      []HostGroupRef `json:"groups"`
	Permissions *bool          `json:"permissions,omitempty"`
	TagFilters  *bool          `json:"tag_filters,omitempty"`
}

// Propagate invokes hostgroup.propagate.
func (s HostGroupAPI) Propagate(ctx context.Context, p HostGroupPropagateParams) (IDReceipt[HostGroupID], error) {
	ids := make([]HostGroupID, len(p.Groups))
	for i, ref := range p.Groups {
		ids[i] = ref.GroupID
	}
	return massIDs(ctx, s.client, "hostgroup.propagate", "groupids", p, ids)
}

// TemplateMassAddParams specifies the targets and links for template.massadd.
type TemplateMassAddParams struct {
	Templates     []TemplateRef      `json:"templates"`
	Groups        []TemplateGroupRef `json:"groups,omitzero"`
	Macros        []HostMacroInput   `json:"macros,omitzero"`
	TemplatesLink []TemplateRef      `json:"templates_link,omitzero"`
}

// MassAdd invokes template.massadd.
func (s TemplateAPI) MassAdd(ctx context.Context, p TemplateMassAddParams) (IDReceipt[TemplateID], error) {
	ids := make([]TemplateID, len(p.Templates))
	for i, ref := range p.Templates {
		ids[i] = ref.TemplateID
	}
	return massIDs(ctx, s.client, "template.massadd", "templateids", p, ids,
		checkLinks(p.Groups), checkLinks(p.Macros), checkLinks(p.TemplatesLink))
}

// TemplateMassRemoveParams specifies the targets and links for template.massremove.
type TemplateMassRemoveParams struct {
	TemplateIDs      []TemplateID      `json:"templateids"`
	GroupIDs         []TemplateGroupID `json:"groupids,omitzero"`
	Macros           []string          `json:"macros,omitzero"`
	TemplateIDsClear []TemplateID      `json:"templateids_clear,omitzero"`
	TemplateIDsLink  []TemplateID      `json:"templateids_link,omitzero"`
}

// MassRemove invokes template.massremove.
func (s TemplateAPI) MassRemove(ctx context.Context, p TemplateMassRemoveParams) (IDReceipt[TemplateID], error) {
	ids := p.TemplateIDs
	return massIDs(ctx, s.client, "template.massremove", "templateids", p, ids,
		checkLinkIDs(p.GroupIDs), checkLinkIDs(p.TemplateIDsClear), checkLinkIDs(p.TemplateIDsLink))
}

// TemplateMassUpdateParams specifies the targets and links for template.massupdate.
type TemplateMassUpdateParams struct {
	Templates      []TemplateRef      `json:"templates"`
	Groups         []TemplateGroupRef `json:"groups,omitzero"`
	Macros         []HostMacroInput   `json:"macros,omitzero"`
	TemplatesClear []TemplateRef      `json:"templates_clear,omitzero"`
	TemplatesLink  []TemplateRef      `json:"templates_link,omitzero"`
}

// MassUpdate invokes template.massupdate (7.4 only).
func (s TemplateAPI) MassUpdate(ctx context.Context, p TemplateMassUpdateParams) (IDReceipt[TemplateID], error) {
	ids := make([]TemplateID, len(p.Templates))
	for i, ref := range p.Templates {
		ids[i] = ref.TemplateID
	}
	return massIDs(ctx, s.client, "template.massupdate", "templateids", p, ids,
		checkLinks(p.Groups), checkLinks(p.Macros), checkLinks(p.TemplatesClear), checkLinks(p.TemplatesLink))
}

// TemplateGroupMassAddParams specifies the targets and links for templategroup.massadd.
type TemplateGroupMassAddParams struct {
	Groups    []TemplateGroupRef `json:"groups"`
	Templates []TemplateRef      `json:"templates,omitzero"`
}

// MassAdd invokes templategroup.massadd.
func (s TemplateGroupAPI) MassAdd(ctx context.Context, p TemplateGroupMassAddParams) (IDReceipt[TemplateGroupID], error) {
	ids := make([]TemplateGroupID, len(p.Groups))
	for i, ref := range p.Groups {
		ids[i] = ref.GroupID
	}
	return massIDs(ctx, s.client, "templategroup.massadd", "groupids", p, ids,
		checkLinks(p.Templates))
}

// TemplateGroupMassRemoveParams specifies the targets and links for templategroup.massremove.
type TemplateGroupMassRemoveParams struct {
	GroupIDs    []TemplateGroupID `json:"groupids"`
	TemplateIDs []TemplateID      `json:"templateids,omitzero"`
}

// MassRemove invokes templategroup.massremove.
func (s TemplateGroupAPI) MassRemove(ctx context.Context, p TemplateGroupMassRemoveParams) (IDReceipt[TemplateGroupID], error) {
	ids := p.GroupIDs
	return massIDs(ctx, s.client, "templategroup.massremove", "groupids", p, ids,
		checkLinkIDs(p.TemplateIDs))
}

// TemplateGroupMassUpdateParams specifies the targets and links for templategroup.massupdate.
type TemplateGroupMassUpdateParams struct {
	Groups    []TemplateGroupRef `json:"groups"`
	Templates []TemplateRef      `json:"templates,omitzero"`
}

// MassUpdate invokes templategroup.massupdate (7.4 only).
func (s TemplateGroupAPI) MassUpdate(ctx context.Context, p TemplateGroupMassUpdateParams) (IDReceipt[TemplateGroupID], error) {
	ids := make([]TemplateGroupID, len(p.Groups))
	for i, ref := range p.Groups {
		ids[i] = ref.GroupID
	}
	return massIDs(ctx, s.client, "templategroup.massupdate", "groupids", p, ids,
		checkLinks(p.Templates))
}

// TemplateGroupPropagateParams specifies the targets and links for templategroup.propagate.
type TemplateGroupPropagateParams struct {
	Groups      []TemplateGroupRef `json:"groups"`
	Permissions *bool              `json:"permissions,omitempty"`
}

// Propagate invokes templategroup.propagate.
func (s TemplateGroupAPI) Propagate(ctx context.Context, p TemplateGroupPropagateParams) (IDReceipt[TemplateGroupID], error) {
	ids := make([]TemplateGroupID, len(p.Groups))
	for i, ref := range p.Groups {
		ids[i] = ref.GroupID
	}
	return massIDs(ctx, s.client, "templategroup.propagate", "groupids", p, ids)
}
