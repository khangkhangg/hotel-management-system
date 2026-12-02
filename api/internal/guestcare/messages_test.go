package guestcare_test

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"

	"hotelpms/api/internal/guestcare"
	"hotelpms/api/internal/testkit"
)

const base = "https://hotel.test"

// store writes the hotel's words for one message in one language.
func (h *hotel) store(t *testing.T, kind, lang, subject, body string, checked bool) {
	t.Helper()
	h.sql(t, `insert into message_template (id, organization_id, property_id, name, rule_kind, updated_at) values ($1, $2, $3, $4, $4, now()) on conflict (property_id, rule_kind) do nothing`,
		uuid.New(), h.w.OrgA, h.prop, kind)
	h.sql(t, `insert into message_text (template_id, organization_id, language, subject, body, checked_at, updated_at)
		select id, organization_id, $3, $4, $5, case when $6::boolean then now() end, now() from message_template where property_id = $1 and rule_kind = $2
		on conflict (template_id, language) do update set subject = excluded.subject, body = excluded.body, checked_at = excluded.checked_at`,
		h.prop, kind, lang, subject, body, checked)
}

func (h *hotel) setSwitch(t *testing.T, kind string, on bool) {
	t.Helper()
	h.sql(t, `insert into automation_setting (organization_id, property_id, kind, enabled, days, updated_at) values ($1, $2, $3, $4, 2, now())
		on conflict (property_id, kind) do update set enabled = excluded.enabled`, h.w.OrgA, h.prop, kind, on)
}

func TestReconfirmSendsTheCheckedTextInTheGuestsLanguage(t *testing.T) {
	h := newHotel(t)
	res := h.riskyStay(t)
	code := h.row(t, `select code from reservation where id = $1`, uuid.MustParse(res))
	h.sql(t, `update guest set locale = 'vi' where email = 'risky@hotel.com'`)
	h.store(t, "reconfirm", "vi", "Xac nhan {booking code}", "Chao {guest name}, {hotel}", true)
	h.store(t, "reconfirm", "en", "Unchecked words", "Unchecked", false)
	if n, err := guestcare.RunReconfirm(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); err != nil || n != 1 {
		t.Fatalf("asked %d: %v", n, err)
	}
	m := h.w.Mail.Sent()[0]
	if m.Subject != "Xac nhan "+code || !strings.Contains(m.Text, "Chao Mai Pham") || !link.MatchString(m.Text) {
		t.Fatalf("not the stored Vietnamese text with the link: %q / %q", m.Subject, m.Text)
	}
}

func TestReconfirmFallsBackToTheBuiltInWordsWhenNothingIsChecked(t *testing.T) {
	h := newHotel(t)
	h.riskyStay(t)
	h.store(t, "reconfirm", "en", "Unchecked words", "Unchecked", false)
	if _, err := guestcare.RunReconfirm(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); err != nil {
		t.Fatal(err)
	}
	if m := h.w.Mail.Sent()[0]; !strings.Contains(m.Subject, "Please confirm your stay") || strings.Contains(m.Text, "Unchecked") {
		t.Fatalf("an unchecked text went out: %q / %q", m.Subject, m.Text)
	}
}

func TestWaitingListUsesTheStoredText(t *testing.T) {
	h := newHotel(t)
	a := h.book(t, "a@hotel.com", "2026-12-10", "2026-12-12")
	h.book(t, "b@hotel.com", "2026-12-10", "2026-12-12")
	h.store(t, "waiting_list", "en", "Room open for {arrival date}", "Hi {guest name}, a room is free at {hotel}.", true)
	h.w.Anon("POST", "/api/public/a1/waitlist", `{"name":"Lan Vo","email":"lan@hotel.com","arrive":"2026-12-10","depart":"2026-12-12","adults":2,"locale":"en"}`).Want(t, 204)
	h.desk.Do("POST", "/api/reservations/"+a+"/cancel", &h.prop, "").Want(t, 204)
	if n, err := guestcare.NotifyWaitlist(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); err != nil || n != 1 {
		t.Fatalf("told %d: %v", n, err)
	}
	m := h.w.Mail.Sent()[0]
	if m.Subject != "Room open for 2026-12-10" || !strings.Contains(m.Text, "Hi Lan Vo, a room is free at") || !strings.Contains(m.Text, base+"/book/a1") {
		t.Fatalf("not the stored text with the booking link: %q / %q", m.Subject, m.Text)
	}
}

