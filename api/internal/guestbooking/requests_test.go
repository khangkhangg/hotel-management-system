package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"hotelpms/api/internal/testkit"
)

const spaService = `{"name":"Spa massage","kind":"service","unit":"per_person","price":500000,"description":"One hour.","byRequest":true,"needsSlot":true,"leadHours":3,"openFrom":"09:00","openTo":"20:00","maxPerDay":1}`

type asked struct {
	ID, Service, Date, Time, Status, Reason string
	People                                  int
}

type stayView struct {
	Room     string
	CheckOut string
	Services []struct{ ID, Name string }
	Requests []asked
	Arrival  *struct {
		Rooms []struct{ Number, DoorCode string }
	}
}

// guestStay opens the stay page as the guest of the first room, with one spa service on offer.
func (h *hotel) guestStay(t *testing.T) (token, service, res string) {
	t.Helper()
	service = idOf(t, h.owner.Do("POST", "/api/extras", h.prop, spaService).Want(t, 201))
	code, room := h.stayIn(t)
	var got struct{ Token string }
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", fmt.Sprintf(`{"code":%q,"name":"Pham"}`, code)).Body), &got))
	return got.Token, service, h.row(t, `select id::text from reservation where code = $1`, code)
}

func (h *hotel) stayView(t *testing.T, token string) stayView {
	t.Helper()
	var v stayView
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("GET", "/api/manage/"+token+"/stay", "").Want(t, 200).Body), &v))
	return v
}

func (h *hotel) ask(token, service, date, clock string, people int) testkit.Reply {
	return h.w.Anon("POST", "/api/manage/"+token+"/requests", fmt.Sprintf(`{"extraId":%q,"date":%q,"time":%q,"people":%d,"note":"Quiet room"}`, service, date, clock, people))
}

func TestTheStayPageListsTheServicesAndTheRoom(t *testing.T) {
	h := newHotel(t, 1)
	token, service, _ := h.guestStay(t)
	v := h.stayView(t, token)
	if v.Room != "101" || len(v.Services) != 1 || v.Services[0].ID != service || len(v.Requests) != 0 {
		t.Fatalf("stay: %+v", v)
	}
}

func TestAGuestAsksOnlyWithinTheServiceRules(t *testing.T) {
	h := newHotel(t, 1)
	token, service, _ := h.guestStay(t)
	h.ask(token, service, "2026-11-24", "21:00", 2).Want(t, 400, "bad_slot")
	h.ask(token, service, "2026-11-24", "08:00", 2).Want(t, 400, "bad_slot")
	h.ask(token, service, "2026-11-23", "13:00", 2).Want(t, 400, "bad_slot") // less than 3 hours ahead
	h.ask(token, service, "2026-11-30", "10:00", 2).Want(t, 400, "bad_slot") // after the stay
	h.ask(token, service, "", "", 2).Want(t, 400)
	h.ask(token, service, "2026-11-24", "10:00", 0).Want(t, 400)
	h.ask(token, uuid.NewString(), "2026-11-24", "10:00", 2).Want(t, 400)
	h.ask(token, service, "2026-11-24", "10:00", 2).Want(t, 201)
	h.ask(token, service, "2026-11-24", "11:00", 1).Want(t, 409, "full") // one a day
	h.ask(token, service, "2026-11-25", "11:00", 1).Want(t, 201)
	h.ask("x.y", service, "2026-11-24", "10:00", 2).Want(t, 404)
}

