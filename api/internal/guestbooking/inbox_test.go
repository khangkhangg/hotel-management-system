package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAGuestAsksForNewDatesAndTheDeskApprovesOrDeclinesThem(t *testing.T) {
	h := newHotel(t, 3)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	keeper := h.w.Member(h.w.OrgA, h.prop, "housekeeping")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	tok := h.link(t, m.Code, "mai@hotel.com")

	for _, bad := range []string{`{"from":"2026-12-14","to":"2026-12-14"}`, `{"from":"x","to":"2026-12-14"}`, `{"from":"2026-12-14","to":"2026-12-16","note":"` + strings.Repeat("a", 1001) + `"}`, `{}`} {
		h.w.Anon("POST", "/api/manage/"+tok+"/change-request", bad).Want(t, 400)
	}
	h.w.Anon("POST", "/api/manage/"+tok+"/change-request", `{"from":"2026-12-14","to":"2026-12-16","note":"Flight moved"}`).Want(t, 201)
	h.w.Anon("POST", "/api/manage/"+tok+"/change-request", `{"from":"2026-12-15","to":"2026-12-16"}`).Want(t, 409, "already_asked")
	h.w.Anon("GET", "/api/manage/"+tok, "").Want(t, 200, `"changeRequest":{"from":"2026-12-14","to":"2026-12-16"`)

	keeper.Do("GET", "/api/change-requests", h.prop, "").Want(t, 403)
	list := desk.Do("GET", "/api/change-requests", h.prop, "").Want(t, 200, "Flight moved", m.Code)
	var reqs []struct{ ID string }
	if err := json.Unmarshal([]byte(list.Body), &reqs); err != nil || len(reqs) != 1 {
		t.Fatalf("%v %s", err, list.Body)
	}
	keeper.Do("POST", "/api/change-requests/"+reqs[0].ID+"/approve", h.prop, "").Want(t, 403)
	desk.Do("POST", "/api/change-requests/"+uuid.NewString()+"/approve", h.prop, "").Want(t, 404)
	desk.Do("POST", "/api/change-requests/"+reqs[0].ID+"/approve", h.prop, "").Want(t, 204)
	if got := h.row(t, `select to_char(lower(stay),'YYYY-MM-DD')||to_char(upper(stay),'YYYY-MM-DD') from reservation_room where reservation_id = (select id from reservation where code = $1)`, m.Code); got != "2026-12-142026-12-16" {
		t.Fatalf("stay not moved: %s", got)
	}
	desk.Do("POST", "/api/change-requests/"+reqs[0].ID+"/approve", h.prop, "").Want(t, 409, "already_decided")
	desk.Do("GET", "/api/change-requests", h.prop, "").Want(t, 200, "[]")

	// A decline leaves the dates alone, and the guest may ask again afterwards.
	h.w.Anon("POST", "/api/manage/"+tok+"/change-request", `{"from":"2026-12-20","to":"2026-12-22"}`).Want(t, 201)
	list = desk.Do("GET", "/api/change-requests", h.prop, "").Want(t, 200)
	if err := json.Unmarshal([]byte(list.Body), &reqs); err != nil || len(reqs) != 1 {
		t.Fatalf("%v %s", err, list.Body)
	}
	desk.Do("POST", "/api/change-requests/"+reqs[0].ID+"/decline", h.prop, "").Want(t, 204)
	if got := h.row(t, `select to_char(lower(stay),'YYYY-MM-DD') from reservation_room where reservation_id = (select id from reservation where code = $1)`, m.Code); got != "2026-12-14" {
		t.Fatalf("decline moved the stay: %s", got)
	}
	h.w.Anon("POST", "/api/manage/"+tok+"/change-request", `{"from":"2026-12-20","to":"2026-12-22"}`).Want(t, 201)
}

