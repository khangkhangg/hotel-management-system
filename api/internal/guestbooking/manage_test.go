package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/testkit"
)

var tokenRe = regexp.MustCompile(`token=([A-Za-z0-9._-]+)`)

// link asks for the manage link and returns its token, read from the email the guest got.
func (h *hotel) link(t *testing.T, code, email string) string {
	t.Helper()
	before := len(h.w.Mail.Sent())
	h.w.Anon("POST", "/api/public/a1/manage-link", fmt.Sprintf(`{"code":%q,"email":%q}`, code, email)).Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) == before {
		return ""
	}
	m := tokenRe.FindStringSubmatch(sent[len(sent)-1].Text)
	if m == nil {
		t.Fatalf("no link in %q", sent[len(sent)-1].Text)
	}
	return m[1]
}

// paidCard books by card and has the webhook confirm it.
func (h *hotel) paidCard(t *testing.T, from, to string) made {
	t.Helper()
	m := h.book(t, "card", from, to)
	h.hook(t, "evt_"+m.Code, "paid", m.Code, m.Total).Want(t, 204)
	return m
}

type view struct {
	Room, Email, Source string
	Guest               string
	Adults, Children    int
	Code                string
	Status              string
	Cancellable         bool
	Paid                int64
	Total               int64
	Due                 int64
	Refund              int64
	Penalty             int64
}

func (h *hotel) view(t *testing.T, token string, status int) view {
	t.Helper()
	var v view
	r := h.w.Anon("GET", "/api/manage/"+token, "").Want(t, status)
	if status == 200 {
		testkit.Must(t, json.Unmarshal([]byte(r.Body), &v))
	}
	return v
}

func TestTheLinkIsOnlyEmailedToTheGuestWhoseBookingItIs(t *testing.T) {
	h := newHotel(t, 2)
	m := h.paidCard(t, "2026-12-10", "2026-12-12")
	n := len(h.w.Mail.Sent())
	if h.link(t, m.Code, "someone@else.com") != "" || len(h.w.Mail.Sent()) != n {
		t.Fatal("a stranger got a link")
	}
	h.w.Anon("POST", "/api/public/a1/manage-link", `{"code":"NOSUCH","email":"mai@hotel.com"}`).Want(t, 204) // no hint whether a code exists
	if h.link(t, m.Code, "MAI@hotel.com ") == "" {
		t.Fatal("the guest got no link")
	}
}

func TestTheLinkShowsTheBookingAndWhatCancellingWouldGive(t *testing.T) {
	h := newHotel(t, 1)
	m := h.paidCard(t, "2026-12-10", "2026-12-12")
	token := h.link(t, m.Code, "mai@hotel.com")
	v := h.view(t, token, 200)
	if v.Code != m.Code || v.Status != "confirmed" || !v.Cancellable || v.Paid != m.Total || v.Refund != m.Total || v.Penalty != 0 {
		t.Fatalf("%+v", v)
	}
	if v.Guest == "" || v.Adults < 1 {
		t.Fatalf("the page names no guest or party size: %+v", v)
	}
	// Looking is not cancelling.
	if got := h.row(t, `select status from reservation where code = $1`, m.Code); got != "confirmed" {
		t.Fatalf("%s", got)
	}
	h.view(t, "not-a-token", 404)
	h.view(t, h.w.OrgA.String()+".wrongsecret", 404)
	h.w.Advance(2 * time.Hour)
	h.view(t, token, 404)
}

// The page says what the stay costs, what is paid and what is still to pay.
func TestTheLinkShowsWhatIsStillToPay(t *testing.T) {
	h := newHotel(t, 2)
	paid := h.paidCard(t, "2026-12-10", "2026-12-12")
	v := h.view(t, h.link(t, paid.Code, "mai@hotel.com"), 200)
	if v.Total != paid.Total || v.Paid != paid.Total || v.Due != 0 {
		t.Fatalf("paid by card: %+v", v)
	}
	m := h.book(t, "hotel", "2026-12-14", "2026-12-15")
	v = h.view(t, h.link(t, m.Code, "mai@hotel.com"), 200)
	if v.Total != m.Total || v.Paid != 0 || v.Due != m.Total {
		t.Fatalf("pay at the hotel: %+v", v)
	}
}

