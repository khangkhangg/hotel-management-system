package guestbooking_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

// proofCookie asks the way a guest does who lost the cookie: the code and the booking email.
func (h *hotel) proofCookie(t *testing.T, code string) string {
	t.Helper()
	r := h.w.Anon("POST", "/api/public/a1/bookings/"+code+"/verify", `{"email":"mai@hotel.com"}`).Want(t, 204)
	if len(r.Cookies) == 0 {
		t.Fatal("the proof sets no cookie")
	}
	return r.Cookies[0].Name + "=" + r.Cookies[0].Value
}

// seen is a guest looking at the booking page with the proof of this booking.
func (h *hotel) seen(t *testing.T, path string) testkit.Reply {
	t.Helper()
	code := strings.SplitN(strings.SplitN(path, "/bookings/", 2)[1], "/", 2)[0]
	return h.w.AnonWith("GET", path, "", map[string]string{"Cookie": h.proofCookie(t, code)})
}

func TestTheConfirmationNeedsTheCodeAndAProof(t *testing.T) {
	h := newHotel(t, 3)
	r := h.w.Anon("POST", "/api/public/a1/bookings", withNotes(h.booking("hotel", "2026-12-10", "2026-12-12"), "High floor", "15:30")).Want(t, 201)
	if len(r.Cookies) == 0 {
		t.Fatal("the booking sets no proof cookie")
	}
	cookie := map[string]string{"Cookie": r.Cookies[0].Name + "=" + r.Cookies[0].Value}
	var m made
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &m))
	page, ics := "/api/public/a1/bookings/"+m.Code, "/api/public/a1/bookings/"+m.Code+"/calendar.ics"
	h.w.Anon("GET", page, "").Want(t, 403, `"proof_needed"`)
	h.w.Anon("GET", ics, "").Want(t, 403, `"proof_needed"`)
	h.w.AnonWith("GET", page, "", map[string]string{"Cookie": "bk_" + m.Code + "=nonsense"}).Want(t, 403)
	got := h.w.AnonWith("GET", page, "", cookie).Want(t, 200, `"room":"Deluxe"`, `"from":"2026-12-10"`, `"to":"2026-12-12"`, `"requests":"High floor"`, `"arrivalTime":"15:30"`, `"paymentKind":"hotel"`, `"hotel":`, `"address":`)
	if strings.Contains(got.Body, "IBAN") {
		t.Fatalf("a hotel payment shows bank details: %s", got.Body)
	}
	h.w.AnonWith("GET", ics, "", cookie).Want(t, 200, "BEGIN:VCALENDAR")
	other := h.book(t, "hotel", "2026-12-14", "2026-12-15")
	h.w.AnonWith("GET", "/api/public/a1/bookings/"+other.Code, "", cookie).Want(t, 403)
}

func TestTheEmailOfTheBookingGivesTheProofAgain(t *testing.T) {
	h := newHotel(t, 3)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	verify := "/api/public/a1/bookings/" + m.Code + "/verify"
	h.w.Anon("POST", verify, `{"email":"someone@else.com"}`).Want(t, 404)
	h.w.Anon("POST", "/api/public/a1/bookings/NOSUCH/verify", `{"email":"mai@hotel.com"}`).Want(t, 404)
	h.w.AnonWith("GET", "/api/public/a1/bookings/"+m.Code, "", map[string]string{"Cookie": h.proofCookie(t, m.Code)}).Want(t, 200, `"code":"`+m.Code+`"`)
}

func TestTheCalendarFileHasTheRoomTheAddressAndTheCheckInTime(t *testing.T) {
	h := newHotel(t, 3)
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update property set time_zone = 'Asia/Ho_Chi_Minh', check_in_time = '14:00', check_out_time = '12:00', address = '88 Bach Dang, Da Nang' where id = $1`, h.w.A1)
		return err
	}))
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	ics := h.seen(t, "/api/public/a1/bookings/"+m.Code+"/calendar.ics").Want(t, 200).Body
	for _, want := range []string{"DTSTART:20261210T070000Z", "DTEND:20261212T050000Z", "LOCATION:88 Bach Dang\\, Da Nang", "Deluxe", m.Code} {
		if !strings.Contains(ics, want) {
			t.Fatalf("the calendar file lacks %q: %s", want, ics)
		}
	}
	if !strings.Contains(ics, "SUMMARY:") || strings.Contains(ics, "VALUE=DATE") {
		t.Fatalf("%s", ics)
	}
}

func TestABookingTheDeskMadeHasNoPaymentKindAndStillOpens(t *testing.T) {
	h := newHotel(t, 3)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update reservation set payment_kind = null where code = $1`, m.Code)
		return err
	}))
	h.w.AnonWith("GET", "/api/public/a1/bookings/"+m.Code, "", map[string]string{"Cookie": h.proofCookie(t, m.Code)}).Want(t, 200, `"code":"`+m.Code+`"`)
}
