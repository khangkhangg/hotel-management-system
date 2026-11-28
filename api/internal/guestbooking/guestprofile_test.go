package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

func bookAs(t *testing.T, h *hotel, name, email, from, to string) string {
	t.Helper()
	body := fmt.Sprintf(`{"guest":{"name":%q,"email":%q,"phone":"+84 90 111 2222","locale":"en"},"paymentKind":"hotel","rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":%q,"to":%q,"adults":2,"children":0}]}`, name, email, h.rt, h.rp, from, to)
	r := h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, 201)
	var m made
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &m))
	return m.Code
}

func guestOf(t *testing.T, h *hotel, code string) string {
	return h.row(t, `select guest_id::text from reservation where code = $1`, code)
}

func TestForgetGuestKeepsLegalRecords(t *testing.T) {
	h := newHotel(t, 2)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	id := stayID(t, h, m.Code)
	room := h.row(t, `select id::text from room where number = '101'`)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("POST", "/api/reservations/"+id+"/assign", h.prop, `{"roomId":"`+room+`"}`).Want(t, 204)
	desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, reg("")).Want(t, 200)
	gid := guestOf(t, h, m.Code)

	desk.Do("POST", "/api/guests/"+gid+"/forget", h.prop, "").Want(t, 403)
	h.mgr.Do("POST", "/api/guests/"+gid+"/forget", h.prop, "").Want(t, 204)

	h.mgr.Do("GET", "/api/guests/"+gid, h.prop, "").Want(t, 200, `"name":"Former guest"`, `"stays":[{`)
	if n := h.row(t, `select count(*) from stay_registration where reservation_id = $1`, id); n != "1" {
		t.Fatalf("the legal registration was removed, rows left: %s", n)
	}
	if got := h.row(t, `select (email is null and phone = '' and notes = '')::text from guest where id = $1`, gid); got != "true" {
		t.Fatalf("contact details and notes are still stored: %s", got)
	}
	if n := h.row(t, `select count(*) from audit_log where action = 'guest.forgotten' and target_id = $1`, gid); n != "1" {
		t.Fatalf("forgetting was not logged, entries: %s", n)
	}
}

func TestMergeKeepsBothHistories(t *testing.T) {
	h := newHotel(t, 2)
	a := bookAs(t, h, "Ana Reyes", "ana.reyes@example.com", "2026-12-10", "2026-12-12")
	b := bookAs(t, h, "A. Reyes", "a.reyes@example.com", "2026-12-20", "2026-12-22")
	ga, gb := guestOf(t, h, a), guestOf(t, h, b)
	rev := h.w.Member(h.w.OrgA, h.prop, "revenue")

	rev.Do("POST", "/api/guests/"+ga+"/merge", h.prop, `{"from":"`+gb+`"}`).Want(t, 403)
	h.mgr.Do("POST", "/api/guests/"+ga+"/merge", h.prop, `{"from":"`+ga+`"}`).Want(t, 400)
	h.mgr.Do("POST", "/api/guests/"+ga+"/merge", h.prop, `{"from":"`+gb+`"}`).Want(t, 204)

	h.mgr.Do("GET", "/api/guests/"+ga, h.prop, "").Want(t, 200, `"name":"Ana Reyes"`, a, b)
	h.mgr.Do("GET", "/api/guests/"+gb, h.prop, "").Want(t, 404)
	if n := h.row(t, `select count(*) from reservation where guest_id = $1`, ga); n != "2" {
		t.Fatalf("both stays should belong to the kept guest, found %s", n)
	}
}

func TestRegistrationRequiresNationalityBeforeSent(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	id := stayID(t, h, m.Code)
	tok := h.link(t, m.Code, "mai@hotel.com")
	noNationality := strings.Replace(reg(""), `"nationality":"DE"`, `"nationality":""`, 1)
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", noNationality).Want(t, 400)
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", reg("")).Want(t, 200)
	if n := h.row(t, `select count(*) from stay_registration where reservation_id = $1 and btrim(nationality) <> ''`, id); n != "1" {
		t.Fatalf("a sent registration has no nationality")
	}
}
