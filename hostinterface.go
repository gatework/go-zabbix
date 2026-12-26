package zabbix

import (
	"context"
)

// HostInterfaceAPI wraps the "hostinterface" API namespace.
type HostInterfaceAPI struct{ client *Client }

// HostInterface returns the hostinterface service.
func (c *Client) HostInterface() HostInterfaceAPI { return HostInterfaceAPI{c} }

// HostInterfaceGetParams are the parameters for hostinterface.get.
// HostInterfaceGetParams queries the list form of hostinterface.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type HostInterfaceGetParams struct {
	LimitSelects int `json:"limitSelects,omitempty"`

	Output                 Selection         `json:"output,omitzero"`
	Filter                 Filter            `json:"filter,omitzero"`
	Search                 Search            `json:"search,omitzero"`
	SearchByAny            bool              `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool              `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool              `json:"startSearch,omitempty"`
	ExcludeSearch          bool              `json:"excludeSearch,omitempty"`
	SortField              []string          `json:"sortfield,omitzero"`
	SortOrder              []string          `json:"sortorder,omitzero"`
	Limit                  int               `json:"limit,omitempty"`
	Editable               bool              `json:"editable,omitempty"`
	InterfaceIDs           []HostInterfaceID `json:"interfaceids,omitzero"`
	HostIDs                []HostID          `json:"hostids,omitzero"`
	TriggerIDs             []TriggerID       `json:"triggerids,omitzero"`
	ItemIDs                []ItemID          `json:"itemids,omitzero"`
	SelectItems            RelationSelection `json:"selectItems,omitempty"`
	SelectHosts            Selection         `json:"selectHosts,omitzero"`
}

// Get retrieves host interfaces matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/get
func (s HostInterfaceAPI) Get(ctx context.Context, params HostInterfaceGetParams) ([]HostInterface, error) {
	return getList[HostInterface](ctx, s.client, "hostinterface.get", params)
}

// Count returns the number of objects matching params.
func (s HostInterfaceAPI) Count(ctx context.Context, params HostInterfaceCountParams) (uint64, error) {
	return getCount(ctx, s.client, "hostinterface.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s HostInterfaceAPI) GetMap(ctx context.Context, params HostInterfaceGetParams) (map[HostInterfaceID]HostInterface, error) {
	return getMap[HostInterfaceID, HostInterface](ctx, s.client, "hostinterface.get", "interfaceid", params)
}

// Create creates host interfaces and returns the new interface ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/create
func (s HostInterfaceAPI) Create(ctx context.Context, interfaces ...HostInterfaceCreateParams) (IDReceipt[HostInterfaceID], error) {
	return mutateIDs[HostInterfaceID](ctx, s.client, "hostinterface.create", "interfaceids", interfaces)
}

// Update updates host interfaces and returns the affected interface ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/update
func (s HostInterfaceAPI) Update(ctx context.Context, interfaces ...HostInterfaceUpdateParams) (IDReceipt[HostInterfaceID], error) {
	return updateIDs[HostInterfaceID](ctx, s.client, "hostinterface.update", "interfaceids", interfaces)
}

// Delete deletes host interfaces by id and returns the deleted interface ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/delete
func (s HostInterfaceAPI) Delete(ctx context.Context, interfaceIDs ...HostInterfaceID) (IDReceipt[HostInterfaceID], error) {
	return deleteIDs(ctx, s.client, "hostinterface.delete", "interfaceids", interfaceIDs)
}

// HostInterfaceMassAddParams are the parameters for hostinterface.massadd.
type HostInterfaceMassAddParams struct {
	Hosts      []HostRef            `json:"hosts"`
	Interfaces []HostInterfaceInput `json:"interfaces"`
}

func (p HostInterfaceMassAddParams) validate() error {
	if len(p.Hosts) == 0 || len(p.Interfaces) == 0 {
		return ValidationError("hostinterface.massadd requires hosts and interfaces")
	}
	for _, host := range p.Hosts {
		if err := host.validate(); err != nil {
			return err
		}
	}
	for _, item := range p.Interfaces {
		if err := item.validate(); err != nil {
			return err
		}
	}
	return nil
}

// MassAdd adds interfaces to the given hosts and returns the new interface ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/massadd
func (s HostInterfaceAPI) MassAdd(ctx context.Context, params HostInterfaceMassAddParams) (IDReceipt[HostInterfaceID], error) {
	return mutateObjectIDs[HostInterfaceID](ctx, s.client, "hostinterface.massadd", "interfaceids", params, false)
}

// HostInterfaceMassRemoveParams are the parameters for hostinterface.massremove.
type HostInterfaceMassRemoveParams struct {
	HostIDs    []HostID                  `json:"hostids"`
	Interfaces []HostInterfaceMatchInput `json:"interfaces"`
}

func (p HostInterfaceMassRemoveParams) validate() error {
	if len(p.HostIDs) == 0 || len(p.Interfaces) == 0 {
		return ValidationError("hostinterface.massremove requires host ids and interfaces")
	}
	for _, id := range p.HostIDs {
		if err := requireWriteID(id, "HostInterfaceMassRemoveParams.HostIDs"); err != nil {
			return err
		}
	}
	for _, item := range p.Interfaces {
		if err := item.validate(); err != nil {
			return err
		}
	}
	return nil
}

// MassRemove removes the given interfaces from the hosts and returns the
// affected interface ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/massremove
func (s HostInterfaceAPI) MassRemove(ctx context.Context, params HostInterfaceMassRemoveParams) (IDReceipt[HostInterfaceID], error) {
	return mutateObjectIDs[HostInterfaceID](ctx, s.client, "hostinterface.massremove", "interfaceids", params, true)
}

// ReplaceHostInterfaces replaces all interfaces on a host with the given set and
// returns the resulting interface ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/replacehostinterfaces
func (s HostInterfaceAPI) ReplaceHostInterfaces(ctx context.Context, params HostInterfaceReplaceParams) (IDReceipt[HostInterfaceID], error) {
	return mutateObjectIDs[HostInterfaceID](ctx, s.client, "hostinterface.replacehostinterfaces", "interfaceids", params, true)
}
