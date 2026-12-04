package guestbooking_test

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// never5xx sends each odd request a guest, a bot or a bad link could make and fails on any server error.
func never5xx(t *testing.T, h *hotel, cases map[string][3]string) {
	t.Helper()
	for name, c := range cases {
		r := h.w.Anon(c[0], c[1], c[2])
		if r.Status >= 500 {
			t.Errorf("%s: %s %s gave %d %s", name, c[0], c[1], r.Status, r.Body)
		}
	}
}

func TestOddRequestsOnTheBookingSiteNeverCrash(t *testing.T) {
	h := newHotel(t, 1)
	rt := func(from, to, extra string) string {
		return fmt.Sprintf(`{"guest":{"name":"Mai Pham","email":"mai@hotel.com","phone":"+84 90 111 2222","locale":"en"},"paymentKind":"hotel","rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":%q,"to":%q,"adults":2,"children":0}]%s}`, h.rt, h.rp, from, to, extra)
	}
	bad := func(s string) string { return strings.Replace(rt("2026-12-10", "2026-12-12", ""), h.rt, s, 1) }
	cases := map[string][3]string{
		"empty body":          {"POST", "/api/public/a1/bookings", ""},
		"not json":            {"POST", "/api/public/a1/bookings", "{{{"},
		"json array":          {"POST", "/api/public/a1/bookings", "[]"},
		"null":                {"POST", "/api/public/a1/bookings", "null"},
		"no rooms":            {"POST", "/api/public/a1/bookings", `{"guest":{"name":"M","email":"m@x.com"},"paymentKind":"hotel","rooms":[]}`},
		"same day":            {"POST", "/api/public/a1/bookings", rt("2026-12-10", "2026-12-10", "")},
		"reversed":            {"POST", "/api/public/a1/bookings", rt("2026-12-12", "2026-12-10", "")},
		"past dates":          {"POST", "/api/public/a1/bookings", rt("2020-01-01", "2020-01-03", "")},
		"far future":          {"POST", "/api/public/a1/bookings", rt("2099-01-01", "2099-01-03", "")},
		"year zero":           {"POST", "/api/public/a1/bookings", rt("0000-01-01", "0000-01-03", "")},
		"bad date text":       {"POST", "/api/public/a1/bookings", rt("tomorrow", "next week", "")},
		"90 nights":           {"POST", "/api/public/a1/bookings", rt("2026-12-01", "2027-03-01", "")},
		"unknown room type":   {"POST", "/api/public/a1/bookings", bad("00000000-0000-0000-0000-000000000000")},
		"room type not uuid":  {"POST", "/api/public/a1/bookings", bad("abc")},
		"unknown pay kind":    {"POST", "/api/public/a1/bookings", strings.Replace(rt("2026-12-10", "2026-12-12", ""), `"hotel"`, `"bitcoin"`, 1)},
		"huge promo":          {"POST", "/api/public/a1/bookings", rt("2026-12-10", "2026-12-12", `,"promoCode":"`+strings.Repeat("x", 5000)+`"`)},
		"wrong promo":         {"POST", "/api/public/a1/bookings", rt("2026-12-10", "2026-12-12", `,"promoCode":"NOPE"`)},
		"promo with nul":      {"POST", "/api/public/a1/bookings", rt("2026-12-10", "2026-12-12", `,"promoCode":"A\u0000B"`)},
		"negative adults":     {"POST", "/api/public/a1/bookings", strings.Replace(rt("2026-12-10", "2026-12-12", ""), `"adults":2`, `"adults":-1`, 1)},
		"zero adults":         {"POST", "/api/public/a1/bookings", strings.Replace(rt("2026-12-10", "2026-12-12", ""), `"adults":2`, `"adults":0`, 1)},
		"huge adults":         {"POST", "/api/public/a1/bookings", strings.Replace(rt("2026-12-10", "2026-12-12", ""), `"adults":2`, `"adults":99999999999`, 1)},
		"locale ar":           {"POST", "/api/public/a1/bookings", strings.Replace(rt("2026-12-10", "2026-12-12", ""), `"locale":"en"`, `"locale":"ar"`, 1)},
		"locale junk":         {"POST", "/api/public/a1/bookings", strings.Replace(rt("2026-12-10", "2026-12-12", ""), `"locale":"en"`, `"locale":"../../x"`, 1)},
		"emoji name":          {"POST", "/api/public/a1/bookings", strings.Replace(rt("2026-12-10", "2026-12-12", ""), `Mai Pham`, "Mai \U0001F600 ‮ Pham", 1)},
		"nul in name":         {"POST", "/api/public/a1/bookings", strings.Replace(rt("2026-12-10", "2026-12-12", ""), `Mai Pham`, `Mai\u0000Pham`, 1)},
		"slug unknown quote":  {"POST", "/api/public/zzz/quote", rt("2026-12-10", "2026-12-12", "")},
		"slug long":           {"GET", "/api/public/" + strings.Repeat("a", 4000), ""},
		"quote empty":         {"POST", "/api/public/a1/quote", ""},
		"quote 90 nights":     {"POST", "/api/public/a1/quote", rt("2026-12-01", "2027-03-01", "")},
		"quote reversed":      {"POST", "/api/public/a1/quote", rt("2026-12-12", "2026-12-10", "")},
		"availability empty":  {"POST", "/api/public/a1/availability", ""},
		"availability junk":   {"POST", "/api/public/a1/availability", `{"from":"x","to":"y","adults":-3}`},
		"availability past":   {"POST", "/api/public/a1/availability", `{"from":"2001-01-01","to":"2001-01-02","adults":2,"children":0}`},
		"status junk code":    {"GET", "/api/public/a1/bookings/%00", ""},
		"status long code":    {"GET", "/api/public/a1/bookings/" + strings.Repeat("Z", 3000), ""},
		"verify empty":        {"POST", "/api/public/a1/bookings/NOPE/verify", ""},
		"verify junk":         {"POST", "/api/public/a1/bookings/NOPE/verify", `{"email":1}`},
		"retry card unknown":  {"POST", "/api/public/a1/bookings/NOPE/retry-card", ""},
		"ics unknown":         {"GET", "/api/public/a1/bookings/NOPE/calendar.ics", ""},
		"photo not uuid":      {"GET", "/api/public/a1/photos/xyz", ""},
		"photo unknown":       {"GET", "/api/public/a1/photos/00000000-0000-0000-0000-000000000000", ""},
		"manage-link empty":   {"POST", "/api/public/a1/manage-link", ""},
		"manage-link junk":    {"POST", "/api/public/a1/manage-link", `{"code":[],"email":{}}`},
		"email to other junk": {"POST", "/api/public/a1/bookings/NOPE/email", `{"email":""}`},
		"public wrong verb":   {"DELETE", "/api/public/a1", ""},
		"book page verb":      {"PUT", "/api/public/a1/bookings", "{}"},
	}
	never5xx(t, h, cases)
}

