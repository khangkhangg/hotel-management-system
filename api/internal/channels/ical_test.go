package channels_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

func TestTheCatalogListsBookingSitesWithTypeConnectionAndCommission(t *testing.T) {
	h := newHotel(t, 1)
	got := h.manager.Do("GET", "/api/channel/providers", &h.w.A1, "").Want(t, 200).Body
	var ps []struct {
		ID, Kind, Connect, Commission string
		Connectable                   bool
		Markets                       []string
	}
	testkit.Must(t, json.Unmarshal([]byte(got), &ps))
	by := map[string]int{}
	for i, p := range ps {
		by[p.ID] = i
	}
	for _, id := range []string{"traveloka", "airbnb", "trip_com", "mytour", "ivivu", "tiket", "grab", "klook", "makemytrip", "cleartrip", "yatra", "despegar", "rakuten", "jalan", "yanolja", "goodchoice", "fliggy", "meituan", "tripadvisor", "trivago", "hostelworld", "hrs", "vrbo",
		"rentalsunited", "sabeeapp", "hostaway", "guesty", "aiosell", "roomraccoon", "littlehotelier", "ratetiger", "yanoljacloud", "ical"} {
		i, ok := by[id]
		if !ok {
			t.Errorf("%s is missing", id)
			continue
		}
		p := ps[i]
		if p.Kind == "" || p.Connect == "" || p.Connectable || len(p.Markets) == 0 {
			t.Errorf("%s: %+v", id, p)
		}
		if p.Kind == "ota" && p.Commission == "" {
			t.Errorf("%s has no commission", id)
		}
	}
	if p := ps[by["traveloka"]]; p.Connect != "via_manager" || p.Kind != "ota" {
		t.Errorf("traveloka %+v", p)
	}
	if p := ps[by["ical"]]; p.Connect != "ical" {
		t.Errorf("ical %+v", p)
	}
	if p := ps[by["channex"]]; p.Kind != "channel_manager" || p.Connect != "api" || !p.Connectable {
		t.Errorf("channex %+v", p)
	}
}

func TestEachRoomTypeGetsAnUnguessableCalendarLinkThatShowsOnlySoldOutNights(t *testing.T) {
	h := newHotel(t, 1)
	body := fmt.Sprintf(`{"roomTypeId":%q}`, h.rt)
	h.desk.Do("POST", "/api/channel/ical", &h.w.A1, body).Want(t, 403)
	var a, b struct{ Token string }
	testkit.Must(t, json.Unmarshal([]byte(h.manager.Do("POST", "/api/channel/ical", &h.w.A1, body).Want(t, 200).Body), &a))
	if len(a.Token) < 32 {
		t.Fatalf("token too short: %q", a.Token)
	}
	h.manager.Do("GET", "/api/channel/ical", &h.w.A1, "").Want(t, 200, a.Token)

	h.w.Anon("GET", "/api/ical/"+a.Token+".ics", "").Want(t, 200, "BEGIN:VCALENDAR")
	if got := h.w.Anon("GET", "/api/ical/"+a.Token+".ics", "").Body; strings.Contains(got, "BEGIN:VEVENT") {
		t.Fatalf("nothing is sold out yet: %s", got)
	}
	h.manager.Do("POST", "/api/reservations", &h.w.A1, fmt.Sprintf(`{"guest":{"name":"Guest"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":2,"children":0}]}`, h.rt, h.rp)).Want(t, 201)
	h.w.Anon("GET", "/api/ical/"+a.Token+".ics", "").Want(t, 200, "DTSTART;VALUE=DATE:20261210", "DTEND;VALUE=DATE:20261212")

	h.w.Anon("GET", "/api/ical/nope.ics", "").Want(t, 404)
	testkit.Must(t, json.Unmarshal([]byte(h.manager.Do("POST", "/api/channel/ical", &h.w.A1, body).Want(t, 200).Body), &b))
	if b.Token == a.Token {
		t.Fatal("a new link must replace the old one")
	}
	h.w.Anon("GET", "/api/ical/"+a.Token+".ics", "").Want(t, 404)
	h.w.Anon("GET", "/api/ical/"+b.Token+".ics", "").Want(t, 200)
}