func TestCancellingInsideThePolicyRefundsTheCardThroughTheProvider(t *testing.T) {
	h := newHotel(t, 1)
	m := h.paidCard(t, "2026-12-10", "2026-12-12")
	token := h.link(t, m.Code, "mai@hotel.com")
	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 200, `"refund":20000`)
	if got := h.row(t, `select status from reservation where code = $1`, m.Code); got != "cancelled" {
		t.Fatalf("%s", got)
	}
	// the page still names the whole party once the rooms are released
	if v := h.view(t, token, 200); v.Adults < 1 {
		t.Fatalf("a cancelled booking lost its party size: %+v", v)
	}
	if got := h.row(t, `select coalesce(sum(sold),0)::text from inventory`); got != "0" {
		t.Fatalf("sold %s", got)
	}
	if len(h.fake.Refunds) != 1 || !strings.HasPrefix(h.fake.Refunds[0], "pi_1:20000:") {
		t.Fatalf("%v", h.fake.Refunds)
	}
	if got := h.row(t, `select status from refund limit 1`); got != "done" {
		t.Fatalf("refund %s", got)
	}
	if got := h.row(t, `select status from payment limit 1`); got != "refunded" {
		t.Fatalf("payment %s", got)
	}
	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 409, "cannot_cancel")
	if len(h.fake.Refunds) != 1 {
		t.Fatal("refunded twice")
	}
}

func TestACancellationInsideTheDeadlineKeepsThePenaltyAndRefundsTheRest(t *testing.T) {
	h := newHotel(t, 1)
	h.row(t, `update rate_plan set free_cancel_until_days = 2, late_cancel_penalty = 'first_night' returning id::text`)
	m := h.paidCard(t, "2026-11-24", "2026-11-26") // tomorrow: past the free deadline
	token := h.link(t, m.Code, "mai@hotel.com")
	v := h.view(t, token, 200)
	if v.Refund != m.Total-10000 || v.Penalty != 0 {
		t.Fatalf("%+v", v)
	}
	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 200, fmt.Sprintf(`"refund":%d`, m.Total-10000))
}

func TestARefundTheProviderRefusesStaysWaitingForStaff(t *testing.T) {
	h := newHotel(t, 1)
	m := h.paidCard(t, "2026-12-10", "2026-12-12")
	token := h.link(t, m.Code, "mai@hotel.com")
	h.fake.FailRefunds = true
	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 200, `"refundPending":true`)
	if got := h.row(t, `select status from reservation where code = $1`, m.Code); got != "cancelled" {
		t.Fatalf("%s", got)
	}
	if got := h.row(t, `select status from refund limit 1`); got != "pending" {
		t.Fatalf("refund %s", got)
	}
}

func TestAPayAtTheHotelBookingCancelsWithNothingToRefund(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	token := h.link(t, m.Code, "mai@hotel.com")
	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 200, `"refund":0`)
	if len(h.fake.Refunds) != 0 {
		t.Fatal("refunded money that was never taken")
	}
}

func TestAGuestWhoPaidAtTheDeskCancelsAndStaffGetAPendingRefund(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	token := h.link(t, m.Code, "mai@hotel.com")
	h.exec(t, `insert into payment (id, organization_id, folio_id, method, amount, created_at)
		select gen_random_uuid(), organization_id, id, 'bank_transfer', 700000, $2 from folio where reservation_id = (select id from reservation where code = $1)`, m.Code, h.w.Now)
	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 200, `"refundPending":true`)
	if got := h.row(t, `select r.amount::text from refund r where r.status = 'pending'`); got != "700000" {
		t.Fatalf("pending refund %s", got)
	}
	if len(h.fake.Refunds) != 0 {
		t.Fatal("money that is not on a card went through the provider")
	}
}

