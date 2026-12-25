package zabbix

// ReportUserInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type ReportUserInput struct {
	UserID       string  `json:"userid"`
	AccessUserID *string `json:"access_userid,omitempty"`
	Exclude      *int    `json:"exclude,omitempty"`
}

func (p ReportUserInput) validate() error {
	if err := requireWriteID(p.UserID, "ReportUserInput.UserID"); err != nil {
		return err
	}
	return nil
}

// ReportUserGroupInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type ReportUserGroupInput struct {
	UsrGrpID     string  `json:"usrgrpid"`
	AccessUserID *string `json:"access_userid,omitempty"`
}

func (p ReportUserGroupInput) validate() error {
	if err := requireWriteID(p.UsrGrpID, "ReportUserGroupInput.UsrGrpID"); err != nil {
		return err
	}
	return nil
}

// MediaMessageTemplateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mediatype/object
type MediaMessageTemplateInput struct {
	EventSource int     `json:"eventsource"`
	Recovery    int     `json:"recovery"`
	Subject     *string `json:"subject,omitempty"`
	Message     *string `json:"message,omitempty"`
}

func (p MediaMessageTemplateInput) validate() error {
	return nil
}

// MediaParameterInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mediatype/object
type MediaParameterInput struct {
	Name      *string `json:"name,omitempty"`
	Value     string  `json:"value"`
	SortOrder *int    `json:"sortorder,omitempty"`
}

func (p MediaParameterInput) validate() error {
	if (p.Name == nil) == (p.SortOrder == nil) {
		return ValidationError("media parameters require exactly one name or sortorder")
	}
	return nil
}

// MediaTypeCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mediatype/object
type MediaTypeCreateParams struct {
	Provider         *int    `json:"provider,omitempty"`
	RedirectionURL   *string `json:"redirection_url,omitempty"`
	ClientID         *string `json:"client_id,omitempty"`
	ClientSecret     *string `json:"client_secret,omitempty"`
	AuthorizationURL *string `json:"authorization_url,omitempty"`
	TokenURL         *string `json:"token_url,omitempty"`
	AccessToken      *string `json:"access_token,omitempty"`
	AccessExpiresIn  *int    `json:"access_expires_in,omitempty"`
	RefreshToken     *string `json:"refresh_token,omitempty"`

	Name               string                      `json:"name"`
	Type               int                         `json:"type"`
	Status             *int                        `json:"status,omitempty"`
	SMTPServer         *string                     `json:"smtp_server,omitempty"`
	SMTPPort           *int                        `json:"smtp_port,omitempty"`
	SMTPHelo           *string                     `json:"smtp_helo,omitempty"`
	SMTPEmail          *string                     `json:"smtp_email,omitempty"`
	SMTPSecurity       *int                        `json:"smtp_security,omitempty"`
	SMTPVerifyPeer     *int                        `json:"smtp_verify_peer,omitempty"`
	SMTPVerifyHost     *int                        `json:"smtp_verify_host,omitempty"`
	SMTPAuthentication *int                        `json:"smtp_authentication,omitempty"`
	Username           *string                     `json:"username,omitempty"`
	Passwd             *string                     `json:"passwd,omitempty"`
	ExecPath           *string                     `json:"exec_path,omitempty"`
	GSMModem           *string                     `json:"gsm_modem,omitempty"`
	Script             *string                     `json:"script,omitempty"`
	Timeout            *string                     `json:"timeout,omitempty"`
	ProcessTags        *int                        `json:"process_tags,omitempty"`
	ShowEventMenu      *int                        `json:"show_event_menu,omitempty"`
	EventMenuURL       *string                     `json:"event_menu_url,omitempty"`
	EventMenuName      *string                     `json:"event_menu_name,omitempty"`
	Description        *string                     `json:"description,omitempty"`
	MaxSessions        *int                        `json:"maxsessions,omitempty"`
	MaxAttempts        *int                        `json:"maxattempts,omitempty"`
	AttemptInterval    *string                     `json:"attempt_interval,omitempty"`
	MessageFormat      *int                        `json:"message_format,omitempty"`
	Parameters         []MediaParameterInput       `json:"parameters,omitzero"`
	MessageTemplates   []MediaMessageTemplateInput `json:"message_templates,omitzero"`
}

