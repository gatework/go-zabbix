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
	"strings"
	"testing"
	"testing/iotest"
)

func TestRequestWriteStages(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		kind    ErrorKind
		stage   RequestStage
		unknown bool
	}{
		{"invalid", 0, "", ErrorKindInvalidParams, RequestStagePreflight, false},
		{"cancelled", 0, "", ErrorKindTransport, RequestStagePreflight, false},
		{"lost", 0, "", ErrorKindTransport, RequestStageDispatch, true},
		{"http", 503, "private", ErrorKindHTTP, RequestStageResponse, true},
		{"read", 200, "", ErrorKindTransport, RequestStageResponse, true},
		{"limit", 200, strings.Repeat(" ", 512), ErrorKindResponseLimit, RequestStageResponse, true},
		{"wrong id", 200, `{"id":2,"jsonrpc":"2.0","result":{"groupids":["7"]}}`, ErrorKindProtocol, RequestStageResponse, true},
		{"receipt", 200, `{"id":1,"jsonrpc":"2.0","result":{"groupids":[]}}`, ErrorKindProtocol, RequestStageResponse, true},
		{"shape", 200, `{"id":1,"jsonrpc":"2.0","result":{"groupids":"7"}}`, ErrorKindDecode, RequestStageResponse, true},
		{"rejected", 200, `{"id":1,"jsonrpc":"2.0","error":{"code":-32602,"message":"private"}}`, ErrorKindAPI, RequestStageResponse, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			for _, version := range []Version{Version74, Version80} {
				calls := 0
				client, err := New("https://example.invalid/?private", version,
					WithMaxResponseBytes(256),
					WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
						calls++
						_ = r.Body.Close()
						if tc.status == 0 {
							return nil, context.DeadlineExceeded
						}
						var body io.Reader = strings.NewReader(tc.body)
						if tc.name == "read" {
							body = iotest.ErrReader(io.ErrUnexpectedEOF)
						}
						return &http.Response{StatusCode: tc.status, Body: io.NopCloser(body)}, nil
					})}))
				if err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithCancel(t.Context())
				if tc.name == "cancelled" {
					cancel()
				}
				input := HostGroupCreateParams{Name: "private"}
				if tc.name == "invalid" {
					input.Name = ""
				}
				receipt, err := client.HostGroup().Create(ctx, input)
				cancel()
				req, ok := errors.AsType[*RequestError](err)
				if !ok || req.Kind != tc.kind || req.Stage != tc.stage || req.WriteUnconfirmed != tc.unknown ||
					errors.Is(fmt.Errorf("create: %w", err), ErrWriteUnconfirmed) != tc.unknown || receipt.IDs() != nil ||
					strings.Contains(err.Error(), "private") {
					t.Fatalf("%s: request=%+v, error=%v", version, req, err)
				}
				if tc.stage == RequestStagePreflight && calls != 0 || tc.stage != RequestStagePreflight && calls != 1 {
					t.Fatalf("calls=%d", calls)
				}
				if tc.name == "lost" && !errors.Is(err, context.DeadlineExceeded) || tc.name == "read" && !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatal("cause lost")
				}
			}
		})
	}
}

func TestRequestReadAndRawCallLeaveWriteDecisionToCaller(t *testing.T) {
	t.Parallel()
	client, err := New("https://example.invalid", Version74, WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		_ = r.Body.Close()
		return nil, io.ErrUnexpectedEOF
	})}))
	if err != nil {
		t.Fatal(err)
	}
	_, readErr := client.Host().Get(t.Context(), HostGetParams{})
	for _, err := range []error{readErr, client.Call(t.Context(), "host.update", nil, nil), client.Call(t.Context(), "private.update", nil, nil)} {
		req, ok := errors.AsType[*RequestError](err)
		if !ok || req.Stage != RequestStageDispatch || req.WriteUnconfirmed || errors.Is(err, ErrWriteUnconfirmed) || strings.Contains(err.Error(), "private") {
			t.Fatalf("unexpected classification: %v", err)
		}
	}
}

func TestWriteClassificationCoversMatrix(t *testing.T) {
	t.Parallel()
	for method := range readMatrix(t, "methods") {
		// These methods are queries, previews, diagnostics or session management.
		exempt := strings.HasSuffix(method, ".get")
		switch method {
		case "apiinfo.version", "configuration.export", "configuration.importcompare", "sla.getsli",
			"script.getscriptsbyevents", "script.getscriptsbyhosts", "user.checkauthentication",
			"user.login", "user.logout", "userdirectory.test":
			exempt = true
		}
		if errors.Is(requestError(method, ErrorKindProtocol, io.ErrUnexpectedEOF), ErrWriteUnconfirmed) == exempt {
			t.Errorf("review write semantics for %s", method)
		}
	}
}

