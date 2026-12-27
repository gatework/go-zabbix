package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	jsonrpcVersion          = "2.0"
	defaultTimeout          = 30 * time.Second
	defaultIdleTimeout      = 90 * time.Second
	defaultUserAgent        = "go-zabbix"
	defaultMaxResponseBytes = 64 << 20 // 64 MiB
)

// Client is a Zabbix API client. Construct one with New; requests on a zero
// Client return an error. Its methods are safe for concurrent use. Each request snapshots its
// credentials; changing credentials does not alter requests already in flight.
type Client struct {
	version        Version
	url            string
	userAgent      string
	httpClient     *http.Client
	ownedTransport *http.Transport
	maxBytes       int64
	logger         *slog.Logger
	id             atomic.Int64

	mu          sync.RWMutex // protects authentication operations and installed credentials
	credentials credentials
	generation  uint64 // newest reserved authentication operation
	installed   uint64 // advances only when the installed identity changes
}

// New constructs a client without network I/O. The endpoint must have an HTTP
// or HTTPS scheme and a hostname, with no user information or fragment. Query
// parameters are allowed but are never included in default errors or logs.
func New(apiURL string, version Version, opts ...Option) (*Client, error) {
	if !version.Valid() {
		return nil, &CompatibilityError{Err: ErrUnsupportedVersion}
	}
	return newClient(apiURL, version, opts...)
}

func newClient(apiURL string, version Version, opts ...Option) (*Client, error) {
	endpoint, err := url.Parse(apiURL)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || strings.Contains(apiURL, "#") {
		return nil, ValidationError("invalid api endpoint")
	}
	endpoint.Scheme = strings.ToLower(endpoint.Scheme)
	if endpoint.Scheme != "http" && endpoint.Scheme != "https" {
		return nil, ValidationError("api endpoint must use http or https")
	}
	cfg := clientConfig{userAgent: defaultUserAgent, maxBytes: defaultMaxResponseBytes}
	for _, opt := range opts {
		if opt == nil {
			return nil, ValidationError("option must not be nil")
		}
		opt(&cfg)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	hc, owned, err := cfg.buildHTTPClient()
	if err != nil {
		return nil, err
	}
	hc.Jar = cfg.apiJar
	logger := cfg.logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Client{
		version: version, url: endpoint.String(), userAgent: cfg.userAgent, httpClient: hc,
		ownedTransport: owned, maxBytes: cfg.maxBytes, logger: logger,
		credentials: cfg.credentials,
	}, nil
}

// CloseIdleConnections releases idle connections in transports owned by this
// client. It does not interrupt active requests or close a borrowed transport,
// and the client remains usable. The owner of a borrowed transport handles its
// cleanup. Default and TLS-adjusted transports have a finite idle timeout.
func (c *Client) CloseIdleConnections() {
	if c != nil && c.ownedTransport != nil {
		c.ownedTransport.CloseIdleConnections()
	}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
	ID      int64  `json:"id"`
}

// Call invokes an arbitrary authenticated Zabbix API method and decodes the
// result into out (which may be nil). A non-nil out must be a non-nil pointer;
// it is replaced only after successful typed decoding. It is the escape hatch
// for methods this library does not yet wrap with a typed helper.
func (c *Client) Call(ctx context.Context, method string, params, out any) error {
	err := c.do(ctx, method, params, out, true)
	// A raw caller owns the operation contract, even for a known name.
	if req, ok := errors.AsType[*RequestError](err); ok && req.WriteUnconfirmed {
		raw := *req
		raw.WriteUnconfirmed = false
		return &raw
	}
	return err
}

func (c *Client) do(ctx context.Context, method string, params, out any, authenticate bool) error {
	token := ""
	if authenticate && c != nil && ctx != nil {
		state, err := c.requestCredentials(ctx, method)
		if err != nil {
			return err
		}
		token = state.token
	}
	return c.doWithToken(ctx, method, params, out, token, authenticate)
}

func (c *Client) checkRequest(ctx context.Context, method string) error {
	if c == nil || c.httpClient == nil {
		return requestError(method, ErrorKindInvalidParams, ValidationError("client must be constructed with new"))
	}
	if ctx == nil {
		return requestError(method, ErrorKindInvalidParams, ValidationError("context must not be nil"))
	}
	if err := ctx.Err(); err != nil {
		return requestErrorAt(method, ErrorKindTransport, RequestStagePreflight, err)
	}
	return nil
}

// doWithToken binds a request to an explicit credential snapshot. Login uses an
// empty token; Logout and compensating cleanup use the exact session they own.
func (c *Client) doWithToken(ctx context.Context, method string, params, out any, token string, useCookies bool) (resultErr error) {
	if err := c.checkRequest(ctx, method); err != nil {
		return err
	}
	destination := reflect.ValueOf(out)
	if out != nil && (destination.Kind() != reflect.Pointer || destination.IsNil()) {
		return requestError(method, ErrorKindInvalidParams, ValidationError("output must be nil or a non-nil pointer"))
	}
	if params == nil {
		params = []any{}
	}
	reqBody := rpcRequest{JSONRPC: jsonrpcVersion, Method: method, Params: params, ID: c.id.Add(1)}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return requestError(method, ErrorKindInvalidParams, err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return requestError(method, ErrorKindInvalidParams, err)
	}
	httpReq.Header.Set("Content-Type", "application/json-rpc")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", c.userAgent)
	if token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}
	hc := c.httpClient
	if !useCookies && hc.Jar != nil {
		// Suppress both Cookie and Set-Cookie without touching a shared client.
		anonymous := *hc
		anonymous.Jar = nil
		hc = &anonymous
	}
	if err := ctx.Err(); err != nil {
		return requestErrorAt(method, ErrorKindTransport, RequestStagePreflight, err)
	}
	var status int
	if c.logger.Enabled(ctx, slog.LevelDebug) {
		started := time.Now()
		defer func() { c.logExchange(ctx, method, reqBody.ID, started, status, resultErr) }()
	}
	httpResp, err := hc.Do(httpReq)
	if err != nil {
		return requestErrorAt(method, ErrorKindTransport, RequestStageDispatch, err)
	}
	status = httpResp.StatusCode
	defer httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusOK {
		return requestError(method, ErrorKindHTTP, &HTTPStatusError{StatusCode: httpResp.StatusCode})
	}
	return c.decodeResponse(method, reqBody.ID, httpResp.Body, out)
}

