package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEachPublicBookingGetsItsOwnAddress(t *testing.T) {
	var seen []string
	h := ownBookingAddress(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = append(seen, r.RemoteAddr) }))
	for _, path := range []string{"/api/public/a1/bookings", "/api/public/a1/bookings", "/api/sign-in"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", path, nil))
	}
	if seen[0] == seen[1] || seen[2] != "192.0.2.1:1234" {
		t.Fatalf("addresses = %v", seen)
	}
}
