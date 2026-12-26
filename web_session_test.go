package zabbix_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gatework/go-zabbix"
)

func TestWebClient_ClearSessionSupersedesLogin(t *testing.T) {
	t.Parallel()
	t.Run("new session", func(t *testing.T) {
		t.Parallel()
		testClearDuringLogin(t, false)
	})
	t.Run("repeated session", func(t *testing.T) {
		t.Parallel()
		testClearDuringLogin(t, true)
	})
}

func testClearDuringLogin(t *testing.T, repeated bool) {
	t.Helper()
	started, release := make(chan struct{}), make(chan struct{})
	var revoked atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/zabbix/index.php" {
			close(started)
			<-release
			http.SetCookie(w, &http.Cookie{Name: "zbx_session", Value: webSessionCookie(), Path: "/zabbix/"})
			http.Redirect(w, r, "/zabbix/zabbix.php", http.StatusSeeOther)
			return
		}
		var request struct {
			Method string `json:"method"`
			ID     int64  `json:"id"`
		}
		if r.URL.Path != "/zabbix/api_jsonrpc.php" || json.NewDecoder(r.Body).Decode(&request) != nil || request.Method != "user.logout" {
			t.Error("expected orphan session cleanup")
		}
		revoked.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": true})
	}))
	t.Cleanup(server.Close)
	// Release the handler before server.Close, including on an early test failure.
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})
	hc := server.Client()
	wantRevoked := int32(1)
	if repeated {
		base, err := url.Parse(server.URL + "/zabbix/")
		if err != nil {
			t.Fatal(err)
		}
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		jar.SetCookies(base, []*http.Cookie{{Name: "zbx_session", Value: webSessionCookie(), Path: "/zabbix/"}})
		hc.Jar = jar
		wantRevoked = 0
	}
	client, err := zabbix.NewWebClient(server.URL+"/zabbix/", zabbix.Version74, zabbix.WebOptions{HTTPClient: hc})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- client.Login(ctx, "monitor", "secret") }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := client.ClearSession(); err != nil {
		t.Fatal(err)
	}
	close(release)
	select {
	case err := <-done:
		if !errors.Is(err, zabbix.WebErrorAuthenticationRequired) {
			t.Fatalf("superseded login: %v", err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if revoked.Load() != wantRevoked {
		t.Fatalf("cleanup requests = %d", revoked.Load())
	}
	if _, err := client.Chart(ctx, chartRequest()); !errors.Is(err, zabbix.WebErrorAuthenticationRequired) {
		t.Fatalf("late login restored cleared cookies: %v", err)
	}
}

func TestWebClient_CookiesArePrivateAndFailedLogoutRetainsSession(t *testing.T) {
	t.Parallel()
	picture := chartPNG(t, 940, 280)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/zabbix/api_jsonrpc.php" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if _, err := r.Cookie("zbx_session"); err != nil {
			t.Error("private cookie disappeared")
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(picture)
	}))
	t.Cleanup(server.Close)
	hc := server.Client()
	hc.Jar, _ = cookiejar.New(nil)
	base, _ := url.Parse(server.URL + "/zabbix/")
	hc.Jar.SetCookies(base, []*http.Cookie{{Name: "zbx_session", Value: webSessionCookie()}})
	client, err := zabbix.NewWebClient(base.String(), zabbix.Version74, zabbix.WebOptions{HTTPClient: hc})
	if err != nil {
		t.Fatal(err)
	}
	// Mutating the caller jar after construction cannot erase the private copy.
	hc.Jar.SetCookies(base, []*http.Cookie{{Name: "zbx_session", MaxAge: -1}})
	if err := client.Logout(t.Context()); err == nil {
		t.Fatal("failed revoke accepted")
	}
	if _, err := client.Chart(t.Context(), chartRequest()); err != nil {
		t.Fatal(err)
	}
	if len(hc.Jar.Cookies(base)) != 0 {
		t.Fatal("private operations mutated caller cookies")
	}
	if err := client.ClearSession(); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Chart(t.Context(), chartRequest()); !errors.Is(err, zabbix.WebErrorAuthenticationRequired) {
		t.Fatal(err)
	}
}

func TestWebClient_FailedLogoutDiscardsResponseCookies(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		status int
		cookie http.Cookie
	}{
		{"http failure deletes cookie", http.StatusServiceUnavailable, http.Cookie{MaxAge: -1}},
		{"rpc false replaces cookie", http.StatusOK, http.Cookie{Value: "replacement"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				cookie, err := r.Cookie("zbx_session")
				if err != nil || cookie.Value != webSessionCookie() {
					t.Error("logout did not use the original session cookie")
				}
				var req struct{ ID int64 }
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					return
				}
				success := calls.Add(1) == 2
				if !success {
					change := tc.cookie
					change.Name, change.Path = "zbx_session", "/zabbix"
					http.SetCookie(w, &change)
					w.WriteHeader(tc.status)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": success})
			}))
			t.Cleanup(server.Close)
			client := newTestWebClient(t, server, zabbix.WebOptions{})
			if err := client.Logout(t.Context()); err == nil {
				t.Fatal("failed revoke accepted")
			}
			if err := client.Logout(t.Context()); err != nil || calls.Load() != 2 {
				t.Fatalf("retry lost the original session: %v, calls = %d", err, calls.Load())
			}
		})
	}
}

