package httpx_test

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hotelpms/api/internal/httpx"
)

func serve(t *testing.T, path string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(nil) })
	boom := func(mux *http.ServeMux, d httpx.Deps) {
		mux.HandleFunc("/api/boom", func(w http.ResponseWriter, r *http.Request) { panic("nil map") })
		mux.HandleFunc("/api/broken", func(w http.ResponseWriter, r *http.Request) {
			httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
		})
		mux.HandleFunc("/api/missing", func(w http.ResponseWriter, r *http.Request) { httpx.Error(w, http.StatusNotFound, "not_found", "x") })
	}
	rec := httptest.NewRecorder()
	httpx.NewRouter(httpx.Deps{}, boom).ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec, out.String()
}

func TestAServerErrorIsLoggedWithMethodPathAndStatus(t *testing.T) {
	rec, logged := serve(t, "/api/broken?x=1")
	if rec.Code != 500 {
		t.Fatalf("got %d", rec.Code)
	}
	for _, want := range []string{"GET", "/api/broken", "500", "Something failed"} {
		if !strings.Contains(logged, want) {
			t.Errorf("log %q lacks %q", logged, want)
		}
	}
}

func TestAPanicAnswers500AndIsLoggedWithItsMessage(t *testing.T) {
	rec, logged := serve(t, "/api/boom")
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), `"internal"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	for _, want := range []string{"panic", "nil map", "/api/boom"} {
		if !strings.Contains(logged, want) {
			t.Errorf("log %q lacks %q", logged, want)
		}
	}
}

func TestAClientErrorIsNotLogged(t *testing.T) {
	if _, logged := serve(t, "/api/missing"); logged != "" {
		t.Errorf("logged %q", logged)
	}
}

func TestLogFailuresKeepsStreamingPossible(t *testing.T) {
	var canFlush bool
	h := httpx.LogFailures(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		canFlush = ok
		if ok {
			f.Flush()
		}
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/stream", nil))
	if !canFlush {
		t.Fatal("a streaming handler could not flush through LogFailures")
	}
}
