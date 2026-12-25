package zabbix

// UserGroupRightInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/object
type UserGroupRightInput struct {
	Permission int    `json:"permission"`
	ID         string `json:"id"`
}

func (p UserGroupRightInput) validate() error {
	if err := requireWriteID(p.ID, "UserGroupRightInput.ID"); err != nil {
		return err
	}
	return nil
}

// UserGroupTagInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/object
type UserGroupTagInput struct {
	GroupID string  `json:"groupid"`
	Tag     *string `json:"tag,omitempty"`
	Value   *string `json:"value,omitempty"`
}

func (p UserGroupTagInput) validate() error {
	if err := requireWriteID(p.GroupID, "UserGroupTagInput.GroupID"); err != nil {
		return err
	}
	return nil
}

// UserMediaInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/object
type UserMediaInput struct {
	MediaTypeID string          `json:"mediatypeid"`
	SendTo      MediaRecipients `json:"sendto"`
	Active      *int            `json:"active,omitempty"`
	Severity    *int            `json:"severity,omitempty"`
	Period      *string         `json:"period,omitempty"`
}

func (p UserMediaInput) validate() error {
	if err := requireWriteID(p.MediaTypeID, "UserMediaInput.MediaTypeID"); err != nil {
		return err
	}
	if p.SendTo.values == nil {
		return ValidationError("usermediainput.sendto is required")
	}

	return nil
}

// ServiceAccessTagInput sets a role's service access tag condition.
// An empty Tag with an omitted or empty Value clears the condition.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type ServiceAccessTagInput struct {
	Tag   string  `json:"tag"`
	Value *string `json:"value,omitempty"`
}

func (p ServiceAccessTagInput) validate() error {
	if p.Tag == "" && p.Value != nil && *p.Value != "" {
		return ValidationError("serviceaccesstaginput.value must be empty when tag is empty")
	}
	return nil
}

// RoleRulesInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type RoleRulesInput struct {
	ProfileRedirectEnforce      *int              `json:"profile.redirect.enforce,omitempty"`
	ProfileRedirectURL          *string           `json:"profile.redirect.url,omitempty"`
	DevicesAccess               *int              `json:"devices.access,omitempty"`
	DevicesActions              []RoleActionInput `json:"devices.actions,omitzero"`
	DevicesActionsDefaultAccess *int              `json:"devices.actions.default_access,omitempty"`

	UI                   []RoleUIInput          `json:"ui,omitzero"`
	UIDefaultAccess      *int                   `json:"ui.default_access,omitempty"`
	ServicesReadMode     *int                   `json:"services.read.mode,omitempty"`
	ServicesReadList     []ServiceRef           `json:"services.read.list,omitzero"`
	ServicesReadTag      *ServiceAccessTagInput `json:"services.read.tag,omitempty"`
	ServicesWriteMode    *int                   `json:"services.write.mode,omitempty"`
	ServicesWriteList    []ServiceRef           `json:"services.write.list,omitzero"`
	ServicesWriteTag     *ServiceAccessTagInput `json:"services.write.tag,omitempty"`
	Modules              []RoleModuleInput      `json:"modules,omitzero"`
	ModulesDefaultAccess *int                   `json:"modules.default_access,omitempty"`
	APIAccess            *int                   `json:"api.access,omitempty"`
	APIMode              *int                   `json:"api.mode,omitempty"`
	API                  []string               `json:"api,omitzero"`
	Actions              []RoleActionInput      `json:"actions,omitzero"`
	ActionsDefaultAccess *int                   `json:"actions.default_access,omitempty"`
}

