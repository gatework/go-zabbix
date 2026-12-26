package zabbix

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/iotest"
)

func TestRPCRejectsAmbiguousEnvelope(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"duplicate version":       `{"jsonrpc":"1.0","jsonrpc":"2.0","id":1,"result":true}`,
		"duplicate id":            `{"jsonrpc":"2.0","id":2,"id":1,"result":true}`,
		"escaped duplicate id":    `{"jsonrpc":"2.0","id":1,"\u0069d":1,"result":true}`,
		"duplicate result":        `{"jsonrpc":"2.0","id":1,"result":null,"result":true}`,
		"duplicate error":         `{"jsonrpc":"2.0","id":1,"error":null,"error":{"code":1,"message":"secret"}}`,
		"wrong case version":      `{"JSONRPC":"2.0","id":1,"result":true}`,
		"wrong case id":           `{"jsonrpc":"2.0","ID":1,"result":true}`,
		"wrong case result":       `{"jsonrpc":"2.0","id":1,"Result":true}`,
		"wrong case error":        `{"jsonrpc":"2.0","id":1,"ERROR":{"code":1,"message":"secret"}}`,
		"wrong case alias":        `{"jsonrpc":"2.0","id":1,"ID":1,"result":true}`,
		"duplicate error code":    `{"jsonrpc":"2.0","id":1,"error":{"code":1,"code":2,"message":"secret"}}`,
		"duplicate error message": `{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"secret","message":"other"}}`,
		"duplicate error data":    `{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"secret","data":"a","data":"b"}}`,
		"wrong case error code":   `{"jsonrpc":"2.0","id":1,"error":{"Code":1,"message":"secret"}}`,
		"wrong case error data":   `{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"secret","Data":"secret"}}`,
		"trailing garbage":        `{"jsonrpc":"2.0","id":1,"result":true}x`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := responseServer(t, func(rpcRequest) string { return body })
			out := json.RawMessage("false")
			err := c.Call(t.Context(), "host.get", nil, &out)
			req, ok := errors.AsType[*RequestError](err)
			if !ok || req.Kind != ErrorKindProtocol || string(out) != "false" {
				t.Fatalf("ambiguous response accepted or output changed: %v", err)
			}
			if _, ok := errors.AsType[*APIError](err); ok || strings.Contains(err.Error(), "secret") {
				t.Fatal("ambiguous error was trusted or disclosed")
			}
		})
	}
}

func TestRPCAllowsExtensionsAndOwnsRawOutput(t *testing.T) {
	t.Parallel()
	c := responseServer(t, func(req rpcRequest) string {
		if req.ID == 1 {
			return `{"trace":{"id":2,"error":{}}, "result":{"Result":true,"n":9007199254740993}, "id":1, "jsonrpc":"2.0"} `
		}
		return `{"jsonrpc":"2.0","id":2,"error":{"code":-32602,"message":"secret","debug":[{"message":"trace"}]}}`
	})
	original := json.RawMessage("unchanged")
	out := original
	if err := c.Call(t.Context(), "host.get", nil, &out); err != nil {
		t.Fatal(err)
	}
	want := []byte(`{"Result":true,"n":9007199254740993}`)
	if !bytes.Equal(out, want) || string(original) != "unchanged" {
		t.Fatal("raw output lost precision or reused the caller's storage")
	}
	err := c.Call(t.Context(), "host.get", nil, &out)
	api, ok := errors.AsType[*APIError](err)
	if !ok || api.Code != -32602 || !bytes.Equal(out, want) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("debug extension changed API error semantics: %v", err)
	}
}

func TestAmbiguousLoginIdentityDoesNotAuthorizeCleanup(t *testing.T) {
	t.Parallel()
	for name, result := range map[string]string{
		"duplicate":                   `{"sessionid":"one","sessionid":"two"}`,
		"wrong case":                  `{"SessionID":"one"}`,
		"conflict and malformed user": `{"sessionid":"one","SessionID":"two","type":"invalid"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			c := responseServer(t, func(req rpcRequest) string {
				calls.Add(1)
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":%s}`, req.ID, result)
			}, WithAPIToken("original"))
			session, err := c.LoginWithUserData(t.Context(), "fixture", "secret")
			state, _ := c.authSnapshot()
			req, ok := errors.AsType[*RequestError](err)
			if !ok || req.Kind != ErrorKindProtocol || session != nil || state.token != "original" || calls.Load() != 1 {
				t.Fatalf("ambiguous session installed or revoked: %v, calls=%d", err, calls.Load())
			}
		})
	}
}

