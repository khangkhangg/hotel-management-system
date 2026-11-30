package booking_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"hotelpms/api/internal/testkit"
)

func (h *hotel) reschedule(p *testkit.Person, id, from, to, room string) testkit.Reply {
	h.w.T.Helper()
	extra := ""
	if room != "" {
		extra = fmt.Sprintf(`,"roomId":%q`, room)
	}
	return p.Do("POST", "/api/reservations/"+id+"/reschedule", &h.property, fmt.Sprintf(`{"from":%q,"to":%q%s}`, from, to, extra))
}

func (h *hotel) soldOn(date string) int {
	h.w.T.Helper()
	s, _ := h.sold(date)
	return s
}

func TestRescheduleChangesNightsPriceAndInventory(t *testing.T) {
	h := newHotel(t, 1)
	a := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	r := h.reschedule(h.desk, a.ID, "2026-12-20", "2026-12-23", "").Want(t, 200)
	var out struct{ Total, PreviousTotal int64 }
	if err := json.Unmarshal([]byte(r.Body), &out); err != nil {
		t.Fatal(err)
	}
	if out.PreviousTotal != 20000 || out.Total != 30000 {
		t.Fatalf("total %d from %d, want 30000 from 20000", out.Total, out.PreviousTotal)
	}
	for date, want := range map[string]int{"2026-12-10": 0, "2026-12-11": 0, "2026-12-20": 1, "2026-12-22": 1, "2026-12-23": 0} {
		if got := h.soldOn(date); got != want {
			t.Errorf("sold on %s = %d, want %d", date, got, want)
		}
	}
	// The only room is free on the old nights again.
	newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
}

func TestRescheduleRefusesNightsThatAreFull(t *testing.T) {
	h := newHotel(t, 1)
	newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	b := newID(t, h.book(h.desk, "2026-12-14", "2026-12-15", "").Want(t, 201))
	h.reschedule(h.desk, b.ID, "2026-12-11", "2026-12-13", "").Want(t, 409)
	// Nothing moved: the refused change leaves the booking where it was.
	if h.soldOn("2026-12-14") != 1 || h.soldOn("2026-12-12") != 0 {
		t.Fatalf("inventory changed by a refused move")
	}
}

func TestRescheduleRefusesARoomThatIsTaken(t *testing.T) {
	h := newHotel(t, 2)
	room := h.roomID("101")
	a := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	b := newID(t, h.book(h.desk, "2026-12-14", "2026-12-16", "").Want(t, 201))
	for _, id := range []string{a.ID, b.ID} {
		h.desk.Do("POST", "/api/reservations/"+id+"/assign", &h.property, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
	}
	h.reschedule(h.desk, b.ID, "2026-12-11", "2026-12-13", "").Want(t, 409)
	if h.soldOn("2026-12-12") != 0 {
		t.Fatalf("inventory changed by a refused move")
	}
}

func TestRescheduleCanPutTheStayInAnotherRoomOfTheSameType(t *testing.T) {
	h := newHotel(t, 2)
	a := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+a.ID+"/assign", &h.property, fmt.Sprintf(`{"roomId":%q}`, h.roomID("101"))).Want(t, 204)
	h.reschedule(h.desk, a.ID, "2026-12-10", "2026-12-12", h.roomID("102")).Want(t, 200)
	// 101 is free for the same nights now.
	b := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/assign", &h.property, fmt.Sprintf(`{"roomId":%q}`, h.roomID("101"))).Want(t, 204)
}

func TestRescheduleNeedsALiveBookingAndThePermission(t *testing.T) {
	h := newHotel(t, 1)
	a := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	hk := h.w.Member(h.w.OrgA, &h.property, "housekeeping")
	h.reschedule(hk, a.ID, "2026-12-20", "2026-12-22", "").Want(t, 403)
	h.desk.Do("POST", "/api/reservations/"+a.ID+"/cancel", &h.property, "").Want(t, 204)
	h.reschedule(h.desk, a.ID, "2026-12-20", "2026-12-22", "").Want(t, 409)
}

func TestSecondDateChangeIsRefusedAndNamesTheFirstEditor(t *testing.T) {
	h := newHotel(t, 2)
	a := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	move := func(p *testkit.Person, to, seenTo, seenRoom string) testkit.Reply {
		return p.Do("POST", "/api/reservations/"+a.ID+"/reschedule", &h.property,
			fmt.Sprintf(`{"from":"2026-12-10","to":%q,"expected":{"from":"2026-12-10","to":%q,"roomId":%q}}`, to, seenTo, seenRoom))
	}
	move(h.desk, "2026-12-13", "2026-12-12", "").Want(t, 200)
	move(h.mgr, "2026-12-14", "2026-12-12", "").Want(t, 409, "changed", h.desk.Name)
	if h.soldOn("2026-12-12") != 1 || h.soldOn("2026-12-13") != 0 {
		t.Fatal("the refused save changed the stay")
	}
	// a room given in between is also a change the second person has not seen
	h.desk.Do("POST", "/api/reservations/"+a.ID+"/assign", &h.property, fmt.Sprintf(`{"roomId":%q}`, h.roomID("101"))).Want(t, 204)
	move(h.mgr, "2026-12-14", "2026-12-13", "").Want(t, 409, "changed")
	move(h.mgr, "2026-12-14", "2026-12-13", h.roomID("101")).Want(t, 200)
}

// A night the guest already holds keeps the price it was sold at. Only new nights are priced at today's rate.
func TestRescheduleKeepsThePriceOfNightsThatStay(t *testing.T) {
	h := newHotel(t, 1)
	a := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	// The rate goes up after the sale.
	h.mgr.Do("PUT", "/api/rates", &h.property, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-14","price":15000}`, h.ratePlan)).Want(t, 200)
	r := h.reschedule(h.desk, a.ID, "2026-12-10", "2026-12-13", "").Want(t, 200)
	var out struct{ Total, PreviousTotal int64 }
	if err := json.Unmarshal([]byte(r.Body), &out); err != nil {
		t.Fatal(err)
	}
	if out.PreviousTotal != 20000 || out.Total != 35000 {
		t.Fatalf("total %d from %d, want 35000 from 20000 (two nights kept at 10000, one new at 15000)", out.Total, out.PreviousTotal)
	}
}