func TestOddRequestsOnTheManagePageNeverCrash(t *testing.T) {
	h := newOrderGuest(t, true, "")
	tok := h.token
	m := "/api/manage/"
	cases := map[string][3]string{}
	for _, tk := range []string{"x", "NOPE", strings.Repeat("a", 5000), "%00", "..", "a b"} {
		for _, p := range []string{"", "/meals", "/review", "/stay", "/bills", "/messages", "/registration", "/extras", "/cancel", "/resend", "/notice", "/requests", "/change-request"} {
			for _, v := range []string{"GET", "POST"} {
				cases[v+" "+tk[:min(len(tk), 6)]+p] = [3]string{v, m + tk + p, "{}"}
			}
		}
	}
	for name, c := range map[string][3]string{
		"meal empty body":      {"POST", m + tok + "/meals", ""},
		"meal junk":            {"POST", m + tok + "/meals", `{"packageId":"x"}`},
		"meal nil ids":         {"POST", m + tok + "/meals", `{"packageId":null,"date":null,"quantity":0,"dishIds":null,"key":""}`},
		"meal zero uuid":       {"POST", m + tok + "/meals", `{"packageId":"00000000-0000-0000-0000-000000000000","date":"2026-12-05","quantity":1,"dishIds":[],"key":"k"}`},
		"meal bad date":        {"POST", m + tok + "/meals", `{"packageId":"` + h.set + `","date":"05/12","quantity":1,"dishIds":[],"key":"k"}`},
		"meal huge qty":        {"POST", m + tok + "/meals", `{"packageId":"` + h.set + `","date":"2026-12-05","quantity":99999999999999,"dishIds":[],"key":"k"}`},
		"meal long key":        {"POST", m + tok + "/meals", `{"packageId":"` + h.set + `","date":"2026-12-05","quantity":1,"dishIds":[],"key":"` + strings.Repeat("k", 500) + `"}`},
		"meal year zero":       {"POST", m + tok + "/meals", `{"packageId":"` + h.set + `","date":"0000-01-01","quantity":1,"dishIds":[],"key":"y0"}`},
		"change dates year 0":  {"POST", m + tok + "/change-request", `{"from":"0000-01-01","to":"0000-01-03","note":"x"}`},
		"notice year zero":     {"POST", m + tok + "/notice", `{"moveOut":"0000-01-01","preview":false}`},
		"request year zero":    {"POST", m + tok + "/requests", `{"service":"spa","date":"0000-01-01","time":"10:00","people":1}`},
		"registration year 0":  {"PUT", m + tok + "/registration", `{"people":[{"fullName":"A","dateOfBirth":"0000-01-01","sex":"male","nationality":"DE","documentType":"passport","documentNumber":"X1"}]}`},
		"meal past date":       {"POST", m + tok + "/meals", `{"packageId":"` + h.set + `","date":"2020-12-05","quantity":1,"dishIds":[],"key":"p"}`},
		"meal after the stay":  {"POST", m + tok + "/meals", `{"packageId":"` + h.set + `","date":"2027-12-05","quantity":1,"dishIds":[],"key":"q"}`},
		"meal many dishes":     {"POST", m + tok + "/meals", `{"packageId":"` + h.set + `","date":"2026-12-05","quantity":1,"dishIds":["` + strings.Repeat(`00000000-0000-0000-0000-000000000000","`, 500) + `00000000-0000-0000-0000-000000000000"],"key":"r"}`},
		"meal cancel unknown":  {"POST", m + tok + "/meals/00000000-0000-0000-0000-000000000000/cancel", ""},
		"meal cancel not uuid": {"POST", m + tok + "/meals/xyz/cancel", ""},
		"extra empty":          {"POST", m + tok + "/extras", ""},
		"extra unknown":        {"POST", m + tok + "/extras", `{"serviceId":"00000000-0000-0000-0000-000000000000","quantity":1}`},
		"extra huge qty":       {"POST", m + tok + "/extras", `{"quantity":999999999999}`},
		"extra negative":       {"POST", m + tok + "/extras", `{"quantity":-4}`},
		"review empty":         {"POST", m + tok + "/review", ""},
		"review rating 99":     {"POST", m + tok + "/review", `{"rating":99,"comment":"x"}`},
		"review rating 0":      {"POST", m + tok + "/review", `{"rating":0,"comment":""}`},
		"review huge comment":  {"POST", m + tok + "/review", `{"rating":5,"comment":"` + strings.Repeat("é", 20000) + `"}`},
		"review nul":           {"POST", m + tok + "/review", `{"rating":5,"comment":"a\u0000b"}`},
		"message empty":        {"POST", m + tok + "/messages", `{"text":""}`},
		"message huge":         {"POST", m + tok + "/messages", `{"text":"` + strings.Repeat("x", 100000) + `"}`},
		"message nul":          {"POST", m + tok + "/messages", `{"text":"a\u0000b"}`},
		"change dates empty":   {"POST", m + tok + "/change-request", ""},
		"change dates junk":    {"POST", m + tok + "/change-request", `{"from":"x","to":"y","note":null}`},
		"change dates past":    {"POST", m + tok + "/change-request", `{"from":"2001-01-01","to":"2001-01-03","note":"x"}`},
		"change dates reverse": {"POST", m + tok + "/change-request", `{"from":"2026-12-09","to":"2026-12-07","note":"x"}`},
		"request empty":        {"POST", m + tok + "/requests", ""},
		"request junk":         {"POST", m + tok + "/requests", `{"service":"x","date":"y","time":"z","people":-1}`},
		"request huge":         {"POST", m + tok + "/requests", `{"service":"spa","date":"2026-12-06","time":"10:00","people":999999,"note":"` + strings.Repeat("n", 50000) + `"}`},
		"request bad time":     {"POST", m + tok + "/requests", `{"service":"spa","date":"2026-12-06","time":"25:99","people":1}`},
		"registration empty":   {"PUT", m + tok + "/registration", ""},
		"registration junk":    {"PUT", m + tok + "/registration", `{"people":"x"}`},
		"registration null":    {"PUT", m + tok + "/registration", `null`},
		"bills sent unknown":   {"POST", m + tok + "/bills/00000000-0000-0000-0000-000000000000/sent", ""},
		"bills sent not uuid":  {"POST", m + tok + "/bills/x/sent", ""},
		"notice empty":         {"POST", m + tok + "/notice", ""},
		"notice junk":          {"POST", m + tok + "/notice", `{"moveOut":"x","preview":false}`},
		"notice past":          {"POST", m + tok + "/notice", `{"moveOut":"2001-01-01","preview":false}`},
		"cancel twice 1":       {"POST", m + tok + "/cancel", ""},
		"cancel twice 2":       {"POST", m + tok + "/cancel", ""},
		"after cancel meals":   {"GET", m + tok + "/meals", ""},
		"after cancel stay":    {"GET", m + tok + "/stay", ""},
		"after cancel page":    {"GET", m + tok, ""},
		"after cancel order":   {"POST", m + tok + "/meals", `{"packageId":"` + h.set + `","date":"2026-12-05","quantity":1,"dishIds":[],"key":"z"}`},
		"after cancel extra":   {"POST", m + tok + "/extras", `{"quantity":1}`},
		"after cancel review":  {"POST", m + tok + "/review", `{"rating":5,"comment":"x"}`},
	} {
		cases[name] = c
	}
	// the order of the map is random, so the cancel cases run last and alone
	late := map[string][3]string{}
	for k, c := range cases {
		if strings.HasPrefix(k, "cancel twice") || strings.HasPrefix(k, "after cancel") {
			late[k] = c
			delete(cases, k)
		}
	}
	never5xx(t, h.hotel, cases)
	for _, k := range []string{"cancel twice 1", "cancel twice 2", "after cancel meals", "after cancel stay", "after cancel page", "after cancel order", "after cancel extra", "after cancel review"} {
		never5xx(t, h.hotel, map[string][3]string{k: late[k]})
	}
}

