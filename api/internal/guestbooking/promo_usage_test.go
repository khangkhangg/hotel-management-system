package guestbooking_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

func (h *hotel) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, q, args...)
		return err
	}))
}

func withSource(body, source string) string {
	return strings.Replace(body, `"guest"`, `"attribution":{"source":"`+source+`"},"guest"`, 1)
}

func (h *hotel) addCode(t *testing.T, body string) {
	t.Helper()
	h.mgr.Do("POST", "/api/promo-codes", h.prop, body).Want(t, 201)
}

func TestACodeTiedToASellerWorksOnlyForThatSellersLink(t *testing.T) {
	h := newHotel(t, 3)
	ch := uuid.NewString()
	h.exec(t, `insert into sales_channel (id, organization_id, property_id, name, kind) values ($1, $2, $3, 'Sunrise Tours', 'tour_agency')`, ch, h.w.OrgA, h.w.A1)
	h.addCode(t, `{"code":"SUNRISE","kind":"percent","value":10,"active":true,"audience":"seller","channelId":"`+ch+`"}`)
	body := h.booking("hotel", "2026-12-10", "2026-12-12")
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(body, "SUNRISE")).Want(t, 409, "promo_invalid")
	h.w.Anon("POST", "/api/public/a1/bookings", withSource(withPromo(body, "SUNRISE"), "other")).Want(t, 409, "promo_invalid")
	h.w.Anon("POST", "/api/public/a1/bookings", withSource(withPromo(body, "SUNRISE"), "sunrise tours")).Want(t, 201)
	// a seller code needs a seller of this hotel
	h.mgr.Do("POST", "/api/promo-codes", h.prop, `{"code":"NOSELLER","kind":"percent","value":10,"active":true,"audience":"seller"}`).Want(t, 400)
	other := h.w.Member(h.w.OrgB, &h.w.B1, "manager")
	other.Do("POST", "/api/promo-codes", &h.w.B1, `{"code":"STOLEN","kind":"percent","value":10,"active":true,"audience":"seller","channelId":"`+ch+`"}`).Want(t, 400)
}

func TestAUseIsRecordedWithTheDiscountTheSourceAndTheCodeOnTheReservation(t *testing.T) {
	h := newHotel(t, 3)
	h.addCode(t, `{"code":"SPRING10","kind":"percent","value":10,"active":true}`)
	h.w.Anon("POST", "/api/public/a1/bookings", withSource(withPromo(h.booking("hotel", "2026-12-10", "2026-12-12"), "spring10"), "newsletter")).Want(t, 201)
	if got := h.row(t, `select discount::text || ' ' || source || ' ' || code from promo_use`); got != "2000 newsletter SPRING10" {
		t.Fatalf("use: %q", got)
	}
	if got := h.row(t, `select promo_code from reservation`); got != "SPRING10" {
		t.Fatalf("reservation: %q", got)
	}
	// a quote is not a use
	h.w.Anon("POST", "/api/public/a1/quote", withPromo(h.booking("hotel", "2026-12-14", "2026-12-16"), "SPRING10")).Want(t, 200)
	if got := h.row(t, `select count(*)::text from promo_use`); got != "1" {
		t.Fatalf("uses: %s", got)
	}
}

func TestAMonthlyCapAndTheStartAndEndDatesLimitWhenACodeWorks(t *testing.T) {
	h := newHotel(t, 5)
	h.addCode(t, `{"code":"CAPPED","kind":"percent","value":10,"active":true,"monthlyCap":1}`)
	h.addCode(t, `{"code":"LATER","kind":"percent","value":10,"active":true,"startsOn":"2026-12-01"}`)
	h.addCode(t, `{"code":"GONE","kind":"percent","value":10,"active":true,"expiresOn":"2026-11-01"}`)
	body := h.booking("hotel", "2026-12-10", "2026-12-12")
	for _, c := range []string{"LATER", "GONE"} {
		h.w.Anon("POST", "/api/public/a1/bookings", withPromo(body, c)).Want(t, 409, "promo_invalid")
	}
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(body, "CAPPED")).Want(t, 201)
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(h.booking("hotel", "2026-12-14", "2026-12-16"), "CAPPED")).Want(t, 409, "promo_invalid")
	// next month the cap starts again
	h.w.Advance(8 * 24 * time.Hour)
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(h.booking("hotel", "2026-12-14", "2026-12-16"), "CAPPED")).Want(t, 201)
	// status words
	l := h.mgr.Do("GET", "/api/promo-codes", h.prop, "").Want(t, 200).Body
	for _, want := range []string{`"used":2`, `"status":"active"`, `"status":"ended"`} {
		if !strings.Contains(l, want) {
			t.Fatalf("list lacks %s: %s", want, l)
		}
	}
}

