package zabbix

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCredentialBindingsAreClientSpecific(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	c := responseServer(t, func(req rpcRequest) string {
		calls.Add(1)
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":"7.4"}`, req.ID)
	}, WithAPIToken("first-secret"))
	other := responseServer(t, func(req rpcRequest) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":true}`, req.ID)
	})
	ctx := other.bindCredentials(c.bindCredentials(t.Context()))
	if err := c.SetAPIToken("second-secret"); err != nil {
		t.Fatal(err)
	}
	// Rebinding inside a nested helper must not mask the original change.
	ctx = c.bindCredentials(ctx)
	if err := c.checkCredentials(ctx); !errors.Is(err, AuthenticationErrorStateChanged) {
		t.Fatalf("lost the original binding: %v", err)
	}
	out := "unchanged"
	err := c.Call(ctx, "host.get", nil, &out)
	req, ok := errors.AsType[*RequestError](err)
	if !ok || req.Method != "host.get" || req.Kind != ErrorKindAuthentication ||
		!errors.Is(err, AuthenticationErrorStateChanged) || out != "unchanged" || calls.Load() != 0 {
		t.Fatalf("stale call = %v, calls=%d", err, calls.Load())
	}
	if strings.Contains(fmt.Sprint(ctx), "secret") || strings.Contains(err.Error(), "secret") {
		t.Fatal("binding disclosed a credential")
	}
	if err := other.Call(ctx, "host.get", nil, nil); err != nil {
		t.Fatalf("unrelated client's binding changed: %v", err)
	}
	if _, err := c.APIInfo().Version(ctx); err != nil || calls.Load() != 1 {
		t.Fatalf("anonymous version probe inherited a credential: %v", err)
	}
}

func TestCredentialBindingOnlyTracksInstalledState(t *testing.T) {
	t.Parallel()
	for _, successful := range []bool{false, true} {
		t.Run("success="+strconv.FormatBool(successful), func(t *testing.T) {
			t.Parallel()
			started := make(chan struct{})
			release, unblock := authLatch(t)
			c := responseServer(t, func(req rpcRequest) string {
				if req.Method == "user.login" {
					close(started)
					<-release
					if !successful {
						return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"error":{"code":-1,"message":"denied"}}`, req.ID)
					}
					return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":"next"}`, req.ID)
				}
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":true}`, req.ID)
			}, WithAPIToken("original"))
			t.Cleanup(unblock)
			before := c.bindCredentials(t.Context())
			done := make(chan error, 1)
			go func() { done <- c.Login(t.Context(), "fixture", "secret") }()
			awaitRequestStart(t, started, done)
			during := c.bindCredentials(t.Context())
			if err := c.Call(before, "host.get", nil, nil); err != nil {
				t.Fatalf("pending login affected original credential: %v", err)
			}
			unblock()
			if err := awaitAuthResult(t, done); (err == nil) != successful {
				t.Fatalf("login = %v", err)
			}
			for _, ctx := range []context.Context{before, during} {
				if err := c.checkCredentials(ctx); errors.Is(err, AuthenticationErrorStateChanged) != successful {
					t.Fatalf("binding change disagrees with login outcome: %v", err)
				}
			}
			if !successful {
				return
			}
			latest := c.bindCredentials(t.Context())
			if err := c.Logout(t.Context()); err != nil {
				t.Fatal(err)
			}
			if err := c.checkCredentials(latest); !errors.Is(err, AuthenticationErrorStateChanged) {
				t.Fatalf("logout did not invalidate binding: %v", err)
			}
		})
	}
}

func TestCredentialChangePreservesInFlightReceipt(t *testing.T) {
	t.Parallel()
	var c *Client
	var calls int
	tr := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		_ = req.Body.Close()
		if req.Header.Get("Authorization") != "Bearer old" {
			t.Error("request did not snapshot the original credential")
		}
		c.ClearCredentials()
		if err := c.SetSessionToken("old"); err != nil {
			t.Error(err)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(
			`{"jsonrpc":"2.0","id":1,"result":{"hostids":["123"]}}`,
		))}, nil
	})
	var err error
	c, err = New("https://example.invalid/", Version74, WithSessionToken("old"), WithHTTPClient(&http.Client{Transport: tr}))
	if err != nil {
		t.Fatal(err)
	}
	ctx := c.bindCredentials(t.Context())
	var out struct {
		IDs []string `json:"hostids"`
	}
	if err := c.Call(ctx, "host.update", nil, &out); err != nil || len(out.IDs) != 1 || out.IDs[0] != "123" {
		t.Fatalf("in-flight receipt lost: %v", err)
	}
	if err := c.Call(ctx, "host.get", nil, nil); !errors.Is(err, AuthenticationErrorStateChanged) || calls != 1 {
		t.Fatalf("read-back crossed credentials: %v, calls=%d", err, calls)
	}
}

func TestPreCanceledAuthenticationDoesNotSupersedeLogin(t *testing.T) {
	t.Parallel()
	started := make(chan struct{})
	release, unblock := authLatch(t)
	var calls atomic.Int32
	c := responseServer(t, func(req rpcRequest) string {
		if calls.Add(1) == 1 {
			close(started)
			<-release
		}
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":"new-session"}`, req.ID)
	}, WithSessionToken("old-session"))
	t.Cleanup(unblock)
	done := make(chan error, 1)
	go func() { done <- c.Login(t.Context(), "fixture", "secret") }()
	awaitRequestStart(t, started, done)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, invoke := range []func() error{
		func() error { return c.Login(ctx, "fixture", "secret") },
		func() error { _, err := c.LoginWithUserData(ctx, "fixture", "secret"); return err },
		func() error { return c.Logout(ctx) },
		func() error { return c.Call(ctx, "host.get", failingJSON{}, nil) },
	} {
		err := invoke()
		req, ok := errors.AsType[*RequestError](err)
		if !ok || req.Kind != ErrorKindTransport || !errors.Is(err, context.Canceled) {
			t.Fatalf("pre-canceled request = %v", err)
		}
	}
	unblock()
	if err := awaitAuthResult(t, done); err != nil || calls.Load() != 1 {
		t.Fatalf("canceled attempt superseded the login: %v, calls=%d", err, calls.Load())
	}
	state, _ := c.authSnapshot()
	if state.kind != credentialSession || state.token != "new-session" {
		t.Fatal("in-flight session was lost")
	}
}
