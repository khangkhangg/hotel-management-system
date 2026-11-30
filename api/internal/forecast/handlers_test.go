package forecast_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/forecast"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

func idOf(t *testing.T, r testkit.Reply) string {
	t.Helper()
	var b struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &b))
	return b.ID
}

// price of a night: it grows every month, so each month and each year differ.
const priceSQL = `1000000 + 10000 * ((extract(year from d)::int - 2024) * 12 + extract(month from d)::int)`

// hotel has 2 rooms on sale and 1 room sold every night from 1 Nov 2024 to today, 23 Nov 2026.
func hotel(t *testing.T) (*testkit.World, *testkit.Person, uuid.UUID) {
	w := testkit.New(t, rooms.Mount, booking.Mount, forecast.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	rt := idOf(t, owner.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	rp := idOf(t, owner.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, rt)).Want(t, 201))
	err := db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		var guest, res, rr uuid.UUID
		if _, err := tx.Exec(testkit.Ctx, `update property set time_zone = 'Asia/Ho_Chi_Minh' where id = $1`, w.A1); err != nil {
			return err
		}
		if err := tx.QueryRow(testkit.Ctx, `insert into guest (id, organization_id, name, created_at) values (gen_random_uuid(), $1, 'Mai', now()) returning id`, w.OrgA).Scan(&guest); err != nil {
			return err
		}
		if _, err := tx.Exec(testkit.Ctx, `insert into inventory (room_type_id, date, organization_id, total)
			select $1, d::date, $2, 2 from generate_series('2024-11-01'::date, '2026-12-31', '1 day') d`, rt, w.OrgA); err != nil {
			return err
		}
		for mo := time.Date(2024, 11, 1, 0, 0, 0, 0, time.UTC); mo.Before(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)); mo = mo.AddDate(0, 1, 0) {
			last := mo.AddDate(0, 1, -1)
			if last.After(time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)) {
				last = time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)
			}
			if err := tx.QueryRow(testkit.Ctx, `insert into reservation (id, organization_id, property_id, code, guest_id, total, currency, created_at)
				select gen_random_uuid(), $1, $2, $3, $4, 0, currency, $5::date from property where id = $2 returning id`, w.OrgA, w.A1, "H"+mo.Format("200601"), guest, mo).Scan(&res); err != nil {
				return err
			}
			if err := tx.QueryRow(testkit.Ctx, `insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults)
				values (gen_random_uuid(), $1, $2, $3, $4, daterange($5::date, $6::date + 1), 2) returning id`, w.OrgA, res, rt, rp, mo, last).Scan(&rr); err != nil {
				return err
			}
			if _, err := tx.Exec(testkit.Ctx, `insert into reservation_night (reservation_room_id, date, organization_id, price)
				select $1, d::date, $2, `+priceSQL+` from generate_series($3::date, $4::date, '1 day') d`, rr, w.OrgA, mo, last); err != nil {
				return err
			}
		}
		return nil
	})
	testkit.Must(t, err)
	return w, owner, uuid.MustParse(rt)
}

func night(d time.Time) int64 { return int64(1_000_000 + 10_000*((d.Year()-2024)*12+int(d.Month()))) }

func sumNights(from, to time.Time) (n int64) {
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		n += night(d)
	}
	return
}

func get[T any](t *testing.T, p *testkit.Person, w *testkit.World, path string) T {
	var out T
	testkit.Must(t, json.Unmarshal([]byte(p.Do("GET", path, &w.A1, "").Want(t, 200).Body), &out))
	return out
}

func TestTheSummaryComparesThePeriodSoFarWithTheSameDaysLastYear(t *testing.T) {
	w, owner, _ := hotel(t)
	s := get[forecast.Summary](t, owner, w, "/api/reports/summary?period=month&compare=last_year")
	d := func(y, m, day int) time.Time { return time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC) }
	if s.From != "2026-11-01" || s.To != "2026-11-23" || s.CompareFrom != "2025-11-01" || s.CompareTo != "2025-11-23" {
		t.Fatalf("dates %+v", s)
	}
	if want := sumNights(d(2026, 11, 1), d(2026, 11, 23)); s.Now.Revenue != want || s.Now.Sold != 23 {
		t.Fatalf("now %+v, want revenue %d", s.Now, want)
	}
	if want := sumNights(d(2025, 11, 1), d(2025, 11, 23)); s.Before == nil || s.Before.Revenue != want {
		t.Fatalf("before %+v, want revenue %d", s.Before, want)
	}
	if s.Now.Occupancy != 50 || s.Now.ADR != s.Now.Rooms/23 || s.Now.RevPAR != s.Now.Rooms/46 {
		t.Fatalf("rates %+v", s.Now)
	}
	// previous period starts one period earlier and lasts as long
	p := get[forecast.Summary](t, owner, w, "/api/reports/summary?period=week&compare=previous")
	if p.From != "2026-11-23" || p.CompareFrom != "2026-11-16" || p.CompareTo != "2026-11-16" {
		t.Fatalf("previous week %+v", p)
	}
	owner.Do("GET", "/api/reports/summary?period=decade", &w.A1, "").Want(t, 400)
}