func TestACancelledBookingReturnsTheUseOnlyWhenTheCodeSaysSo(t *testing.T) {
	h := newHotel(t, 4)
	h.addCode(t, `{"code":"BACK","kind":"percent","value":10,"active":true,"maxUses":5}`)
	h.addCode(t, `{"code":"KEEP","kind":"percent","value":10,"active":true,"maxUses":5,"returnOnCancel":false}`)
	for i, c := range []string{"BACK", "KEEP"} {
		from, to := "2026-12-1"+string(rune('0'+i*2)), "2026-12-1"+string(rune('1'+i*2))
		h.w.Anon("POST", "/api/public/a1/bookings", withPromo(h.booking("hotel", from, to), c)).Want(t, 201)
	}
	for _, c := range []string{"BACK", "KEEP"} {
		id := h.row(t, `select r.id::text from reservation r where r.promo_code = $1`, c)
		h.mgr.Do("POST", "/api/reservations/"+id+"/cancel", h.prop, "").Want(t, 204)
	}
	if got := h.row(t, `select used::text from promo_code where code = 'BACK'`); got != "0" {
		t.Fatalf("BACK used %s", got)
	}
	if got := h.row(t, `select used::text from promo_code where code = 'KEEP'`); got != "1" {
		t.Fatalf("KEEP used %s", got)
	}
	if got := h.row(t, `select count(*)::text from promo_use where returned_at is not null`); got != "1" {
		t.Fatalf("returned %s", got)
	}
}

func TestACodeForPastGuestsNeedsAnEarlierCompletedStay(t *testing.T) {
	h := newHotel(t, 4)
	h.addCode(t, `{"code":"WELCOMEBACK","kind":"percent","value":10,"active":true,"audience":"past_guests"}`)
	body := h.booking("hotel", "2026-12-10", "2026-12-12")
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(body, "WELCOMEBACK")).Want(t, 409, "promo_invalid")
	h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, 201)
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(h.booking("hotel", "2026-12-14", "2026-12-16"), "WELCOMEBACK")).Want(t, 409, "promo_invalid")
	h.exec(t, `update reservation set status = 'checked_out'`)
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(h.booking("hotel", "2026-12-14", "2026-12-16"), "WELCOMEBACK")).Want(t, 201)
	stranger := strings.ReplaceAll(h.booking("hotel", "2026-12-18", "2026-12-20"), "mai@hotel.com", "new@hotel.com")
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(stranger, "WELCOMEBACK")).Want(t, 409, "promo_invalid")
}

func TestThePromoBoardShowsExtraNightsGainStatusAndIsPrivate(t *testing.T) {
	h := newHotel(t, 3)
	h.addCode(t, `{"code":"SPRING10","kind":"percent","value":10,"active":true}`)
	h.addCode(t, `{"code":"PAUSED","kind":"percent","value":10,"active":false}`)
	h.w.Anon("POST", "/api/public/a1/bookings", withPromo(h.booking("hotel", "2026-12-10", "2026-12-12"), "SPRING10")).Want(t, 201)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("GET", "/api/promo-codes/board", h.prop, "").Want(t, 403)
	// 1 of 3 rooms is the booking itself, so both nights were quiet: 2 extra nights worth 20000, less the 2000 given
	h.mgr.Do("GET", "/api/promo-codes/board", h.prop, "").Want(t, 200, `"code":"SPRING10"`, `"extraNights":2`, `"gain":18000`, `"status":"active"`, `"status":"paused"`, `"pastGuests":0`)
	other := h.w.Member(h.w.OrgB, &h.w.B1, "manager")
	other.Do("GET", "/api/promo-codes/board", &h.w.B1, "").Want(t, 200, `"codes":[]`)
	other.Do("PUT", "/api/promo-codes/"+idOfCode(t, h, "SPRING10"), &h.w.B1, `{"code":"X1X","kind":"percent","value":5,"active":true}`).Want(t, 404)
}

func idOfCode(t *testing.T, h *hotel, code string) string {
	return h.row(t, `select id::text from promo_code where code = $1`, code)
}

func TestThePreviewEstimatesTheEffectBeforeSaving(t *testing.T) {
	h := newHotel(t, 3)
	// Mon to Thu from 7 Dec to 31 Dec: 16 nights x 3 rooms = 48 quiet room nights at 10000
	h.mgr.Do("POST", "/api/promo-codes/preview", h.prop, `{"code":"MIDWEEK10","kind":"percent","value":10,"active":true,"arriveFrom":"2026-12-07","arriveTo":"2026-12-31","weekdays":15}`).
		Want(t, 200, `"extraLikely":6`, `"extraLow":4`, `"extraHigh":7`, `"discountGiven":10000`, `"gain":50000`, `"worstCase":30000`, `"guests":0`)
	h.mgr.Do("POST", "/api/promo-codes/preview", h.prop, `{"code":"x","kind":"percent","value":10}`).Want(t, 400)
}

func TestSendingACodeMailsOnlyPastGuestsWhoAgreedToOffers(t *testing.T) {
	h := newHotel(t, 3)
	h.addCode(t, `{"code":"BACKAGAIN","kind":"percent","value":10,"active":true,"audience":"past_guests"}`)
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("hotel", "2026-12-10", "2026-12-12")).Want(t, 201)
	h.exec(t, `update reservation set status = 'checked_out'`)
	id := idOfCode(t, h, "BACKAGAIN")
	h.mgr.Do("POST", "/api/promo-codes/"+id+"/send", h.prop, "").Want(t, 200, `"sent":0`)
	h.exec(t, `update guest set accepts_offers = true`)
	h.mgr.Do("POST", "/api/promo-codes/"+id+"/send", h.prop, "").Want(t, 200, `"sent":1`)
	got := h.w.Mail.Sent()
	if len(got) == 0 || got[len(got)-1].To != "mai@hotel.com" || !strings.Contains(got[len(got)-1].Text, "BACKAGAIN") {
		t.Fatalf("mail: %+v", got)
	}
	h.w.Member(h.w.OrgA, h.prop, "front_desk").Do("POST", "/api/promo-codes/"+id+"/send", h.prop, "").Want(t, 403)
}
