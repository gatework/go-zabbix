package zabbix

// HTTP agent settings shared by items, rule prototypes and low-level discovery.
// Only creation requires the full configuration. Updates can use stored fields.
type agentHTTP struct {
	kind                       *int
	url, delay                 *string
	postType                   *int
	posts                      *string
	method, retrieve           *int
	headers, query, parameters []ItemHTTPFieldInput
}

func (h agentHTTP) validate(create bool) error {
	if err := validateHTTPFields(h.headers, h.query, h.parameters); err != nil {
		return err
	}
	if err := uniqueParameterNames(h.parameters); err != nil {
		return err
	}
	if h.method != nil && (*h.method < 0 || *h.method > 3) {
		return ValidationError("invalid HTTP agent request method")
	}
	if h.retrieve != nil && (*h.retrieve < 0 || *h.retrieve > 2 || h.method != nil && *h.method == 3 && *h.retrieve != 1) {
		return ValidationError("invalid HTTP agent retrieve mode")
	}
	if h.kind != nil && *h.kind == 19 {
		if create && (h.url == nil || h.delay == nil) || h.url != nil && *h.url == "" || h.delay != nil && *h.delay == "" {
			return ValidationError("HTTP agent requires a URL and interval")
		}
	}
	if h.postType != nil {
		switch *h.postType {
		case 0:
		case 2, 3:
			if create && h.posts == nil || h.posts != nil && *h.posts == "" {
				return ValidationError("JSON and XML require an HTTP request body")
			}
		default:
			return ValidationError("invalid HTTP agent body type")
		}
	}
	return nil
}

func validateHTTPFields(groups ...[]ItemHTTPFieldInput) error {
	for _, group := range groups {
		if err := checkLinks(group); err != nil {
			return err
		}
	}
	return nil
}

// Script parameters have unique names. Headers and query fields intentionally
// permit duplicates and retain their order.
func uniqueParameterNames(params []ItemHTTPFieldInput) error {
	seen := make(map[string]struct{}, len(params))
	for _, p := range params {
		if _, ok := seen[p.Name]; ok {
			return ValidationError("duplicate script parameter name")
		}
		seen[p.Name] = struct{}{}
	}
	return nil
}

// Some associations use the literal "0" for no target.
func optionalCollectionID[T ~string](id *T, field string) error {
	if id == nil || *id == "0" {
		return nil
	}
	return requireWriteID(string(*id), field)
}

func validateScenario(steps []HTTPTestStepInput, tags []TagInput, headers, variables []ItemHTTPFieldInput, create bool) error {
	if err := validateHTTPFields(headers, variables); err != nil {
		return err
	}
	if err := checkLinks(tags); err != nil {
		return err
	}
	seen := make(map[int]struct{}, len(steps))
	for _, step := range steps {
		if err := step.validate(create); err != nil {
			return err
		}
		if step.No == nil {
			continue
		}
		if _, ok := seen[*step.No]; ok {
			return ValidationError("duplicate scenario step number")
		}
		seen[*step.No] = struct{}{}
	}
	return nil
}

func (p HTTPTestStepInput) validate(create bool) error {
	if p.HTTPStepID != nil {
		if create {
			return ValidationError("new scenarios cannot refer to existing steps")
		}
		if err := requireWriteID(*p.HTTPStepID, "httpstepid"); err != nil {
			return err
		}
	} else if p.Name == nil || p.No == nil || p.URL == nil {
		return ValidationError("new scenario steps require name, number and URL")
	}
	if p.No != nil && *p.No <= 0 || p.Name != nil && *p.Name == "" || p.URL != nil && *p.URL == "" {
		return ValidationError("invalid scenario step number, name or URL")
	}
	return validateHTTPFields(p.Headers, p.QueryFields, p.Variables)
}