func TestTheGuestCanHaveTheConfirmationSentAgain(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	token := h.link(t, m.Code, "mai@hotel.com")
	n := len(h.w.Mail.Sent())
	h.w.Anon("POST", "/api/manage/"+token+"/resend", "").Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != n+1 || !strings.Contains(sent[n].Text, m.Code) {
		t.Fatalf("%+v", sent)
	}
}

func TestTheLinkShowsTheRoomAndOnlyAMaskedEmail(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	v := h.view(t, h.link(t, m.Code, "mai@hotel.com"), 200)
	if v.Room != "Deluxe" || v.Email != "m**@hotel.com" || v.Source != "website" {
		t.Fatalf("%+v", v)
	}
}

func TestABookingFromAnotherSiteCannotBeCancelledHere(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	h.row(t, `update reservation set source_channel = 'booking_com' where code = $1 returning id::text`, m.Code)
	v := h.view(t, h.link(t, m.Code, "mai@hotel.com"), 200)
	if v.Cancellable || v.Source != "booking_com" {
		t.Fatalf("%+v", v)
	}
	token := h.link(t, m.Code, "mai@hotel.com")
	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 409, "cannot_cancel")
	if after := h.view(t, token, 200); after.Status == "cancelled" {
		t.Fatalf("the booking was cancelled anyway: %+v", after)
	}
}

func TestTheConfirmationCanGoToAnotherEmailWhenTheCodeAndEmailMatch(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	n := len(h.w.Mail.Sent())
	body := func(email string) string {
		return fmt.Sprintf(`{"email":%q,"newEmail":"lan@example.com"}`, email)
	}
	h.w.Anon("POST", "/api/public/a1/bookings/"+m.Code+"/email", body("other@hotel.com")).Want(t, 204)
	if len(h.w.Mail.Sent()) != n {
		t.Fatal("a stranger could send mail")
	}
	h.w.Anon("POST", "/api/public/a1/bookings/"+m.Code+"/email", body("mai@hotel.com")).Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != n+1 || sent[n].To != "lan@example.com" || !strings.Contains(sent[n].Text, m.Code) {
		t.Fatalf("%+v", sent)
	}
}

func TestTheGuestCanAddAnExtraFromTheLinkAndOwesMore(t *testing.T) {
	h := newHotel(t, 2)
	pick := idOf(t, h.owner.Do("POST", "/api/extras", h.prop, `{"name":"Airport pickup","kind":"service","unit":"each","price":2500}`).Want(t, 201))
	off := idOf(t, h.owner.Do("POST", "/api/extras", h.prop, `{"name":"Tour","kind":"tour","unit":"each","price":9000}`).Want(t, 201))
	h.owner.Do("PATCH", "/api/extras/"+off, h.prop, `{"active":false}`).Want(t, 200)
	m := h.book(t, "hotel", "2026-12-14", "2026-12-15")
	token := h.link(t, m.Code, "mai@hotel.com")
	before := h.view(t, token, 200)

	h.w.Anon("POST", "/api/manage/"+token+"/extras", fmt.Sprintf(`{"id":%q,"quantity":2}`, pick)).Want(t, 201)
	after := h.view(t, token, 200)
	if after.Total != before.Total+5000 || after.Due != before.Due+5000 {
		t.Fatalf("two pickups should add 5000: before %+v after %+v", before, after)
	}
	h.w.Anon("POST", "/api/manage/"+token+"/extras", fmt.Sprintf(`{"id":%q,"quantity":1}`, off)).Want(t, 400)
	h.w.Anon("POST", "/api/manage/"+token+"/extras", fmt.Sprintf(`{"id":%q,"quantity":0}`, pick)).Want(t, 400)
	h.w.Anon("POST", "/api/manage/"+token+"/extras", fmt.Sprintf(`{"id":%q,"quantity":11}`, pick)).Want(t, 400)

	h.w.Anon("POST", "/api/manage/"+token+"/cancel", "").Want(t, 200)
	h.w.Anon("POST", "/api/manage/"+token+"/extras", fmt.Sprintf(`{"id":%q,"quantity":1}`, pick)).Want(t, 409)
	h.w.Anon("POST", "/api/manage/not-a-token/extras", `{}`).Want(t, 404)
}
