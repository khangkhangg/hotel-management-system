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

func TestGuestSearchFindsOneGuestByBookingCode(t *testing.T) {
	h := newHotel(t, 2)
	a := bookAs(t, h, "Ana Reyes", "ana.reyes@example.com", "2026-12-10", "2026-12-12")
	bookAs(t, h, "Ben Cole", "ben.cole@example.com", "2026-12-20", "2026-12-22")
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	got := desk.Do("GET", "/api/guests?q="+strings.ToLower(a), h.prop, "").Want(t, 200, "Ana Reyes")
	if strings.Contains(got.Body, "Ben Cole") {
		t.Fatalf("a booking code matched two guests: %s", got.Body)
	}
}

func TestGuestFiltersHereTodayAndNextThirtyDays(t *testing.T) {
	h := newHotel(t, 2)
	a := bookAs(t, h, "Ana Reyes", "ana.reyes@example.com", "2026-12-10", "2026-12-12")
	b := bookAs(t, h, "Ben Cole", "ben.cole@example.com", "2026-12-20", "2026-12-22")
	h.row(t, `update reservation set status = 'checked_in' where code = $1 returning id::text`, a)
	h.row(t, `update reservation_room set stay = daterange(current_date + 2, current_date + 4) where reservation_id = (select id from reservation where code = $1) returning id::text`, b)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	here := desk.Do("GET", "/api/guests?filter=here", h.prop, "").Want(t, 200, "Ana Reyes")
	if strings.Contains(here.Body, "Ben Cole") {
		t.Fatalf("here today lists a guest who is not in the house: %s", here.Body)
	}
	soon := desk.Do("GET", "/api/guests?filter=next30", h.prop, "").Want(t, 200, "Ben Cole")
	if strings.Contains(soon.Body, "Ana Reyes") {
		t.Fatalf("next 30 days lists a guest who already arrived: %s", soon.Body)
	}
	desk.Do("GET", "/api/guests?filter=all", h.prop, "").Want(t, 200, "Ana Reyes", "\"stays\":1")
}

func TestGuestNotesKeepAuthorAndDate(t *testing.T) {
	h := newHotel(t, 2)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	gid := guestOf(t, h, m.Code)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("POST", "/api/guests/"+gid+"/notes", h.prop, `{"body":"Prefers a quiet room"}`).Want(t, 201)
	desk.Do("POST", "/api/guests/"+gid+"/notes", h.prop, `{"body":"  "}`).Want(t, 400)
	got := desk.Do("GET", "/api/guests/"+gid, h.prop, "").Want(t, 200, "Prefers a quiet room", desk.Name, "createdAt")
	rev := h.w.Member(h.w.OrgA, h.prop, "revenue")
	rev.Do("POST", "/api/guests/"+gid+"/notes", h.prop, `{"body":"x"}`).Want(t, 403)
	if strings.Contains(got.Body, "Prefers a quiet room") == false {
		t.Fatal("note missing")
	}
}

func TestMergeWarnsOfAPossibleSameGuestAndCanBeUndoneWithin24Hours(t *testing.T) {
	h := newHotel(t, 2)
	a := bookAs(t, h, "Ana Reyes", "ana.reyes@example.com", "2026-12-10", "2026-12-12")
	b := bookAs(t, h, "ana reyes", "areyes@example.com", "2026-12-20", "2026-12-22")
	ga, gb := guestOf(t, h, a), guestOf(t, h, b)
	h.mgr.Do("GET", "/api/guests/"+ga, h.prop, "").Want(t, 200, `"possibleSame"`, gb, `"reason":"name"`)
	h.mgr.Do("POST", "/api/guests/"+ga+"/merge", h.prop, `{"from":"`+gb+`"}`).Want(t, 204)
	h.mgr.Do("GET", "/api/guests/"+ga, h.prop, "").Want(t, 200, `"lastMerge":{`, `"mergedAt"`)
	h.mgr.Do("POST", "/api/guests/"+ga+"/merge/undo", h.prop, "").Want(t, 204)
	h.mgr.Do("GET", "/api/guests/"+gb, h.prop, "").Want(t, 200, "areyes@example.com")
	if n := h.row(t, `select count(*) from reservation where guest_id = $1`, gb); n != "1" {
		t.Fatalf("the stay did not go back to the guest, found %s", n)
	}
	h.mgr.Do("POST", "/api/guests/"+ga+"/merge/undo", h.prop, "").Want(t, 404)
}

