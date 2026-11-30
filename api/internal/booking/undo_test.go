package booking_test

import (
	"testing"
	"time"

	"hotelpms/api/internal/booking"
)

func TestUndoPutsACancelledBookingBackWithItsNights(t *testing.T) {
	h := newHotel(t, 1)
	b := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/cancel", &h.property, "").Want(t, 204)
	if s, _ := h.sold("2026-12-10"); s != 0 {
		t.Fatalf("sold %d after cancelling", s)
	}
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/undo", &h.property, "").Want(t, 204)
	if got := status(t, h, b.ID); got != "confirmed" {
		t.Fatalf("status %q after undo, want confirmed", got)
	}
	for _, d := range []string{"2026-12-10", "2026-12-11"} {
		if s, _ := h.sold(d); s != 1 {
			t.Fatalf("%s: sold %d after undo, want 1", d, s)
		}
	}
	// The booking is back, so a second undo has nothing to put back.
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/undo", &h.property, "").Want(t, 409, "nothing_to_undo")
}

func TestUndoIsRefusedWhenTheNightsWereSoldMeanwhile(t *testing.T) {
	h := newHotel(t, 1)
	b := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/cancel", &h.property, "").Want(t, 204)
	h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201)
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/undo", &h.property, "").Want(t, 409, "sold_out")
	if got := status(t, h, b.ID); got != "cancelled" {
		t.Fatalf("status %q after a refused undo, want cancelled", got)
	}
}

func TestUndoIsRefusedAfterTheWindowAndForAnotherPerson(t *testing.T) {
	h := newHotel(t, 1)
	b := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/cancel", &h.property, "").Want(t, 204)
	h.mgr.Do("POST", "/api/reservations/"+b.ID+"/undo", &h.property, "").Want(t, 409, "nothing_to_undo")
	old := booking.UndoWindow
	booking.UndoWindow = -time.Second
	defer func() { booking.UndoWindow = old }()
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/undo", &h.property, "").Want(t, 409, "nothing_to_undo")
	if got := status(t, h, b.ID); got != "cancelled" {
		t.Fatalf("status %q, want cancelled", got)
	}
}
