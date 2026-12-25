package zabbix

import (
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAnonymousCookies(t *testing.T) {
	t.Parallel()
	t.Run("default", func(t *testing.T) {
		t.Parallel()
		testCookies(t, false)
	})
	t.Run("proxy", func(t *testing.T) {
		t.Parallel()
		testCookies(t, true)
	})
	var jar *cookiejar.Jar
	if _, err := New("https://example.invalid", Version74, WithAPICookieJar(jar)); err == nil {
		t.Error("accepted typed nil jar")
	}
}

func testCookies(t *testing.T, optIn bool) {
	t.Helper()
	wantCookie := ""
	if optIn {
		wantCookie = "proxy=one"
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		if err := jsonDecodeRequest(r, &req); err != nil {
			t.Error(err)
			return
		}
		if req.Method == "host.get" {
			if r.Header.Get("Cookie") != wantCookie {
				t.Error("unexpected API cookies")
			}
			http.SetCookie(w, &http.Cookie{Name: "proxy", Value: "two", Path: "/"})
			writeRPCResult(w, req.ID, []Host{})
			return
		}
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Errorf("%s leaked credentials", req.Method)
		}
		http.SetCookie(w, &http.Cookie{Name: "anon", Value: "unexpected", Path: "/"})
		switch req.Method {
		case "apiinfo.version":
			writeRPCResult(w, req.ID, "8.0.1")
		case "user.login":
			writeRPCResult(w, req.ID, "session")
		case "user.checkauthentication":
			writeRPCResult(w, req.ID, User{UserID: "1"})
		case "serverinfo.get":
			writeRPCResult(w, req.ID, ServerInfo{ServerID: "fixture"})
		default:
			t.Errorf("unexpected %s", req.Method)
		}
	}))
	defer server.Close()
	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(u, []*http.Cookie{{Name: "proxy", Value: "one", Path: "/"}})
	hc := &http.Client{Jar: jar}
	options := []Option{WithHTTPClient(hc), WithAPIToken("dummy")}
	if optIn {
		options = append([]Option{WithAPICookieJar(jar)}, options...)
	}
	c, err := Dial(t.Context(), server.URL, options...)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Login(t.Context(), "test", "test"); err != nil {
		t.Fatal(err)
	}
	if _, err = c.User().CheckAuthentication(t.Context(), UserCheckAuthenticationParams{Token: "other"}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.ServerInfo().Get(t.Context(), ServerInfoGetParams{ServerID: "fixture"}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Host().Get(t.Context(), HostGetParams{}); err != nil {
		t.Fatal(err)
	}
	want := "one"
	if optIn {
		want = "two"
	}
	if cookies := jar.Cookies(u); hc.Jar != jar || len(cookies) != 1 || cookies[0].Value != want {
		t.Error("unexpected changes to borrowed jar")
	}
}

func TestLogoutOverlappingLogin(t *testing.T) {
	for _, fail := range []bool{true, false} {
		t.Run(map[bool]string{true: "failed", false: "pending"}[fail], func(t *testing.T) {
			logout, sendLogout := authLatch(t)
			login, sendLogin := authLatch(t)
			atLogout, notifyLogout := authLatch(t)
			atLogin, notifyLogin := authLatch(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req rpcRequest
				if err := jsonDecodeRequest(r, &req); err != nil {
					t.Error(err)
					return
				}
				switch req.Method {
				case "user.logout":
					notifyLogout()
					<-logout
					writeRPCResult(w, req.ID, true)
				case "user.login":
					notifyLogin()
					<-login
					if fail {
						http.Error(w, "failure", http.StatusForbidden)
						return
					}
					writeRPCResult(w, req.ID, "next")
				case "host.get":
					if r.Header.Get("Authorization") != "" {
						t.Error("revoked session sent")
					}
					writeRPCResult(w, req.ID, []Host{})
				default:
					t.Errorf("unexpected %s", req.Method)
				}
			}))
			defer server.Close()
			defer sendLogout()
			defer sendLogin()
			c, err := New(server.URL, Version80, WithSessionToken("old"))
			if err != nil {
				t.Fatal(err)
			}
			defer c.CloseIdleConnections()
			before := c.bindCredentials(t.Context())
			revoked, entered := make(chan error, 1), make(chan error, 1)
			go func() { revoked <- c.Logout(t.Context()) }()
			awaitRequestStart(t, atLogout, revoked)
			go func() { entered <- c.Login(t.Context(), "test", "test") }()
			awaitRequestStart(t, atLogin, entered)
			if fail {
				sendLogin()
				if awaitAuthResult(t, entered) == nil {
					t.Fatal("expected login failure")
				}
			}
			sendLogout()
			if err := awaitAuthResult(t, revoked); err != nil {
				t.Error(err)
			}
			if c.HasCredentials() || !errors.Is(c.checkCredentials(before), AuthenticationErrorStateChanged) {
				t.Error("old identity still installed")
			}
			if _, err = c.Host().Get(t.Context(), HostGetParams{}); err != nil {
				t.Fatal(err)
			}
			if !fail {
				between := c.bindCredentials(t.Context())
				sendLogin()
				if err := awaitAuthResult(t, entered); err != nil {
					t.Fatal(err)
				}
				state, _ := c.authSnapshot()
				if state.token != "next" || !errors.Is(c.checkCredentials(between), AuthenticationErrorStateChanged) {
					t.Error("new identity not installed independently")
				}
			}
		})
	}
}
