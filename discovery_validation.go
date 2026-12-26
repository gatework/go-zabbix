package zabbix

// Rule and rule-prototype writes replace their nested configuration in full.
func validateLLDRule(filter *DiscoveryFilterInput, paths []LLDMacroPathInput, steps []DiscoveryPreprocessingInput, overrides []LLDOverrideInput) error {
	if filter != nil {
		if err := filter.validate(); err != nil {
			return err
		}
	}
	if err := checkLinks(paths); err != nil {
		return err
	}
	if err := checkLinks(steps); err != nil {
		return err
	}
	names := make(map[string]bool, len(overrides))
	positions := make(map[int]bool, len(overrides))
	for _, override := range overrides {
		if err := override.validate(); err != nil {
			return err
		}
		if names[*override.Name] || positions[*override.Step] {
			return ValidationError("override names and positions must be unique")
		}
		names[*override.Name], positions[*override.Step] = true, true
	}
	return nil
}

func (p LLDOverrideInput) validate() error {
	if p.Name == nil || *p.Name == "" || p.Step == nil || *p.Step < 1 {
		return ValidationError("an override requires a name and positive step")
	}
	if p.Stop != nil && *p.Stop != 0 && *p.Stop != 1 {
		return ValidationError("invalid override stop flag")
	}
	if p.Filter != nil {
		if err := p.Filter.validate(); err != nil {
			return err
		}
	}
	return checkLinks(p.Operations)
}

func (p LLDOperationInput) validate() error {
	if p.Operationobject == nil || *p.Operationobject < 0 || *p.Operationobject > 4 {
		return ValidationError("unknown discovery override object")
	}
	if p.Operator != nil && (*p.Operator < 0 || *p.Operator > 3 && *p.Operator != 8 && *p.Operator != 9) {
		return ValidationError("invalid discovery override operator")
	}
	if p.Opstatus != nil && !validLLDFlag(p.Opstatus.Status) || p.Opdiscover != nil && !validLLDFlag(p.Opdiscover.Discover) {
		return ValidationError("invalid discovery override flag")
	}
	if p.Opseverity != nil && (*p.Operationobject != 1 || p.Opseverity.Severity == nil || !Severity(*p.Opseverity.Severity).Valid()) {
		return ValidationError("a valid severity is required for a trigger override")
	}
	if p.Opperiod != nil && (p.Opperiod.Delay == nil || *p.Opperiod.Delay == "") ||
		p.Ophistory != nil && (p.Ophistory.History == nil || *p.Ophistory.History == "") ||
		p.Optrends != nil && (p.Optrends.Trends == nil || *p.Optrends.Trends == "") {
		return ValidationError("discovery override intervals must not be empty")
	}
	return p.validateLinks()
}

func validLLDFlag(value *int) bool { return value != nil && (*value == 0 || *value == 1) }

func (p LLDOperationInput) validateLinks() error {
	for _, tag := range p.Optag {
		if tag.Tag == nil || *tag.Tag == "" {
			return ValidationError("an override tag name is required")
		}
	}
	if (len(p.Optemplate) > 0 || p.Opinventory != nil) && *p.Operationobject != 3 {
		return ValidationError("templates and inventory overrides require a host prototype")
	}
	for _, template := range p.Optemplate {
		if template.TemplateID == nil {
			return ValidationError("missing override template id")
		}
		if err := requireWriteID(*template.TemplateID, "templateid"); err != nil {
			return err
		}
	}
	if inv := p.Opinventory; inv != nil && (inv.InventoryMode == nil || *inv.InventoryMode < -1 || *inv.InventoryMode > 1) {
		return ValidationError("invalid inventory override")
	}
	return nil
}

func (p DiscoveryFilterInput) validate() error {
	if p.Conditions == nil || p.EvalType < 0 || p.EvalType > 3 {
		return ValidationError("discovery filters require conditions and a supported evaluation type")
	}
	if err := checkLinks(p.Conditions); err != nil {
		return err
	}
	if p.EvalType != 3 {
		return nil
	}
	if p.Formula == nil || *p.Formula == "" || len(p.Conditions) == 0 {
		return ValidationError("custom discovery filters require a formula and conditions")
	}
	seen := make(map[string]bool, len(p.Conditions))
	for _, condition := range p.Conditions {
		if condition.FormulaID == nil || *condition.FormulaID == "" || seen[*condition.FormulaID] {
			return ValidationError("custom discovery filters require unique formula ids")
		}
		for _, c := range *condition.FormulaID {
			if c < 'A' || c > 'Z' {
				return ValidationError("formula ids must contain only uppercase letters")
			}
		}
		seen[*condition.FormulaID] = true
	}
	return nil
}

func (p DiscoveryConditionInput) validate() error {
	if p.Macro == "" {
		return ValidationError("discovery condition requires an LLD macro")
	}
	if p.Operator == nil || *p.Operator == 8 || *p.Operator == 9 {
		if p.Value == nil {
			return ValidationError("discovery regular expression requires a value")
		}
	} else if *p.Operator != 12 && *p.Operator != 13 {
		return ValidationError("unknown discovery filter operator")
	}
	return nil
}

// Network discovery checks are separate from the LLD rule model. A patch
// containing a dcheckid may retain properties stored by the server.
func validateNetworkCheck(kind int, key, community *string, uniq, redirect, hostSource, nameSource *int, newCheck bool) error {
	if kind < 0 || kind > 15 {
		return ValidationError("unknown network discovery check type")
	}
	keyed := kind == 9 || kind == 10 || kind == 11 || kind == 13
	if keyed && (newCheck && key == nil || key != nil && *key == "") {
		return ValidationError("network discovery agent checks require a key or OID")
	}
	if (kind == 10 || kind == 11) && (newCheck && community == nil || community != nil && *community == "") {
		return ValidationError("network discovery SNMP v1 and v2 checks require a community")
	}
	if uniq != nil && (!validLLDFlag(uniq) || *uniq == 1 && !keyed) {
		return ValidationError("invalid unique discovery check")
	}
	if redirect != nil && (!validLLDFlag(redirect) || *redirect == 1 && kind != 12) {
		return ValidationError("invalid ICMP redirect flag")
	}
	if hostSource != nil && (*hostSource < 1 || *hostSource > 3) || nameSource != nil && (*nameSource < 0 || *nameSource > 3) {
		return ValidationError("invalid discovery name source")
	}
	return nil
}