func (p MediaTypeCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("mediatypecreateparams.name is required")
	}
	for _, value := range p.Parameters {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.MessageTemplates {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// MediaTypeUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mediatype/object
type MediaTypeUpdateParams struct {
	Provider         *int    `json:"provider,omitempty"`
	RedirectionURL   *string `json:"redirection_url,omitempty"`
	ClientID         *string `json:"client_id,omitempty"`
	ClientSecret     *string `json:"client_secret,omitempty"`
	AuthorizationURL *string `json:"authorization_url,omitempty"`
	TokenURL         *string `json:"token_url,omitempty"`
	AccessToken      *string `json:"access_token,omitempty"`
	AccessExpiresIn  *int    `json:"access_expires_in,omitempty"`
	RefreshToken     *string `json:"refresh_token,omitempty"`

	MediaTypeID        string                      `json:"mediatypeid"`
	Name               *string                     `json:"name,omitempty"`
	Type               *int                        `json:"type,omitempty"`
	Status             *int                        `json:"status,omitempty"`
	SMTPServer         *string                     `json:"smtp_server,omitempty"`
	SMTPPort           *int                        `json:"smtp_port,omitempty"`
	SMTPHelo           *string                     `json:"smtp_helo,omitempty"`
	SMTPEmail          *string                     `json:"smtp_email,omitempty"`
	SMTPSecurity       *int                        `json:"smtp_security,omitempty"`
	SMTPVerifyPeer     *int                        `json:"smtp_verify_peer,omitempty"`
	SMTPVerifyHost     *int                        `json:"smtp_verify_host,omitempty"`
	SMTPAuthentication *int                        `json:"smtp_authentication,omitempty"`
	Username           *string                     `json:"username,omitempty"`
	Passwd             *string                     `json:"passwd,omitempty"`
	ExecPath           *string                     `json:"exec_path,omitempty"`
	GSMModem           *string                     `json:"gsm_modem,omitempty"`
	Script             *string                     `json:"script,omitempty"`
	Timeout            *string                     `json:"timeout,omitempty"`
	ProcessTags        *int                        `json:"process_tags,omitempty"`
	ShowEventMenu      *int                        `json:"show_event_menu,omitempty"`
	EventMenuURL       *string                     `json:"event_menu_url,omitempty"`
	EventMenuName      *string                     `json:"event_menu_name,omitempty"`
	Description        *string                     `json:"description,omitempty"`
	MaxSessions        *int                        `json:"maxsessions,omitempty"`
	MaxAttempts        *int                        `json:"maxattempts,omitempty"`
	AttemptInterval    *string                     `json:"attempt_interval,omitempty"`
	MessageFormat      *int                        `json:"message_format,omitempty"`
	Parameters         []MediaParameterInput       `json:"parameters,omitzero"`
	MessageTemplates   []MediaMessageTemplateInput `json:"message_templates,omitzero"`
}

func (p MediaTypeUpdateParams) validate() error {
	if err := requireWriteID(p.MediaTypeID, "MediaTypeUpdateParams.MediaTypeID"); err != nil {
		return err
	}
	for _, value := range p.Parameters {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.MessageTemplates {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p MediaTypeUpdateParams) writeID() string { return p.MediaTypeID }

// ReportCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type ReportCreateParams struct {
	Weekdays *int `json:"weekdays,omitempty"`

	UserID      string                 `json:"userid"`
	Name        string                 `json:"name"`
	DashboardID string                 `json:"dashboardid"`
	Period      *int                   `json:"period,omitempty"`
	Cycle       *int                   `json:"cycle,omitempty"`
	StartTime   *int                   `json:"start_time,omitempty"`
	ActiveSince *string                `json:"active_since,omitempty"`
	ActiveTill  *string                `json:"active_till,omitempty"`
	Status      *int                   `json:"status,omitempty"`
	Description *string                `json:"description,omitempty"`
	Subject     *string                `json:"subject,omitempty"`
	Message     *string                `json:"message,omitempty"`
	Users       []ReportUserInput      `json:"users,omitzero"`
	UserGroups  []ReportUserGroupInput `json:"user_groups,omitzero"`
}

func (p ReportCreateParams) validate() error {
	if err := requireWriteID(p.UserID, "ReportCreateParams.UserID"); err != nil {
		return err
	}
	if p.Name == "" {
		return ValidationError("reportcreateparams.name is required")
	}
	if err := requireWriteID(p.DashboardID, "ReportCreateParams.DashboardID"); err != nil {
		return err
	}
	for _, value := range p.Users {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.UserGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	if len(p.Users) == 0 && len(p.UserGroups) == 0 {
		return ValidationError("report requires a user or user group")
	}
	return nil
}

// ReportUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type ReportUpdateParams struct {
	Weekdays *int `json:"weekdays,omitempty"`

	ReportID    string                 `json:"reportid"`
	UserID      *string                `json:"userid,omitempty"`
	Name        *string                `json:"name,omitempty"`
	DashboardID *string                `json:"dashboardid,omitempty"`
	Period      *int                   `json:"period,omitempty"`
	Cycle       *int                   `json:"cycle,omitempty"`
	StartTime   *int                   `json:"start_time,omitempty"`
	ActiveSince *string                `json:"active_since,omitempty"`
	ActiveTill  *string                `json:"active_till,omitempty"`
	Status      *int                   `json:"status,omitempty"`
	Description *string                `json:"description,omitempty"`
	Subject     *string                `json:"subject,omitempty"`
	Message     *string                `json:"message,omitempty"`
	Users       []ReportUserInput      `json:"users,omitzero"`
	UserGroups  []ReportUserGroupInput `json:"user_groups,omitzero"`
}

func (p ReportUpdateParams) validate() error {
	if err := requireWriteID(p.ReportID, "ReportUpdateParams.ReportID"); err != nil {
		return err
	}
	for _, value := range p.Users {
		if err := value.validate(); err != nil {
			return err
		}
	}
	for _, value := range p.UserGroups {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ReportUpdateParams) writeID() string { return p.ReportID }
