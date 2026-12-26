package zabbix

import "context"

// AutoregistrationAPI wraps the "autoregistration" API namespace, a global
// singleton with only get and update.
type AutoregistrationAPI struct{ client *Client }

// Autoregistration returns the autoregistration service.
func (c *Client) Autoregistration() AutoregistrationAPI { return AutoregistrationAPI{c} }

// Autoregistration object (global active-agent autoregistration settings). On update
// the TLSPSKIdentity and TLSPSK fields may also be supplied.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/autoregistration/object
type Autoregistration struct {
	TLSAccept      string `json:"tls_accept,omitempty"`
	TLSPSKIdentity string `json:"tls_psk_identity,omitempty"`
	TLSPSK         string `json:"tls_psk,omitempty"`
}

// Get retrieves the global autoregistration settings.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/autoregistration/get
func (s AutoregistrationAPI) Get(ctx context.Context) (*Autoregistration, error) {
	return s.GetFields(ctx, Extend())
}

// GetFields retrieves selected singleton properties using Fields or Extend.
func (s AutoregistrationAPI) GetFields(ctx context.Context, output Selection) (*Autoregistration, error) {
	return getSingleton[Autoregistration](ctx, s.client, "autoregistration.get", output)
}

// Update updates global autoregistration settings and requires a true result.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/autoregistration/update
func (s AutoregistrationAPI) Update(ctx context.Context, params AutoregistrationUpdateParams) error {
	return mutateSetting(ctx, s.client, "autoregistration.update", params)
}
