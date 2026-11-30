package booking_test

import (
	"fmt"
	"testing"
	"time"
)

func (h *hotel) price(from, to string) {
	h.w.T.Helper()
	h.mgr.Do("PUT", "/api/rates", &h.property, fmt.Sprintf(`{"ratePlanId":%q,"from":%q,"to":%q,"price":10000}`, h.ratePlan, from, to)).Want(h.w.T, 200)
}

func (h *hotel) quoteURL(from, to string) string {
	return fmt.Sprintf("/api/quote?roomTypeId=%s&ratePlanId=%s&adults=2&children=0&from=%s&to=%s", h.roomType, h.ratePlan, from, to)
}

func TestAStayOfUpTo365NightsIsQuotedBookedAndRescheduled(t *testing.T) {
	h := newHotel(t, 1)
	h.price("2026-12-01", "2027-12-10")
	// 2026-12-01 to 2027-12-01 is 365 nights.
	h.desk.Do("GET", h.quoteURL("2026-12-01", "2027-12-01"), &h.property, "").Want(t, 200, `"nights":365`, `"total":3650000`, `"available":true`)
	h.desk.Do("GET", h.quoteURL("2026-12-01", "2027-12-02"), &h.property, "").Want(t, 400, "bad_request", "365 nights")
	h.book(h.desk, "2026-12-01", "2027-12-02", "").Want(t, 400, "bad_request", "365 nights")
	a := newID(t, h.book(h.desk, "2026-12-01", "2027-12-01", "").Want(t, 201))
	h.reschedule(h.desk, a.ID, "2026-12-02", "2027-12-03", "").Want(t, 400, "bad_request")
	h.reschedule(h.desk, a.ID, "2026-12-02", "2027-12-02", "").Want(t, 200, `"total":3650000`)
	h.desk.Do("GET", "/api/calendar?from=2027-06-01&to=2027-06-15", &h.property, "").Want(t, 200, `"from":"2026-12-02"`, `"to":"2027-12-02"`)
}

func TestANightPastTheInventoryWindowIsRefusedAsTooFarAheadNotSoldOut(t *testing.T) {
	h := newHotel(t, 1)
	day := func(n int) string { return h.w.Now.AddDate(0, 0, n).Format(time.DateOnly) }
	h.price(day(790), day(810))
	// Inventory covers today and the 800 days after it, so a departure on day 801 is the latest one.
	h.desk.Do("GET", h.quoteURL(day(800), day(802)), &h.property, "").Want(t, 400, "too_far_ahead")
	h.book(h.desk, day(800), day(802), "").Want(t, 400, "too_far_ahead")
	a := newID(t, h.book(h.desk, day(799), day(801), "").Want(t, 201))
	h.reschedule(h.desk, a.ID, day(800), day(802), "").Want(t, 400, "too_far_ahead")
}