func TestRPCStreamReadFailuresTakePrecedence(t *testing.T) {
	t.Parallel()
	const valid = `{"jsonrpc":"2.0","id":1,"result":true}`
	const exact = int64(len(valid))
	for _, tc := range []struct {
		name  string
		body  io.Reader
		limit int64
		kind  ErrorKind
	}{
		{"valid prefix plus byte", strings.NewReader(valid + " "), exact, ErrorKindResponseLimit},
		{"malformed oversized body", iotest.OneByteReader(strings.NewReader("x" + valid)), exact, ErrorKindResponseLimit},
		{"malformed and truncated", io.MultiReader(strings.NewReader("x"), iotest.ErrReader(io.ErrUnexpectedEOF)), exact, ErrorKindTransport},
		{"error with last chunk", iotest.DataErrReader(io.MultiReader(strings.NewReader(valid), iotest.ErrReader(io.ErrUnexpectedEOF))), exact + 1, ErrorKindTransport},
		{"joined eof", io.MultiReader(strings.NewReader(valid), iotest.ErrReader(errors.Join(io.EOF, io.ErrUnexpectedEOF))), exact + 1, ErrorKindTransport},
		{"probe read error", io.MultiReader(strings.NewReader(valid), iotest.ErrReader(io.ErrUnexpectedEOF)), exact, ErrorKindTransport},
		{"largest limit", iotest.OneByteReader(strings.NewReader(valid)), math.MaxInt64, ErrorKindUnknown},
		{"exact with eof", iotest.DataErrReader(strings.NewReader(valid)), exact, ErrorKindUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tr := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				_ = req.Body.Close()
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(tc.body)}, nil
			})
			c, err := New("https://example.invalid/", Version74, WithMaxResponseBytes(tc.limit), WithHTTPClient(&http.Client{Transport: tr}))
			if err != nil {
				t.Fatal(err)
			}
			out := false
			err = c.Call(t.Context(), "host.get", nil, &out)
			if tc.kind == ErrorKindUnknown {
				if err != nil || !out {
					t.Fatalf("valid stream rejected: %v", err)
				}
				return
			}
			req, ok := errors.AsType[*RequestError](err)
			if !ok || req.Kind != tc.kind || out {
				t.Fatalf("stream error = %v, out=%v", err, out)
			}
			if tc.kind == ErrorKindTransport && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatal("read failure lost its cause")
			}
		})
	}
}

func TestRPCStreamDrainsInvalidResponseForReuse(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if calls.Add(1) == 1 {
			// Force more data than the decoder initially buffers.
			_, _ = io.WriteString(w, "x"+strings.Repeat(" ", 64<<10))
			return
		}
		writeRPCResult(w, 2, true)
	}))
	t.Cleanup(server.Close)
	c, err := New(server.URL, Version74)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.CloseIdleConnections)
	err = c.Call(t.Context(), "host.get", nil, nil)
	if req, ok := errors.AsType[*RequestError](err); !ok || req.Kind != ErrorKindProtocol {
		t.Fatalf("malformed response = %v", err)
	}
	var reused atomic.Bool
	ctx := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) { reused.Store(info.Reused) },
	})
	if err := c.Call(ctx, "host.get", nil, nil); err != nil || !reused.Load() {
		t.Fatalf("second request = %v, reused=%v", err, reused.Load())
	}
}

// One shared client receives good responses interleaved with failures on
// different connections. A failed call must never publish even the first
// decoded field or affect a neighbour's output.
func TestConcurrentClientResponses(t *testing.T) {
	t.Parallel()
	const workers, calls = 8, 12
	replies := [...]struct {
		kind    ErrorKind
		payload string
	}{
		{ErrorKindUnknown, ""},
		{ErrorKindProtocol, `"result":null,"result":{"value":1}`},
		{ErrorKindDecode, `"result":{"value":1,"count":"private-fixture"}`},
		{ErrorKindAPI, `"error":{"code":-32602,"message":"private-fixture"}`},
		{ErrorKindResponseLimit, `"result":"` + strings.Repeat("private-fixture", 32) + `"`},
		{ErrorKindHTTP, ""},
	}
	var ids sync.Map
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		var q struct {
			ID     int64
			Params struct{ Index int }
		}
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			t.Error(err)
			return
		}
		if _, exists := ids.LoadOrStore(q.ID, struct{}{}); exists {
			t.Errorf("reused RPC ID %d", q.ID)
		}
		i := q.Params.Index
		reply := replies[i%len(replies)]
		if reply.kind == ErrorKindHTTP {
			http.Error(w, "private-fixture", http.StatusBadGateway)
			return
		}
		if reply.kind == ErrorKindUnknown {
			reply.payload = fmt.Sprintf(`"result":{"value":%d}`, i)
		}
		_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,%s}`, q.ID, reply.payload)
	}))
	t.Cleanup(server.Close)
	c, err := New(server.URL, Version80, WithMaxResponseBytes(256))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.CloseIdleConnections)
	type result struct{ Value, Count int }
	var group sync.WaitGroup
	for worker := range workers {
		group.Go(func() {
			for n := range calls {
				i := worker*calls + (worker+n)%calls
				got := result{-1, -1}
				err := c.Call(t.Context(), "test.echo", map[string]int{"index": i}, &got)
				want := replies[i%len(replies)].kind
				if want == ErrorKindUnknown {
					if err != nil || got != (result{i, 0}) {
						t.Errorf("request %d: %v, %v", i, got, err)
					}
					continue
				}
				fail, ok := errors.AsType[*RequestError](err)
				if !ok || fail.Kind != want || got != (result{-1, -1}) || strings.Contains(err.Error(), "private-fixture") {
					t.Errorf("request %d: want %v with original output and no payload", i, want)
				}
			}
		})
	}
	group.Wait()
	if requests.Load() != workers*calls {
		t.Errorf("received %d requests for %d calls", requests.Load(), workers*calls)
	}
}