func TestApprovingDatesThatDoNotFitFailsAndKeepsTheRequestOpen(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	h.book(t, "hotel", "2026-12-14", "2026-12-16")
	tok := h.link(t, a.Code, "mai@hotel.com")
	h.w.Anon("POST", "/api/manage/"+tok+"/change-request", `{"from":"2026-12-14","to":"2026-12-16"}`).Want(t, 201)
	var reqs []struct{ ID string }
	json.Unmarshal([]byte(desk.Do("GET", "/api/change-requests", h.prop, "").Want(t, 200).Body), &reqs)
	desk.Do("POST", "/api/change-requests/"+reqs[0].ID+"/approve", h.prop, "").Want(t, 409, "sold_out")
	desk.Do("GET", "/api/change-requests", h.prop, "").Want(t, 200, a.Code)
}

func TestStaffCreateAnIssueFromAThreadAndItIsLinkedToTheStay(t *testing.T) {
	h := newHotel(t, 2)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	keeper := h.w.Member(h.w.OrgA, h.prop, "housekeeping")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	res := h.row(t, `select id::text from reservation where code = $1`, m.Code)
	body := `{"description":"The shower is cold"}`
	desk.Do("POST", "/api/reservations/"+res+"/issues", h.prop, body).Want(t, 409, "stay_without_room")
	h.sql(t, `update reservation_room set room_id = (select id from room limit 1) where reservation_id = $1`, res)
	keeper.Do("POST", "/api/reservations/"+res+"/issues", h.prop, body).Want(t, 403)
	desk.Do("POST", "/api/reservations/"+res+"/issues", h.prop, `{"description":""}`).Want(t, 400)
	desk.Do("POST", "/api/reservations/"+uuid.NewString()+"/issues", h.prop, body).Want(t, 404)
	desk.Do("POST", "/api/reservations/"+res+"/issues", h.prop, body).Want(t, 201)
	if got := h.row(t, `select description||'|'||reservation_id::text||'|'||status from maintenance_ticket`); got != "The shower is cold|"+res+"|open" {
		t.Fatalf("ticket: %s", got)
	}
}

func TestAfterCheckOutTheGuestGetsAnEmailWithFiveStarsAndOneTapRatesTheStay(t *testing.T) {
	h := newHotel(t, 2)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	res := h.row(t, `select id::text from reservation where code = $1`, m.Code)
	desk.Do("POST", "/api/reservations/"+res+"/review-request", h.prop, "").Want(t, 409, "not_stayed")
	h.sql(t, `update reservation set status = 'checked_out' where code = $1`, m.Code)
	before := len(h.w.Mail.Sent())
	desk.Do("POST", "/api/reservations/"+res+"/review-request", h.prop, "").Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != before+1 || sent[before].To != "mai@hotel.com" {
		t.Fatalf("no star mail: %+v", sent)
	}
	for s := 1; s <= 5; s++ {
		if !strings.Contains(sent[before].Text, "&stars="+string(rune('0'+s))) {
			t.Fatalf("star %d missing in %q", s, sent[before].Text)
		}
	}
	tok := tokenRe.FindStringSubmatch(sent[before].Text)[1]
	h.w.Anon("POST", "/api/manage/"+tok+"/review", `{"rating":5,"comment":""}`).Want(t, 201)
	h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, `"count":1`, `"average":5`)
}

func TestApprovingNewDatesPastTheInventoryWindowIsRefused(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	day := func(n int) string { return h.w.Now.AddDate(0, 0, n).Format(time.DateOnly) }
	h.w.Anon("POST", "/api/manage/"+h.link(t, m.Code, "mai@hotel.com")+"/change-request", fmt.Sprintf(`{"from":%q,"to":%q}`, day(800), day(802))).Want(t, 201)
	var reqs []struct{ ID string }
	if err := json.Unmarshal([]byte(desk.Do("GET", "/api/change-requests", h.prop, "").Want(t, 200).Body), &reqs); err != nil || len(reqs) != 1 {
		t.Fatal(err, reqs)
	}
	desk.Do("POST", "/api/change-requests/"+reqs[0].ID+"/approve", h.prop, "").Want(t, 409, "stay_rule")
}
