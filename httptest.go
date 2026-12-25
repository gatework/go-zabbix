package zabbix

import (
	"context"
	"encoding/json"
)

// HTTPTestAPI provides the httptest methods.
type HTTPTestAPI struct{ client *Client }

// HTTPTest returns the httptest service.
func (c *Client) HTTPTest() HTTPTestAPI { return HTTPTestAPI{c} }

// HTTPTest describes the HTTPTest object.
type HTTPTest struct {
	Steps          Relation[HTTPTestStep] `json:"steps,omitzero"`
	Hosts          []Host                 `json:"hosts,omitzero"`
	Tags           []Tag                  `json:"tags,omitzero"`
	InheritedTags  []InheritedTag         `json:"inheritedTags,omitzero"`
	HTTPTestID     string                 `json:"httptestid,omitempty"`
	HostID         string                 `json:"hostid,omitempty"`
	Name           string                 `json:"name,omitempty"`
	Agent          string                 `json:"agent,omitempty"`
	Authentication string                 `json:"authentication,omitempty"`
	Delay          string                 `json:"delay,omitempty"`
	Headers        []ItemHTTPField        `json:"headers,omitzero"`
	HTTPPassword   string                 `json:"http_password,omitempty"`
	HTTPProxy      string                 `json:"http_proxy,omitempty"`
	HTTPUser       string                 `json:"http_user,omitempty"`
	Retries        string                 `json:"retries,omitempty"`
	SSLCertFile    string                 `json:"ssl_cert_file,omitempty"`
	SSLKeyFile     string                 `json:"ssl_key_file,omitempty"`
	SSLKeyPassword string                 `json:"ssl_key_password,omitempty"`
	Status         string                 `json:"status,omitempty"`
	TemplateID     string                 `json:"templateid,omitempty"`
	Variables      []ItemHTTPField        `json:"variables,omitzero"`
	VerifyHost     string                 `json:"verify_host,omitempty"`
	VerifyPeer     string                 `json:"verify_peer,omitempty"`
	UUID           string                 `json:"uuid,omitempty"`
}

// HTTPTestStep describes the HTTPTestStep object.
type HTTPTestStep struct {
	HTTPStepID      string          `json:"httpstepid,omitempty"`
	Name            string          `json:"name,omitempty"`
	No              string          `json:"no,omitempty"`
	URL             string          `json:"url,omitempty"`
	FollowRedirects string          `json:"follow_redirects,omitempty"`
	Headers         []ItemHTTPField `json:"headers,omitzero"`
	Posts           json.RawMessage `json:"posts,omitzero"`
	Required        string          `json:"required,omitempty"`
	RetrieveMode    string          `json:"retrieve_mode,omitempty"`
	StatusCodes     string          `json:"status_codes,omitempty"`
	Timeout         string          `json:"timeout,omitempty"`
	Variables       []ItemHTTPField `json:"variables,omitzero"`
	QueryFields     []ItemHTTPField `json:"query_fields,omitzero"`
}

// HTTPTestStepInput describes the HTTPTestStepInput object.
type HTTPTestStepInput struct {
	HTTPStepID      *string              `json:"httpstepid,omitempty"`
	Name            *string              `json:"name,omitempty"`
	No              *int                 `json:"no,omitempty"`
	URL             *string              `json:"url,omitempty"`
	FollowRedirects *int                 `json:"follow_redirects,omitempty"`
	Headers         []ItemHTTPFieldInput `json:"headers,omitzero"`
	Posts           json.RawMessage      `json:"posts,omitzero"`
	Required        *string              `json:"required,omitempty"`
	RetrieveMode    *int                 `json:"retrieve_mode,omitempty"`
	StatusCodes     *string              `json:"status_codes,omitempty"`
	Timeout         *string              `json:"timeout,omitempty"`
	Variables       []ItemHTTPFieldInput `json:"variables,omitzero"`
	QueryFields     []ItemHTTPFieldInput `json:"query_fields,omitzero"`
}

// HTTPTestCreateParams describes the HTTPTestCreateParams object.
type HTTPTestCreateParams struct {
	Steps          []HTTPTestStepInput  `json:"steps,omitzero"`
	Tags           []TagInput           `json:"tags,omitzero"`
	HostID         string               `json:"hostid"`
	Name           string               `json:"name"`
	Agent          *string              `json:"agent,omitempty"`
	Authentication *int                 `json:"authentication,omitempty"`
	Delay          *string              `json:"delay,omitempty"`
	Headers        []ItemHTTPFieldInput `json:"headers,omitzero"`
	HTTPPassword   *string              `json:"http_password,omitempty"`
	HTTPProxy      *string              `json:"http_proxy,omitempty"`
	HTTPUser       *string              `json:"http_user,omitempty"`
	Retries        *int                 `json:"retries,omitempty"`
	SSLCertFile    *string              `json:"ssl_cert_file,omitempty"`
	SSLKeyFile     *string              `json:"ssl_key_file,omitempty"`
	SSLKeyPassword *string              `json:"ssl_key_password,omitempty"`
	Status         *int                 `json:"status,omitempty"`
	Variables      []ItemHTTPFieldInput `json:"variables,omitzero"`
	VerifyHost     *int                 `json:"verify_host,omitempty"`
	VerifyPeer     *int                 `json:"verify_peer,omitempty"`
	UUID           *string              `json:"uuid,omitempty"`
}

