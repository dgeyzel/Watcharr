package app_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/sbondCo/Watcharr/app"
	"github.com/sbondCo/Watcharr/internal/testutil/testserver"
)

var wantHeaders = map[string]string{
	"Strict-Transport-Security": "max-age=31536000",
	"X-Content-Type-Options":    "nosniff",
	"X-Frame-Options":           "DENY",
	"Referrer-Policy":           "strict-origin-when-cross-origin",
}

func checkSecurityHeaders(t *testing.T, name string, h http.Header) {
	t.Helper()
	for k, v := range wantHeaders {
		if got := h.Values(k); len(got) != 1 || got[0] != v {
			t.Errorf("%s: %s = %q, want exactly %q", name, k, got, v)
		}
	}
	if h.Get("Permissions-Policy") == "" {
		t.Errorf("%s: no Permissions-Policy", name)
	}
}

// Every response carries the security headers: api, 404s and the UI pages
// proxied from the SvelteKit server (whose own CSP is passed through).
func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	ui := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Write([]byte("<!doctype html><p>ui</p>"))
	}))
	t.Cleanup(ui.Close)
	u, _ := url.Parse(ui.URL)
	s := testserver.NewWithOptions(t, app.Options{UIProxyHost: u.Host})
	token := s.SeedAdmin()

	cases := map[string]*httptest.ResponseRecorder{
		"public api":   s.Do(http.MethodGet, "/api/public/stats", nil, ""),
		"admin api":    s.Do(http.MethodGet, "/api/watched", nil, token),
		"unauthorized": s.Do(http.MethodGet, "/api/watched", nil, ""),
		"unknown api":  s.Do(http.MethodGet, "/api/nope", nil, ""),
	}
	for name, rec := range cases {
		checkSecurityHeaders(t, name, rec.Header())
	}

	// The reverse proxy needs a real connection (a ResponseRecorder can't
	// CloseNotify), so serve the engine for the UI page.
	srv := httptest.NewServer(s.Engine)
	t.Cleanup(srv.Close)
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	checkSecurityHeaders(t, "proxied ui page", resp.Header)
	if got := resp.Header.Get("Content-Security-Policy"); got != "default-src 'self'" {
		t.Errorf("ui page CSP not passed through: %q", got)
	}
}

// Production is same origin: no CORS headers, even when asked.
func TestNoCORSInProduction(t *testing.T) {
	s := testserver.New(t)
	for _, method := range []string{http.MethodGet, http.MethodOptions} {
		req := httptest.NewRequest(method, "/api/public/stats", nil)
		req.Header.Set("Origin", "https://evil.example")
		req.Header.Set("Access-Control-Request-Method", "GET")
		rec := httptest.NewRecorder()
		s.Engine.ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("%s: Access-Control-Allow-Origin = %q, want none", method, got)
		}
	}
}

// Dev mode (UI on its own port) still gets CORS.
func TestCORSInDevMode(t *testing.T) {
	s := testserver.NewWithOptions(t, app.Options{DevCORS: true})
	req := httptest.NewRequest(http.MethodGet, "/api/public/stats", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	s.Engine.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got == "" {
		t.Fatal("dev mode: no Access-Control-Allow-Origin")
	}
}
