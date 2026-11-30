package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"

	"hotelpms/api/internal/testkit"
)

type bills struct {
	Room  string
	Bills []struct {
		ID, Status, Reference, DueOn, SentOn string
		Total, Owed, LateFee                 int64
		LateFeeFrom                          string
		Lines                                []struct {
			Description string
			Amount      int64
		}
	}
	Upcoming int
	Deposit  struct{ Held, Taken, Returned int64 }
	Cancel   *struct{ Keep, Back, Owe int64 }
	Notice   *struct {
		Days    int
		MoveOut string
	}
}

func (h *hotel) bills(t *testing.T, token string) bills {
	t.Helper()
	var b bills
	r := h.w.Anon("GET", "/api/manage/"+token+"/bills", "").Want(t, 200)
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &b))
	return b
}

// paidStay books a long stay, takes its transfer at the desk and returns the link the guest was mailed.
func (h *hotel) paidStay(t *testing.T, plan, email, from, to string) (code, token string) {
	t.Helper()
	body := strings.Replace(h.long(plan, "bank_transfer", from, to), "mai@hotel.com", email, 1)
	var o offer
	r := h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, 201)
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &o))
	sent := h.w.Mail.Sent()
	token = tokenRe.FindStringSubmatch(sent[len(sent)-1].Text)[1]
	h.deskConfirm(t, o.Code, 204)
	return o.Code, token
}

func (h *hotel) checkIn(t *testing.T, code string) {
	t.Helper()
	id := h.row(t, `select id::text from reservation where code = $1`, code)
	room := h.row(t, `select id::text from room where property_id = $1 order by number limit 1`, h.prop)
	h.owner.Do("POST", "/api/reservations/"+id+"/assign", h.prop, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
	h.owner.Do("POST", "/api/reservations/"+id+"/check-in", h.prop, `{}`).Want(t, 204)
}

func TestAGuestLinkShowsOnlyItsOwnStay(t *testing.T) {
	h, plan := longHotel(t, 2, true)
	_, mine := h.paidStay(t, plan, "mai@hotel.com", "2026-12-10", "2027-03-10")
	otherCode, other := h.paidStay(t, plan, "bo@hotel.com", "2026-12-10", "2027-03-10")

	b := h.bills(t, mine)
	if len(b.Bills) != 1 || b.Bills[0].Status != "paid" || b.Bills[0].Total != 146000 || b.Upcoming != 2 || b.Deposit.Held != 50000 || b.Room != "" {
		t.Fatalf("%+v", b)
	}
	theirs := h.bills(t, other).Bills[0]
	raw := h.w.Anon("GET", "/api/manage/"+mine+"/bills", "").Want(t, 200).Body
	for _, secret := range []string{theirs.ID, theirs.Reference, otherCode, "bo@hotel.com", "pack", "Roles", "changed"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("the link shows %q: %s", secret, raw)
		}
	}
	h.w.Anon("POST", "/api/manage/"+mine+"/bills/"+theirs.ID+"/sent", `{"note":"x"}`).Want(t, 404)
	if got := h.row(t, `select count(*)::text from billing_period where guest_sent_on is not null`); got != "0" {
		t.Fatalf("another stay was written: %s", got)
	}
	// A visitor with no link, or a made up one, sees and does nothing.
	forged := h.w.OrgA.String() + ".nope"
	h.w.Anon("GET", "/api/manage/"+forged+"/bills", "").Want(t, 404)
	h.w.Anon("POST", "/api/manage/"+forged+"/bills/"+theirs.ID+"/sent", `{}`).Want(t, 404)
	h.w.Anon("POST", "/api/manage/"+forged+"/notice", `{}`).Want(t, 404)
	h.w.Anon("GET", "/api/statements", "").Want(t, 401)

	// The link works for the whole stay and 60 days after move out.
	h.w.Advance(160 * 24 * time.Hour) // 2027-05-02
	h.bills(t, mine)
	h.w.Advance(10 * 24 * time.Hour)
	h.w.Anon("GET", "/api/manage/"+mine+"/bills", "").Want(t, 404)
}