func (p RoleRulesInput) validate() error {
	for _, value := range p.DevicesActions {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.UI {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.ServicesReadList {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.ServicesReadTag != nil {
		if err := p.ServicesReadTag.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.ServicesWriteList {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if p.ServicesWriteTag != nil {
		if err := p.ServicesWriteTag.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Modules {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Actions {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// RoleUIInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type RoleUIInput struct {
	Name   string `json:"name"`
	Status *int   `json:"status,omitempty"`
}

func (p RoleUIInput) validate() error {
	if p.Name == "" {
		return ValidationError("roleuiinput.name is required")
	}
	return nil
}

// RoleModuleInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type RoleModuleInput struct {
	ModuleID string `json:"moduleid"`
	Status   *int   `json:"status,omitempty"`
}

func (p RoleModuleInput) validate() error {
	if err := requireWriteID(p.ModuleID, "RoleModuleInput.ModuleID"); err != nil {
		return err
	}
	return nil
}

// RoleActionInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type RoleActionInput struct {
	Name   string `json:"name"`
	Status *int   `json:"status,omitempty"`
}

func (p RoleActionInput) validate() error {
	if p.Name == "" {
		return ValidationError("roleactioninput.name is required")
	}
	return nil
}

// ProvisioningGroupInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/object
type ProvisioningGroupInput struct {
	Name       string         `json:"name"`
	RoleID     string         `json:"roleid"`
	UserGroups []UserGroupRef `json:"user_groups"`
}

func (p ProvisioningGroupInput) validate() error {
	if p.Name == "" {
		return ValidationError("provisioninggroupinput.name is required")
	}
	if err := requireWriteID(p.RoleID, "ProvisioningGroupInput.RoleID"); err != nil {
		return err
	}
	if len(p.UserGroups) == 0 {
		return ValidationError("provisioninggroupinput.usergroups must not be empty")
	}
	for _, value := range p.UserGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// ProvisioningMediaInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/object
type ProvisioningMediaInput struct {
	Name        string  `json:"name"`
	MediaTypeID string  `json:"mediatypeid"`
	Attribute   string  `json:"attribute"`
	Active      *int    `json:"active,omitempty"`
	Severity    *int    `json:"severity,omitempty"`
	Period      *string `json:"period,omitempty"`
}

func (p ProvisioningMediaInput) validate() error {
	if p.Name == "" {
		return ValidationError("provisioningmediainput.name is required")
	}
	if err := requireWriteID(p.MediaTypeID, "ProvisioningMediaInput.MediaTypeID"); err != nil {
		return err
	}
	if p.Attribute == "" {
		return ValidationError("provisioningmediainput.attribute is required")
	}
	return nil
}

// UserGroupCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/object
type UserGroupCreateParams struct {
	ProxyMode      *int             `json:"proxy_mode,omitempty"`
	ProxyGroupMode *int             `json:"proxy_group_mode,omitempty"`
	Proxies        []ProxyRef       `json:"proxies,omitzero"`
	ProxyGroups    []ProxyGroupRef  `json:"proxy_groups,omitzero"`
	APMFilters     []APMFilterInput `json:"apm_filters,omitzero"`

	Name                string                `json:"name"`
	GUIAccess           *int                  `json:"gui_access,omitempty"`
	UsersStatus         *int                  `json:"users_status,omitempty"`
	DebugMode           *int                  `json:"debug_mode,omitempty"`
	UserDirectoryID     *string               `json:"userdirectoryid,omitempty"`
	MFAStatus           *int                  `json:"mfa_status,omitempty"`
	MFAID               *string               `json:"mfaid,omitempty"`
	TagFilters          []UserGroupTagInput   `json:"tag_filters,omitzero"`
	Users               []UserRef             `json:"users,omitzero"`
	HostGroupRights     []UserGroupRightInput `json:"hostgroup_rights,omitzero"`
	TemplateGroupRights []UserGroupRightInput `json:"templategroup_rights,omitzero"`
}

func (p UserGroupCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("usergroupcreateparams.name is required")
	}
	for _, value := range p.TagFilters {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Users {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.HostGroupRights {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.TemplateGroupRights {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// UserGroupUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/object
type UserGroupUpdateParams struct {
	ProxyMode      *int             `json:"proxy_mode,omitempty"`
	ProxyGroupMode *int             `json:"proxy_group_mode,omitempty"`
	Proxies        []ProxyRef       `json:"proxies,omitzero"`
	ProxyGroups    []ProxyGroupRef  `json:"proxy_groups,omitzero"`
	APMFilters     []APMFilterInput `json:"apm_filters,omitzero"`

	UsrGrpID            string                `json:"usrgrpid"`
	Name                *string               `json:"name,omitempty"`
	GUIAccess           *int                  `json:"gui_access,omitempty"`
	UsersStatus         *int                  `json:"users_status,omitempty"`
	DebugMode           *int                  `json:"debug_mode,omitempty"`
	UserDirectoryID     *string               `json:"userdirectoryid,omitempty"`
	MFAStatus           *int                  `json:"mfa_status,omitempty"`
	MFAID               *string               `json:"mfaid,omitempty"`
	TagFilters          []UserGroupTagInput   `json:"tag_filters,omitzero"`
	Users               []UserRef             `json:"users,omitzero"`
	HostGroupRights     []UserGroupRightInput `json:"hostgroup_rights,omitzero"`
	TemplateGroupRights []UserGroupRightInput `json:"templategroup_rights,omitzero"`
}

func (p UserGroupUpdateParams) validate() error {
	if err := requireWriteID(p.UsrGrpID, "UserGroupUpdateParams.UsrGrpID"); err != nil {
		return err
	}
	for _, value := range p.TagFilters {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Users {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.HostGroupRights {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.TemplateGroupRights {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p UserGroupUpdateParams) writeID() string { return p.UsrGrpID }

// TokenCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/token/object
type TokenCreateParams struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	UserID      *string `json:"userid,omitempty"`
	Status      *int    `json:"status,omitempty"`
	ExpiresAt   *int64  `json:"expires_at,omitempty"`
}

func (p TokenCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("tokencreateparams.name is required")
	}
	return nil
}

// TokenUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/token/object
type TokenUpdateParams struct {
	TokenID     string  `json:"tokenid"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *int    `json:"status,omitempty"`
	ExpiresAt   *int64  `json:"expires_at,omitempty"`
}

func (p TokenUpdateParams) validate() error {
	if err := requireWriteID(p.TokenID, "TokenUpdateParams.TokenID"); err != nil {
		return err
	}
	return nil
}

func (p TokenUpdateParams) writeID() string { return p.TokenID }

// UserCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/object
type UserCreateParams struct {
	DefaultMaintenancePeriod *string `json:"default_maintenance_period,omitempty"`

	Username    string           `json:"username"`
	Passwd      *string          `json:"passwd,omitempty"`
	RoleID      *string          `json:"roleid,omitempty"`
	Autologin   *int             `json:"autologin,omitempty"`
	Autologout  *string          `json:"autologout,omitempty"`
	Lang        *string          `json:"lang,omitempty"`
	Name        *string          `json:"name,omitempty"`
	Refresh     *string          `json:"refresh,omitempty"`
	RowsPerPage *int             `json:"rows_per_page,omitempty"`
	Surname     *string          `json:"surname,omitempty"`
	Theme       *string          `json:"theme,omitempty"`
	URL         *string          `json:"url,omitempty"`
	Timezone    *string          `json:"timezone,omitempty"`
	UserGroups  []UserGroupRef   `json:"usrgrps,omitzero"`
	Medias      []UserMediaInput `json:"medias,omitzero"`
}

func (p UserCreateParams) validate() error {
	if p.Username == "" {
		return ValidationError("usercreateparams.username is required")
	}
	for _, value := range p.UserGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Medias {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// UserUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/object
type UserUpdateParams struct {
	DefaultMaintenancePeriod *string `json:"default_maintenance_period,omitempty"`

	UserID          string           `json:"userid"`
	Username        *string          `json:"username,omitempty"`
	Passwd          *string          `json:"passwd,omitempty"`
	RoleID          *string          `json:"roleid,omitempty"`
	Autologin       *int             `json:"autologin,omitempty"`
	Autologout      *string          `json:"autologout,omitempty"`
	Lang            *string          `json:"lang,omitempty"`
	Name            *string          `json:"name,omitempty"`
	Refresh         *string          `json:"refresh,omitempty"`
	RowsPerPage     *int             `json:"rows_per_page,omitempty"`
	Surname         *string          `json:"surname,omitempty"`
	Theme           *string          `json:"theme,omitempty"`
	URL             *string          `json:"url,omitempty"`
	Timezone        *string          `json:"timezone,omitempty"`
	UserGroups      []UserGroupRef   `json:"usrgrps,omitzero"`
	Medias          []UserMediaInput `json:"medias,omitzero"`
	CurrentPassword *string          `json:"current_passwd,omitempty"`
}

func (p UserUpdateParams) validate() error {
	if err := requireWriteID(p.UserID, "UserUpdateParams.UserID"); err != nil {
		return err
	}
	for _, value := range p.UserGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.Medias {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p UserUpdateParams) writeID() string { return p.UserID }

// MFACreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/object
type MFACreateParams struct {
	Type         *int    `json:"type,omitempty"`
	Name         string  `json:"name"`
	HashFunction *int    `json:"hash_function,omitempty"`
	CodeLength   *int    `json:"code_length,omitempty"`
	APIHostname  *string `json:"api_hostname,omitempty"`
	ClientID     *string `json:"clientid,omitempty"`
	ClientSecret *string `json:"client_secret,omitempty"`
}

func (p MFACreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("mfacreateparams.name is required")
	}
	return nil
}

// MFAUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mfa/object
type MFAUpdateParams struct {
	MFAID        string  `json:"mfaid"`
	Type         *int    `json:"type,omitempty"`
	Name         *string `json:"name,omitempty"`
	HashFunction *int    `json:"hash_function,omitempty"`
	CodeLength   *int    `json:"code_length,omitempty"`
	APIHostname  *string `json:"api_hostname,omitempty"`
	ClientID     *string `json:"clientid,omitempty"`
	ClientSecret *string `json:"client_secret,omitempty"`
}

func (p MFAUpdateParams) validate() error {
	if err := requireWriteID(p.MFAID, "MFAUpdateParams.MFAID"); err != nil {
		return err
	}
	return nil
}

func (p MFAUpdateParams) writeID() string { return p.MFAID }

// RoleCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type RoleCreateParams struct {
	Name  string          `json:"name"`
	Type  int             `json:"type"`
	Rules *RoleRulesInput `json:"rules,omitempty"`
}

func (p RoleCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("rolecreateparams.name is required")
	}
	if p.Rules != nil {
		if err := p.Rules.validate(); err != nil {
			return err
		}
	}
	return nil
}

// RoleUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type RoleUpdateParams struct {
	RoleID string          `json:"roleid"`
	Name   *string         `json:"name,omitempty"`
	Type   *int            `json:"type,omitempty"`
	Rules  *RoleRulesInput `json:"rules,omitempty"`
}

func (p RoleUpdateParams) validate() error {
	if err := requireWriteID(p.RoleID, "RoleUpdateParams.RoleID"); err != nil {
		return err
	}
	if p.Rules != nil {
		if err := p.Rules.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p RoleUpdateParams) writeID() string { return p.RoleID }

// UserDirectoryCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/object
type UserDirectoryCreateParams struct {
	GroupFilter         *string `json:"group_filter,omitempty"`
	GroupMember         *string `json:"group_member,omitempty"`
	GroupMembership     *string `json:"group_membership,omitempty"`
	UserRefAttr         *string `json:"user_ref_attr,omitempty"`
	EncryptNameID       *int    `json:"encrypt_nameid,omitempty"`
	EncryptAssertions   *int    `json:"encrypt_assertions,omitempty"`
	NameIDFormat        *string `json:"nameid_format,omitempty"`
	SCIMStatus          *int    `json:"scim_status,omitempty"`
	SignAssertions      *int    `json:"sign_assertions,omitempty"`
	SignAuthnRequests   *int    `json:"sign_authn_requests,omitempty"`
	SignMessages        *int    `json:"sign_messages,omitempty"`
	SignLogoutRequests  *int    `json:"sign_logout_requests,omitempty"`
	SignLogoutResponses *int    `json:"sign_logout_responses,omitempty"`
	IDPCertificate      *string `json:"idp_certificate,omitempty"`
	SPPrivateKey        *string `json:"sp_private_key,omitempty"`
	SPCertificate       *string `json:"sp_certificate,omitempty"`

	Name              *string                  `json:"name,omitempty"`
	IDPType           int                      `json:"idp_type"`
	ProvisionStatus   *int                     `json:"provision_status,omitempty"`
	Description       *string                  `json:"description,omitempty"`
	Host              *string                  `json:"host,omitempty"`
	Port              *int                     `json:"port,omitempty"`
	BaseDN            *string                  `json:"base_dn,omitempty"`
	SearchAttribute   *string                  `json:"search_attribute,omitempty"`
	BindDN            *string                  `json:"bind_dn,omitempty"`
	StartTLS          *int                     `json:"start_tls,omitempty"`
	SearchFilter      *string                  `json:"search_filter,omitempty"`
	GroupBaseDN       *string                  `json:"group_basedn,omitempty"`
	UserUsername      *string                  `json:"user_username,omitempty"`
	UserLastname      *string                  `json:"user_lastname,omitempty"`
	IDPEntityID       *string                  `json:"idp_entityid,omitempty"`
	SSOURL            *string                  `json:"sso_url,omitempty"`
	SLOURL            *string                  `json:"slo_url,omitempty"`
	UsernameAttribute *string                  `json:"username_attribute,omitempty"`
	SPEntityID        *string                  `json:"sp_entityid,omitempty"`
	BindPassword      *string                  `json:"bind_password,omitempty"`
	GroupName         *string                  `json:"group_name,omitempty"`
	ProvisionGroups   []ProvisioningGroupInput `json:"provision_groups,omitzero"`
	ProvisionMedia    []ProvisioningMediaInput `json:"provision_media,omitzero"`
}

func (p UserDirectoryCreateParams) validate() error {
	for _, value := range p.ProvisionGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.ProvisionMedia {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// UserDirectoryUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/userdirectory/object
type UserDirectoryUpdateParams struct {
	GroupFilter         *string `json:"group_filter,omitempty"`
	GroupMember         *string `json:"group_member,omitempty"`
	GroupMembership     *string `json:"group_membership,omitempty"`
	UserRefAttr         *string `json:"user_ref_attr,omitempty"`
	EncryptNameID       *int    `json:"encrypt_nameid,omitempty"`
	EncryptAssertions   *int    `json:"encrypt_assertions,omitempty"`
	NameIDFormat        *string `json:"nameid_format,omitempty"`
	SCIMStatus          *int    `json:"scim_status,omitempty"`
	SignAssertions      *int    `json:"sign_assertions,omitempty"`
	SignAuthnRequests   *int    `json:"sign_authn_requests,omitempty"`
	SignMessages        *int    `json:"sign_messages,omitempty"`
	SignLogoutRequests  *int    `json:"sign_logout_requests,omitempty"`
	SignLogoutResponses *int    `json:"sign_logout_responses,omitempty"`
	IDPCertificate      *string `json:"idp_certificate,omitempty"`
	SPPrivateKey        *string `json:"sp_private_key,omitempty"`
	SPCertificate       *string `json:"sp_certificate,omitempty"`

	UserDirectoryID   string                   `json:"userdirectoryid"`
	Name              *string                  `json:"name,omitempty"`
	IDPType           *int                     `json:"idp_type,omitempty"`
	ProvisionStatus   *int                     `json:"provision_status,omitempty"`
	Description       *string                  `json:"description,omitempty"`
	Host              *string                  `json:"host,omitempty"`
	Port              *int                     `json:"port,omitempty"`
	BaseDN            *string                  `json:"base_dn,omitempty"`
	SearchAttribute   *string                  `json:"search_attribute,omitempty"`
	BindDN            *string                  `json:"bind_dn,omitempty"`
	StartTLS          *int                     `json:"start_tls,omitempty"`
	SearchFilter      *string                  `json:"search_filter,omitempty"`
	GroupBaseDN       *string                  `json:"group_basedn,omitempty"`
	UserUsername      *string                  `json:"user_username,omitempty"`
	UserLastname      *string                  `json:"user_lastname,omitempty"`
	IDPEntityID       *string                  `json:"idp_entityid,omitempty"`
	SSOURL            *string                  `json:"sso_url,omitempty"`
	SLOURL            *string                  `json:"slo_url,omitempty"`
	UsernameAttribute *string                  `json:"username_attribute,omitempty"`
	SPEntityID        *string                  `json:"sp_entityid,omitempty"`
	BindPassword      *string                  `json:"bind_password,omitempty"`
	GroupName         *string                  `json:"group_name,omitempty"`
	ProvisionGroups   []ProvisioningGroupInput `json:"provision_groups,omitzero"`
	ProvisionMedia    []ProvisioningMediaInput `json:"provision_media,omitzero"`
}

func (p UserDirectoryUpdateParams) validate() error {
	if err := requireWriteID(p.UserDirectoryID, "UserDirectoryUpdateParams.UserDirectoryID"); err != nil {
		return err
	}
	for _, value := range p.ProvisionGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.ProvisionMedia {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p UserDirectoryUpdateParams) writeID() string { return p.UserDirectoryID }
