package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

type arrivalView struct {
	Arrival *struct {
		Text         string `json:"text"`
		WifiName     string `json:"wifiName"`
		WifiPassword string `json:"wifiPassword"`
		Rooms        []struct {
			Number       string `json:"number"`
			DoorCode     string `json:"doorCode"`
			WifiName     string `json:"wifiName"`
			WifiPassword string `json:"wifiPassword"`
			Note         string `json:"note"`
		} `json:"rooms"`
	} `json:"arrival"`
}

// arrivalHotel opens a hotel whose room 101 has the door code 4821, with the given release rule.
func arrivalHotel(t *testing.T, rule string) *hotel {
	t.Helper()
	t.Setenv("SECRETS_KEY", "test-only-key")
	h := newHotel(t, 4)
	h.owner.Do("PUT", "/api/arrival/settings", h.prop, fmt.Sprintf(`{"releaseRule":%q,"keyText":"Lift to the 3rd floor","wifiName":"Hotel;Guest","wifiPassword":"pa:ss,1"}`, rule)).Want(t, 204)
	room := h.row(t, `select id::text from room where property_id = $1 and number = '101'`, h.prop)
	h.owner.Do("PUT", "/api/arrival/rooms/"+room, h.prop, `{"pin":"4821","wifiName":"","wifiPassword":"","note":"Key box by the lift"}`).Want(t, 204)
	return h
}

var tokens = map[string]string{}

// arrivalOf reads what the guest's manage page shows for the booking.
func (h *hotel) arrivalOf(t *testing.T, code string) arrivalView {
	t.Helper()
	var v arrivalView
	key := h.prop.String() + code
	if tokens[key] == "" {
		tokens[key] = h.link(t, code, "mai@hotel.com") // the link request is rate limited, so ask once
	}
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("GET", "/api/manage/"+tokens[key], "").Want(t, 200).Body), &v))
	return v
}

func (h *hotel) verify(t *testing.T, code string) {
	t.Helper()
	h.owner.Do("PUT", "/api/reservations/"+stayID(t, h, code)+"/registration", h.prop, reg("")).Want(t, 200)
}

func TestTheDoorCodeIsHiddenUntilTheIdentityIsCheckedOnTheArrivalDay(t *testing.T) {
	h := arrivalHotel(t, "arrival_day_after_id")
	today := h.today(t)
	later := h.book(t, "hotel", "2026-11-24", "2026-11-25")

	if h.arrivalOf(t, today.Code).Arrival != nil {
		t.Fatal("the code showed before the desk checked the identity")
	}
	h.verify(t, today.Code)
	h.verify(t, later.Code)
	if h.arrivalOf(t, later.Code).Arrival != nil {
		t.Fatal("the code showed before the arrival day")
	}
	a := h.arrivalOf(t, today.Code).Arrival
	if a == nil || a.Text != "Lift to the 3rd floor" || a.WifiName != "Hotel;Guest" || a.WifiPassword != "pa:ss,1" {
		t.Fatalf("the hotel words and wifi are missing: %+v", a)
	}
	if len(a.Rooms) != 0 {
		t.Fatalf("no room is assigned yet but %+v were shown", a.Rooms)
	}
	h.checkIn(t, today.Code)
	a = h.arrivalOf(t, today.Code).Arrival
	if len(a.Rooms) != 1 || a.Rooms[0].Number != "101" || a.Rooms[0].DoorCode != "4821" || a.Rooms[0].Note != "Key box by the lift" || a.Rooms[0].WifiName != "Hotel;Guest" {
		t.Fatalf("the room card is wrong: %+v", a.Rooms)
	}
}

func TestTheDefaultRuleWaitsForCheckIn(t *testing.T) {
	h := arrivalHotel(t, "after_checkin")
	m := h.today(t)
	h.verify(t, m.Code)
	if h.arrivalOf(t, m.Code).Arrival != nil {
		t.Fatal("the code showed before check-in")
	}
	h.checkIn(t, m.Code)
	if h.arrivalOf(t, m.Code).Arrival == nil {
		t.Fatal("the code did not show after check-in")
	}
}

