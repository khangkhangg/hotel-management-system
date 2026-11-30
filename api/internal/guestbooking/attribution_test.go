package guestbooking_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// bookWith books two nights and sends the attribution object as the booking page would.
func (h *hotel) bookWith(t *testing.T, attribution string) string {
	t.Helper()
	body := strings.TrimSuffix(h.booking("hotel", "2026-12-01", "2026-12-03"), "}") + `,"attribution":` + attribution + `}`
	h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, http.StatusCreated)
	return h.row(t, `select concat_ws('|', utm_source, utm_medium, utm_campaign, referrer_host) from reservation order by created_at desc limit 1`)
}

func TestABookingKeepsWhereTheGuestCameFrom(t *testing.T) {
	h := newHotel(t, 2)
	got := h.bookWith(t, `{"source":"facebook","medium":"cpc","campaign":"december","referrer":"https://www.google.com/search?q=hotel+near+ben+thanh"}`)
	if want := "facebook|cpc|december|www.google.com"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestABookingWithNoAttributionStaysValid(t *testing.T) {
	h := newHotel(t, 2)
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("hotel", "2026-12-01", "2026-12-03")).Want(t, http.StatusCreated)
	if got := h.row(t, `select concat_ws('|', utm_source, utm_medium, utm_campaign, referrer_host) from reservation order by created_at desc limit 1`); got != "|||" {
		t.Fatalf("expected nothing stored, got %q", got)
	}
}

func TestAttributionIsCleanedBeforeItIsKept(t *testing.T) {
	h := newHotel(t, 2)
	long := strings.Repeat("a", 300)
	got := h.bookWith(t, fmt.Sprintf(`{"source":%q,"medium":"c\u0000p\nc","campaign":"  winter  ","referrer":"not a link"}`, long))
	parts := strings.Split(got, "|")
	if len(parts[0]) != 100 {
		t.Errorf("source kept %d characters, want 100", len(parts[0]))
	}
	if parts[1] != "cpc" {
		t.Errorf("control characters kept: %q", parts[1])
	}
	if parts[2] != "winter" {
		t.Errorf("not trimmed: %q", parts[2])
	}
	if len(parts) > 3 && parts[3] != "" {
		t.Errorf("a text that is not a link left a host: %q", parts[3])
	}
}
