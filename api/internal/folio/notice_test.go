package folio_test

import (
	"encoding/json"
	"fmt"
	"testing"
)

func (h *hotel) checkIn(res string) {
	h.w.T.Helper()
	var rooms []struct{ ID string }
	must(h.w.T, json.Unmarshal([]byte(h.desk.Do("GET", "/api/rooms", &h.prop, "").Want(h.w.T, 200).Body), &rooms))
	h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, rooms[0].ID)).Want(h.w.T, 204)
	h.desk.Do("POST", "/api/reservations/"+res+"/check-in", &h.prop, `{}`).Want(h.w.T, 204)
}

func TestNoticeShowsTheCostThenTrimsTheNightsAndUnsentMonths(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-11-23", "2027-03-23")
	url := "/api/reservations/" + res + "/long-stay/notice"
	h.desk.Do("POST", url, &h.prop, `{"preview":true}`).Want(t, 409, "not_in_house")
	h.checkIn(res)
	h.send(res, 0)
	before := h.long(res)
	h.w.Member(h.w.OrgA, &h.w.A1, "housekeeping").Do("POST", url, &h.prop, `{}`).Want(t, 403)

	// 30 days of notice from 23 Nov, so the last night is 23 Dec.
	h.desk.Do("POST", url, &h.prop, `{"moveOut":"2026-12-23","preview":true}`).Want(t, 409, "too_early", "2026-12-24")
	h.desk.Do("POST", url, &h.prop, `{"preview":true}`).Want(t, 200,
		`"moveOut":"2026-12-24"`, `"previousMoveOut":"2027-03-23"`, `"total":144667`, `"previousTotal":560000`, `"balance":144667`)
	equal(t, h.long(res).periods(), before.periods())

	h.desk.Do("POST", url, &h.prop, `{"moveOut":"2026-12-24"}`).Want(t, 200)
	v := h.long(res)
	if v.Total != 144667 || len(v.LongStay.Periods) != 2 || v.LongStay.Periods[0].ID != before.LongStay.Periods[0].ID || v.LongStay.Periods[0].Total != 140000 {
		t.Fatalf("after the notice: %d %v", v.Total, v.periods())
	}
	const given = `select count(*) from long_stay where reservation_id = $1 and ends_on = '2026-12-24'`
	if h.count(given, res) != 1 {
		t.Fatal("the move out date was not kept")
	}
	h.desk.Do("POST", url, &h.prop, `{}`).Want(t, 409, "notice_too_late")
	// The hotel takes a notice back by changing the dates.
	h.reschedule(res, "2026-11-23", "2027-03-23")
	if h.count(`select count(*) from long_stay where reservation_id = $1 and ends_on is null`, res) != 1 {
		t.Fatal("the notice stayed after the dates changed")
	}
}

func TestNoticeKeepsASentMonthAndCorrectsIt(t *testing.T) {
	h := newLongHotel(t)
	h.rules(`{"noticeDays":0,"minNights":1}`)
	res := h.stay("2026-11-23", "2026-12-23")
	h.checkIn(res)
	h.send(res, 0)
	h.desk.Do("POST", "/api/reservations/"+res+"/long-stay/notice", &h.prop, `{"moveOut":"2026-12-08"}`).Want(t, 200)
	equal(t, h.sorted(res), []string{
		"adjustment -70000 Correction, 2026-11-23 to 2026-12-22",
		"room 140000 Studio, 2026-11-23 to 2026-12-22",
	})
}