func TestThePaymentRuleWaitsForTheBalance(t *testing.T) {
	h := arrivalHotel(t, "after_payment")
	m := h.book(t, "card", "2026-11-23", "2026-11-24")
	h.verify(t, m.Code)
	if h.arrivalOf(t, m.Code).Arrival != nil {
		t.Fatal("the code showed with money still owed")
	}
	h.hook(t, "evt_"+m.Code, "paid", m.Code, m.Total)
	if h.arrivalOf(t, m.Code).Arrival == nil {
		t.Fatal("the code did not show once paid")
	}
}

func TestTheDoorCodeIsGoneAfterCheckOutOrACancellation(t *testing.T) {
	h := arrivalHotel(t, "arrival_day_after_id")
	for _, status := range []string{"cancelled", "no_show", "checked_out"} {
		m := h.today(t)
		h.verify(t, m.Code)
		if h.arrivalOf(t, m.Code).Arrival == nil {
			t.Fatal("the code did not show")
		}
		h.exec(t, `update reservation set status = $2 where code = $1`, m.Code, status)
		if h.arrivalOf(t, m.Code).Arrival != nil {
			t.Fatalf("the code still shows for a %s booking", status)
		}
	}
}

func TestTheDoorCodeIsSealedAndNeverLogged(t *testing.T) {
	h := arrivalHotel(t, "arrival_day_after_id")
	m := h.today(t)
	h.verify(t, m.Code)
	if n := h.row(t, `select count(*)::text from room_access where convert_from(door_pin_sealed, 'LATIN1') like '%4821%'`); n != "0" {
		t.Fatal("the door code is stored as plain text")
	}
	h.checkIn(t, m.Code)
	id := stayID(t, h, m.Code)
	h.w.Member(h.w.OrgA, h.prop, "front_desk").Do("GET", "/api/reservations/"+id+"/arrival", h.prop, "").Want(t, 200, "4821")
	if n := h.row(t, `select count(*)::text from audit_log where action = 'arrival.read'`); n != "1" {
		t.Fatalf("the desk read of the code was not logged once: %s", n)
	}
	if n := h.row(t, `select count(*)::text from audit_log a where a::text like '%4821%' or a::text like '%pa:ss%'`); n != "0" {
		t.Fatal("a secret reached the audit log")
	}
}

func TestSendNowMailsOnlyALinkAndOnlyOnceTheRuleIsMet(t *testing.T) {
	h := arrivalHotel(t, "arrival_day_after_id")
	m := h.today(t)
	id := stayID(t, h, m.Code)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("POST", "/api/reservations/"+id+"/arrival/send", h.prop, "").Want(t, 409, "not_yet")
	h.verify(t, m.Code)
	before := len(h.w.Mail.Sent())
	desk.Do("POST", "/api/reservations/"+id+"/arrival/send", h.prop, "").Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != before+1 {
		t.Fatalf("expected one email, got %d", len(sent)-before)
	}
	mail := sent[len(sent)-1]
	if !strings.Contains(mail.Text, "/book/a1/manage?token=") || strings.Contains(mail.Text, "4821") {
		t.Fatalf("the email must hold a link and no code: %q", mail.Text)
	}
}

func TestArrivalSetupIsForOwnerAndManagerOnly(t *testing.T) {
	h := arrivalHotel(t, "arrival_day_after_id")
	room := h.row(t, `select id::text from room where property_id = $1 and number = '101'`, h.prop)
	for role, want := range map[string]int{"owner": 204, "manager": 204, "front_desk": 403, "revenue": 403, "housekeeping": 403} {
		who := h.owner
		if role != "owner" {
			who = h.w.Member(h.w.OrgA, h.prop, role)
		}
		who.Do("PUT", "/api/arrival/settings", h.prop, `{"releaseRule":"arrival_day_after_id","keyText":"Lift","wifiName":"W","wifiPassword":"p"}`).Want(t, want)
		who.Do("PUT", "/api/arrival/rooms/"+room, h.prop, `{"pin":"4821","wifiName":"","wifiPassword":"","note":""}`).Want(t, want)
		read := 200
		if want == 403 {
			read = 403
		}
		who.Do("GET", "/api/arrival/settings", h.prop, "").Want(t, read)
		who.Do("GET", "/api/arrival/rooms", h.prop, "").Want(t, read)
	}
}
