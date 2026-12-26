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

func TestLoginCleanupPreservesInstalledCredential(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, initial, next string
		malformed           bool
	}{
		{"active session", "original", "returned", false},
		{"previous session", "returned", "next", false},
		{"current session with malformed data", "returned", "", true},
		{"new session with malformed data", "original", "returned", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			started, signal := authLatch(t)
			release, unblock := authLatch(t)
			var cleanups atomic.Int32
			c := responseServer(t, func(req rpcRequest) string {
				if req.Method == "user.logout" {
					cleanups.Add(1)
					return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":true}`, req.ID)
				}
				signal()
				<-release
				if tc.malformed {
					return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"sessionid":"returned","auth_type":"invalid"}}`, req.ID)
				}
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":"returned"}`, req.ID)
			}, WithSessionToken(tc.initial))
			t.Cleanup(unblock)
			done := make(chan error, 1)
			go func() {
				if tc.malformed {
					_, err := c.LoginWithUserData(t.Context(), "fixture", "secret")
					done <- err
					return
				}
				done <- c.Login(t.Context(), "fixture", "secret")
			}()
			awaitRequestStart(t, started, done)
			wantToken := tc.initial
			if tc.next != "" {
				if err := c.SetSessionToken(tc.next); err != nil {
					t.Fatal(err)
				}
				wantToken = tc.next
			}
			unblock()
			err := awaitAuthResult(t, done)
			want := ErrorKindAuthentication
			if tc.malformed {
				want = ErrorKindDecode
			}
			req, ok := errors.AsType[*RequestError](err)
			state, _ := c.authSnapshot()
			if !ok || req.Kind != want || state.kind != credentialSession || state.token != wantToken || cleanups.Load() != 0 {
				t.Fatalf("login error=%v, attempted logouts of existing credentials=%d", err, cleanups.Load())
			}
		})
	}
}

func TestLoginRejectsInvalidUserIdentity(t *testing.T) {
	t.Parallel()
	for name, conflict := range map[string]string{
		"missing user":   `"username":"fixture"`,
		"null user":      `"userid":null`,
		"zero user":      `"userid":"0"`,
		"malformed user": `"userid":"bad"`,
		"duplicate user": `"userid":"8","userid":"7"`,
		"mfa":            `"userid":"7","mfaid":0,"MFAID":1`,
		"secret":         `"userid":"7","secret":"first","secret":"second"`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var cleanups atomic.Int32
			c := responseServer(t, func(req rpcRequest) string {
				if req.Method == "user.logout" {
					cleanups.Add(1)
					return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":true}`, req.ID)
				}
				return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"sessionid":"private",%s}}`, req.ID, conflict)
			}, WithSessionToken("current"))
			s, err := c.LoginWithUserData(t.Context(), "fixture", "secret")
			req, ok := errors.AsType[*RequestError](err)
			if s != nil || !ok || req.Kind != ErrorKindProtocol || req.Method != "user.login" || strings.Contains(err.Error(), "private") {
				t.Fatalf("unexpected login outcome: %v", err)
			}
			// A distinct, unambiguous session ID still authorizes cleanup.
			state, _ := c.authSnapshot()
			if cleanups.Load() != 1 || state.token != "current" {
				t.Fatal("failed to clean up the new session or preserve the original")
			}
		})
	}
}

func TestCheckAuthenticationAmbiguousUserIdentity(t *testing.T) {
	t.Parallel()
	c := responseServer(t, func(r rpcRequest) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"userid":"9","userid":"1"}}`, r.ID)
	})
	session, err := c.User().CheckAuthentication(t.Context(), UserCheckAuthenticationParams{SessionID: "fixture"})
	req, ok := errors.AsType[*RequestError](err)
	if session != nil || !ok || req.Kind != ErrorKindProtocol || req.Method != "user.checkauthentication" {
		t.Fatalf("expected an authentication protocol error, got %v", err)
	}
}
