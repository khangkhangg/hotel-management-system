package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hotelpms/api/internal/httpx"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.NewRouter(httpx.Deps{}).ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestUnknownRouteIsJSON404(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.NewRouter(httpx.Deps{}).ServeHTTP(rec, httptest.NewRequest("GET", "/api/nope", nil))
	if rec.Code != 404 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("got %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestHealthRefusesPost(t *testing.T) {
	h := httpx.NewRouter(httpx.Deps{})
	token, cookie := fetchToken(t, h) // the CSRF check runs first, so send a valid token to reach the method check
	r := httptest.NewRequest("POST", "/api/health", nil)
	r.Header.Set("X-CSRF-Token", token)
	r.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != 405 || rec.Header().Get("Allow") != "GET" {
		t.Fatalf("got %d allow=%q, want 405 and Allow: GET", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestHealthPostWithoutATokenIsRefusedByCSRFFirst(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.NewRouter(httpx.Deps{}).ServeHTTP(rec, httptest.NewRequest("POST", "/api/health", nil))
	if rec.Code != 403 {
		t.Fatalf("got %d, want 403", rec.Code)
	}
}

func TestEveryResponseCarriesATraceID(t *testing.T) {
	for _, path := range []string{"/api/health", "/api/nope"} {
		rec := httptest.NewRecorder()
		httpx.NewRouter(httpx.Deps{}).ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Header().Get("X-Trace-Id") == "" {
			t.Fatalf("%s has no X-Trace-Id", path)
		}
	}
}

// PostgreSQL text cannot hold a NUL, so a guest typing one in any field used to end as a 500.
func TestANulInAJSONBodyOrPathIsRefusedBeforeItReachesTheDatabase(t *testing.T) {
	h := httpx.NewRouter(httpx.Deps{})
	for name, r := range map[string]*http.Request{
		"escaped in body": httptest.NewRequest("POST", "/api/health", strings.NewReader(`{"name":"a\u0000b"}`)),
		"raw in body":     httptest.NewRequest("POST", "/api/health", strings.NewReader("{\"name\":\"a\x00b\"}")),
		"in the path":     httptest.NewRequest("GET", "/api/health%00", nil),
	} {
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != 400 {
			t.Errorf("%s: got %d, want 400", name, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("a clean request got %d", rec.Code)
	}
	// A photo holds NUL bytes by nature and is left to its own handler, which here is the CSRF check.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/health", strings.NewReader("\x89PNG\r\n\x1a\n\x00\x00")))
	if rec.Code != 403 {
		t.Fatalf("a binary body got %d", rec.Code)
	}
}
