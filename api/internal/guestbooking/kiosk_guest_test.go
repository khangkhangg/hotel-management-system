package guestbooking_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hotelpms/api/internal/guestbooking"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/testkit"
)

// today books a stay that starts on the test clock's day, so the tablet may take it.
func (h *hotel) today(t *testing.T) made { return h.book(t, "hotel", "2026-11-23", "2026-11-24") }

// readyTablet turns self check-in on and pairs a tablet.
func (h *hotel) readyTablet(t *testing.T) string {
	t.Helper()
	h.kioskOn(t)
	return h.pairTablet(t)
}

func (h *hotel) find(t *testing.T, dev, code, name string) tabReply {
	t.Helper()
	return h.call(t, "POST", "/find", fmt.Sprintf(`{"code":%q,"lastName":%q}`, code, name), dev, "")
}

// guest finds the booking and returns the visit token.
func (h *hotel) guest(t *testing.T, dev string, m made) string {
	t.Helper()
	r := h.find(t, dev, m.Code, "Pham").Want(t, 200, `"state":"ok"`)
	var out struct{ Session string }
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	if out.Session == "" {
		t.Fatal("no session")
	}
	return out.Session
}

func TestWrongCodeAndWrongNameLookTheSame(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	m := h.today(t)
	a := h.find(t, dev, "NOPE-0000", "Pham")
	b := h.find(t, dev, m.Code, "Nobody")
	if a.Status != 404 || a.Status != b.Status || a.Body != b.Body {
		t.Fatalf("a wrong code and a wrong name differ: %d %s / %d %s", a.Status, a.Body, b.Status, b.Body)
	}
	// both counted as a try, so 3 more wrong ones use up the 5
	for i := 0; i < 3; i++ {
		h.find(t, dev, "NOPE-0000", "Pham").Want(t, 404)
	}
	h.find(t, dev, m.Code, "Pham").Want(t, 429, "slow_down")
}

func TestFindStopsAfter5TriesPerDevice(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	m := h.today(t)
	for i := 0; i < 5; i++ {
		h.find(t, dev, "NOPE-0000", "Pham").Want(t, 404)
	}
	h.find(t, dev, m.Code, "Pham").Want(t, 429)
	h.find(t, h.pairTablet(t), m.Code, "Pham").Want(t, 200) // another tablet on the same network is not locked out
}

func TestFindSaysTooEarlyCancelledAndAlreadyIn(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	early := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	r := h.find(t, dev, early.Code, "Pham").Want(t, 200, `"state":"too_early"`, `"session"`)
	for _, leak := range []string{"firstName", "arrival", "roomType", "form"} {
		if strings.Contains(r.Body, leak) {
			t.Fatalf("a booking the tablet cannot take shows %q: %s", leak, r.Body)
		}
	}
	gone := h.today(t)
	desk.Do("POST", "/api/reservations/"+stayID(t, h, gone.Code)+"/cancel", h.prop, `{}`).Want(t, 204)
	h.find(t, dev, gone.Code, "Pham").Want(t, 200, `"state":"cancelled"`)
	in := h.today(t)
	h.sql(t, `update reservation set status = 'checked_in' where code = $1`, in.Code)
	h.find(t, h.pairTablet(t), in.Code, "Pham").Want(t, 200, `"state":"already_in"`)
}

func TestFindMatchesVietnameseNamesWithoutAccents(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	m := h.today(t)
	h.sql(t, `update guest set name = 'Nguyễn Đức Văn'`)
	for _, name := range []string{"nguyen", "NGUYỄN", "van", "Văn", " VAN "} {
		h.find(t, dev, m.Code, name).Want(t, 200, `"state":"ok"`)
		h.w.Advance(11 * time.Minute) // the try limit counts 10 minutes
	}
	h.find(t, dev, m.Code, "duc").Want(t, 404)
	h.w.Advance(11 * time.Minute)
	h.find(t, dev, strings.ToLower(m.Code[:2])+" "+m.Code[2:], "van").Want(t, 200) // the code ignores case and spaces
}

func TestVisitShowsNoPrivateFields(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	m := h.today(t)
	ses := h.guest(t, dev, m)
	tok := h.link(t, m.Code, "mai@hotel.com")
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", reg("")).Want(t, 200)
	bodies := []string{h.call(t, "GET", "/visit", "", dev, ses).Want(t, 200, `"firstName":"Mai"`, `"firstName":"Anna"`).Body, h.find(t, dev, m.Code, "Pham").Want(t, 200).Body}
	for _, b := range bodies {
		for _, secret := range []string{"mai@hotel.com", "+84 90 111 2222", "C01X00T47", "1990-04-02", "Meyer", "Pham"} {
			if strings.Contains(b, secret) {
				t.Fatalf("the tablet got %q: %s", secret, b)
			}
		}
	}
}