func TestANightlyBookingHasNoBills(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	token := h.link(t, m.Code, "mai@hotel.com")
	h.w.Anon("GET", "/api/manage/"+token+"/bills", "").Want(t, 404)
	h.w.Anon("POST", "/api/manage/"+token+"/notice", `{}`).Want(t, 404)
}

func TestTheGuestSaysTheTransferWasSentAndNothingElseChanges(t *testing.T) {
	h, plan := longHotel(t, 1, true)
	o := h.longBook(t, plan, "2026-12-10", "2027-03-10")
	sent := h.w.Mail.Sent()
	token := tokenRe.FindStringSubmatch(sent[len(sent)-1].Text)[1]
	b := h.bills(t, token)
	h.w.Anon("POST", "/api/manage/"+token+"/bills/"+b.Bills[0].ID+"/sent", `{"note":"from my work account"}`).Want(t, 204)
	if got := h.bills(t, token).Bills[0]; got.SentOn != "2026-11-23" || got.Status != "open" || got.Owed != 146000 {
		t.Fatalf("%+v", got)
	}
	if got := h.row(t, `select status from reservation where code = $1`, o.Code); got != "pending" {
		t.Fatalf("%s", got)
	}
	h.owner.Do("GET", "/api/statements", h.prop, "").Want(t, 200, `"guestSentOn":"2026-11-23"`, `"guestSentNote":"from my work account"`)
	h.w.Anon("POST", "/api/manage/"+token+"/bills/"+b.Bills[0].ID+"/sent", fmt.Sprintf(`{"note":%q}`, strings.Repeat("x", 201))).Want(t, 400)
}

func TestCancellingBeforeMoveInShowsWhatComesBackFirst(t *testing.T) {
	h, plan := longHotel(t, 1, true)
	_, token := h.paidStay(t, plan, "mai@hotel.com", "2026-11-27", "2027-02-27")
	b := h.bills(t, token) // inside the 7 free days, so the first month is kept
	if b.Cancel == nil || b.Cancel.Keep != 140000 || b.Cancel.Back != 56000 || b.Cancel.Owe != 0 || b.Notice != nil {
		t.Fatalf("%+v", b.Cancel)
	}
	if got := h.row(t, `select status from reservation`); got != "confirmed" {
		t.Fatalf("looking cancelled it: %s", got)
	}
}

func TestAGuestGivesNoticeAfterSeeingTheCost(t *testing.T) {
	h, plan := longHotel(t, 1, true)
	code, token := h.paidStay(t, plan, "mai@hotel.com", "2026-11-23", "2027-03-23")
	url := "/api/manage/" + token + "/notice"
	h.w.Anon("POST", url, `{"preview":true}`).Want(t, 409, "not_in_house")
	h.checkIn(t, code)
	if b := h.bills(t, token); b.Room != "101" || b.Notice == nil || b.Notice.Days != 30 || b.Cancel != nil {
		t.Fatalf("%+v", b)
	}
	// 30 days from 23 Nov: the first move out day is 24 Dec, and 24 Dec to 23 Mar is no longer owed.
	h.w.Anon("POST", url, `{"preview":true}`).Want(t, 200, `"moveOut":"2026-12-24"`, `"lastNight":"2026-12-23"`, `"depositHeld":50000`, `"depositReturnDays":7`, `"balance":4667`)
	if got := h.row(t, `select upper(stay)::text from reservation_room`); got != "2027-03-23" {
		t.Fatalf("a preview moved the stay to %s", got)
	}
	h.w.Anon("POST", url, `{"moveOut":"2026-12-01"}`).Want(t, 409, "too_early")
	h.w.Anon("POST", url, `{"moveOut":"2026-12-24"}`).Want(t, 200)
	if got := h.row(t, `select upper(stay)::text from reservation_room`); got != "2026-12-24" {
		t.Fatalf("%s", got)
	}
	h.w.Anon("POST", url, `{"preview":true}`).Want(t, 409, "already_given")
	if b := h.bills(t, token); b.Notice == nil || b.Notice.MoveOut != "2026-12-24" {
		t.Fatalf("%+v", b.Notice)
	}
	if got := h.row(t, `select count(*)::text from notification where title like $1`, "%gave notice%"); got == "0" {
		t.Fatal("the hotel was not told")
	}
}

