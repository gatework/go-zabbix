package zabbix

import "encoding/json"

// MapElementTarget specifies what a network map element represents.
// Use HostRef, HostGroupRef, MapRef, MapTriggers or MapImage.
type MapElementTarget interface {
	mapElementTarget()
}

// MapRef selects a single nested map.
type MapRef struct {
	SysmapID MapID `json:"sysmapid"`
}

// MapTriggers selects one or more triggers, preserving display order.
type MapTriggers []TriggerRef

// MapImage displays only the element icon, with no resource association.
type MapImage struct{}

func (HostRef) mapElementTarget()      {}
func (HostGroupRef) mapElementTarget() {}
func (MapRef) mapElementTarget()       {}
func (MapTriggers) mapElementTarget()  {}
func (MapImage) mapElementTarget()     {}

// MarshalJSON derives both the element type and the shape of its references.
// The local ID used by links stays independent of the referenced resource.
func (p MapElementInput) MarshalJSON() ([]byte, error) {
	kind, refs, err := mapTargetFields(p.Target)
	if err != nil {
		return nil, err
	}
	type fields MapElementInput
	return json.Marshal(struct {
		fields
		ElementType int `json:"elementtype"`
		Elements    any `json:"elements,omitempty"`
	}{fields(p), kind, refs})
}

// Match concrete targets before touching their fields to reject typed nils
// and unrelated structs embedding one of the accepted reference types.
func mapTargetFields(target MapElementTarget) (int, any, error) {
	switch r := target.(type) {
	case HostRef:
		return 0, []HostRef{r}, r.validate()
	case *HostRef:
		if r != nil {
			return mapTargetFields(*r)
		}
	case MapRef:
		return 1, []MapRef{r}, requireWriteID(r.SysmapID, "sysmapid")
	case *MapRef:
		if r != nil {
			return mapTargetFields(*r)
		}
	case MapTriggers:
		if len(r) == 0 {
			return 0, nil, ValidationError("map trigger target requires at least one trigger")
		}
		return 2, r, checkLinks(r)
	case *MapTriggers:
		if r != nil {
			return mapTargetFields(*r)
		}
	case HostGroupRef:
		return 3, []HostGroupRef{r}, r.validate()
	case *HostGroupRef:
		if r != nil {
			return mapTargetFields(*r)
		}
	case MapImage:
		return 4, nil, nil
	case *MapImage:
		if r != nil {
			return mapTargetFields(*r)
		}
	}
	return 0, nil, ValidationError("map element requires a supported target")
}

func (p MapElementInput) validate() error {
	if _, _, err := mapTargetFields(p.Target); err != nil {
		return err
	}
	if err := requireWriteID(p.IconIDOff, "iconid_off"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.IconIDOn, "iconid_on"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.IconIDDisabled, "iconid_disabled"); err != nil {
		return err
	}
	if err := validateDefaultRef(p.IconIDMaintenance, "iconid_maintenance"); err != nil {
		return err
	}
	for _, tag := range p.Tags {
		if tag.Tag == "" || outsideWriteRange(tag.Operator, 0, 5) {
			return ValidationError("invalid map element tag")
		}
	}
	for _, link := range p.URLs {
		if link.Name == nil || *link.Name == "" || link.URL == nil || *link.URL == "" {
			return ValidationError("map element URLs require a name and URL")
		}
	}
	return nil
}

// Links use caller-defined element IDs. Existing elements are resolved by
// Zabbix when a partial update omits the element list.
func validateMapTopology(elements []MapElementInput, links []MapLinkInput, create bool) error {
	if err := checkLinks(elements); err != nil {
		return err
	}
	if err := checkLinks(links); err != nil {
		return err
	}
	if !create && elements == nil {
		return nil
	}
	ids := make(map[MapElementID]bool, len(elements))
	for _, element := range elements {
		if element.SelementID == nil {
			continue
		}
		id := *element.SelementID
		if id == "" || ids[id] {
			return ValidationError("map element identifiers must be non-empty and distinct")
		}
		ids[id] = true
	}
	for _, link := range links {
		if !ids[link.SelementID1] || !ids[link.SelementID2] {
			return ValidationError("map link refers to a missing element")
		}
	}
	return nil
}
