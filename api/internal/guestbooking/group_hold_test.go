package guestbooking_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/testkit"
)

// held is the rooms taken off sale on the two nights of the sample group, as "night one,night two".
func held(t *testing.T, h *hotel) string {
	t.Helper()
	return h.row(t, `select coalesce(string_agg(blocked::text, ',' order by date), '') from inventory where room_type_id = $1::uuid and date between '2026-12-10' and '2026-12-11'`, h.rt)
}

func holdGroup(h *hotel, rooms int, releaseOn string) string {
	return strings.NewReplacer(`"rooms":2`, fmt.Sprintf(`"rooms":%d,"roomTypeId":%q`, rooms, h.rt), `"releaseOn":"2026-12-01"`, `"releaseOn":"`+releaseOn+`"`).Replace(newGroup)
}

func TestGroupHoldTakesRoomsOffSaleUntilTheyAreLinkedOrReleased(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")

	desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 4, "2026-12-01")).Want(t, 409, "sold_out")
	if got := held(t, h); got != "0,0" {
		t.Fatalf("a refused hold took rooms: %s", got)
	}

	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 2, "2026-12-01")).Want(t, 201))
	if got := held(t, h); got != "2,2" {
		t.Fatalf("the hold is %s, want 2,2", got)
	}
	// One room is left to sell: the public page takes one booking and refuses the second.
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("hotel", "2026-12-10", "2026-12-12")).Want(t, 201)
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("hotel", "2026-12-10", "2026-12-12")).Want(t, 409, "sold_out")
	desk.Do("GET", "/api/group-bookings", h.prop, "").Want(t, 200, `"id":"`+id+`"`, `"held":2`)
	desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200, `"held":2`)
}

func TestGroupHoldIsGivenBackOnReleaseAndOnTheReleaseDate(t *testing.T) {
	h := newHotel(t, 4)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	a := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 2, "2026-12-01")).Want(t, 201))
	b := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 2, "2026-12-05")).Want(t, 201))
	if got := held(t, h); got != "4,4" {
		t.Fatalf("both holds: %s", got)
	}
	desk.Do("POST", "/api/group-bookings/"+a+"/release", h.prop, "").Want(t, 204)
	if got := held(t, h); got != "2,2" {
		t.Fatalf("after one release: %s", got)
	}
	desk.Do("POST", "/api/group-bookings/"+a+"/release", h.prop, "").Want(t, 409, "group_released")
	if got := held(t, h); got != "2,2" {
		t.Fatalf("a second release gave rooms back twice: %s", got)
	}

	// The release date is a day of the hotel; the sweeper gives the rest back once it has come.
	h.w.Advance(15 * 24 * time.Hour)
	n, err := guestbooking.ReleaseGroupHolds(testkit.Ctx, h.w.Pool, h.w.Now)
	testkit.Must(t, err)
	if n != 1 {
		t.Fatalf("released %d groups, want 1", n)
	}
	if got := held(t, h); got != "0,0" {
		t.Fatalf("after the release date: %s", got)
	}
	desk.Do("GET", "/api/group-bookings", h.prop, "").Want(t, 200, `"id":"`+b+`"`, `"status":"released"`)
}

func TestGroupHoldFollowsTheLinkedStay(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 2, "2026-12-01")).Want(t, 201))
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, m.Code)).Want(t, 204)
	if got := held(t, h); got != "1,1" {
		t.Fatalf("one stay linked, one room still held: %s", got)
	}
	desk.Do("POST", "/api/group-bookings/"+id+"/release", h.prop, "").Want(t, 204)
	if got := held(t, h); got != "0,0" {
		t.Fatalf("release gives back what the stays did not use: %s", got)
	}
	// A sold room is never given back by a release.
	if got := h.row(t, `select sold::text from inventory where room_type_id = $1::uuid and date = '2026-12-10'`, h.rt); got != "1" {
		t.Fatalf("the linked stay lost its room: sold %s", got)
	}
}

func TestGroupDetailCountsRoomsTakenAndANotFoundCodeSaysSo(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 201))
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, a.Code)).Want(t, 204)
	desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200, `"roomsTaken":1`)
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, `{"code":"NOPE0000"}`).Want(t, 404, "No booking has this code.")
}

func TestRemovingALinkedBookingPutsItsRoomBackInTheHold(t *testing.T) {
	h := newHotel(t, 4)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 2, "2026-12-01")).Want(t, 201))
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, a.Code)).Want(t, 204)
	if got := held(t, h); got != "1,1" {
		t.Fatalf("after linking one booking the hold is %s, want 1,1", got)
	}
	desk.Do("DELETE", "/api/group-bookings/"+id+"/link/"+a.Code, h.prop, "").Want(t, 204)
	if got := held(t, h); got != "2,2" {
		t.Fatalf("after removing it the hold is %s, want 2,2", got)
	}
	desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200, `"linked":0`)
	desk.Do("DELETE", "/api/group-bookings/"+id+"/link/"+a.Code, h.prop, "").Want(t, 404)
	h.w.Member(h.w.OrgA, h.prop, "housekeeping").Do("DELETE", "/api/group-bookings/"+id+"/link/"+a.Code, h.prop, "").Want(t, 403)
}

func TestAStayOutsideTheGroupDatesCannotBeLinked(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, newGroup).Want(t, 201))
	late := h.book(t, "hotel", "2026-12-20", "2026-12-22")
	desk.Do("POST", "/api/group-bookings/"+id+"/link", h.prop, fmt.Sprintf(`{"code":%q}`, late.Code)).Want(t, 409, "outside_group")
	desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200, `"roomsTaken":0`)
}

func TestCalendarDropsAHoldWhoseReleaseDateHasCome(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 2, "2026-12-05")).Want(t, 201)
	desk.Do("GET", "/api/calendar?from=2026-12-01&to=2026-12-20", h.prop, "").Want(t, 200, `"holds":[{`)
	h.w.Advance(15 * 24 * time.Hour) // 2026-12-08, the sweeper has not run
	got := desk.Do("GET", "/api/calendar?from=2026-12-01&to=2026-12-20", h.prop, "")
	got.Want(t, 200)
	if strings.Contains(got.Body, `"holds":[{`) {
		t.Fatalf("a hold past its release date still shows: %s", got.Body)
	}
}

func TestGroupDetailNamesTheHeldRoomType(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := idOf(t, desk.Do("POST", "/api/group-bookings", h.prop, holdGroup(h, 2, "2026-12-01")).Want(t, 201))
	got := desk.Do("GET", "/api/group-bookings/"+id, h.prop, "").Want(t, 200)
	if !strings.Contains(got.Body, `"roomTypeId":"`) {
		t.Fatalf("detail has no room type: %s", got.Body)
	}
}