func TestSameNumberAloneIsNotASuggestedMerge(t *testing.T) {
	h := newHotel(t, 2)
	a := bookAs(t, h, "Ana Reyes", "ana@example.com", "2026-12-10", "2026-12-12")
	b := bookAs(t, h, "Ben Carter", "ben@example.com", "2026-12-10", "2026-12-12")
	ga, gb := guestOf(t, h, a), guestOf(t, h, b)
	r := h.mgr.Do("GET", "/api/guests/"+ga, h.prop, "").Want(t, 200)
	if strings.Contains(r.Body, gb) || !strings.Contains(r.Body, `"possibleSame":[]`) {
		t.Fatalf("two guests with one phone number and different names must not be offered for merge: %s", r.Body)
	}
}

func TestCareNeedsStopAt500Characters(t *testing.T) {
	h := newHotel(t, 2)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	gid := guestOf(t, h, m.Code)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("PATCH", "/api/guests/"+gid, h.prop, `{"careNeeds":"`+strings.Repeat("x", 501)+`"}`).Want(t, 400)
	desk.Do("PATCH", "/api/guests/"+gid, h.prop, `{"careNeeds":"`+strings.Repeat("x", 500)+`"}`).Want(t, 204)
}

func TestMergeUndoClosesAfter24Hours(t *testing.T) {
	h := newHotel(t, 2)
	a := bookAs(t, h, "Ana Reyes", "ana.reyes@example.com", "2026-12-10", "2026-12-12")
	b := bookAs(t, h, "Ana R", "areyes@example.com", "2026-12-20", "2026-12-22")
	ga, gb := guestOf(t, h, a), guestOf(t, h, b)
	h.mgr.Do("POST", "/api/guests/"+ga+"/merge", h.prop, `{"from":"`+gb+`"}`).Want(t, 204)
	h.row(t, `update guest_merge set merged_at = now() - interval '25 hours' returning id::text`)
	h.mgr.Do("POST", "/api/guests/"+ga+"/merge/undo", h.prop, "").Want(t, 410)
}

func TestProfileHoldsCareNeedsConsentAndRegistrationStatus(t *testing.T) {
	h := newHotel(t, 2)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	id := stayID(t, h, m.Code)
	gid := guestOf(t, h, m.Code)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("PATCH", "/api/guests/"+gid, h.prop, `{"careNeeds":"Feather-free pillows","marketingConsent":true}`).Want(t, 204)
	get := func(who *testkit.Person) string {
		return who.Do("GET", "/api/guests/"+gid, h.prop, "").Want(t, 200).Body
	}
	for _, want := range []string{`"careNeeds":"Feather-free pillows"`, `"marketingConsent":true`, `"registration":"none"`} {
		if got := get(desk); !strings.Contains(got, want) {
			t.Fatalf("want %s in %s", want, got)
		}
	}
	desk.Do("POST", "/api/reservations/"+id+"/assign", h.prop, `{"roomId":"`+h.row(t, `select id::text from room where number = '101'`)+`"}`).Want(t, 204)
	desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, reg("")).Want(t, 200)
	got := get(desk)
	if !strings.Contains(got, `"registration":"verified"`) || !strings.Contains(got, `"keptUntil":"2031-12-12"`) {
		t.Fatalf("want verified and kept until 5 years after departure, got %s", got)
	}
	hk := h.w.Member(h.w.OrgA, h.prop, "housekeeping")
	hk.Do("GET", "/api/guests/"+gid, h.prop, "").Want(t, 403)
}