func TestOddRequestsOnTheKioskNeverCrash(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	k := "/api/public/a1/kiosk/"
	for name, c := range map[string][3]string{
		"status no tablet":  {"GET", k + "status", ""},
		"find no tablet":    {"POST", k + "find", `{"code":"X","lastName":"Y"}`},
		"visit no session":  {"GET", k + "visit", ""},
		"people no session": {"PUT", k + "people", "{}"},
		"sign no session":   {"POST", k + "sign", "{}"},
		"finish no session": {"POST", k + "finish", "{}"},
		"end no session":    {"POST", k + "end", ""},
		"help no tablet":    {"POST", k + "help", ""},
		"pair empty":        {"POST", k + "pair", ""},
		"pair junk":         {"POST", k + "pair", `{"code":123}`},
		"pair long":         {"POST", k + "pair", `{"code":"` + strings.Repeat("9", 5000) + `"}`},
		"unknown slug":      {"POST", "/api/public/zzz/kiosk/find", "{}"},
	} {
		never5xx(t, h, map[string][3]string{name: c})
	}
	for name, body := range map[string]string{"empty": "", "junk": "{{", "null": "null", "number code": `{"code":5}`, "long": `{"code":"` + strings.Repeat("A", 9000) + `","lastName":"` + strings.Repeat("é", 9000) + `"}`, "nul": `{"code":"A\u0000","lastName":"\u0000"}`} {
		if r := h.call(t, "POST", "/find", body, dev, ""); r.Status >= 500 {
			t.Errorf("kiosk find %s gave %d %s", name, r.Status, r.Body)
		}
	}
}

