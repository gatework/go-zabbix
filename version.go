package zabbix

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// Version identifies a supported major.minor API line, independent of patch level.
type Version string

// Supported Zabbix API lines.
const (
	Version74 Version = "7.4"
	Version80 Version = "8.0"
)

// Valid reports whether the SDK has a contract for v.
func (v Version) Valid() bool { return v == Version74 || v == Version80 }

// Supports checks public method availability, independent of user permissions.
func (v Version) Supports(method string) bool {
	required, ok := methodVersions[strings.ToLower(method)]
	return ok && v.Valid() && (required == "" || required == v)
}

// Version returns the immutable API line selected during construction.
func (c *Client) Version() Version {
	if c == nil {
		return ""
	}
	return c.version
}

// Local compatibility failures, suitable for errors.Is.
var (
	ErrUnsupportedVersion   = errors.New("zabbix: unsupported API version")
	ErrUnsupportedMethod    = errors.New("zabbix: method unavailable in selected API version")
	ErrUnsupportedParameter = errors.New("zabbix: parameter unavailable in selected API version")
)

// CompatibilityError identifies a contract mismatch without retaining input values.
type CompatibilityError struct {
	Version   Version
	Method    string
	Parameter string
	Err       error
}

func (e *CompatibilityError) Error() string {
	if e.Err == nil {
		return "zabbix: incompatible API contract"
	}
	return e.Err.Error()
}
func (e *CompatibilityError) Unwrap() error { return e.Err }

// Dial probes apiinfo.version once without credentials. No other RPC is sent.
// Use New when the target API line is known.
func Dial(ctx context.Context, apiURL string, opts ...Option) (*Client, error) {
	c, err := newClient(apiURL, "", opts...)
	if err != nil {
		return nil, err
	}
	release, err := c.APIInfo().Version(ctx)
	if err == nil {
		line, patch, ok := strings.Cut(release, ".")
		minor, patch, hasPatch := strings.Cut(patch, ".")
		version := Version(line + "." + minor)
		if ok && hasPatch && version.Valid() && patch != "" && strings.Trim(patch, "0123456789") == "" {
			c.version = version
			return c, nil
		}
		err = &CompatibilityError{Method: "apiinfo.version", Err: ErrUnsupportedVersion}
	}
	c.CloseIdleConnections()
	return nil, err
}

// call is the typed path. The raw Call deliberately bypasses version checks.
func (c *Client) call(ctx context.Context, method string, params, out any) error {
	if err := c.checkRequest(ctx, method); err != nil {
		return err
	}
	if !c.version.Supports(method) {
		return requestError(method, ErrorKindInvalidParams, &CompatibilityError{Version: c.version, Method: method, Err: ErrUnsupportedMethod})
	}
	if needsParameterCheck(c.version, method) {
		body, ok := params.(json.RawMessage)
		if !ok {
			encoded, err := json.Marshal(params)
			if err != nil {
				return requestError(method, ErrorKindInvalidParams, err)
			}
			body = encoded
		}
		if err := checkVersionedParams(c.version, method, body); err != nil {
			return requestError(method, ErrorKindInvalidParams, err)
		}
		params = body
	}
	return c.do(ctx, method, params, out, true)
}
