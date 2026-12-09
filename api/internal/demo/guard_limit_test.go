package demo_test

import (
	"strings"
	"testing"

	"hotelpms/api/internal/demo"
)

func TestGuardLimitsWritesPerDemoSession(t *testing.T) {
	_, srv, _ := server(t, true)
	prev := demo.WritesPerHour
	demo.WritesPerHour = 3
	t.Cleanup(func() { demo.WritesPerHour = prev })
	res, _ := call(srv, "POST", "/api/demo/login", `{"role":"manager"}`, "")
	c := sid(res)
	res, _ = call(srv, "POST", "/api/demo/login", `{"role":"owner"}`, "")
	o := sid(res)
	const path = "/api/limit-probe"
	for i := 1; i <= 3; i++ {
		if res, body := callAs(srv, "POST", path, `{}`, "application/json", c); res.StatusCode == 429 {
			t.Fatalf("write %d limited too early: %s", i, body)
		}
	}
	res, body := callAs(srv, "POST", path, `{}`, "application/json", c)
	if res.StatusCode != 429 || !strings.Contains(body, "demo_limit") || res.Header.Get("Retry-After") == "" {
		t.Fatalf("4th write: %d %s", res.StatusCode, body)
	}
	if res, _ := callAs(srv, "GET", path, "", "", c); res.StatusCode == 429 {
		t.Error("a read was limited")
	}
	if res, body := callAs(srv, "POST", path, `{}`, "application/json", o); res.StatusCode == 429 {
		t.Errorf("another session shares the count: %s", body)
	}
	// no session at all (a guest booking) is never counted
	for i := 0; i < 5; i++ {
		if res, _ := call(srv, "POST", path, `{}`, ""); res.StatusCode == 429 {
			t.Fatal("a visitor without a demo session was limited")
		}
	}
	// guest booking calls, sign-out and demo login never count (finding 2 and 10)
	for _, p := range []string{"/api/public/quote", "/api/public/book", "/api/sign-out", "/api/demo/login"} {
		if res, _ := callAs(srv, "POST", p, "{}", "application/json", c); res.StatusCode == 429 {
			t.Errorf("%s was limited", p)
		}
	}
}