// The hotel prices its nights up to 1 Jan 2027, so a stay that runs past the last priced night has no price for one night.
func TestAStayThatRunsPastTheLastPricedNightIsRefusedNotACrash(t *testing.T) {
	h := newHotel(t, 1)
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("hotel", "2026-12-30", "2027-01-03")).Want(t, 409, `"stay_rule"`)
	h.w.Anon("POST", "/api/public/a1/quote", h.booking("hotel", "2026-12-30", "2027-01-03")).Want(t, 409, `"stay_rule"`)
	if got := h.row(t, `select count(*)::text from reservation`); got != "0" {
		t.Fatalf("a refused stay left %s bookings", got)
	}
}

func TestTwoRoomsOfATypeWithOneFreeIsASoldOutAnswer(t *testing.T) {
	h := newHotel(t, 1)
	room := fmt.Sprintf(`{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":2,"children":0}`, h.rt, h.rp)
	body := `{"guest":{"name":"Mai Pham","email":"mai@hotel.com","phone":"+84 90 111 2222","locale":"en"},"paymentKind":"hotel","rooms":[` + room + `,` + room + `]}`
	h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, 409, `"sold_out"`)
}

func TestOddAnswersOnTheKioskNeverCrash(t *testing.T) {
	h := newHotel(t, 1)
	dev := h.readyTablet(t)
	ses := h.guest(t, dev, h.today(t))
	ok := reg("")
	odd := map[string]string{
		"nul in the name":     strings.Replace(ok, "Anna Meyer", `Anna\u0000Meyer`, 1),
		"huge name":           strings.Replace(ok, "Anna Meyer", strings.Repeat("Ä", 9000), 1),
		"born in the future":  strings.Replace(ok, "1990-04-02", "2090-04-02", 1),
		"born year zero":      strings.Replace(ok, "1990-04-02", "0000-01-01", 1),
		"date as text":        strings.Replace(ok, "1990-04-02", "tomorrow", 1),
		"unknown nationality": strings.Replace(ok, `"DE"`, `"ZZ"`, 1),
		"nationality number":  strings.Replace(ok, `"DE"`, `7`, 1),
		"passport expired":    strings.Replace(ok, "2031-01-01", "2001-01-01", 1),
		"no fields":           `{}`,
		"people is a list":    `[]`,
		"huge document":       strings.Replace(ok, "C01X00T47", strings.Repeat("9", 4000), 1),
	}
	for name, body := range odd {
		if r := h.call(t, "PUT", "/people", body, dev, ses); r.Status >= 500 {
			t.Errorf("%s gave %d %s", name, r.Status, r.Body)
		}
	}
	for name, body := range map[string]string{
		"signature not an image": `{"signature":"data:image/png;base64,@@@@","locale":"en"}`,
		"signature wrong type":   `{"signature":"data:text/html;base64,PGI+","locale":"en"}`,
		"signature plain text":   `{"signature":"hello","locale":"en"}`,
		"locale junk":            `{"signature":"` + png(100) + `","locale":"../../etc"}`,
		"empty":                  ``,
	} {
		if r := h.call(t, "POST", "/sign", body, dev, ses); r.Status >= 500 {
			t.Errorf("sign %s gave %d %s", name, r.Status, r.Body)
		}
	}
	for _, p := range []string{"/finish", "/help", "/end", "/visit"} {
		m := "POST"
		if p == "/visit" {
			m = "GET"
		}
		if r := h.call(t, m, p, "{}", dev, ses); r.Status >= 500 {
			t.Errorf("%s gave %d %s", p, r.Status, r.Body)
		}
	}
}