func TestBookingConfirmationGoesOnceForAStaffBooking(t *testing.T) {
	h := newHotel(t)
	h.book(t, "conf@hotel.com", "2026-12-20", "2026-12-21")
	h.store(t, "booking_confirmation", "en", "Booked {booking code}", "Hi {guest name}, see you on {arrival date}.", true)
	if n, err := guestcare.RunMessages(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); err != nil || n != 1 {
		t.Fatalf("sent %d: %v", n, err)
	}
	m := h.w.Mail.Sent()[0]
	if m.To != "conf@hotel.com" || !strings.HasPrefix(m.Subject, "Booked ") || !strings.Contains(m.Text, "see you on 2026-12-20") {
		t.Fatalf("wrong confirmation: %+v", m)
	}
	if n, _ := guestcare.RunMessages(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); n != 0 {
		t.Fatalf("sent again: %d", n)
	}
	if got := h.row(t, `select count(*)::text from message_log where kind = 'booking_confirmation' and status = 'sent'`); got != "1" {
		t.Fatalf("%s logged, want 1", got)
	}
	h.setSwitch(t, "booking_confirmation", false)
	h.book(t, "off@hotel.com", "2026-12-22", "2026-12-23")
	if n, _ := guestcare.RunMessages(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); n != 0 {
		t.Fatalf("a switched-off confirmation went out: %d", n)
	}
}

