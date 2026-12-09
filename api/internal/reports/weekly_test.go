package reports_test

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/reports"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

// Two rooms at 100.00 a night. Today ends as 2026-12-07, so the week is the nights of 11-30 to 12-06
// and the week before is 11-23 to 11-29.
func TestWeeklyNumbersAreComparedWithTheWeekBefore(t *testing.T) {
	w := testkit.New(t, rooms.Mount, booking.Mount, reports.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	rt := idOf(t, owner.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	for _, n := range []string{"101", "102"} {
		owner.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":%q,"floor":1}`, rt, n)).Want(t, 201)
	}
	rp := idOf(t, owner.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, rt)).Want(t, 201))
	owner.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":10000}`, rp)).Want(t, 200)
	book := func(from, to string) {
		desk.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(
			`{"guest":{"name":"Mai Pham","email":"mai@hotel.com"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":%q,"to":%q,"adults":2,"children":0}]}`,
			rt, rp, from, to)).Want(t, 201)
	}
	book("2026-11-23", "2026-11-26") // 3 nights last week
	book("2026-11-30", "2026-12-02") // 2 nights this week
	book("2026-12-02", "2026-12-04") // 2 nights this week
	w.Advance(4 * 24 * time.Hour)
	book("2026-12-08", "2026-12-09") // made 10 days before today: the week before for pickup
	w.Advance(10 * 24 * time.Hour)
	book("2026-12-10", "2026-12-12") // made today: this week for pickup

	var out reports.Weekly
	body := owner.Do("GET", "/api/reports/weekly", &w.A1, "").Want(t, 200).Body
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if out.Currency != "USD" || out.ThisWeek.From != "2026-11-30" || out.LastWeek.From != "2026-11-23" {
		t.Errorf("windows = %q %q %q", out.Currency, out.ThisWeek.From, out.LastWeek.From)
	}
	for _, c := range []struct {
		name string
		p    reports.Period
		want reports.Period
	}{
		{"this week", out.ThisWeek, reports.Period{Sold: 4, Available: 14, Revenue: 40000, Occupancy: 28.6, ADR: 10000, RevPAR: 2857}},
		{"last week", out.LastWeek, reports.Period{Sold: 3, Available: 14, Revenue: 30000, Occupancy: 21.4, ADR: 10000, RevPAR: 2143}},
	} {
		got := c.p
		got.From, got.To = "", ""
		if got != c.want {
			t.Errorf("%s = %+v, want %+v", c.name, got, c.want)
		}
	}
	if len(out.Nights) != 14 || out.Nights[0].Date != "2026-12-07" {
		t.Fatalf("nights = %+v", out.Nights)
	}
	if n := out.Nights[1]; n.Booked != 1 || n.Pickup != 0 || n.PickupBefore != 1 {
		t.Errorf("12-08 = %+v", n)
	}
	if n := out.Nights[3]; n.Booked != 1 || n.Pickup != 1 || n.PickupBefore != 0 {
		t.Errorf("12-10 = %+v", n)
	}
	if out.Pickup != 2 || out.PickupBefore != 1 {
		t.Errorf("pickup = %d, before = %d", out.Pickup, out.PickupBefore)
	}

	rows, err := csv.NewReader(strings.NewReader(owner.Do("GET", "/api/reports/weekly.csv", &w.A1, "").Want(t, 200).Body)).ReadAll()
	testkit.Must(t, err)
	want := map[string][2]string{"occupancy %": {"28.6", "21.4"}, "adr": {"100.00", "100.00"}, "revpar": {"28.57", "21.43"}, "pickup 2026-12-10": {"1", "0"}}
	for _, r := range rows[1:] {
		if w, ok := want[r[0]]; ok && (r[1] != w[0] || r[2] != w[1]) {
			t.Errorf("csv %s = %v, want %v", r[0], r[1:], w)
		}
		delete(want, r[0])
	}
	if len(want) > 0 || strings.Join(rows[0], ",") != "measure,this week,last week" {
		t.Errorf("csv header %v, missing %v", rows[0], want)
	}

	// Only owners and managers see the figures.
	desk.Do("GET", "/api/reports/weekly", &w.A1, "").Want(t, 403)
	desk.Do("GET", "/api/reports/weekly.csv", &w.A1, "").Want(t, 403)
}

func TestOccupancyStopsAtOneHundredWhenOverbooked(t *testing.T) {
	if got := reports.OccupancyPercent(30, 24); got != 100 {
		t.Fatalf("30 of 24 read %v, want 100", got)
	}
	if got := reports.OccupancyPercent(11, 24); got != 45.8 {
		t.Fatalf("11 of 24 read %v, want 45.8", got)
	}
}
