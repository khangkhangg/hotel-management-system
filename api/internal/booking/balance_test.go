package booking_test

import (
	"encoding/json"
	"testing"
)

// The desk settles today's arrivals and the guests in the house, so those stays carry what is still owed.
// Later stays do not, because working it out for every stay on the grid would cost a query each.
func TestTheCalendarShowsTheBalanceOfStaysTheDeskSettlesToday(t *testing.T) {
	h := newHotel(t, 3)
	today := newID(t, h.book(h.desk, "2026-11-23", "2026-11-25", "").Want(t, 201))
	later := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	r := h.desk.Do("GET", "/api/calendar?from=2026-11-22&to=2026-12-20", &h.property, "").Want(t, 200)
	var out struct {
		Stays []struct {
			ReservationID string `json:"reservationId"`
			Balance       *int64 `json:"balance"`
		}
	}
	if err := json.Unmarshal([]byte(r.Body), &out); err != nil {
		t.Fatal(err)
	}
	got := map[string]*int64{}
	for _, s := range out.Stays {
		got[s.ReservationID] = s.Balance
	}
	if b := got[today.ID]; b == nil || *b != 20000 {
		t.Errorf("balance of today's arrival = %v, want 20000", b)
	}
	if got[later.ID] != nil {
		t.Errorf("a later stay carries a balance: %v", *got[later.ID])
	}
}