func TestTheDeskAcceptsAndTheGuestIsToldAndBilled(t *testing.T) {
	h := newHotel(t, 1)
	token, service, res := h.guestStay(t)
	h.ask(token, service, "2026-11-24", "10:00", 2).Want(t, 201)
	var list []struct {
		ID, Guest, Room, Status string
	}
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/service-requests", h.prop, "").Want(t, 200, "Spa massage", "Quiet room").Body), &list))
	if len(list) != 1 || list[0].Guest != "Mai Pham" || list[0].Room != "101" || list[0].Status != "pending" {
		t.Fatalf("list: %+v", list)
	}
	h.w.Anon("GET", "/api/service-requests", "").Want(t, 401)
	id := list[0].ID
	h.mgr.Do("POST", "/api/service-requests/"+id+"/done", h.prop, "").Want(t, 409) // not confirmed yet
	h.mgr.Do("POST", "/api/service-requests/"+id+"/accept", h.prop, "").Want(t, 204)
	h.mgr.Do("POST", "/api/service-requests/"+id+"/accept", h.prop, "").Want(t, 409)
	h.mgr.Do("GET", "/api/reservations/"+res+"/folio", h.prop, "").Want(t, 200, "Spa massage", "1000000")
	h.w.Anon("GET", "/api/manage/"+token+"/messages", "").Want(t, 200, "confirmed")
	if v := h.stayView(t, token); v.Requests[0].Status != "confirmed" {
		t.Fatalf("status: %+v", v.Requests)
	}
	h.mgr.Do("POST", "/api/service-requests/"+id+"/move", h.prop, `{"date":"2026-11-24","time":"15:30"}`).Want(t, 204)
	h.mgr.Do("POST", "/api/service-requests/"+id+"/move", h.prop, `{"date":"soon","time":"15:30"}`).Want(t, 400)
	if v := h.stayView(t, token); v.Requests[0].Time != "15:30" {
		t.Fatalf("moved: %+v", v.Requests)
	}
	h.mgr.Do("POST", "/api/service-requests/"+id+"/done", h.prop, "").Want(t, 204)
	if v := h.stayView(t, token); v.Requests[0].Status != "done" {
		t.Fatalf("done: %+v", v.Requests)
	}
}

func TestADeclineNeedsAReasonAndLeavesTheBillAlone(t *testing.T) {
	h := newHotel(t, 1)
	token, service, res := h.guestStay(t)
	h.ask(token, service, "2026-11-24", "10:00", 2).Want(t, 201)
	id := h.stayView(t, token).Requests[0].ID
	h.mgr.Do("POST", "/api/service-requests/"+id+"/decline", h.prop, `{"reason":" "}`).Want(t, 400)
	h.mgr.Do("POST", "/api/service-requests/"+id+"/decline", h.prop, `{"reason":"The spa is closed that day."}`).Want(t, 204)
	v := h.stayView(t, token)
	if v.Requests[0].Status != "declined" || !strings.Contains(v.Requests[0].Reason, "closed") {
		t.Fatalf("declined: %+v", v.Requests)
	}
	h.w.Anon("GET", "/api/manage/"+token+"/messages", "").Want(t, 200, "closed that day")
	if strings.Contains(h.mgr.Do("GET", "/api/reservations/"+res+"/folio", h.prop, "").Body, "Spa massage") {
		t.Fatal("a declined request reached the bill")
	}
	// A declined day is free again.
	h.ask(token, service, "2026-11-24", "11:00", 1).Want(t, 201)
}

func TestAFreeServiceNeedsNoSlotAndAcceptingItBillsNothing(t *testing.T) {
	h := newHotel(t, 1)
	token, _, res := h.guestStay(t)
	bed := idOf(t, h.owner.Do("POST", "/api/extras", h.prop, `{"name":"Extra bed","kind":"service","unit":"each","price":0,"byRequest":true}`).Want(t, 201))
	h.w.Anon("POST", "/api/manage/"+token+"/requests", fmt.Sprintf(`{"extraId":%q,"people":1}`, bed)).Want(t, 201)
	var list []struct{ ID, Service string }
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/service-requests", h.prop, "").Body), &list))
	h.mgr.Do("POST", "/api/service-requests/"+list[0].ID+"/accept", h.prop, "").Want(t, 204)
	if strings.Contains(h.mgr.Do("GET", "/api/reservations/"+res+"/folio", h.prop, "").Body, "Extra bed") {
		t.Fatal("a free service reached the bill")
	}
}

func TestThePublicPageOffersAServiceToAskForNotToBuy(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("POST", "/api/extras", h.prop, spaService).Want(t, 201)
	h.owner.Do("POST", "/api/extras", h.prop, `{"name":"Airport pickup","kind":"service","unit":"each","price":2500}`).Want(t, 201)
	var got struct {
		Extras   []struct{ Name string }
		Services []struct{ Name, Description string }
	}
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("GET", "/api/public/a1", "").Want(t, 200).Body), &got))
	if len(got.Extras) != 1 || got.Extras[0].Name != "Airport pickup" || len(got.Services) != 1 || got.Services[0].Name != "Spa massage" || got.Services[0].Description == "" {
		t.Fatalf("public: %+v", got)
	}
}
