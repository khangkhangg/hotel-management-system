package guestbooking_test

import (
	"strings"
	"testing"
)

// Limits count characters: 1000 Vietnamese letters are 2000+ bytes and must still fit.
func TestBankDetailsAndGuestNameCountCharactersNotBytes(t *testing.T) {
	h := newHotel(t, 2)
	put := func(n int) int {
		return h.owner.Do("PUT", "/api/payment-types/bank_transfer", h.prop, `{"enabled":true,"holdHours":24,"bankDetails":"`+strings.Repeat("ệ", n)+`"}`).Status
	}
	if s := put(1000); s != 204 {
		t.Fatalf("1000 characters: status %d, want 204", s)
	}
	if s := put(1001); s != 400 {
		t.Fatalf("1001 characters: status %d, want 400", s)
	}
	name := func(n int) int {
		body := strings.Replace(h.booking("hotel", "2026-12-10", "2026-12-12"), "Mai Pham", strings.Repeat("好", n), 1)
		return h.w.Anon("POST", "/api/public/a1/bookings", body).Status
	}
	if s := name(200); s != 201 {
		t.Fatalf("200 Chinese characters: status %d, want 201", s)
	}
	if s := name(201); s != 400 {
		t.Fatalf("201 Chinese characters: status %d, want 400", s)
	}
}
