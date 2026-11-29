package lostfound_test

import (
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/lostfound"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

const pngHeader = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"

func TestAnItemCanCarryOnePhotoThatIsSniffedAndCapped(t *testing.T) {
	h := newHotel(t)
	id := idOf(t, h.keeper.Do("POST", "/api/lost-items", &h.prop, `{"description":"Scarf","foundOn":"2026-11-22"}`).Want(t, 201))
	path := "/api/lost-items/" + id + "/photo"
	h.keeper.Do("GET", path, &h.prop, "").Want(t, 404)
	h.keeper.Do("POST", path, &h.prop, "not an image").Want(t, 400, "bad_photo")
	h.keeper.Do("POST", path, &h.prop, pngHeader+strings.Repeat("x", 2<<20)).Want(t, 413, "photo_too_big")
	h.keeper.Do("POST", path, &h.prop, pngHeader+"data").Want(t, 204)
	if got := h.desk.Do("GET", path, &h.prop, "").Want(t, 200).Body; got != pngHeader+"data" {
		t.Fatalf("the photo came back changed: %q", got)
	}
	h.revenue.Do("GET", path, &h.prop, "").Want(t, 403)
	h.w.Anon("GET", path, "").Want(t, 401)
	h.desk.Do("GET", "/api/lost-items", &h.prop, "").Want(t, 200, `"hasPhoto":true`)
}

// Found in is free text. Last guest is the person who had that room and is for the desk and managers only.
func TestLastGuestIsWhoHadTheRoomAndHousekeepingNeverSeesThem(t *testing.T) {
	w := testkit.New(t, rooms.Mount, booking.Mount, lostfound.Mount)
	mgr, desk, keeper := w.Member(w.OrgA, &w.A1, "manager"), w.Member(w.OrgA, &w.A1, "front_desk"), w.Member(w.OrgA, &w.A1, "housekeeping")
	rt := idOf(t, mgr.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	room := idOf(t, mgr.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"101","floor":1}`, rt)).Want(t, 201))
	rp := idOf(t, mgr.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, rt)).Want(t, 201))
	mgr.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":10000}`, rp)).Want(t, 200)
	res := idOf(t, desk.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(
		`{"guest":{"name":"Kim Park","email":"kim@example.com"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-23","to":"2026-11-24","adults":2,"children":0}]}`, rt, rp)).Want(t, 201))
	desk.Do("POST", "/api/reservations/"+res+"/assign", &w.A1, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
	desk.Do("POST", "/api/reservations/"+res+"/check-in", &w.A1, "").Want(t, 204)
	desk.Do("POST", "/api/reservations/"+res+"/check-out", &w.A1, "").Want(t, 204)

	keeper.Do("POST", "/api/lost-items", &w.A1, `{"description":"Charger","foundIn":"101","foundOn":"2026-11-24"}`).Want(t, 201)
	desk.Do("GET", "/api/lost-items", &w.A1, "").Want(t, 200, `"foundIn":"101"`, `"lastGuest":"Kim Park"`)
	if r := keeper.Do("GET", "/api/lost-items", &w.A1, "").Want(t, 200, `"foundIn":"101"`); strings.Contains(r.Body, "Kim Park") {
		t.Fatalf("housekeeping sees the last guest: %s", r.Body)
	}
}
