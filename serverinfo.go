package zabbix

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
)

// ServerInfoAPI provides the serverinfo methods.
type ServerInfoAPI struct{ client *Client }

// ServerInfo returns the serverinfo service.
func (c *Client) ServerInfo() ServerInfoAPI { return ServerInfoAPI{c} }

// ServerInfo describes the ServerInfo object.
type ServerInfo struct {
	ServerID   ServerID `json:"serverid,omitempty"`
	LastAccess int64    `json:"lastaccess,omitempty"`
}

// ServerInfoGetParams selects server identity and last access.
type ServerInfoGetParams struct {
	ServerID ServerID  `json:"serverid"`
	Output   Selection `json:"output,omitzero"`
}

// Get retrieves an HA cluster or server heartbeat without a bearer token.
func (s ServerInfoAPI) Get(ctx context.Context, params ServerInfoGetParams) (*ServerInfo, error) {
	const method = "serverinfo.get"
	if err := s.client.checkRequest(ctx, method); err != nil {
		return nil, err
	}
	if !s.client.version.Supports(method) {
		return nil, requestError(method, ErrorKindInvalidParams, &CompatibilityError{Version: s.client.version, Method: method, Err: ErrUnsupportedMethod})
	}
	if params.ServerID == "" {
		return nil, requestError(method, ErrorKindInvalidParams, ValidationError("server id is required"))
	}
	args, err := queryArguments(method, params)
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := s.client.do(ctx, method, args.body, &raw, false); err != nil {
		return nil, err
	}
	out, err := decodeSingleton[ServerInfo](method, args, raw)
	if err != nil {
		return nil, err
	}
	if !isEmptyArray(raw) {
		var id json.RawMessage
		if err := decodeProtocolObject(raw, map[string]any{"serverid": &id}); err != nil {
			return nil, resultError(method, err)
		}
		if id != nil && out.ServerID == "" {
			return nil, requestError(method, ErrorKindProtocol, errResultIdentity)
		}
	}
	// Omitted output and "extend" both request the ID. An explicit field
	// list may legitimately ask for only the last access time.
	expectID := true
	if output := args.fields["output"]; len(output) != 0 && output[0] == '[' {
		var fields []string
		if err := json.Unmarshal(output, &fields); err != nil {
			return nil, requestError(method, ErrorKindInvalidParams, err)
		}
		expectID = slices.Contains(fields, "serverid")
	}
	if (expectID || out.ServerID != "") && out.ServerID != params.ServerID {
		return nil, requestError(method, ErrorKindProtocol, errors.New("missing or unexpected server information"))
	}
	return out, nil
}