func TestExtraLinesWithoutANightCountOnTheHotelDayTheyWereAdded(t *testing.T) {
	w, owner, _ := hotel(t)
	// 20:00 UTC on 22 November is already 23 November, today, in the hotel.
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `with f as (insert into folio (id, organization_id, property_id, reservation_id, currency, created_at)
			select gen_random_uuid(), organization_id, property_id, id, currency, created_at from reservation where property_id = $1 limit 1 returning id, organization_id)
			insert into folio_line (id, organization_id, folio_id, kind, description, quantity, unit_price, created_at)
			select gen_random_uuid(), organization_id, id, 'extra', 'Dinner', 2, 5000, '2026-11-22 20:00+00' from f`, w.A1)
		return err
	}))
	s := get[forecast.Summary](t, owner, w, "/api/reports/summary?period=day&compare=previous")
	if s.Now.Extras != 10000 {
		t.Fatalf("today %+v", s.Now)
	}
}

func TestTheTrendHasMonthsWeeksAndDaysWithLastYearsDays(t *testing.T) {
	w, owner, _ := hotel(t)
	m := get[forecast.Trend](t, owner, w, "/api/reports/trend?step=month")
	if len(m.Points) != 13 || m.Points[12].Days != 23 || m.Points[11].Days != 31 || m.Expected <= 0 || len(m.LastYear) != 0 {
		t.Fatalf("months %d points, last %+v, expected %d", len(m.Points), m.Points[12], m.Expected)
	}
	wk := get[forecast.Trend](t, owner, w, "/api/reports/trend?step=week")
	if len(wk.Points) != 8 || wk.Points[7].From != "2026-11-23" || wk.Points[7].Days != 1 || wk.Points[6].Days != 7 {
		t.Fatalf("weeks %+v", wk.Points)
	}
	dy := get[forecast.Trend](t, owner, w, "/api/reports/trend?step=day&period=week")
	if len(dy.Points) != 1 || len(dy.LastYear) != 1 || dy.LastYear[0].From != "2025-11-23" {
		t.Fatalf("days %+v %+v", dy.Points, dy.LastYear)
	}
}

func TestTheForecastHasThreeMonthsWithARangeAndKeepsTheFirstOneAsTheTarget(t *testing.T) {
	w, owner, _ := hotel(t)
	f := get[forecast.Outlook](t, owner, w, "/api/forecast")
	if !f.Enough || len(f.Months) != 3 || f.Months[0].Month != "2026-12-01" || f.Months[2].Month != "2027-02-01" {
		t.Fatalf("%+v", f)
	}
	for _, m := range f.Months {
		if m.Forecast <= 0 || m.Low >= m.Forecast || m.High <= m.Forecast || m.Target != m.Forecast || m.LastYear <= 0 {
			t.Fatalf("month %+v", m)
		}
	}
	if f.Accuracy.Of != 12 || f.Accuracy.Within == 0 {
		t.Fatalf("accuracy %+v", f.Accuracy)
	}
	if f.Months[2].Holiday != "Tet" || len(f.Holidays) == 0 {
		t.Fatalf("Tet is the holiday of February 2027: %+v", f.Months[2])
	}
	// the numbers move; the first forecast of each month stays
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update reservation_night set price = price * 2 where date >= '2025-12-01'`)
		return err
	}))
	g := get[forecast.Outlook](t, owner, w, "/api/forecast")
	for i, m := range g.Months {
		if m.Target != f.Months[i].Forecast || m.Forecast == m.Target {
			t.Fatalf("month %d: target %d, forecast %d, first forecast %d", i, m.Target, m.Forecast, f.Months[i].Forecast)
		}
	}
}

func TestAHotelWithUnderThreeMonthsOfHistoryGetsNoForecast(t *testing.T) {
	w := testkit.New(t, rooms.Mount, booking.Mount, forecast.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	f := get[forecast.Outlook](t, owner, w, "/api/forecast")
	if f.Enough || len(f.Months) != 0 {
		t.Fatalf("%+v", f)
	}
}

func TestOnlyOwnerManagerAndRevenueMayReadReports(t *testing.T) {
	w := testkit.New(t, rooms.Mount, booking.Mount, forecast.Mount)
	for role, status := range map[string]int{"owner": 200, "manager": 200, "revenue": 200, "front_desk": 403, "housekeeping": 403} {
		var prop *uuid.UUID
		if role != "owner" {
			prop = &w.A1
		}
		w.Member(w.OrgA, prop, role).Do("GET", "/api/forecast", &w.A1, "").Want(t, status)
	}
}
