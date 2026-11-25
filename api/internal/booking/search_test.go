package booking_test

import (
	"strings"
	"testing"
)

func TestReservationSearchFindsAGuestByPhone(t *testing.T) {
	h := newHotel(t, 1)
	b := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	got := h.desk.Do("GET", "/api/reservations?q=90%2000", &h.property, "").Want(t, 200)
	if !strings.Contains(got.Body, b.Code) {
		t.Fatalf("a phone number found nothing: %s", got.Body)
	}
	none := h.desk.Do("GET", "/api/reservations?q=555%20555", &h.property, "").Want(t, 200)
	if strings.Contains(none.Body, b.Code) {
		t.Fatalf("a wrong phone number found the booking: %s", none.Body)
	}
}