func TestASessionDoesNotWorkOnAnotherTablet(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	other := h.pairTablet(t)
	h.call(t, "GET", "/visit", "", other, ses).Want(t, 401, "session_over")
	h.call(t, "GET", "/visit", "", dev, "").Want(t, 401, "session_over")
	h.call(t, "GET", "/visit", "", dev, ses).Want(t, 200)
}

func TestASessionEndsAfter15QuietMinutes(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	h.w.Advance(14 * time.Minute)
	h.call(t, "GET", "/visit", "", dev, ses).Want(t, 200) // a request keeps it alive
	h.w.Advance(14 * time.Minute)
	h.call(t, "GET", "/visit", "", dev, ses).Want(t, 200)
	h.w.Advance(16 * time.Minute)
	h.call(t, "GET", "/visit", "", dev, ses).Want(t, 401, "session_over")
}

func TestANewFindAndEndCloseTheOldSession(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	m := h.today(t)
	first := h.guest(t, dev, m)
	second := h.guest(t, dev, m)
	h.call(t, "GET", "/visit", "", dev, first).Want(t, 401)
	h.call(t, "POST", "/end", "", dev, second).Want(t, 204)
	h.call(t, "GET", "/visit", "", dev, second).Want(t, 401)
}

func TestTurningKioskOffEndsSessions(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	h.owner.Do("PUT", "/api/kiosk/settings", h.prop, `{"enabled":false}`).Want(t, 200)
	h.call(t, "GET", "/visit", "", dev, ses).Want(t, 403, "off")
	h.find(t, dev, "X", "Y").Want(t, 403, "off")
	h.kioskOn(t)
	h.call(t, "GET", "/visit", "", dev, ses).Want(t, 401, "session_over")
}

func (h *hotel) people(t *testing.T) string {
	return h.row(t, `select count(*)::text from stay_registration`)
}

func TestATabletGuestIsSavedLikeAnOnlineOne(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	m := h.today(t)
	ses := h.guest(t, dev, m)
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 200, `"firstName":"Anna"`)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	desk.Do("GET", "/api/reservations/"+stayID(t, h, m.Code)+"/registration", h.prop, "").Want(t, 200, `"fullName":"Anna Meyer"`, `"status":"received"`)
	h.call(t, "PUT", "/people", reg(`,"id":"00000000-0000-0000-0000-000000000001"`), dev, ses).Want(t, 400)
	h.call(t, "PUT", "/people", `{"fullName":"X"}`, dev, ses).Want(t, 400)
}

func TestAVerifiedGuestIsNotChanged(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	m := h.today(t)
	ses := h.guest(t, dev, m)
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 200)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := h.row(t, `select id::text from stay_registration`)
	desk.Do("PUT", "/api/reservations/"+stayID(t, h, m.Code)+"/registration", h.prop, reg(`,"id":"`+id+`"`)).Want(t, 200)
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 409, "already_verified")
}

func png(n int) string {
	b := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, n)...)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
}

func TestSigningNeedsEveryAdult(t *testing.T) {
	h := newHotel(t, 1) // the booking has 2 adults
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	sign := fmt.Sprintf(`{"signature":%q,"locale":"en"}`, png(100))
	h.call(t, "POST", "/sign", sign, dev, ses).Want(t, 409, "guests_missing")
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 200)
	h.call(t, "POST", "/sign", sign, dev, ses).Want(t, 409, "guests_missing")
	h.call(t, "PUT", "/people", second(""), dev, ses).Want(t, 200)
	h.call(t, "POST", "/sign", sign, dev, ses).Want(t, 204)
}

func TestAnEmptyOrHugeSignatureIsRefused(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 200)
	h.call(t, "PUT", "/people", second(""), dev, ses).Want(t, 200)
	for _, bad := range []string{"", "data:image/png;base64,", png(300 * 1024), "data:image/jpeg;base64,/9j/4AAQ", "data:image/png;base64,AAAA"} {
		h.call(t, "POST", "/sign", fmt.Sprintf(`{"signature":%q,"locale":"en"}`, bad), dev, ses).Want(t, 400)
	}
	if h.row(t, `select count(*)::text from stay_signature`) != "0" {
		t.Fatal("a bad signature was stored")
	}
}

func TestTheSignatureKeepsTheRulesAndLanguage(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 200)
	h.call(t, "PUT", "/people", second(""), dev, ses).Want(t, 200)
	h.call(t, "POST", "/sign", fmt.Sprintf(`{"signature":%q,"locale":"ar"}`, png(50)), dev, ses).Want(t, 204)
	h.owner.Do("PUT", "/api/kiosk/settings", h.prop, `{"enabled":true,"rules":"Changed later."}`).Want(t, 200)
	if got := h.row(t, `select rules || '/' || locale from stay_signature`); got != "No smoking./ar" {
		t.Fatalf("signature record %q", got)
	}
}