func TestAutomaticListCountsFilledInReviewsAndWaiting(t *testing.T) {
	h := newHotel(t)
	a := uuid.MustParse(h.book(t, "a@hotel.com", "2026-12-10", "2026-12-12"))
	b := uuid.MustParse(h.book(t, "b@hotel.com", "2026-12-10", "2026-12-12"))
	for _, r := range []uuid.UUID{a, b} {
		for _, kind := range []string{"checkin_invite", "review_request"} {
			h.sql(t, `insert into message_log (id, organization_id, property_id, reservation_id, guest_name, kind, channel, status, sent_at) values ($1, $2, $3, $4, 'x', $5, 'email', 'sent', now())`,
				uuid.New(), h.w.OrgA, h.prop, r, kind)
		}
	}
	h.sql(t, `insert into stay_registration (id, organization_id, property_id, reservation_id, full_name, date_of_birth, sex, nationality, document_type, document_number, arrival_date, departure_date, created_at, updated_at)
		values ($1, $2, $3, $4, 'A', '1990-01-01', 'male', 'VN', 'passport', 'P1', '2026-12-10', '2026-12-12', now(), now())`, uuid.New(), h.w.OrgA, h.prop, a)
	h.sql(t, `insert into review (id, organization_id, property_id, reservation_id, rating, name, created_at) values ($1, $2, $3, $4, 5, 'A', now())`, uuid.New(), h.w.OrgA, h.prop, a)
	h.w.Anon("POST", "/api/public/a1/waitlist", `{"name":"Lan Vo","email":"lan@hotel.com","arrive":"2026-12-10","depart":"2026-12-12","adults":2,"locale":"en"}`).Want(t, 204)
	var out struct {
		Items []struct {
			Kind                       string
			FilledIn, Reviews, Waiting int
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/messages/automatic", &h.prop, "").Want(t, 200).Body), &out))
	got := map[string][3]int{}
	for _, i := range out.Items {
		got[i.Kind] = [3]int{i.FilledIn, i.Reviews, i.Waiting}
	}
	if got["checkin_invite"][0] != 1 || got["review_request"][1] != 1 || got["waiting_list"][2] != 1 {
		t.Fatalf("counts %v", got)
	}
}

var manageLink = regexp.MustCompile(`https://hotel\.test/book/a1/manage\?token=\S+`)

func TestFrontDeskSendsAStoredTextByHandFromABooking(t *testing.T) {
	h := newHotel(t)
	id := h.book(t, "hand@hotel.com", "2026-12-20", "2026-12-21")
	h.store(t, "room_ready", "en", "Your room", "Hi {guest name}, room ready at {hotel}.", true)
	h.desk.Do("POST", "/api/reservations/"+id+"/send-template", &h.prop, `{"kind":"room_ready"}`).Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != 1 || sent[0].To != "hand@hotel.com" || sent[0].Subject != "Your room" || !strings.Contains(sent[0].Text, "Hi Mai Pham, room ready at") {
		t.Fatalf("wrong mail: %+v", sent)
	}
	if got := h.row(t, `select count(*)::text from message_log where kind = 'room_ready' and status = 'sent' and reservation_id = $1`, uuid.MustParse(id)); got != "1" {
		t.Fatalf("%s logged, want 1", got)
	}
	// a text that carries a private link goes out only from its own sender, and the booking must be this hotel's
	h.desk.Do("POST", "/api/reservations/"+id+"/send-template", &h.prop, `{"kind":"reconfirm"}`).Want(t, 400)
	h.desk.Do("POST", "/api/reservations/"+uuid.NewString()+"/send-template", &h.prop, `{"kind":"room_ready"}`).Want(t, 404)
	h.w.Member(h.w.OrgA, &h.prop, "housekeeping").Do("POST", "/api/reservations/"+id+"/send-template", &h.prop, `{"kind":"room_ready"}`).Want(t, 403)
}

func TestCheckinInviteGoesOnceInsideItsWindowAndOnlyWhenSwitchedOn(t *testing.T) {
	h := newHotel(t)
	h.book(t, "soon@hotel.com", "2026-11-25", "2026-11-27")
	h.book(t, "later@hotel.com", "2026-12-20", "2026-12-22")
	h.setSwitch(t, "booking_confirmation", false)
	if n, _ := guestcare.RunMessages(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); n != 0 {
		t.Fatalf("an invite went out while it was off: %d", n)
	}
	h.setSwitch(t, "checkin_invite", true)
	if n, err := guestcare.RunMessages(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); err != nil || n != 1 {
		t.Fatalf("sent %d: %v", n, err)
	}
	m := h.w.Mail.Sent()[0]
	if m.To != "soon@hotel.com" || !manageLink.MatchString(m.Text) {
		t.Fatalf("wrong invite: %+v", m)
	}
	if n, _ := guestcare.RunMessages(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now); n != 0 {
		t.Fatalf("invited twice: %d", n)
	}
}

func TestArrivalInformationGoesOnceOnTheArrivalDayAfterTheIdentityCheckAndWithoutTheCode(t *testing.T) {
	h := newHotel(t)
	code := h.book(t, "now@hotel.com", "2026-11-23", "2026-11-24")
	h.sql(t, `insert into kiosk_settings (property_id, organization_id, release_rule) values ($1, $2, 'arrival_day_after_id')`, h.prop, h.w.OrgA)
	run := func() int {
		n, err := guestcare.RunMessages(testkit.Ctx, h.w.Pool, h.w.Mail, base, h.w.Now)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	h.setSwitch(t, "booking_confirmation", false)
	h.setSwitch(t, "checkin_invite", false)
	if run() != 0 {
		t.Fatal("sent while the hotel had it off")
	}
	h.setSwitch(t, "arrival_info", true)
	if run() != 0 {
		t.Fatal("sent before the identity was checked")
	}
	h.sql(t, `insert into stay_registration (id, organization_id, property_id, reservation_id, full_name, date_of_birth, sex, nationality, document_type, document_number, arrival_date, departure_date, status, created_at, updated_at)
		select gen_random_uuid(), organization_id, property_id, id, 'A B', '1990-01-01', 'female', 'DE', 'passport', 'X1', '2026-11-23', '2026-11-24', 'verified', now(), now() from reservation where id = $1::uuid`, code)
	if run() != 1 {
		t.Fatal("not sent once the identity was checked")
	}
	m := h.w.Mail.Sent()[0]
	if m.To != "now@hotel.com" || !manageLink.MatchString(m.Text) {
		t.Fatalf("wrong mail: %+v", m)
	}
	if run() != 0 {
		t.Fatal("sent twice")
	}
}
