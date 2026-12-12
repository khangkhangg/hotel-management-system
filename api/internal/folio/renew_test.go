package folio_test

import (
	"slices"
	"testing"
)

func TestRenewingAtANewRentRebuildsTheMonthsNotYetSent(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-11-23", "2027-03-23")
	url := "/api/reservations/" + res + "/long-stay/renew"
	h.desk.Do("POST", url, &h.prop, `{"from":"2026-12-23","monthlyRent":200000}`).Want(t, 403)
	h.mgr.Do("POST", url, &h.prop, `{"from":"2026-12-23","monthlyRent":200000,"preview":true}`).Want(t, 200,
		`"total":740000`, `"previousTotal":560000`)
	if v := h.long(res); v.Total != 560000 {
		t.Fatalf("a preview changed the bill: %d", v.Total)
	}
	h.mgr.Do("POST", url, &h.prop, `{"from":"2026-12-23","monthlyRent":200000}`).Want(t, 200)
	v := h.long(res)
	equal(t, v.periods(), []string{
		"1 2026-11-23 2026-12-22 due 2026-11-23 upcoming 140000",
		"2 2026-12-23 2027-01-21 due 2026-12-23 upcoming 200000",
		"3 2027-01-22 2027-02-20 due 2027-01-22 upcoming 200000",
		"4 2027-02-21 2027-03-22 due 2027-02-21 upcoming 200000",
	})
	// the form shows the rent each month has now, beside the new one
	var rents []int64
	for _, m := range h.long(res).LongStay.Periods {
		rents = append(rents, m.Rent)
	}
	if !slices.Equal(rents, []int64{140000, 200000, 200000, 200000}) {
		t.Fatalf("rents %v", rents)
	}
}

func TestARentChangeStartsOnAMonthNotYetSent(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-11-23", "2027-03-23")
	url := "/api/reservations/" + res + "/long-stay/renew"
	h.mgr.Do("POST", url, &h.prop, `{"from":"2026-12-24","monthlyRent":200000}`).Want(t, 409, "not_a_period_start")
	h.mgr.Do("POST", url, &h.prop, `{"from":"2026-12-23","monthlyRent":0}`).Want(t, 400)
	h.send(res, 0)
	h.mgr.Do("POST", url, &h.prop, `{"from":"2026-11-23","monthlyRent":200000}`).Want(t, 409, "period_sent")
	if v := h.long(res); v.Total != 560000 {
		t.Fatalf("a refused change moved the bill: %d", v.Total)
	}
}
