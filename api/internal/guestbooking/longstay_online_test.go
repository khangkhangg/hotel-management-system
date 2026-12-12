package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/testkit"
)

// longHotel needs longstay.Mount, which newHotel adds. It has one monthly plan at 1,400.00 with a 500.00 deposit and a 60.00 cleaning fee.
// The clock starts on 2026-11-23 and the hotel sells long stays online only when online is true.
func longHotel(t *testing.T, rooms int, online bool) (*hotel, string) {
	t.Helper()
	h := newHotel(t, rooms)
	var made struct{ RatePlanID string }
	r := h.mgr.Do("PUT", "/api/long-stay-plans/new", h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Monthly stay","model":"all_in","monthlyRent":140000,"deposit":50000,"cleaningFee":6000}`, h.rt)).Want(t, 201)
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &made))
	if online {
		h.owner.Do("PUT", "/api/long-stay/rules", h.prop, `{"onlineBooking":true}`).Want(t, 204)
	}
	return h, made.RatePlanID
}

func (h *hotel) long(plan, kind, from, to string) string {
	return strings.Replace(h.booking(kind, from, to), h.rp, plan, 1)
}

type offer struct {
	Total   int64
	Monthly *struct {
		Rent, CleaningFee, Deposit, Today, StayCost int64
		Periods                                     []struct {
			From, To, DueOn string
			Amount          int64
		}
		Reference, PayBy string
	}
	Code, Status, HoldUntil, BankDetails string
}

func (h *hotel) longBook(t *testing.T, plan, from, to string) offer {
	t.Helper()
	var o offer
	r := h.w.Anon("POST", "/api/public/a1/bookings", h.long(plan, "bank_transfer", from, to)).Want(t, 201)
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &o))
	return o
}

func TestALongStayIsSoldOnlineOnlyWhenTheHotelTurnsItOn(t *testing.T) {
	h, plan := longHotel(t, 1, false)
	h.w.Anon("POST", "/api/public/a1/quote", h.long(plan, "hotel", "2026-12-10", "2027-03-10")).Want(t, 404)
	h.w.Anon("POST", "/api/public/a1/bookings", h.long(plan, "bank_transfer", "2026-12-10", "2027-03-10")).Want(t, 404)

	h.owner.Do("PUT", "/api/long-stay/rules", h.prop, `{"onlineBooking":true}`).Want(t, 204)
	info := h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, `"Monthly stay"`, `"monthly":true`, `"longStay":{"minNights":28,"maxNights":365}`).Body
	if strings.Contains(info, "pack") || strings.Contains(info, "Roles") {
		t.Fatalf("settings reach the guest: %s", info)
	}
	h.owner.Do("PUT", "/api/payment-types/bank_transfer", h.prop, `{"enabled":false,"holdHours":24}`).Want(t, 204)
	h.w.Anon("POST", "/api/public/a1/quote", h.long(plan, "hotel", "2026-12-10", "2027-03-10")).Want(t, 404)
}

func TestTheLongStayPriceShowsEveryBillAndHoldsNothing(t *testing.T) {
	h, plan := longHotel(t, 1, true)
	var o offer
	r := h.w.Anon("POST", "/api/public/a1/quote", h.long(plan, "hotel", "2026-12-10", "2027-03-10")).Want(t, 200)
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &o))
	m := o.Monthly
	if m == nil || m.Rent != 140000 || m.CleaningFee != 6000 || m.Deposit != 50000 || m.Today != 196000 || m.StayCost != 426000 || o.Total != 426000 || len(m.Periods) != 3 {
		t.Fatalf("%s", r.Body)
	}
	if m.Periods[1].From != "2027-01-09" || m.Periods[1].Amount != 140000 || m.Reference != "" {
		t.Fatalf("%s", r.Body)
	}
	if got := h.row(t, `select count(*)::text from reservation`); got != "0" {
		t.Fatalf("a quote left %s bookings", got)
	}
	h.w.Anon("POST", "/api/public/a1/quote", h.long(plan, "hotel", "2026-12-10", "2026-12-20")).Want(t, 409, "stay_length")
	// Nightly plans keep their old limits.
	h.w.Anon("POST", "/api/public/a1/quote", h.booking("hotel", "2026-12-01", "2027-02-15")).Want(t, 400)
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("bank_transfer", "2026-12-01", "2027-01-05")).Want(t, 400)
}

func TestALongStayHoldsTheRoomForABankTransfer(t *testing.T) {
	h, plan := longHotel(t, 3, true)
	h.w.Anon("POST", "/api/public/a1/bookings", h.long(plan, "hotel", "2026-12-10", "2027-03-10")).Want(t, 409, "payment_type_off")

	o := h.longBook(t, plan, "2026-12-10", "2027-03-10")
	if o.Status != "pending" || o.BankDetails != "IBAN 123" || o.Monthly.Today != 196000 || !strings.HasPrefix(o.Monthly.Reference, "LS-") || o.HoldUntil != "2026-11-26T12:00:00Z" {
		t.Fatalf("%+v %+v", o, o.Monthly)
	}
	if got := h.row(t, `select p.status || ' ' || p.reference from billing_period p join reservation r on r.id = p.reservation_id where r.code = $1 and p.seq = 1`, o.Code); got != "open "+o.Monthly.Reference {
		t.Fatalf("first bill %s", got)
	}
	sent := h.w.Mail.Sent()
	text := sent[len(sent)-1].Text
	if !strings.Contains(text, o.Monthly.Reference) || !strings.Contains(text, "$1,960.00") || !tokenRe.MatchString(text) {
		t.Fatalf("mail %q", text)
	}

	// Never later than the day before move in, and a move in today waits for the front desk.
	near := h.longBook(t, plan, "2026-11-25", "2027-01-25")
	until, err := time.Parse(time.RFC3339, near.HoldUntil)
	testkit.Must(t, err)
	if !until.Before(time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)) || !until.After(h.w.Now) {
		t.Fatalf("hold %s", near.HoldUntil)
	}
	today := h.longBook(t, plan, "2026-11-23", "2027-01-23")
	if today.HoldUntil != "" || today.Monthly.PayBy == "" {
		t.Fatalf("%+v %+v", today, today.Monthly)
	}

	// An unpaid hold gives the room back and costs nothing.
	h.w.Advance(4 * 24 * time.Hour)
	n, err := guestbooking.ExpireHolds(testkit.Ctx, h.w.Pool, h.w.Now)
	testkit.Must(t, err)
	if n != 2 {
		t.Fatalf("released %d", n)
	}
	// The guest who opens the link after the hold ran out is told so, and can ask the hotel for more time.
	h.w.Anon("GET", "/api/manage/"+tokenRe.FindStringSubmatch(text)[1], "").Want(t, 200, `"holdEnded":true`)
	h.owner.Do("GET", "/api/reservations/"+h.row(t, `select id::text from reservation where code = $1`, o.Code)+"/folio", h.prop, "").Want(t, 200, `"balance":0`)
}

func TestTheDeskTakesTheFirstMonthAndTheDepositFromOneTransfer(t *testing.T) {
	h, plan := longHotel(t, 1, true)
	o := h.longBook(t, plan, "2026-12-10", "2027-03-10")
	h.deskConfirm(t, o.Code, 204)
	if got := h.row(t, `select string_agg(purpose || ' ' || amount, ', ' order by amount desc) from payment`); got != "stay 146000, deposit 50000" {
		t.Fatalf("payments %s", got)
	}
	if got := h.row(t, `select status from reservation where code = $1`, o.Code); got != "confirmed" {
		t.Fatalf("%s", got)
	}
}
