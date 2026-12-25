package zabbix

// ConnectorTagInput contains writable Zabbix 7.4 fields.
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
	return nil
}

// RegexpExpressionInput contains writable Zabbix 7.4 fields.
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
	return nil
}

// TaskCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/task/object
type TaskCreateParams struct {
	Type    int `json:"type"`
	Request any `json:"request"`
}

func (p TaskCreateParams) validate() error {
	if p.Request == nil {
		return ValidationError("taskcreateparams.request is required")
	}
	if p.Type != 1 && p.Type != 2 && p.Type != 6 {
		return ValidationError("task type must be 1, 2, or 6")
	}
	return nil
}

// ConnectorCreateParams contains writable Zabbix 7.4 fields.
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
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

// ConnectorUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/connector/object
type ConnectorUpdateParams struct {
	ConnectorID     string              `json:"connectorid"`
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
	for _, value := range p.Tags {
		if err := value.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ConnectorUpdateParams) writeID() string { return p.ConnectorID }

// RegexpCreateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/object
type RegexpCreateParams struct {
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

// RegexpUpdateParams contains writable Zabbix 7.4 fields.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/regexp/object
type RegexpUpdateParams struct {
	RegexpID    string                  `json:"regexpid"`
	Name        *string                 `json:"name,omitempty"`
	TestString  *string                 `json:"test_string,omitempty"`
	Expressions []RegexpExpressionInput `json:"expressions,omitzero"`
}

func (p RegexpUpdateParams) validate() error {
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

func (p RegexpUpdateParams) writeID() string { return p.RegexpID }
