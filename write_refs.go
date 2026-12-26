package zabbix

import "strings"

// HostRef identifies an existing object in a write operation.
type HostRef struct {
	HostID HostID `json:"hostid"`
}

func (p HostRef) validate() error { return requireWriteID(p.HostID, "HostRef.HostID") }

// HostGroupRef identifies an existing object in a write operation.
type HostGroupRef struct {
	GroupID HostGroupID `json:"groupid"`
}

func (p HostGroupRef) validate() error { return requireWriteID(p.GroupID, "HostGroupRef.GroupID") }

// TemplateGroupRef identifies an existing object in a write operation.
type TemplateGroupRef struct {
	GroupID TemplateGroupID `json:"groupid"`
}

func (p TemplateGroupRef) validate() error {
	return requireWriteID(p.GroupID, "TemplateGroupRef.GroupID")
}

// TemplateRef identifies an existing object in a write operation.
type TemplateRef struct {
	TemplateID TemplateID `json:"templateid"`
}

func (p TemplateRef) validate() error { return requireWriteID(p.TemplateID, "TemplateRef.TemplateID") }

// UserRef identifies an existing object in a write operation.
type UserRef struct {
	UserID UserID `json:"userid"`
}

func (p UserRef) validate() error { return requireWriteID(p.UserID, "UserRef.UserID") }

// UserGroupRef identifies an existing object in a write operation.
type UserGroupRef struct {
	UsrGrpID UserGroupID `json:"usrgrpid"`
}

func (p UserGroupRef) validate() error { return requireWriteID(p.UsrGrpID, "UserGroupRef.UsrGrpID") }

// ServiceRef identifies an existing object in a write operation.
type ServiceRef struct {
	ServiceID ServiceID `json:"serviceid"`
}

func (p ServiceRef) validate() error { return requireWriteID(p.ServiceID, "ServiceRef.ServiceID") }

// TriggerRef identifies an existing object in a write operation.
type TriggerRef struct {
	TriggerID TriggerID `json:"triggerid"`
}

func (p TriggerRef) validate() error { return requireWriteID(p.TriggerID, "TriggerRef.TriggerID") }

// ScriptRef identifies an existing object in a write operation.
type ScriptRef struct {
	ScriptID ScriptID `json:"scriptid"`
}

func (p ScriptRef) validate() error { return requireWriteID(p.ScriptID, "ScriptRef.ScriptID") }

// TagInput contains writable Zabbix fields.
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
func requireWriteID[I ~string](id I, field string) error {
	if !positiveDecimalID(id) {
		return ValidationError(strings.ToLower(field) + " must be a positive decimal id")
	}
	return nil
}

// positiveDecimalID is shared by request and response validation. The caller
// decides whether a bad ID is a local mistake or a protocol violation.
func positiveDecimalID[I ~string](id I) bool {
	nonzero := false
	for i := range len(id) {
		if id[i] < '0' || id[i] > '9' {
			return false
		}
		nonzero = nonzero || id[i] != '0'
	}
	return nonzero
}
