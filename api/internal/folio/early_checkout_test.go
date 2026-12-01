package folio_test

import (
	"fmt"
	"testing"
)

// The desk opens the bill before the guest leaves, so its lines are already written.
func TestAnEarlyNightlyCheckOutDropsTheNightsNotStayedFromABuiltBill(t *testing.T) {
	h := newHotel(t)
	h.owner.Do("POST", "/api/tax-rules", &h.prop, `{"name":"City","percent":5,"inclusive":false}`).Want(t, 201)
	res := h.reservation() // 10 to 12 Dec, 10000 a night
	h.mgr.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, h.roomID())).Want(t, 204)
	h.on("2026-12-10")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-in", &h.prop, "").Want(t, 204)
	if v := h.folio(h.desk, res); v.Total != 21000 {
		t.Fatalf("before leaving: %+v", v)
	}
	h.on("2026-12-11")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	if v := h.folio(h.desk, res); len(v.Lines) != 2 || v.Total != 10500 || v.Balance != 10500 {
		t.Fatalf("after leaving a night early, want 1 night and its tax: %+v", v)
	}
}
