package zabbix

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"testing"
)

func FuzzWebSessionID(f *testing.F) {
	for _, seed := range []string{
		`{"sessionid":"fixture","sign":"signature","other":true}`,
		`{"sessionid":"one","sessionid":"two","sign":"signature"}`,
		`{"SessionID":"one","sign":"signature"}`,
		`{"sessionid":"one","sign":"a","Sign":"b"}`,
		`{"sessionid":"bad\ntoken","sign":"signature"}`,
		`{"sessionid":"one","sign":""}`,
		`{"sessionid":"one"}`,
		`%zz`,
		`%00`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		// Exercise arbitrary wire bytes and mutations of a decoded envelope.
		// Keep the oversize case without expanding it further for base64.
		if len(data) > 16<<10 {
			checkWebSessionCookie(t, string(data[:(16<<10)+1]))
			return
		}
		checkWebSessionCookie(t, string(data))
		encoded := base64.StdEncoding.EncodeToString(data)
		checkWebSessionCookie(t, encoded)
		checkWebSessionCookie(t, url.PathEscape(encoded))
	})
}

func checkWebSessionCookie(t *testing.T, value string) {
	t.Helper()
	cookies := []*http.Cookie{
		{Name: "unrelated", Value: "ignored"},
		{Name: "zbx_session", Value: value},
	}
	id, err := webSessionID(cookies)
	if err != nil {
		if id != "" || !errors.Is(err, WebErrorAuthenticationRequired) {
			t.Fatal("failed cookie decode exposed a session or lost the error category")
		}
		return
	}
	unescaped, err := url.PathUnescape(value)
	if err != nil || len(value) > 16<<10 {
		t.Fatal("accepted a malformed or oversized cookie")
	}
	raw, err := base64.StdEncoding.DecodeString(unescaped)
	var fields map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &fields) != nil {
		t.Fatal("accepted a malformed session envelope")
	}
	var session, sign string
	if json.Unmarshal(fields["sessionid"], &session) != nil || session != id || validateToken(id) != nil ||
		json.Unmarshal(fields["sign"], &sign) != nil || sign == "" {
		t.Fatal("accepted an incomplete or inconsistent session identity")
	}
	cookies = append(cookies, &http.Cookie{Name: "zbx_session", Value: value + "x"})
	if conflict, err := webSessionID(cookies); conflict != "" || !errors.Is(err, WebErrorAuthenticationRequired) {
		t.Fatal("accepted ambiguous cookie values")
	}
}
