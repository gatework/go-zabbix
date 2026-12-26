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
	HTTPTestID     HTTPTestID             `json:"httptestid,omitempty"`
	HostID         HostID                 `json:"hostid,omitempty"`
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
	TemplateID     TemplateID             `json:"templateid,omitempty"`
	Variables      []ItemHTTPField        `json:"variables,omitzero"`
	VerifyHost     string                 `json:"verify_host,omitempty"`
	VerifyPeer     string                 `json:"verify_peer,omitempty"`
	UUID           string                 `json:"uuid,omitempty"`
}

// HTTPTestStep describes the HTTPTestStep object.
type HTTPTestStep struct {
	HTTPStepID      HTTPStepID      `json:"httpstepid,omitempty"`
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
	HTTPStepID      *HTTPStepID          `json:"httpstepid,omitempty"`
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
	HostID         HostID               `json:"hostid"`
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
	HTTPTestID     HTTPTestID           `json:"httptestid"`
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
	GroupIDs               []HostGroupID     `json:"groupids,omitzero"`
	HostIDs                []HostID          `json:"hostids,omitzero"`
	HTTPTestIDs            []HTTPTestID      `json:"httptestids,omitzero"`
	Inherited              *bool             `json:"inherited,omitempty"`
	Monitored              *bool             `json:"monitored,omitempty"`
	Templated              *bool             `json:"templated,omitempty"`
	TemplateIDs            []TemplateID      `json:"templateids,omitzero"`
	ExpandName             *bool             `json:"expandName,omitempty"`
	ExpandStepName         *bool             `json:"expandStepName,omitempty"`
	EvalType               *int              `json:"evaltype,omitempty"`
	Tags                   []TagFilter       `json:"tags,omitzero"`
	SelectHosts            Selection         `json:"selectHosts,omitzero"`
	SelectSteps            RelationSelection `json:"selectSteps,omitempty"`
	SelectTags             Selection         `json:"selectTags,omitzero"`
	SortField              []string          `json:"sortfield,omitzero"`
	Editable               *bool             `json:"editable,omitempty"`
	ExcludeSearch          *bool             `json:"excludeSearch,omitempty"`
	Filter                 Filter            `json:"filter,omitzero"`
	Limit                  int               `json:"limit,omitempty"`
	Output                 Selection         `json:"output,omitzero"`
	Search                 Search            `json:"search,omitzero"`
	SearchByAny            *bool             `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled *bool             `json:"searchWildcardsEnabled,omitempty"`
	SortOrder              []string          `json:"sortorder,omitzero"`
	StartSearch            *bool             `json:"startSearch,omitempty"`
	InheritedTags          *bool             `json:"inheritedTags,omitempty"`
	SelectInheritedTags    Selection         `json:"selectInheritedTags,omitzero"`
}

// Get queries httptest.get.
func (s HTTPTestAPI) Get(ctx context.Context, params HTTPTestGetParams) ([]HTTPTest, error) {
	return getList[HTTPTest](ctx, s.client, "httptest.get", params)
}

// Count queries httptest.get.
func (s HTTPTestAPI) Count(ctx context.Context, params HTTPTestCountParams) (uint64, error) {
	return getCount(ctx, s.client, "httptest.get", params)
}

// GetMap returns records keyed by their IDs.
func (s HTTPTestAPI) GetMap(ctx context.Context, params HTTPTestGetParams) (map[HTTPTestID]HTTPTest, error) {
	return getMap[HTTPTestID, HTTPTest](ctx, s.client, "httptest.get", "httptestid", params)
}

func (p HTTPTestCreateParams) validate() error {
	if p.Name == "" || len(p.Steps) == 0 {
		return ValidationError("scenario name and steps are required")
	}
	if err := requireWriteID(p.HostID, "hostid"); err != nil {
		return err
	}
	return validateScenario(p.Steps, p.Tags, p.Headers, p.Variables, true)
}
func (p HTTPTestUpdateParams) validate() error {
	if err := requireWriteID(p.HTTPTestID, "httptestid"); err != nil {
		return err
	}
	return validateScenario(p.Steps, p.Tags, p.Headers, p.Variables, false)
}
func (p HTTPTestUpdateParams) writeID() HTTPTestID { return p.HTTPTestID }

// Create invokes httptest.create.
func (s HTTPTestAPI) Create(ctx context.Context, params ...HTTPTestCreateParams) (IDReceipt[HTTPTestID], error) {
	return mutateIDs[HTTPTestID](ctx, s.client, "httptest.create", "httptestids", params)
}

// Update invokes httptest.update.
func (s HTTPTestAPI) Update(ctx context.Context, params ...HTTPTestUpdateParams) (IDReceipt[HTTPTestID], error) {
	return updateIDs[HTTPTestID](ctx, s.client, "httptest.update", "httptestids", params)
}

// Delete invokes httptest.delete.
func (s HTTPTestAPI) Delete(ctx context.Context, params ...HTTPTestID) (IDReceipt[HTTPTestID], error) {
	return deleteIDs(ctx, s.client, "httptest.delete", "httptestids", params)
}