func (c *Client) decodeResponse(method string, id int64, body io.Reader, out any) error {
	reader := responseReader{limited: io.LimitedReader{R: body, N: c.maxBytes}}
	result, err := decodeRPCResponse(&reader, id)
	if readErr := reader.finish(method, c.maxBytes); readErr != nil {
		return readErr
	}
	if err != nil {
		kind := ErrorKindProtocol
		if _, ok := errors.AsType[*APIError](err); ok {
			kind = ErrorKindAPI
		}
		return requestError(method, kind, err)
	}
	// The decoder already owns the complete result. Transfer it directly
	// for namespace helpers and raw callers after validating the envelope.
	if message, ok := out.(*json.RawMessage); ok {
		*message = result
		return nil
	}
	if out != nil {
		destination := reflect.ValueOf(out)
		decoded := reflect.New(destination.Type().Elem())
		if err := json.Unmarshal(result, decoded.Interface()); err != nil {
			return resultError(method, err)
		}
		destination.Elem().Set(decoded.Elem())
	}
	return nil
}

// responseReader keeps transport failures distinct from JSON errors even
// when a decoder stops early or a Read returns data and an error together.
type responseReader struct {
	limited io.LimitedReader
	readErr error
}

func (r *responseReader) Read(p []byte) (int, error) {
	if r.readErr != nil {
		return 0, r.readErr
	}
	n, err := r.limited.Read(p)
	r.readErr = err
	return n, err
}

func (r *responseReader) finish(method string, limit int64) error {
	if r.readErr == nil && r.limited.N > 0 {
		// An invalid envelope must not mask a truncated or oversized body.
		_, r.readErr = io.Copy(io.Discard, &r.limited)
	}
	// io.Reader reserves the exact io.EOF sentinel for a clean end of input.
	// A joined error containing EOF can also carry a transport failure.
	//nolint:errorlint // Only the exact EOF sentinel denotes a clean io.Reader end.
	if r.readErr != nil && r.readErr != io.EOF {
		return requestError(method, ErrorKindTransport, r.readErr)
	}
	if r.limited.N == 0 {
		// Probe separately to avoid overflowing a limit of math.MaxInt64.
		var extra [1]byte
		n, err := io.ReadFull(r.limited.R, extra[:])
		if n != 0 {
			return requestError(method, ErrorKindResponseLimit, fmt.Errorf("response exceeds %d byte limit", limit))
		}
		if err != nil && err != io.EOF {
			return requestError(method, ErrorKindTransport, err)
		}
	}
	return nil
}

func readResponseBody(method string, body io.Reader, limit int64) ([]byte, error) {
	reader := responseReader{limited: io.LimitedReader{R: body, N: limit}}
	raw, err := io.ReadAll(&reader)
	if err != nil {
		return nil, requestError(method, ErrorKindTransport, err)
	}
	if err := reader.finish(method, limit); err != nil {
		return nil, err
	}
	return raw, nil
}