func TestRPCCompletionLog(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	client := responseServer(t, func(req rpcRequest) string {
		if req.ID == 1 {
			return `{"jsonrpc":"2.0","id":1,"result":[]}`
		}
		return `{"jsonrpc":"2.0","id":2,"error":{"code":-32602,"message":"private-error","data":"private-body"}}`
	}, WithAPIToken("private-token"), WithLogger(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	if _, err := client.Host().Get(t.Context(), HostGetParams{}); err != nil {
		t.Fatal(err)
	}
	err := client.Call(t.Context(), "private-operation", map[string]string{"field": "private-value"}, nil)
	if err == nil || strings.Contains(err.Error(), "private") || strings.Contains(logs.String(), "private") {
		t.Fatal("raw identity or payload appeared in diagnostics")
	}
	for i, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal(err)
		}
		if i > 1 || event["id"] != float64(i+1) || event["method"] != []string{"host.get", "raw"}[i] || event["component"] != "go-zabbix" ||
			event["http_status"] != float64(200) || event["stage"] != "response" || event["duration_ms"] == nil ||
			event["error_kind"] != []string{"", string(ErrorKindAPI)}[i] {
			t.Fatalf("event=%+v", event)
		}
	}
	if bytes.Count(logs.Bytes(), []byte("\n")) != 2 {
		t.Fatal("expected one completion per dispatch")
	}
}

type delegatedParams struct{ cause error }

func (p delegatedParams) MarshalJSON() ([]byte, error) { return nil, p.cause }

func TestRequestWriteOutcomeBelongsToCurrentRPC(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		cause error
	}{
		{"delegated mutation", requestErrorAt("host.update", ErrorKindTransport, RequestStageDispatch, io.ErrUnexpectedEOF)},
		{"joined marker", errors.Join(ErrWriteUnconfirmed, io.ErrUnexpectedEOF)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client, err := New("https://example.invalid/?private", Version80,
				WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					defer req.Body.Close()
					return nil, tc.cause
				})}))
			if err != nil {
				t.Fatal(err)
			}
			ctx := t.Context()
			_, readErr := client.Host().Get(ctx, HostGetParams{})
			loginErr := client.Login(ctx, "test", "fixture")
			_, writeErr := client.HostGroup().Create(ctx, HostGroupCreateParams{Name: "fixture"})
			for _, rpc := range []struct {
				name    string
				err     error
				stage   RequestStage
				unknown bool
			}{
				{"read", readErr, RequestStageDispatch, false},
				{"login", loginErr, RequestStageDispatch, false},
				{"write", writeErr, RequestStageDispatch, true},
				{"known raw", client.Call(ctx, "host.update", nil, nil), RequestStageDispatch, false},
				{"extension", client.Call(ctx, "extension", nil, nil), RequestStageDispatch, false},
				{"preflight", client.Call(ctx, "host.update", delegatedParams{tc.cause}, nil), RequestStagePreflight, false},
			} {
				req, ok := errors.AsType[*RequestError](rpc.err)
				if !ok || req.Stage != rpc.stage || req.WriteUnconfirmed != rpc.unknown ||
					errors.Is(fmt.Errorf("wrapped: %w", rpc.err), ErrWriteUnconfirmed) != rpc.unknown {
					t.Errorf("%s: wrong operation outcome %v", rpc.name, rpc.err)
					continue
				}
				if strings.Contains(rpc.err.Error(), "private") || !errors.Is(rpc.err, tc.cause) ||
					!errors.Is(rpc.err, io.ErrUnexpectedEOF) || !errors.Is(req.Err, ErrWriteUnconfirmed) {
					t.Errorf("%s: lost cause or exposed diagnostics", rpc.name)
				}
				if _, ok := errors.AsType[*url.Error](rpc.err); !ok && rpc.stage == RequestStageDispatch {
					t.Errorf("%s: lost transport error", rpc.name)
				}
				if _, ok := errors.AsType[*json.MarshalerError](rpc.err); !ok && rpc.stage == RequestStagePreflight {
					t.Errorf("%s: lost marshal error", rpc.name)
				}
			}
		})
	}
}

func TestRequestNestedOutcomes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		cause error
	}{
		{"ordinary cause", io.ErrUnexpectedEOF},
		{"nested write", errors.Join(io.ErrUnexpectedEOF, ErrWriteUnconfirmed)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.cause
			for range 64 {
				err = requestError("host.get", ErrorKindTransport, fmt.Errorf("delegated: %w", err))
			}
			if errors.Is(err, ErrWriteUnconfirmed) || !errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, context.Canceled) {
				t.Fatal("incorrect nested outcome or missing diagnostic")
			}
			if _, ok := errors.AsType[*APIError](err); ok {
				t.Fatal("unexpected API error")
			}
		})
	}
	//nolint:errorlint // Verify the immediate cause itself, including that no wrapper was added.
	if errors.Unwrap(requestError("host.get", ErrorKindTransport, io.ErrUnexpectedEOF)) != io.ErrUnexpectedEOF {
		t.Fatal("ordinary error chain changed")
	}
}
