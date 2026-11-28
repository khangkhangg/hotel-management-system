package access_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/testkit"
)

// A phone that reconnects sends its queued taps again. The same key must apply once.
func TestReplayedOfflineActionAppliesOnce(t *testing.T) {
	applied := 0
	w := testkit.New(t, func(mux *http.ServeMux, d httpx.Deps) {
		h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			applied++
			httpx.JSON(rw, http.StatusCreated, map[string]int{"applied": applied})
		})
		mux.HandleFunc("/api/test/clean", httpx.Wrap(access.Require(d, access.ReservationsView)(h)))
	})
	p := w.Member(w.OrgA, &w.A1, "front_desk")
	send := func(key string) (int, string, string) {
		req, _ := http.NewRequest(http.MethodPost, w.Srv.URL+"/api/test/clean", strings.NewReader("{}"))
		req.AddCookie(&http.Cookie{Name: "sid", Value: p.Session})
		req.AddCookie(&http.Cookie{Name: "csrf", Value: "t"})
		req.Header.Set("X-CSRF-Token", "t")
		req.Header.Set("X-Property-Id", w.A1.String())
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		res, err := http.DefaultClient.Do(req)
		testkit.Must(t, err)
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b), res.Header.Get("Idempotent-Replay")
	}

	s1, b1, r1 := send("k1")
	s2, b2, r2 := send("k1")
	if applied != 1 || s1 != 201 || s2 != 201 || b1 != b2 || r1 != "" || r2 != "true" {
		t.Fatalf("same key: applied %d, %d %q %q, %d %q %q", applied, s1, b1, r1, s2, b2, r2)
	}
	send("k2")
	if applied != 2 {
		t.Fatalf("a new key must apply: applied %d", applied)
	}
	send("")
	send("")
	if applied != 4 {
		t.Fatalf("no key means no protection: applied %d", applied)
	}
}
