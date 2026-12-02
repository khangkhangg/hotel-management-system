package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

// waiting books a stay, registers both adults on the tablet and finishes.
func (h *hotel) waiting(t *testing.T, dev string) made {
	t.Helper()
	m := h.today(t)
	ses := h.guest(t, dev, m)
	h.ready(t, dev, ses)
	h.call(t, "POST", "/finish", `{"paper":false}`, dev, ses).Want(t, 200)
	return m
}

type deskVisit struct {
	ID, ReservationID, Code, Guest, Device, State string
}

func visits(t *testing.T, p *testkit.Person, h *hotel) []deskVisit {
	t.Helper()
	var out []deskVisit
	testkit.Must(t, json.Unmarshal([]byte(p.Do("GET", "/api/kiosk/visits", h.prop, "").Want(t, 200).Body), &out))
	return out
}

func TestTheDeskSeesWhoWaitsAndWhoNeedsHelp(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	dev := h.readyTablet(t)
	m := h.waiting(t, dev)
	other := h.pairTablet(t)
	h.call(t, "POST", "/help", "", other, "").Want(t, 204)
	got := visits(t, desk, h)
	if len(got) != 2 || got[0].State != "help" || got[1].State != "waiting" || got[1].Code != m.Code || got[1].Guest != "Mai Pham" || got[1].Device != "Lobby" {
		t.Fatalf("desk list: %+v", got)
	}
}

func TestClosingAVisitRemovesIt(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	h.waiting(t, h.readyTablet(t))
	id := visits(t, desk, h)[0].ID
	desk.Do("POST", "/api/kiosk/visits/"+id+"/close", h.prop, "").Want(t, 204)
	if n := len(visits(t, desk, h)); n != 0 {
		t.Fatalf("%d visits after closing", n)
	}
	desk.Do("POST", "/api/kiosk/visits/"+id+"/close", h.prop, "").Want(t, 404)
}

func TestCheckInClosesTheWaitingVisit(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	m := h.waiting(t, h.readyTablet(t))
	h.sql(t, `update reservation set status = 'checked_in' where code = $1`, m.Code)
	if n := len(visits(t, desk, h)); n != 0 {
		t.Fatalf("a checked in guest still waits: %d", n)
	}
}

func TestHousekeepingSeesNoVisits(t *testing.T) {
	h := newHotel(t, 1)
	h.w.Member(h.w.OrgA, h.prop, "housekeeping").Do("GET", "/api/kiosk/visits", h.prop, "").Want(t, 403)
	h.w.Member(h.w.OrgA, h.prop, "housekeeping").Do("POST", "/api/kiosk/visits/"+fmt.Sprint("00000000-0000-0000-0000-000000000001")+"/close", h.prop, "").Want(t, 403)
}

func TestTheDeskReadsTheSignatureAndAnotherPropertyCannot(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	m := h.waiting(t, h.readyTablet(t))
	id := stayID(t, h, m.Code)
	r := desk.Do("GET", "/api/reservations/"+id+"/signature", h.prop, "").Want(t, 200, `"signature":"data:image/png;base64,`, `"rules":"No smoking."`, `"locale":"en"`, `"signedAt"`)
	if strings.Contains(r.Body, "null") {
		t.Fatal(r.Body)
	}
	elsewhere := h.w.Member(h.w.OrgA, &h.w.A2, "front_desk")
	elsewhere.Do("GET", "/api/reservations/"+id+"/signature", &h.w.A2, "").Want(t, 404)
	desk.Do("GET", "/api/reservations/"+stayID(t, h, h.book(t, "hotel", "2026-12-10", "2026-12-12").Code)+"/signature", h.prop, "").Want(t, 404)
}
