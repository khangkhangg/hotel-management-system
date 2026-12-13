package demoseed

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
)

// monthsAgo is the revenue in millions of each month, last month first: Oct 910 back to
// Dec 820 of the report boards. Months before those are 7% lower than the same month a year later.
var monthsAgo = []int64{910, 880, 960, 1120, 1090, 1010, 940, 880, 700, 760, 820}

// SeedHistory gives the hotel 24 months of stays that ended, so the reports and the
// forecast have something to read. Every day has the same number of rooms sold (about 74%
// of the rooms), each at the price that makes the month earn its amount. The month so
// far earns 861m in 27 days; the same days a year ago earned 805m. Running it twice changes nothing.
func SeedHistory(ctx context.Context, pool *pgxpool.Pool, org, property, owner uuid.UUID, today time.Time) error {
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	who := audit.WithWho(ctx, audit.Who{UserID: owner, OrgID: org, PropertyID: property, Role: "owner"})
	return db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		var done bool
		if err := tx.QueryRow(who, `select exists (select 1 from reservation where code like 'HIST%' and property_id = $1)`, property).Scan(&done); err != nil {
			return err
		}
		if done { // put back after ClearHistory
			_, err := tx.Exec(who, `update reservation set status = 'checked_out' where code like 'HIST%' and property_id = $1`, property)
			return err
		}
		var rooms int
		var unit int64 // minor units in one major unit
		if err := tx.QueryRow(who, `select (select count(*) from room where property_id = $1), power(10, case when currency in ('VND', 'JPY', 'KRW') then 0 else 2 end)::bigint from property where id = $1`, property).Scan(&rooms, &unit); err != nil {
			return err
		}
		sold := max(1, rooms*74/100)
		first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(-2, 0, 0)
		if _, err := tx.Exec(who, `insert into inventory (room_type_id, date, organization_id, total)
			select t.id, d::date, $2, (select count(*) from room r where r.room_type_id = t.id)
			from room_type t cross join generate_series($3::date, $4::date, '1 day') d where t.property_id = $1
			on conflict do nothing`, property, org, first, today); err != nil {
			return err
		}
		var guest uuid.UUID
		if err := tx.QueryRow(who, `insert into guest (id, organization_id, name, created_at) values (gen_random_uuid(), $1, 'History guest', now()) returning id`, org).Scan(&guest); err != nil {
			return err
		}
		var typ, plan uuid.UUID
		if err := tx.QueryRow(who, `select rt.id, rp.id from room_type rt join rate_plan rp on rp.room_type_id = rt.id where rt.property_id = $1 and rp.id not in (select rate_plan_id from long_stay_plan) order by rt.created_at limit 1`, property).Scan(&typ, &plan); err != nil {
			return err
		}
		thisMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
		for k := 0; k <= 24; k++ {
			mo := thisMonth.AddDate(0, -k, 0)
			last := mo.AddDate(0, 1, -1)
			var perDay int64 // millions of the currency a day
			switch {
			case k == 0:
				last, perDay = today, 861*1000/27
			case k == 12:
				perDay = 805 * 1000 / 27
			case k <= len(monthsAgo):
				perDay = monthsAgo[k-1] * 1000 / int64(mo.AddDate(0, 1, -1).Day())
			default:
				perDay = monthsAgo[(k-1)%len(monthsAgo)] * 1000 / int64(mo.AddDate(0, 1, -1).Day()) * 93 / 100
			}
			if k == 0 && today.Day() <= 2 {
				continue // nothing has ended before today this month
			}
			if cutoff := today.AddDate(0, 0, -2); last.After(cutoff) {
				last = cutoff // the last night, so no roomless stay is due out today, also on the 1st
			}
			// The demo's own stays keep their rooms, so the history only fills what they leave free.
			var free int
			if err := tx.QueryRow(who, `select (select count(*) from room where room_type_id = $1) - coalesce(max(n), 0) from (
				select count(*) n from reservation_room rr join reservation r on r.id = rr.reservation_id
				cross join generate_series($2::date, $3::date, '1 day') d
				where rr.room_type_id = $1 and rr.active and r.code not like 'HIST%' and r.status not in ('cancelled', 'no_show') and rr.stay @> d::date
				group by d) x`, typ, mo, last).Scan(&free); err != nil {
				return err
			}
			rented := max(1, min(sold, free))
			price := perDay * 1000 * unit / int64(sold) // perDay is in thousands of millions; shared by the rooms of a whole day, so a night never costs more than a room's share
			price = price / 1000 * 1000
			var res uuid.UUID
			if err := tx.QueryRow(who, `insert into reservation (id, organization_id, property_id, code, guest_id, status, total, currency, created_at)
				select gen_random_uuid(), $1, $2, $3, $4, 'checked_out', 0, currency, $5::date - 20 from property where id = $2 returning id`,
				org, property, "HIST"+mo.Format("200601"), guest, mo).Scan(&res); err != nil {
				return err
			}
			for i := 0; i < rented; i++ {
				var rr uuid.UUID
				if err := tx.QueryRow(who, `insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults)
					values (gen_random_uuid(), $1, $2, $3, $4, daterange($5::date, $6::date + 1), 2) returning id`, org, res, typ, plan, mo, last).Scan(&rr); err != nil {
					return err
				}
				if _, err := tx.Exec(who, `insert into reservation_night (reservation_room_id, date, organization_id, price)
					select $1, d::date, $2, $5 from generate_series($3::date, $4::date, '1 day') d`, rr, org, mo, last, price); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ClearHistory takes the history out of the reports again, so the browser tests that follow
// find the quiet hotel. The app may not delete stays, so they are cancelled, which reports skip.
func ClearHistory(ctx context.Context, pool *pgxpool.Pool, org, property, owner uuid.UUID, today time.Time) error {
	who := audit.WithWho(ctx, audit.Who{UserID: owner, OrgID: org, PropertyID: property, Role: "owner"})
	return db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		_, err := tx.Exec(who, `update reservation set status = 'cancelled' where code like 'HIST%' and property_id = $1`, property)
		return err
	})
}

// HotelNow is now where the sample hotel is (Ho Chi Minh City), because that is its today.
func HotelNow() time.Time {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.Now()
	}
	return time.Now().In(loc)
}
