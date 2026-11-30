package booking_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
)

func monthlyBody(roomType string, rent int) string {
	return fmt.Sprintf(`{"roomTypeId":%q,"name":"Monthly","model":"all_in","monthlyRent":%d,"deposit":0,"depositMonths":1,"cleaningFee":6000,"cleanEveryDays":7,"cleanVisitPrice":0,"dueDays":0,"includes":""}`, roomType, rent)
}

// longStay adds a long stay plan to the hotel and books with it from now on. The plan has no nightly rates.
func (h *hotel) longStay(rent int) (nightly string) {
	h.w.T.Helper()
	nightly = h.ratePlan
	got := h.mgr.Do("PUT", "/api/long-stay-plans/new", &h.property, monthlyBody(h.roomType, rent)).Want(h.w.T, 201)
	var out struct{ RatePlanID string }
	must(h.w.T, json.Unmarshal([]byte(got.Body), &out))
	h.ratePlan = out.RatePlanID
	return nightly
}

func TestALongStayIsPricedFromTheMonthlyRentAndKeepsItsTerms(t *testing.T) {
	h := newHotel(t, 2)
	nightly := h.longStay(140000)
	// 45 nights are one rent and half of one.
	h.desk.Do("GET", h.quoteURL("2026-12-01", "2027-01-15"), &h.property, "").Want(t, 200, `"nights":45`, `"total":210000`)
	a := newID(t, h.book(h.desk, "2026-12-01", "2027-01-15", "").Want(t, 201))
	var rent, minNights, maxNights, deposit, notice, grace int
	var part string
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select monthly_rent, part_period, min_nights, max_nights, deposit, notice_days, grace_days from long_stay where reservation_id = $1`, a.ID).
			Scan(&rent, &part, &minNights, &maxNights, &deposit, &notice, &grace)
	}))
	if rent != 140000 || part != "per_30" || minNights != 28 || maxNights != 365 || deposit != 140000 || notice != 30 || grace != 5 {
		t.Fatalf("terms copied: %d %s %d %d %d %d %d", rent, part, minNights, maxNights, deposit, notice, grace)
	}

	// A later plan and rule change leaves the booked stay as it was.
	h.mgr.Do("PUT", "/api/long-stay-plans/"+h.ratePlan, &h.property, monthlyBody(h.roomType, 200000)).Want(t, 204)
	h.mgr.Do("PUT", "/api/long-stay/rules", &h.property, `{"minNights":60}`).Want(t, 204)
	h.desk.Do("GET", "/api/reservations/"+a.ID, &h.property, "").Want(t, 200, `"total":210000`)
	h.reschedule(h.desk, a.ID, "2026-12-01", "2027-01-30", "").Want(t, 200, `"total":280000`)
	h.reschedule(h.desk, a.ID, "2026-12-01", "2026-12-20", "").Want(t, 400, "long_stay_length", "28 to 365 nights")
	h.desk.Do("POST", "/api/reservations/"+a.ID+"/move", &h.property, fmt.Sprintf(`{"roomTypeId":%q,"ratePlanId":%q}`, h.roomType, nightly)).Want(t, 409, "long_stay_move")
	h.desk.Do("POST", "/api/reservations/"+a.ID+"/move", &h.property, fmt.Sprintf(`{"roomTypeId":%q,"ratePlanId":%q}`, h.roomType, h.ratePlan)).Want(t, 204)
	h.desk.Do("GET", "/api/reservations/"+a.ID, &h.property, "").Want(t, 200, `"total":280000`)

	// A new booking follows today's rules.
	h.book(h.desk, "2026-12-01", "2027-01-15", "").Want(t, 400, "long_stay_length", "60 to 365 nights")
	h.desk.Do("GET", h.quoteURL("2026-12-01", "2027-01-15"), &h.property, "").Want(t, 400, "long_stay_length")
}

func TestALongStayIsOneRoomAndNightlyStaysCannotMoveOntoIt(t *testing.T) {
	h := newHotel(t, 3)
	nightly := h.longStay(140000)
	line := func(plan string) string {
		return fmt.Sprintf(`{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-01","to":"2026-12-31","adults":1,"children":0}`, h.roomType, plan)
	}
	post := func(rooms string) (int, string) {
		r := h.desk.Do("POST", "/api/reservations", &h.property, fmt.Sprintf(`{"guest":{"name":"Mai Pham"},"rooms":[%s]}`, rooms))
		return r.Status, r.Body
	}
	h.desk.Do("POST", "/api/reservations", &h.property, fmt.Sprintf(`{"guest":{"name":"Mai Pham"},"rooms":[%s,%s]}`, line(h.ratePlan), line(nightly))).Want(t, 400, "long_stay_one_room")
	status, body := post(line(nightly))
	if status != 201 {
		t.Fatalf("nightly booking: %d %s", status, body)
	}
	var other idBody
	must(t, json.Unmarshal([]byte(body), &other))
	h.desk.Do("POST", "/api/reservations/"+other.ID+"/move", &h.property, fmt.Sprintf(`{"roomTypeId":%q,"ratePlanId":%q}`, h.roomType, h.ratePlan)).Want(t, 409, "long_stay_move")
}