// ready registers both adults and signs.
func (h *hotel) ready(t *testing.T, dev, ses string) {
	t.Helper()
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 200)
	h.call(t, "PUT", "/people", second(""), dev, ses).Want(t, 200)
	h.call(t, "POST", "/sign", fmt.Sprintf(`{"signature":%q,"locale":"en"}`, png(50)), dev, ses).Want(t, 204)
}

func TestFinishDoesNotCheckTheGuestIn(t *testing.T) {
	h := newHotel(t, 1)
	h.w.Member(h.w.OrgA, h.prop, "front_desk")
	dev := h.readyTablet(t)
	m := h.today(t)
	ses := h.guest(t, dev, m)
	h.call(t, "POST", "/finish", `{"paper":false}`, dev, ses).Want(t, 409, "guests_missing")
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 200)
	h.call(t, "PUT", "/people", second(""), dev, ses).Want(t, 200)
	h.call(t, "POST", "/finish", `{"paper":false}`, dev, ses).Want(t, 400, "missing_field") // not signed
	h.call(t, "POST", "/sign", fmt.Sprintf(`{"signature":%q,"locale":"en"}`, png(50)), dev, ses).Want(t, 204)
	h.call(t, "POST", "/finish", `{"paper":false}`, dev, ses).Want(t, 200, `"keyText":"At the desk"`, `"wifiPassword":"s3cret-pw"`, `"breakfast":"07:00 to 10:00"`, `"firstName":"Mai"`)
	if got := h.row(t, `select status from reservation where code = $1`, m.Code); got != "confirmed" {
		t.Fatalf("the tablet changed the stay to %s", got)
	}
	if h.row(t, `select count(*)::text from audit_log where action = 'kiosk.finished'`) != "1" {
		t.Fatal("no audit entry")
	}
	if h.row(t, `select count(*)::text from notification where title like '%tablet%'`) != "1" {
		t.Fatal("the desk was not told")
	}
	if h.row(t, `select state from kiosk_visit`) != "waiting" {
		t.Fatal("the visit is not waiting for the desk")
	}
}

func TestFinishOnPaperNeedsNoSignature(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	h.call(t, "PUT", "/people", reg(""), dev, ses).Want(t, 200)
	h.call(t, "PUT", "/people", second(""), dev, ses).Want(t, 200)
	h.call(t, "POST", "/finish", `{"paper":true}`, dev, ses).Want(t, 200)
}

func TestRoomIsHiddenUntilItIsClean(t *testing.T) {
	h := newHotel(t, 2)
	dev := h.readyTablet(t)
	m := h.today(t)
	ses := h.guest(t, dev, m)
	h.ready(t, dev, ses)
	h.call(t, "POST", "/finish", `{"paper":false}`, dev, ses).Want(t, 200, `"room":null`)
	h.sql(t, `update reservation_room set room_id = (select id from room where number = '101')`)
	h.sql(t, `update room set status = 'dirty'`)
	h.call(t, "POST", "/finish", `{"paper":false}`, dev, ses).Want(t, 200, `"room":null`)
	h.sql(t, `update room set status = 'clean'`)
	h.call(t, "POST", "/finish", `{"paper":false}`, dev, ses).Want(t, 200, `"room":"101"`)
}

func TestNothingDueIsNull(t *testing.T) {
	h := newHotel(t, 2)
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	h.call(t, "GET", "/visit", "", dev, ses).Want(t, 200, `"due":{"amount":`)
	paid := h.paidCard(t, "2026-11-23", "2026-11-24")
	dev2 := h.pairTablet(t)
	h.call(t, "GET", "/visit", "", dev2, h.guest(t, dev2, paid)).Want(t, 200, `"due":null`)
}

func TestHelpTellsTheDeskOnce(t *testing.T) {
	h := newHotel(t, 1)
	h.w.Member(h.w.OrgA, h.prop, "front_desk")
	dev := h.readyTablet(t)
	for i := 0; i < 5; i++ {
		h.call(t, "POST", "/help", "", dev, "").Want(t, 204)
	}
	if n := h.row(t, `select count(*)::text from notification where title like '%help%'`); n != "1" {
		t.Fatalf("%s notifications for the desk", n)
	}
	h.call(t, "POST", "/help", "", "", "").Want(t, 401, "unpaired")
}

func TestOldVisitsAreSwept(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	h.guest(t, dev, h.today(t))
	testkit.Must(t, guestbooking.DropVisits(testkit.Ctx, h.w.Pool, h.w.Now.Add(2*time.Hour)))
	if h.row(t, `select count(*)::text from kiosk_visit`) != "1" {
		t.Fatal("a young visit was swept")
	}
	testkit.Must(t, guestbooking.DropVisits(testkit.Ctx, h.w.Pool, h.w.Now.Add(25*time.Hour)))
	if h.row(t, `select count(*)::text from kiosk_visit`) != "0" {
		t.Fatal("an old visit stayed")
	}
}
