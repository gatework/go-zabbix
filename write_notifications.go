package zabbix

import "time"

// MediaChannel selects how a notification is sent.
type MediaChannel int

// Supported types of notification delivery.
const (
	MediaChannelEmail   MediaChannel = 0
	MediaChannelScript  MediaChannel = 1
	MediaChannelSMS     MediaChannel = 2
	MediaChannelWebhook MediaChannel = 4
	MediaChannelPush    MediaChannel = 5 // Zabbix 8.0.
)

// Valid reports whether a channel is defined on either supported API line.
func (m MediaChannel) Valid() bool {
	return m == MediaChannelEmail || m == MediaChannelScript || m == MediaChannelSMS || m == MediaChannelWebhook || m == MediaChannelPush
}

// ReportCycle specifies the delivery frequency, independent of the reporting period.
type ReportCycle int

// Supported report delivery frequencies.
const (
	ReportCycleDaily ReportCycle = iota
	ReportCycleWeekly
	ReportCycleMonthly
	ReportCycleYearly
)

// Valid reports whether a frequency is supported.
func (c ReportCycle) Valid() bool { return c >= ReportCycleDaily && c <= ReportCycleYearly }

// ReportUserInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type ReportUserInput struct {
	UserID       UserID  `json:"userid"`
	AccessUserID *UserID `json:"access_userid,omitempty"`
	Exclude      *int    `json:"exclude,omitempty"`
}

func (p ReportUserInput) validate() error {
	if !validWriteFlags(p.Exclude) {
		return ValidationError("invalid report exclusion flag")
	}
	if err := requireWriteID(p.UserID, "ReportUserInput.UserID"); err != nil {
		return err
	}
	return validateDefaultRef(p.AccessUserID, "access_userid")
}

// ReportUserGroupInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type ReportUserGroupInput struct {
	UsrGrpID     UserGroupID `json:"usrgrpid"`
	AccessUserID *UserID     `json:"access_userid,omitempty"`
}

func (p ReportUserGroupInput) validate() error {
	if err := requireWriteID(p.UsrGrpID, "ReportUserGroupInput.UsrGrpID"); err != nil {
		return err
	}
	return validateDefaultRef(p.AccessUserID, "access_userid")
}

// MediaMessageTemplateInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mediatype/object
type MediaMessageTemplateInput struct {
	EventSource EventSource `json:"eventsource"`
	Recovery    int         `json:"recovery"`
	Subject     *string     `json:"subject,omitempty"`
	Message     *string     `json:"message,omitempty"`
}

func (p MediaMessageTemplateInput) validate() error {
	if p.EventSource < 0 || p.EventSource > 4 || p.Recovery < 0 || p.Recovery > 2 {
		return ValidationError("invalid message source or operation")
	}
	if (p.EventSource == 1 || p.EventSource == 2) && p.Recovery != 0 || p.EventSource == 3 && p.Recovery == 2 {
		return ValidationError("unsupported message operation for event source")
	}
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
	if p.Name != nil && *p.Name == "" {
		return ValidationError("webhook parameter name cannot be empty")
	}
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
	Type               MediaChannel                `json:"type"`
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
	if !validWriteFlags(p.Status, p.SMTPVerifyHost, p.SMTPVerifyPeer, p.ProcessTags, p.ShowEventMenu) {
		return ValidationError("invalid media delivery setting")
	}
	switch p.Type {
	case MediaChannelEmail:
		if p.SMTPServer == nil || *p.SMTPServer == "" || p.SMTPEmail == nil || *p.SMTPEmail == "" {
			return ValidationError("email requires SMTP server and sender")
		}
	case MediaChannelScript:
		if p.ExecPath == nil || *p.ExecPath == "" {
			return ValidationError("script media requires an executable path")
		}
	case MediaChannelSMS:
		if p.GSMModem == nil || *p.GSMModem == "" {
			return ValidationError("SMS requires a modem")
		}
	case MediaChannelWebhook:
		if p.Script == nil || *p.Script == "" {
			return ValidationError("webhook requires a script")
		}
	case MediaChannelPush:
		// No SMTP, executable or webhook configuration required.
	}
	return validateMediaChannel(&p.Type, p.Parameters, p.MessageTemplates)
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

	MediaTypeID        MediaTypeID                 `json:"mediatypeid"`
	Name               *string                     `json:"name,omitempty"`
	Type               *MediaChannel               `json:"type,omitempty"`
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
	if !validWriteFlags(p.Status, p.SMTPVerifyHost, p.SMTPVerifyPeer, p.ProcessTags, p.ShowEventMenu) {
		return ValidationError("invalid media delivery setting")
	}
	return validateMediaChannel(p.Type, p.Parameters, p.MessageTemplates)
}

