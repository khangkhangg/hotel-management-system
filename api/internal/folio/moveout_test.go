package folio_test

import (
	"fmt"
	"strings"
	"testing"
)

const cleaning = "adjustment 6000 Cleaning fee"

func (h *hotel) cleaningFee() {
	h.w.T.Helper()
	h.mgr.Do("PUT", "/api/long-stay-plans/"+h.rp, &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Monthly","model":"all_in","monthlyRent":140000,"deposit":0,"depositMonths":1,"cleaningFee":6000,"cleanEveryDays":7,"cleanVisitPrice":0,"dueDays":0,"includes":""}`, h.rt)).Want(h.w.T, 204)
}

func (h *hotel) cleaningLines(res string) (n int) {
	for _, l := range h.long(res).lines() {
		if strings.Contains(l, "Cleaning fee") || strings.Contains(l, "cleaning fee") {
			n++
		}
	}
	return n
}

func TestTheCleaningFeeIsOnTheFirstBillOnce(t *testing.T) {
	h := newLongHotel(t)
	h.cleaningFee()
	res := h.stay("2026-12-01", "2027-03-01")
	h.long(res)
	if v := h.long(res); h.cleaningLines(res) != 1 || v.LongStay.Periods[0].Total != 146000 || v.LongStay.Periods[1].Total != 140000 {
		t.Fatalf("booked: %v %v", v.lines(), v.periods())
	}
	h.send(res, 0)
	h.reschedule(res, "2026-12-01", "2027-01-30")
	if v := h.long(res); h.cleaningLines(res) != 1 || v.Total != 286000 {
		t.Fatalf("after the change: %d %v", v.Total, v.lines())
	}
}

func TestALateCancelGivesTheCleaningFeeBack(t *testing.T) {
	for name, sent := range map[string]bool{"sent": true, "unsent": false} {
		t.Run(name, func(t *testing.T) {
			h := newLongHotel(t)
			h.cleaningFee()
			res := h.stay("2026-11-27", "2027-01-26")
			if sent {
				h.send(res, 0)
			}
			pay(t, h, h.deposit(res).FolioID, 146000)
			h.cancel(res)
			if v := h.deposit(res); v.Total != 140000 || v.Balance != -6000 {
				t.Fatalf("total %d balance %d: %v", v.Total, v.Balance, h.long(res).lines())
			}
		})
	}
}

// movedIn is a guest in house for 60 nights from 23 Nov, five days later. Notice is 30 days.
func movedIn(t *testing.T) (*hotel, string) {
	h := newLongHotel(t)
	res := h.stay("2026-11-23", "2027-01-22")
	h.checkIn(res)
	h.on("2026-11-28")
	return h, res
}

// A dinner on the bill counts in both totals, so they agree with the balance the dialog shows.
func TestTheCheckOutPreviewTotalsCountEveryLineOnTheBill(t *testing.T) {
	h, res := movedIn(t)
	f := h.folio(h.desk, res).FolioID
	h.desk.Do("POST", "/api/folios/"+f+"/lines", &h.prop, `{"kind":"extra","description":"Dinner","quantity":1,"unitPrice":40000}`).Want(t, 201)
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, `{"preview":true}`).Want(t, 200,
		`"total":208000`, `"previousTotal":320000`, `"balance":208000`)
}

func TestAnEarlyCheckOutKeepsRentToTheEndOfTheNotice(t *testing.T) {
	h, res := movedIn(t)
	url := "/api/reservations/" + res + "/check-out"

	h.desk.Do("POST", url, &h.prop, `{}`).Want(t, 409, "confirm_rent", "2026-12-29")
	h.desk.Do("POST", url, &h.prop, `{"preview":true}`).Want(t, 200,
		`"early":true`, `"rentTo":"2026-12-29"`, `"total":168000`, `"previousTotal":280000`, `"balance":168000`)
	if v := h.long(res); v.Total != 280000 {
		t.Fatalf("a preview changed the stay: %d", v.Total)
	}
	h.desk.Do("POST", url, &h.prop, `{"confirm":true}`).Want(t, 204)
	if v := h.long(res); v.Total != 168000 || len(v.LongStay.Periods) != 2 {
		t.Fatalf("rent after the check-out: %d %v", v.Total, v.periods())
	}
	// The room is free from the day the guest left.
	h.desk.Do("GET", "/api/reservations/"+res, &h.prop, "").Want(t, 200, `"checked_out"`, `"to":"2026-11-28"`)
	h.on("2026-12-20")
	h.desk.Do("GET", "/api/statements", &h.prop, "").Want(t, 200, `"seq":2`)
}

func TestOnlyAManagerOrOwnerEndsTheRentSoonerAndWithAReason(t *testing.T) {
	h, res := movedIn(t)
	url := "/api/reservations/" + res + "/check-out"
	body := `{"confirm":true,"reason":"Flat flooded"}`

	h.desk.Do("POST", url, &h.prop, body).Want(t, 403)
	h.mgr.Do("POST", url, &h.prop, `{"preview":true,"reason":"Flat flooded"}`).Want(t, 200, `"rentTo":"2026-11-28"`, `"total":23335`)
	h.mgr.Do("POST", url, &h.prop, body).Want(t, 204)
	if v := h.long(res); v.Total != 23335 {
		t.Fatalf("rent: %d", v.Total)
	}
	const logged = `select count(*) from audit_log where target_id = $1 and action = 'long_stay.ended_early' and reason = 'Flat flooded'`
	if h.count(logged, res) != 1 {
		t.Fatal("the reason was not recorded")
	}
}

func TestAnEarlyCheckOutAfterNoticeKeepsTheNoticeDate(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-11-23", "2027-03-23")
	h.checkIn(res)
	h.desk.Do("POST", "/api/reservations/"+res+"/long-stay/notice", &h.prop, `{}`).Want(t, 200)
	h.on("2026-11-28")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, `{"confirm":true}`).Want(t, 204)
	if v := h.long(res); v.Total != 144667 {
		t.Fatalf("rent: %d %v", v.Total, v.lines())
	}
}