// HTTPTestUpdateParams describes the HTTPTestUpdateParams object.
type HTTPTestUpdateParams struct {
	Steps          []HTTPTestStepInput  `json:"steps,omitzero"`
	Tags           []TagInput           `json:"tags,omitzero"`
	HTTPTestID     string               `json:"httptestid"`
	Name           *string              `json:"name,omitempty"`
	Agent          *string              `json:"agent,omitempty"`
	Authentication *int                 `json:"authentication,omitempty"`
	Delay          *string              `json:"delay,omitempty"`
	Headers        []ItemHTTPFieldInput `json:"headers,omitzero"`
	HTTPPassword   *string              `json:"http_password,omitempty"`
	HTTPProxy      *string              `json:"http_proxy,omitempty"`
	HTTPUser       *string              `json:"http_user,omitempty"`
	Retries        *int                 `json:"retries,omitempty"`
	SSLCertFile    *string              `json:"ssl_cert_file,omitempty"`
	SSLKeyFile     *string              `json:"ssl_key_file,omitempty"`
	SSLKeyPassword *string              `json:"ssl_key_password,omitempty"`
	Status         *int                 `json:"status,omitempty"`
	Variables      []ItemHTTPFieldInput `json:"variables,omitzero"`
	VerifyHost     *int                 `json:"verify_host,omitempty"`
	VerifyPeer     *int                 `json:"verify_peer,omitempty"`
	UUID           *string              `json:"uuid,omitempty"`
}

// HTTPTestGetParams selects records for httptest.get.
type HTTPTestGetParams struct {
	GroupIDs               []string       `json:"groupids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	HTTPTestIDs            []string       `json:"httptestids,omitzero"`
	Inherited              *bool          `json:"inherited,omitempty"`
	Monitored              *bool          `json:"monitored,omitempty"`
	Templated              *bool          `json:"templated,omitempty"`
	TemplateIDs            []string       `json:"templateids,omitzero"`
	ExpandName             *bool          `json:"expandName,omitempty"`
	ExpandStepName         *bool          `json:"expandStepName,omitempty"`
	EvalType               *int           `json:"evaltype,omitempty"`
	Tags                   []TagFilter    `json:"tags,omitzero"`
	SelectHosts            any            `json:"selectHosts,omitempty"`
	SelectSteps            any            `json:"selectSteps,omitempty"`
	SelectTags             any            `json:"selectTags,omitempty"`
	SortField              []string       `json:"sortfield,omitzero"`
	Editable               *bool          `json:"editable,omitempty"`
	ExcludeSearch          *bool          `json:"excludeSearch,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	Output                 any            `json:"output,omitempty"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            *bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool          `json:"searchWildcardsEnabled,omitempty"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	StartSearch            *bool          `json:"startSearch,omitempty"`
	InheritedTags          *bool          `json:"inheritedTags,omitempty"`
	SelectInheritedTags    any            `json:"selectInheritedTags,omitempty"`
}

// Get queries httptest.get.
func (s HTTPTestAPI) Get(ctx context.Context, params HTTPTestGetParams) ([]HTTPTest, error) {
	return getList[HTTPTest](ctx, s.client, "httptest.get", params)
}

// HTTPTestCountParams selects records for httptest.get.
type HTTPTestCountParams struct {
	GroupIDs               []string       `json:"groupids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	HTTPTestIDs            []string       `json:"httptestids,omitzero"`
	Inherited              *bool          `json:"inherited,omitempty"`
	Monitored              *bool          `json:"monitored,omitempty"`
	Templated              *bool          `json:"templated,omitempty"`
	TemplateIDs            []string       `json:"templateids,omitzero"`
	ExpandName             *bool          `json:"expandName,omitempty"`
	ExpandStepName         *bool          `json:"expandStepName,omitempty"`
	EvalType               *int           `json:"evaltype,omitempty"`
	Tags                   []TagFilter    `json:"tags,omitzero"`
	Editable               *bool          `json:"editable,omitempty"`
	ExcludeSearch          *bool          `json:"excludeSearch,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            *bool          `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool          `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            *bool          `json:"startSearch,omitempty"`
	InheritedTags          *bool          `json:"inheritedTags,omitempty"`
}

// Count queries httptest.get.
func (s HTTPTestAPI) Count(ctx context.Context, params HTTPTestCountParams) (uint64, error) {
	return getCount(ctx, s.client, "httptest.get", params)
}

// GetMap returns records keyed by their IDs.
func (s HTTPTestAPI) GetMap(ctx context.Context, params HTTPTestGetParams) (map[string]HTTPTest, error) {
	return getMap[HTTPTest](ctx, s.client, "httptest.get", params)
}

func (p HTTPTestCreateParams) validate() error {
	if p.Name == "" || len(p.Steps) == 0 {
		return ValidationError("scenario name and steps are required")
	}
	return requireWriteID(p.HostID, "hostid")
}
func (p HTTPTestUpdateParams) validate() error { return requireWriteID(p.HTTPTestID, "httptestid") }
func (p HTTPTestUpdateParams) writeID() string { return p.HTTPTestID }

// Create invokes httptest.create.
func (s HTTPTestAPI) Create(ctx context.Context, params ...HTTPTestCreateParams) (IDReceipt, error) {
	return mutateIDs(ctx, s.client, "httptest.create", "httptestids", params)
}

// Update invokes httptest.update.
func (s HTTPTestAPI) Update(ctx context.Context, params ...HTTPTestUpdateParams) (IDReceipt, error) {
	return updateIDs(ctx, s.client, "httptest.update", "httptestids", params)
}

// Delete invokes httptest.delete.
func (s HTTPTestAPI) Delete(ctx context.Context, params ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "httptest.delete", "httptestids", params)
}
