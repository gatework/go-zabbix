package zabbix

// ConnectorTagInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/object
type ConnectorTagInput struct {
	Tag      string  `json:"tag"`
	Operator *int    `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

func (p ConnectorTagInput) validate() error {
	if p.Tag == "" {
		return ValidationError("connectortaginput.tag is required")
	}
	if p.Operator == nil {
		return nil
	}
	switch *p.Operator {
	case 0, 1, 2, 3:
		return nil
	case 12, 13:
		if p.Value != nil && *p.Value != "" {
			return ValidationError("connector tag existence checks cannot include a value")
		}
		return nil
	}
	return ValidationError("invalid connector tag operator")
}

// RegexpExpressionInput contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/object
type RegexpExpressionInput struct {
	Expression     string  `json:"expression"`
	ExpressionType int     `json:"expression_type"`
	ExpDelimiter   *string `json:"exp_delimiter,omitempty"`
	CaseSensitive  *int    `json:"case_sensitive,omitempty"`
}

func (p RegexpExpressionInput) validate() error {
	if p.Expression == "" {
		return ValidationError("regexpexpressioninput.expression is required")
	}
	if p.ExpressionType < 0 || p.ExpressionType > 4 || !validWriteFlags(p.CaseSensitive) {
		return ValidationError("invalid expression type or case setting")
	}
	if p.ExpDelimiter != nil {
		delimiter := *p.ExpDelimiter
		if p.ExpressionType == 1 && delimiter != "," && delimiter != "." && delimiter != "/" || p.ExpressionType != 1 && delimiter != "" {
			return ValidationError("invalid expression delimiter")
		}
	}
	return nil
}

// ConnectorCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/object
type ConnectorCreateParams struct {
	Name            string              `json:"name"`
	Protocol        *int                `json:"protocol,omitempty"`
	DataType        *int                `json:"data_type,omitempty"`
	URL             string              `json:"url"`
	MaxRecords      *int                `json:"max_records,omitempty"`
	MaxSenders      *int                `json:"max_senders,omitempty"`
	MaxAttempts     *int                `json:"max_attempts,omitempty"`
	AttemptInterval *string             `json:"attempt_interval,omitempty"`
	Timeout         *string             `json:"timeout,omitempty"`
	HTTPProxy       *string             `json:"http_proxy,omitempty"`
	AuthType        *int                `json:"authtype,omitempty"`
	Username        *string             `json:"username,omitempty"`
	Password        *string             `json:"password,omitempty"`
	Token           *string             `json:"token,omitempty"`
	VerifyPeer      *int                `json:"verify_peer,omitempty"`
	VerifyHost      *int                `json:"verify_host,omitempty"`
	SSLCertFile     *string             `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string             `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string             `json:"ssl_key_password,omitempty"`
	Description     *string             `json:"description,omitempty"`
	Status          *int                `json:"status,omitempty"`
	TagsEvalType    *int                `json:"tags_evaltype,omitempty"`
	ItemValueType   *int                `json:"item_value_type,omitempty"`
	Tags            []ConnectorTagInput `json:"tags,omitzero"`
}

func (p ConnectorCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("connectorcreateparams.name is required")
	}
	if p.URL == "" {
		return ValidationError("connectorcreateparams.url is required")
	}
	if outsideWriteRange(p.Protocol, 0, 0) || !validWriteFlags(p.DataType, p.Status, p.VerifyHost, p.VerifyPeer) || outsideWriteRange(p.ItemValueType, 1, 127) {
		return ValidationError("invalid connector protocol, flags or item mask")
	}
	if outsideWriteRange(p.MaxRecords, 0, 2147483647) || outsideWriteRange(p.MaxSenders, 1, 100) || outsideWriteRange(p.MaxAttempts, 1, 5) {
		return ValidationError("invalid connector limits")
	}
	if err := validateConnectorAuth(p.AuthType, p.Username, p.Password, p.Token, true); err != nil {
		return err
	}
	return checkLinks(p.Tags)
}

// ConnectorUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/object
type ConnectorUpdateParams struct {
	ConnectorID     ConnectorID         `json:"connectorid"`
	Name            *string             `json:"name,omitempty"`
	Protocol        *int                `json:"protocol,omitempty"`
	DataType        *int                `json:"data_type,omitempty"`
	URL             *string             `json:"url,omitempty"`
	MaxRecords      *int                `json:"max_records,omitempty"`
	MaxSenders      *int                `json:"max_senders,omitempty"`
	MaxAttempts     *int                `json:"max_attempts,omitempty"`
	AttemptInterval *string             `json:"attempt_interval,omitempty"`
	Timeout         *string             `json:"timeout,omitempty"`
	HTTPProxy       *string             `json:"http_proxy,omitempty"`
	AuthType        *int                `json:"authtype,omitempty"`
	Username        *string             `json:"username,omitempty"`
	Password        *string             `json:"password,omitempty"`
	Token           *string             `json:"token,omitempty"`
	VerifyPeer      *int                `json:"verify_peer,omitempty"`
	VerifyHost      *int                `json:"verify_host,omitempty"`
	SSLCertFile     *string             `json:"ssl_cert_file,omitempty"`
	SSLKeyFile      *string             `json:"ssl_key_file,omitempty"`
	SSLKeyPassword  *string             `json:"ssl_key_password,omitempty"`
	Description     *string             `json:"description,omitempty"`
	Status          *int                `json:"status,omitempty"`
	TagsEvalType    *int                `json:"tags_evaltype,omitempty"`
	ItemValueType   *int                `json:"item_value_type,omitempty"`
	Tags            []ConnectorTagInput `json:"tags,omitzero"`
}

func (p ConnectorUpdateParams) validate() error {
	if err := requireWriteID(p.ConnectorID, "ConnectorUpdateParams.ConnectorID"); err != nil {
		return err
	}
	if outsideWriteRange(p.Protocol, 0, 0) || !validWriteFlags(p.DataType, p.Status, p.VerifyHost, p.VerifyPeer) || outsideWriteRange(p.ItemValueType, 1, 127) {
		return ValidationError("invalid connector protocol, flags or item mask")
	}
	if outsideWriteRange(p.MaxRecords, 0, 2147483647) || outsideWriteRange(p.MaxSenders, 1, 100) || outsideWriteRange(p.MaxAttempts, 1, 5) {
		return ValidationError("invalid connector limits")
	}
	if err := validateConnectorAuth(p.AuthType, p.Username, p.Password, p.Token, false); err != nil {
		return err
	}
	return checkLinks(p.Tags)
}

func (p ConnectorUpdateParams) writeID() ConnectorID { return p.ConnectorID }

// RegexpCreateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/object
type RegexpCreateParams struct {
	Description *string `json:"description,omitempty"`

	Name        string                  `json:"name"`
	TestString  *string                 `json:"test_string,omitempty"`
	Expressions []RegexpExpressionInput `json:"expressions"`
}

func (p RegexpCreateParams) validate() error {
	if p.Name == "" {
		return ValidationError("regexpcreateparams.name is required")
	}
	if len(p.Expressions) == 0 {
		return ValidationError("regexpcreateparams.expressions must not be empty")
	}
	for _, value := range p.Expressions {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// RegexpUpdateParams contains writable Zabbix fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/object
type RegexpUpdateParams struct {
	Description *string `json:"description,omitempty"`

	RegexpID    RegexpID                `json:"regexpid"`
	Name        *string                 `json:"name,omitempty"`
	TestString  *string                 `json:"test_string,omitempty"`
	Expressions []RegexpExpressionInput `json:"expressions,omitzero"`
}

func (p RegexpUpdateParams) validate() error {
	if p.Expressions != nil && len(p.Expressions) == 0 {
		return ValidationError("regular expression requires at least one expression")
	}
	if err := requireWriteID(p.RegexpID, "RegexpUpdateParams.RegexpID"); err != nil {
		return err
	}
	for _, value := range p.Expressions {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p RegexpUpdateParams) writeID() RegexpID { return p.RegexpID }

func validateConnectorAuth(kind *int, username, password, token *string, creating bool) error {
	if outsideWriteRange(kind, 0, 5) {
		return ValidationError("invalid connector authentication type")
	}
	if kind == nil {
		if !creating {
			return nil
		}
		kind = new(0)
	}
	if *kind == 5 {
		if creating && token == nil || token != nil && *token == "" {
			return ValidationError("bearer authentication requires a token")
		}
	} else if token != nil && *token != "" {
		return ValidationError("connector token requires bearer authentication")
	}
	if (*kind == 0 || *kind == 5) && (username != nil && *username != "" || password != nil && *password != "") {
		return ValidationError("connector credentials do not match authentication type")
	}
	return nil
}
