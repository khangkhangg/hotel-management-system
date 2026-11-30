package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"hotelpms/api/internal/testkit"
)

type feed struct {
	Holds []struct {
		ID, Name, From, To, ReleaseOn string
		Rooms, Unlinked               int
	}
	StopSells []struct{ RoomTypeID, From, To string }
}

func (h *hotel) feed(t *testing.T) (out feed) {
	t.Helper()
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	testkit.Must(t, json.Unmarshal([]byte(desk.Do("GET", "/api/calendar?from=2026-12-09&to=2026-12-16", h.prop, "").Want(t, 200).Body), &out))
	return
}

func TestCalendarListsHeldGroupRoomsUntilReleased(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 201))
	got := h.feed(t).Holds
	if len(got) != 1 || got[0].Name != "Pham wedding" || got[0].Rooms != 2 || got[0].Unlinked != 2 || got[0].From != "2026-12-10" || got[0].To != "2026-12-12" || got[0].ReleaseOn != "2026-12-01" {
		t.Fatalf("holds = %+v, want the open group with 2 rooms unlinked", got)
	}
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, a.Code)).Want(t, 204)
	if got := h.feed(t).Holds; len(got) != 1 || got[0].Unlinked != 1 {
		t.Fatalf("holds after one link = %+v, want 1 room still held", got)
	}
	desk.Do("POST", "/api/group-bookings/"+id+"/release", h.prop, "").Want(t, 204)
	if got := h.feed(t).Holds; len(got) != 0 {
		t.Fatalf("a released group still holds rooms: %+v", got)
	}
}

func TestCalendarListsStopSellRunsPerRoomType(t *testing.T) {
	h := newHotel(t, 3)
	h.mgr.Do("PUT", "/api/rates", h.prop, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-12-11","to":"2026-12-13","price":10000,"closed":true}`, h.rp)).Want(t, 200)
	got := h.feed(t).StopSells
	if len(got) != 1 || got[0].RoomTypeID != h.rt || got[0].From != "2026-12-11" || got[0].To != "2026-12-13" {
		t.Fatalf("stop sells = %+v, want one run 11 to 13 Dec", got)
	}
}

func TestCalendarShowsAGroupWithNoReleaseDate(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 1, "")).Want(t, 201)
	if got := h.feed(t).Holds; len(got) != 1 || got[0].ReleaseOn != "" {
		t.Fatalf("holds = %+v, want the group with no release date", got)
	}
}

func TestCalendarCarriesTheCheckoutCutoffTheFrontDeskNeeds(t *testing.T) {
	h := newHotel(t, 3)
	h.mgr.Do("PUT", "/api/checkout-rules", h.prop, `{"cutoff":"11:30","fee":0}`).Want(t, 204)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("GET", "/api/calendar?from=2026-12-09&to=2026-12-16", h.prop, "").Want(t, 200, `"checkoutCutoff":"11:30"`)
}