func TestAnotherSitesStayTakesNoNoticeHere(t *testing.T) {
	h, plan := longHotel(t, 1, true)
	code, token := h.paidStay(t, plan, "mai@hotel.com", "2026-11-23", "2027-03-23")
	h.checkIn(t, code)
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update reservation set source_channel = $1`, "agoda")
		return err
	}))
	h.w.Anon("POST", "/api/manage/"+token+"/notice", `{}`).Want(t, 409, "other_site")
}

func TestAnIssuedBillIsMailedWithALinkThatShowsItsLateFee(t *testing.T) {
	h, plan := longHotel(t, 1, true)
	h.owner.Do("PUT", "/api/long-stay/rules", h.prop, `{"lateFeeFlat":2500}`).Want(t, 204)
	code, token := h.paidStay(t, plan, "mai@hotel.com", "2026-11-23", "2027-02-21")
	h.checkIn(t, code)
	second := h.row(t, `select id::text from billing_period where seq = 2`)
	h.owner.Do("POST", "/api/billing-periods/"+second+"/statement", h.prop, `{}`).Want(t, 204)
	sent := h.w.Mail.Sent()
	text := sent[len(sent)-1].Text
	ref := h.row(t, `select reference from billing_period where seq = 2`)
	if !strings.Contains(text, ref) || !strings.Contains(text, "$1,400.00") || !strings.Contains(text, "23 Dec 2026") {
		t.Fatalf("mail %q", text)
	}
	fresh := tokenRe.FindStringSubmatch(text)[1]
	got := h.bills(t, fresh).Bills
	if len(got) != 2 || got[1].Status != "open" || got[1].LateFee != 2500 || got[1].LateFeeFrom != "2026-12-28" {
		t.Fatalf("%+v", got)
	}
	// Sent again, no second mail goes out.
	n := len(h.w.Mail.Sent())
	h.owner.Do("POST", "/api/billing-periods/"+second+"/statement", h.prop, `{}`).Want(t, 204)
	if len(h.w.Mail.Sent()) != n {
		t.Fatal("mailed twice")
	}
	h.w.Advance(31 * 24 * time.Hour)
	if got := h.bills(t, token).Bills[1]; got.Status != "late" {
		t.Fatalf("%+v", got)
	}
}

func TestSendingALongStayConfirmationAgainStatesTheBillToPayNow(t *testing.T) {
	h, plan := longHotel(t, 1, true)
	o := h.longBook(t, plan, "2026-12-10", "2027-03-10")
	sent := h.w.Mail.Sent()
	token := tokenRe.FindStringSubmatch(sent[len(sent)-1].Text)[1]
	again := func() string {
		h.w.Anon("POST", "/api/manage/"+token+"/resend", "").Want(t, 204)
		all := h.w.Mail.Sent()
		return all[len(all)-1].Text
	}
	// Not paid yet: the first month and the deposit, not the whole stay.
	text := again()
	if !strings.Contains(text, "$1,960.00") || !strings.Contains(text, o.Monthly.Reference) || !strings.Contains(text, "IBAN 123") || !tokenRe.MatchString(text) || strings.Contains(text, "426000") {
		t.Fatalf("%q", text)
	}
	h.bills(t, tokenRe.FindStringSubmatch(text)[1])

	// Another address gets the amount and reference, but no link into the stay.
	h.w.Anon("POST", "/api/public/a1/bookings/"+o.Code+"/email", `{"email":"mai@hotel.com","newEmail":"work@example.com"}`).Want(t, 204)
	all := h.w.Mail.Sent()
	if last := all[len(all)-1]; last.To != "work@example.com" || !strings.Contains(last.Text, "$1,960.00") || !strings.Contains(last.Text, o.Monthly.Reference) || tokenRe.MatchString(last.Text) {
		t.Fatalf("%+v", last)
	}

	h.deskConfirm(t, o.Code, 204)
	if text := again(); !strings.Contains(text, "Nothing to pay now") || !tokenRe.MatchString(text) {
		t.Fatalf("%q", text)
	}
}