func (p MediaTypeUpdateParams) writeID() MediaTypeID { return p.MediaTypeID }

// ReportCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type ReportCreateParams struct {
	Weekdays *int `json:"weekdays,omitempty"`

	UserID      UserID                 `json:"userid"`
	Name        string                 `json:"name"`
	DashboardID DashboardID            `json:"dashboardid"`
	Period      *int                   `json:"period,omitempty"`
	Cycle       *ReportCycle           `json:"cycle,omitempty"`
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
	if !validWriteFlags(p.Status) || outsideWriteRange(p.Period, 0, 3) {
		return ValidationError("invalid report status or period")
	}
	if len(p.Users) == 0 && len(p.UserGroups) == 0 {
		return ValidationError("report requires a user or user group")
	}
	if err := checkLinks(p.Users); err != nil {
		return err
	}
	if err := checkLinks(p.UserGroups); err != nil {
		return err
	}
	return validateReportSchedule(p.Cycle, p.Weekdays, p.StartTime, p.ActiveSince, p.ActiveTill, true)
}

// ReportUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/report/object
type ReportUpdateParams struct {
	Weekdays *int `json:"weekdays,omitempty"`

	ReportID    ReportID               `json:"reportid"`
	UserID      *UserID                `json:"userid,omitempty"`
	Name        *string                `json:"name,omitempty"`
	DashboardID *DashboardID           `json:"dashboardid,omitempty"`
	Period      *int                   `json:"period,omitempty"`
	Cycle       *ReportCycle           `json:"cycle,omitempty"`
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
	if !validWriteFlags(p.Status) || outsideWriteRange(p.Period, 0, 3) {
		return ValidationError("invalid report status or period")
	}
	if err := validateOptionalRef(p.UserID, "userid"); err != nil {
		return err
	}
	if err := validateOptionalRef(p.DashboardID, "dashboardid"); err != nil {
		return err
	}
	if p.Users != nil && p.UserGroups != nil && len(p.Users) == 0 && len(p.UserGroups) == 0 {
		return ValidationError("report requires a user or user group")
	}
	if err := checkLinks(p.Users); err != nil {
		return err
	}
	if err := checkLinks(p.UserGroups); err != nil {
		return err
	}
	return validateReportSchedule(p.Cycle, p.Weekdays, p.StartTime, p.ActiveSince, p.ActiveTill, false)
}

func (p ReportUpdateParams) writeID() ReportID { return p.ReportID }

func validateMediaChannel(kind *MediaChannel, params []MediaParameterInput, templates []MediaMessageTemplateInput) error {
	if kind != nil && !kind.Valid() {
		return ValidationError("unsupported media channel")
	}
	names := make(map[string]bool)
	positions := make(map[int]bool)
	for _, param := range params {
		if err := param.validate(); err != nil {
			return err
		}
		if param.Name != nil {
			if kind != nil && *kind != MediaChannelWebhook || names[*param.Name] || len(positions) > 0 {
				return ValidationError("named parameters require a webhook and unique names")
			}
			names[*param.Name] = true
		} else {
			if kind != nil && *kind != MediaChannelScript || positions[*param.SortOrder] || len(names) > 0 {
				return ValidationError("ordered parameters require script media and unique positions")
			}
			positions[*param.SortOrder] = true
		}
	}
	seen := make(map[[2]int]bool, len(templates))
	for _, template := range templates {
		if err := template.validate(); err != nil {
			return err
		}
		key := [2]int{int(template.EventSource), template.Recovery}
		if seen[key] {
			return ValidationError("duplicate media message template")
		}
		seen[key] = true
	}
	return nil
}

// Partial updates can inherit the cycle or weekdays from the stored report.
func validateReportSchedule(cycle *ReportCycle, weekdays, start *int, since, till *string, creating bool) error {
	if cycle != nil && !cycle.Valid() || outsideWriteRange(weekdays, 0, 127) || outsideWriteRange(start, 0, 86340) {
		return ValidationError("invalid report cycle, weekday mask or start time")
	}
	if creating && cycle == nil {
		cycle = new(ReportCycleDaily)
	}
	if cycle != nil && (creating || weekdays != nil) {
		if (*cycle == ReportCycleWeekly) != (weekdays != nil && *weekdays != 0) {
			return ValidationError("weekly reports require weekdays, other cycles require zero or no weekdays")
		}
	}
	for _, date := range []*string{since, till} {
		if date != nil && *date != "" {
			if _, err := time.Parse(time.DateOnly, *date); err != nil {
				return ValidationError("invalid report date")
			}
		}
	}
	if since != nil && till != nil && *till != "" && *since > *till {
		return ValidationError("report date range is reversed")
	}
	return nil
}
