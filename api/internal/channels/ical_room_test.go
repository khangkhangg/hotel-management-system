package channels_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

func (h *hotel) roomID(t *testing.T, number string) string {
	t.Helper()
	return h.row(t, `select id::text from room where number = $1`, number)
}

func (h *hotel) roomLink(t *testing.T, room string) string {
	t.Helper()
	var a struct{ Token string }
	testkit.Must(t, json.Unmarshal([]byte(h.manager.Do("POST", "/api/channel/ical", &h.w.A1, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 200).Body), &a))
	return a.Token
}

func TestEachRoomGetsItsOwnCalendarLinkThatShowsOnlyItsOwnNights(t *testing.T) {
	h := newHotel(t, 3)
	r1, r2, r3 := h.roomID(t, "101"), h.roomID(t, "102"), h.roomID(t, "103")
	a, b, c := h.roomLink(t, r1), h.roomLink(t, r2), h.roomLink(t, r3)
	if a == b || b == c || a == c || len(a) < 32 {
		t.Fatalf("links must differ and be long: %q %q %q", a, b, c)
	}
	h.desk.Do("POST", "/api/channel/ical", &h.w.A1, fmt.Sprintf(`{"roomId":%q}`, r1)).Want(t, 403)
	h.manager.Do("POST", "/api/channel/ical", &h.w.A1, `{"roomId":"00000000-0000-0000-0000-000000000000"}`).Want(t, 404)

	var l []struct {
		Rooms []struct{ RoomID, Number, Token string }
	}
	testkit.Must(t, json.Unmarshal([]byte(h.manager.Do("GET", "/api/channel/ical", &h.w.A1, "").Want(t, 200).Body), &l))
	if len(l) != 1 || len(l[0].Rooms) != 3 || l[0].Rooms[1].Number != "102" || l[0].Rooms[1].Token != b {
		t.Fatalf("the list must show one link per room: %+v", l)
	}

	// A stay in room 102 closes nights on its feed only.
	h.manager.Do("POST", "/api/reservations", &h.w.A1, fmt.Sprintf(`{"guest":{"name":"Guest"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":2,"children":0}]}`, h.rt, h.rp)).Want(t, 201)
	h.row(t, `update reservation_room set room_id = $1::uuid where active returning id::text`, r2)
	if got := h.w.Anon("GET", "/api/ical/"+b+".ics", "").Want(t, 200).Body; !strings.Contains(got, "DTSTART;VALUE=DATE:20261210") || !strings.Contains(got, "DTEND;VALUE=DATE:20261212") {
		t.Fatalf("room 102 must show its stay: %s", got)
	}
	for _, other := range []string{a, c} {
		if got := h.w.Anon("GET", "/api/ical/"+other+".ics", "").Want(t, 200).Body; strings.Contains(got, "BEGIN:VEVENT") {
			t.Fatalf("another room must stay free: %s", got)
		}
	}
	// The room type link still works as before.
	h.manager.Do("POST", "/api/channel/ical", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q}`, h.rt)).Want(t, 200)
}

func TestACalendarLinkCanBeImportedForOneRoom(t *testing.T) {
	h := newHotel(t, 2)
	r2 := h.roomID(t, "102")
	h.manager.Do("POST", "/api/channel/ical-imports", &h.w.A1, fmt.Sprintf(`{"roomId":%q,"name":"Airbnb","url":%q}`, r2, feedURL)).Want(t, 201)
	got := h.imports(t)
	if len(got) != 1 || got[0].RoomNumber != "102" || got[0].RoomTypeID != h.rt {
		t.Fatalf("the link must name its room and the room type: %+v", got)
	}
}

func TestAirbnbStartsWithTheCalendarRouteAndEveryBookingSiteHasACountry(t *testing.T) {
	h := newHotel(t, 1)
	var ps []struct {
		ID, Kind string
		Steps    []string
		Markets  []string
	}
	testkit.Must(t, json.Unmarshal([]byte(h.manager.Do("GET", "/api/channel/providers", &h.w.A1, "").Want(t, 200).Body), &ps))
	for _, p := range ps {
		if p.Kind == "ota" && len(p.Markets) == 0 {
			t.Errorf("%s has no country tag", p.ID)
		}
		if p.ID == "airbnb" && (len(p.Steps) < 2 || !strings.Contains(p.Steps[0], "calendar link")) {
			t.Errorf("Airbnb must start with the calendar link: %v", p.Steps)
		}
	}
}
