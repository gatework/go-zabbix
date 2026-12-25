package zabbix

import "strings"

// HostRef identifies an existing object in a write operation.
type HostRef struct {
	HostID string `json:"hostid"`
}

func (p HostRef) validate() error { return requireWriteID(p.HostID, "HostRef.HostID") }

// HostGroupRef identifies an existing object in a write operation.
type HostGroupRef struct {
	GroupID string `json:"groupid"`
}

func (p HostGroupRef) validate() error { return requireWriteID(p.GroupID, "HostGroupRef.GroupID") }

// TemplateGroupRef identifies an existing object in a write operation.
type TemplateGroupRef struct {
	GroupID string `json:"groupid"`
}

func (p TemplateGroupRef) validate() error {
	return requireWriteID(p.GroupID, "TemplateGroupRef.GroupID")
}

// TemplateRef identifies an existing object in a write operation.
type TemplateRef struct {
	TemplateID string `json:"templateid"`
}

func (p TemplateRef) validate() error { return requireWriteID(p.TemplateID, "TemplateRef.TemplateID") }

// UserRef identifies an existing object in a write operation.
type UserRef struct {
	UserID string `json:"userid"`
}

func (p UserRef) validate() error { return requireWriteID(p.UserID, "UserRef.UserID") }

// UserGroupRef identifies an existing object in a write operation.
type UserGroupRef struct {
	UsrGrpID string `json:"usrgrpid"`
}

func (p UserGroupRef) validate() error { return requireWriteID(p.UsrGrpID, "UserGroupRef.UsrGrpID") }

// ServiceRef identifies an existing object in a write operation.
type ServiceRef struct {
	ServiceID string `json:"serviceid"`
}

func (p ServiceRef) validate() error { return requireWriteID(p.ServiceID, "ServiceRef.ServiceID") }

// TriggerRef identifies an existing object in a write operation.
type TriggerRef struct {
	TriggerID string `json:"triggerid"`
}

func (p TriggerRef) validate() error { return requireWriteID(p.TriggerID, "TriggerRef.TriggerID") }

// ScriptRef identifies an existing object in a write operation.
type ScriptRef struct {
	ScriptID string `json:"scriptid"`
}

func (p ScriptRef) validate() error { return requireWriteID(p.ScriptID, "ScriptRef.ScriptID") }

// TagInput contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object
type TagInput struct {
	Tag   string  `json:"tag"`
	Value *string `json:"value,omitempty"`
}

func (p TagInput) validate() error {
	if p.Tag == "" {
		return ValidationError("taginput.tag is required")
	}
	return nil
}

// requireWriteID accepts decimal wire IDs without converting through a machine integer.
func requireWriteID(id, field string) error {
	nonzero := false
	for _, c := range id {
		if c < '0' || c > '9' {
			return ValidationError(strings.ToLower(field) + " must be a positive decimal id")
		}
		nonzero = nonzero || c != '0'
	}
	if !nonzero {
		return ValidationError(strings.ToLower(field) + " must be a positive decimal id")
	}
	return nil
}