// Every page behind the guest's link, for a stay that is waiting, in the house, left, a no-show or cancelled.
func TestEveryPageOfTheManageLinkOpensForAStayInAnyState(t *testing.T) {
	h := newHotel(t, 6)
	stay := func(string) (code, token string) {
		m := h.today(t)
		h.w.Advance(time.Hour) // the booking limit is per hour and address
		return m.Code, h.link(t, m.Code, "mai@hotel.com")
	}
	checkIn := func(code string, nth int) {
		id := stayID(t, h, code)
		room := h.row(t, `select id::text from room where property_id = $1 order by number offset $2 limit 1`, h.prop, nth)
		h.owner.Do("POST", "/api/reservations/"+id+"/assign", h.prop, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
		h.owner.Do("POST", "/api/reservations/"+id+"/check-in", h.prop, `{}`).Want(t, 204)
	}
	owner := func(code, step string) {
		h.owner.Do("POST", "/api/reservations/"+stayID(t, h, code)+step, h.prop, `{}`)
	}
	type state struct{ name, token string }
	var states []state
	code, tok := stay("waiting")
	states = append(states, state{"waiting", tok})
	code, tok = stay("in")
	checkIn(code, 0)
	states = append(states, state{"in the house", tok})
	code, tok = stay("left")
	checkIn(code, 1)
	owner(code, "/check-out")
	states = append(states, state{"checked out", tok})
	code, tok = stay("no-show")
	owner(code, "/no-show")
	states = append(states, state{"no-show", tok})
	code, tok = stay("cancelled")
	owner(code, "/cancel")
	states = append(states, state{"cancelled", tok})
	for _, s := range states {
		for _, p := range []string{"", "/meals", "/stay", "/bills", "/messages", "/review", "/registration"} {
			if r := h.w.Anon("GET", "/api/manage/"+s.token+p, ""); r.Status >= 500 {
				t.Errorf("%s %s gave %d %s", s.name, p, r.Status, r.Body)
			}
		}
		for p, body := range map[string]string{"/review": `{"rating":5,"comment":"fine"}`, "/messages": `{"text":"hello"}`, "/cancel": ``, "/resend": ``, "/change-request": `{"from":"2026-12-01","to":"2026-12-03"}`} {
			if r := h.w.Anon("POST", "/api/manage/"+s.token+p, body); r.Status >= 500 {
				t.Errorf("%s POST %s gave %d %s", s.name, p, r.Status, r.Body)
			}
		}
	}
}
