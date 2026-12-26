package zabbix

import "context"

// AuthenticationAPI wraps the "authentication" API namespace, a global singleton
// with only get and update.
type AuthenticationAPI struct{ client *Client }

// Authentication returns the authentication service.
func (c *Client) Authentication() AuthenticationAPI { return AuthenticationAPI{c} }

// Authentication object (global authentication settings).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/authentication/object
type Authentication struct {
	SAMLCaseSensitive string `json:"saml_case_sensitive,omitempty"`
	LDAPJITStatus     string `json:"ldap_jit_status,omitempty"`
	SAMLJITStatus     string `json:"saml_jit_status,omitempty"`

	AuthenticationType   string          `json:"authentication_type,omitempty"`
	HTTPAuthEnabled      string          `json:"http_auth_enabled,omitempty"`
	HTTPLoginForm        string          `json:"http_login_form,omitempty"`
	HTTPStripDomains     string          `json:"http_strip_domains,omitempty"`
	HTTPCaseSensitive    string          `json:"http_case_sensitive,omitempty"`
	LDAPAuthEnabled      string          `json:"ldap_auth_enabled,omitempty"`
	LDAPUserDirectoryID  UserDirectoryID `json:"ldap_userdirectoryid,omitempty"`
	LDAPCaseSensitive    string          `json:"ldap_case_sensitive,omitempty"`
	SAMLAuthEnabled      string          `json:"saml_auth_enabled,omitempty"`
	PasswdMinLength      string          `json:"passwd_min_length,omitempty"`
	PasswdCheckRules     string          `json:"passwd_check_rules,omitempty"`
	JITProvisionInterval string          `json:"jit_provision_interval,omitempty"`
	DisabledUsrGrpID     UserGroupID     `json:"disabled_usrgrpid,omitempty"`
	MFAStatus            string          `json:"mfa_status,omitempty"`
	MFAID                MFAID           `json:"mfaid,omitempty"`
}

// Get retrieves the global authentication settings.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/authentication/get
func (s AuthenticationAPI) Get(ctx context.Context) (*Authentication, error) {
	return s.GetFields(ctx, Extend())
}

// GetFields retrieves selected singleton properties using Fields or Extend.
func (s AuthenticationAPI) GetFields(ctx context.Context, output Selection) (*Authentication, error) {
	return getSingleton[Authentication](ctx, s.client, "authentication.get", output)
}

// Update updates the global authentication settings and returns the updated
// parameter names.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/authentication/update
func (s AuthenticationAPI) Update(ctx context.Context, params AuthenticationUpdateParams) (FieldReceipt, error) {
	return mutateFields(ctx, s.client, "authentication.update", params)
}
