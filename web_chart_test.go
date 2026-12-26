package zabbix_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gatework/go-zabbix"
)

func TestWebClient_InvalidRequestsDoNotReachServer(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	t.Cleanup(server.Close)
	client := newTestWebClient(t, server, zabbix.WebOptions{})
	for _, invalid := range []func(*zabbix.ChartRequest){
		func(r *zabbix.ChartRequest) { r.ItemIDs = nil },
		func(r *zabbix.ChartRequest) { r.GraphID = "200" },
		func(r *zabbix.ChartRequest) { r.ItemIDs = []zabbix.ItemID{"../index.php"} },
		func(r *zabbix.ChartRequest) { r.Width = 1 },
		func(r *zabbix.ChartRequest) { r.To = r.From.Add(59 * time.Second) },
		func(r *zabbix.ChartRequest) { r.To = time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC) },
	} {
		request := chartRequest()
		invalid(&request)
		if _, err := client.Chart(t.Context(), request); !errors.Is(err, zabbix.WebErrorInvalidRequest) {
			t.Fatalf("invalid request = %v", err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("invalid request performed network I/O")
	}
}

func TestWebClient_ChartCancellation(t *testing.T) {
	t.Parallel()
	started, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })
	client := newTestWebClient(t, server, zabbix.WebOptions{})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := client.Chart(ctx, chartRequest()); done <- err }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("chart did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("chart did not cancel")
	}
}

func TestWebClient_GraphChecksActualChartCookie(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name              string
		cookiePath        string
		otherGraphSession bool
	}{
		{"missing", "/zabbix/chart.php", false},
		{"different", "/zabbix/chart.php", true},
		{"ambiguous", "/zabbix/", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var charts atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/zabbix/index.php" {
					http.SetCookie(w, &http.Cookie{Name: "zbx_session", Value: webSessionCookie(), Path: tc.cookiePath})
					if tc.otherGraphSession {
						http.SetCookie(w, &http.Cookie{Name: "zbx_session", Value: webSessionCookieFor("other"), Path: "/zabbix/chart2.php"})
					}
					http.Redirect(w, r, "/zabbix/zabbix.php", http.StatusSeeOther)
					return
				}
				charts.Add(1)
				w.WriteHeader(http.StatusUnauthorized)
			}))
			t.Cleanup(server.Close)
			client, err := zabbix.NewWebClient(server.URL+"/zabbix/", zabbix.Version74, zabbix.WebOptions{HTTPClient: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			if err := client.Login(t.Context(), "fixture", "secret"); err != nil {
				t.Fatal(err)
			}
			request := chartRequest()
			request.GraphID, request.ItemIDs = "200", nil
			_, err = client.Chart(t.Context(), request)
			if !errors.Is(err, zabbix.WebErrorAuthenticationRequired) || charts.Load() != 0 {
				t.Fatalf("invalid graph session: %v, chart requests = %d", err, charts.Load())
			}
		})
	}
}

func TestWebClient_FailedChartRetainsSessionForLogout(t *testing.T) {
	t.Parallel()
	var revoked atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/zabbix/chart.php" {
			http.SetCookie(w, &http.Cookie{Name: "zbx_session", MaxAge: -1, Path: "/zabbix"})
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		var req struct{ ID int64 }
		if r.URL.Path != "/zabbix/api_jsonrpc.php" || json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("expected logout")
			return
		}
		revoked.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": true})
	}))
	t.Cleanup(server.Close)
	client := newTestWebClient(t, server, zabbix.WebOptions{})
	if _, err := client.Chart(t.Context(), chartRequest()); err == nil {
		t.Fatal("chart unexpectedly succeeded")
	}
	if err := client.Logout(t.Context()); err != nil || revoked.Load() != 1 {
		t.Fatalf("failed chart prevented logout: %v, revocations = %d", err, revoked.Load())
	}
}