func TestWebClient_LogoutPreservesNewGeneration(t *testing.T) {
	t.Parallel()
	started, release := make(chan struct{}), make(chan struct{})
	picture := chartPNG(t, 940, 280)
	newCookie := webSessionCookieFor("new-session")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/zabbix/api_jsonrpc.php":
			cookie, err := r.Cookie("zbx_session")
			if err != nil || cookie.Value != webSessionCookie() || r.Header.Get("Authorization") != "Bearer 0123456789abcdef0123456789abcdef" {
				t.Error("logout did not use matching credentials for the original session")
			}
			var req struct{ ID int64 }
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
				return
			}
			close(started)
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "zbx_session", MaxAge: -1, Path: "/zabbix/"})
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": true})
		case "/zabbix/index.php":
			http.SetCookie(w, &http.Cookie{Name: "zbx_session", Value: newCookie, Path: "/zabbix/"})
			http.Redirect(w, r, "/zabbix/zabbix.php", http.StatusSeeOther)
		case "/zabbix/chart.php":
			assertChartRequestWithCookie(t, r, newCookie)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(picture)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	client := newTestWebClient(t, server, zabbix.WebOptions{Timezone: time.FixedZone("UTC+8", 8*3600)})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- client.Logout(ctx) }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := client.ClearSession(); err != nil {
		t.Fatal(err)
	}
	if err := client.Login(ctx, "monitor", "fixture"); err != nil {
		t.Fatal(err)
	}
	unblock()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := client.Chart(ctx, chartRequest()); err != nil {
		t.Fatalf("older logout removed the new session: %v", err)
	}
}

func TestClient_ZeroValueRequestsReturnErrors(t *testing.T) {
	t.Parallel()
	var client zabbix.Client
	for name, invoke := range map[string]func() error{
		"raw":     func() error { return client.Call(t.Context(), "host.get", nil, nil) },
		"version": func() error { _, err := client.APIInfo().Version(t.Context()); return err },
		"login":   func() error { return client.Login(t.Context(), "monitor", "secret") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var requestErr *zabbix.RequestError
			if err := invoke(); !errors.As(err, &requestErr) || requestErr.Kind != zabbix.ErrorKindInvalidParams {
				t.Fatalf("zero client = %v", err)
			}
		})
	}
}

func TestWebClientRejectsAmbiguousBorrowedSession(t *testing.T) {
	t.Parallel()
	base, err := url.Parse("https://example.invalid/zabbix/")
	if err != nil {
		t.Fatal(err)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(base, []*http.Cookie{
		{Name: "zbx_session", Value: webSessionCookieFor("root"), Path: "/"},
		{Name: "zbx_session", Value: webSessionCookieFor("frontend"), Path: "/zabbix/"},
	})
	hc := &http.Client{Jar: jar}
	client, err := zabbix.NewWebClient(base.String(), zabbix.Version74, zabbix.WebOptions{HTTPClient: hc})
	if client != nil || !errors.Is(err, zabbix.WebErrorInvalidRequest) {
		t.Fatalf("accepted ambiguous session identities: %v", err)
	}
	if len(jar.Cookies(base)) != 2 {
		t.Fatal("constructor altered the caller's jar")
	}
}

func TestWebClientLogoutRefusesConflictingCookiePaths(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/zabbix/chart.php", "/zabbix/"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.URL.Path != "/zabbix/index.php" {
					t.Error("ambiguous identity authorized a logout")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				http.SetCookie(w, &http.Cookie{Name: "zbx_session", Value: webSessionCookieFor("frontend"), Path: path})
				http.SetCookie(w, &http.Cookie{Name: "zbx_session", Value: webSessionCookieFor("other"), Path: "/zabbix/api_jsonrpc.php"})
				http.Redirect(w, r, "/zabbix/zabbix.php", http.StatusSeeOther)
			}))
			t.Cleanup(server.Close)
			client, err := zabbix.NewWebClient(server.URL+"/zabbix/", zabbix.Version74, zabbix.WebOptions{HTTPClient: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			if err := client.Login(t.Context(), "fixture", "secret"); err != nil {
				t.Fatal(err)
			}
			if err := client.Logout(t.Context()); !errors.Is(err, zabbix.WebErrorAuthenticationRequired) || calls.Load() != 1 {
				t.Fatalf("conflicting session logout: %v, calls=%d", err, calls.Load())
			}
		})
	}
}
