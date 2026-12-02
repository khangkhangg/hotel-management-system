package demoseed

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
)

// seedPromoYield gives the Promo and Yield screens something to judge: past sales that fill one room type on
// a few nights (some through a booking site), single-night Friday stays, four promo codes in different states and
// one yield rule. Running it twice changes nothing.
func seedPromoYield(ctx context.Context, pool *pgxpool.Pool, org, property uuid.UUID, today, now time.Time) error {
	return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		var done bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from promo_code where property_id = $1)`, property).Scan(&done); err != nil || done {
			return err
		}
		var typ, plan uuid.UUID
		var rooms int
		if err := tx.QueryRow(ctx, `select rt.id, rp.id, (select count(*) from room r where r.room_type_id = rt.id) from room_type rt join rate_plan rp on rp.room_type_id = rt.id
			where rt.property_id = $1 order by (select count(*) from room r where r.room_type_id = rt.id) < 3, 3, rt.created_at limit 1`, property).Scan(&typ, &plan, &rooms); err != nil {
			return err
		}
		guests := make([]uuid.UUID, 10)
		for i := range guests {
			if err := tx.QueryRow(ctx, `insert into guest (id, organization_id, name, email, accepts_offers, created_at) values ($1, $2, $3, $4, true, $5)
				on conflict (organization_id, email) where email is not null do update set accepts_offers = true returning id`,
				ids.New(), org, fmt.Sprintf("Past Guest %d", i+1), fmt.Sprintf("past%d@example.test", i+1), now).Scan(&guests[i]); err != nil {
				return err
			}
		}
		n := 0
		sell := func(date time.Time, nights int, source string, price int64, hour int, promo string, discount int64) error {
			n++
			res, rr := ids.New(), ids.New()
			from, to := date.Format("2006-01-02"), date.AddDate(0, 0, nights).Format("2006-01-02")
			at := date.AddDate(0, 0, -10).Add(time.Duration(hour) * time.Hour)
			if _, err := tx.Exec(ctx, `insert into reservation (id, organization_id, property_id, code, guest_id, source_channel, total, currency, created_at, status, promo_code)
				select $1, $2, $3, $4, $5, $6, $7, p.currency, $8, 'checked_out', $9 from property p where p.id = $3`, res, org, property, fmt.Sprintf("PY%03d", n), guests[n%len(guests)], source, price*int64(nights), at, promo); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults) values ($1, $2, $3, $4, $5, daterange($6::date, $7::date), 2)`,
				rr, org, res, typ, plan, from, to); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into reservation_night (reservation_room_id, organization_id, date, price) select $1, $2, d::date, $3 from generate_series($4::date, $5::date - 1, '1 day') d`, rr, org, price, from, to); err != nil {
				return err
			}
			if promo == "" {
				return nil
			}
			_, err := tx.Exec(ctx, `insert into promo_use (id, organization_id, property_id, promo_code_id, code, reservation_id, discount, source, used_at)
				select $1, $2, $3, id, code, $4, $5, 'newsletter', $6 from promo_code where property_id = $3 and code = $7`, ids.New(), org, property, res, discount, at, promo)
			return err
		}
		for _, c := range []struct {
			code      string
			kind      string
			value     int
			used      int
			starts    string
			expires   string
			active    bool
			audience  string
			weekdays  int
			monthlyCp any
		}{
			{"SPRING15", "percent", 15, 0, "", "", true, "anyone", 0, 20},
			{"WELCOME", "percent", 5, 0, "", "", true, "past_guests", 0, nil},
			{"AUTUMN10", "percent", 10, 0, "", today.AddDate(0, 0, -20).Format("2006-01-02"), true, "anyone", 0, nil},
			{"NEWYEAR", "percent", 10, 0, today.AddDate(0, 0, 30).Format("2006-01-02"), "", true, "anyone", 0, nil},
		} {
			if _, err := tx.Exec(ctx, `insert into promo_code (id, organization_id, property_id, code, kind, value, used, active, audience, weekdays, starts_on, expires_on, monthly_cap)
				values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, nullif($11, '')::date, nullif($12, '')::date, $13)`,
				ids.New(), org, property, c.code, c.kind, c.value, c.used, c.active, c.audience, c.weekdays, c.starts, c.expires, c.monthlyCp); err != nil {
				return err
			}
		}
		monday := today.AddDate(0, 0, -((int(today.Weekday())+6)%7)-70) // a Monday, 10 weeks back
		for i := 0; i < 6; i++ {
			d := monday.AddDate(0, 0, 7*i+1) // a Tuesday
			// fill the type: the booking site sells at the third-last room, then a direct guest takes the last ones
			for k := 0; k < max(rooms-2, 1); k++ {
				if err := sell(d, 1, "website", 10000, k, "", 0); err != nil {
					return err
				}
			}
			if err := sell(d, 1, "booking_com", 8000, 20, "", 0); err != nil {
				return err
			}
			if err := sell(d, 1, "website", 12000, 21, "", 0); err != nil {
				return err
			}
		}
		for i := 0; i < 4; i++ { // single-night Friday stays
			if err := sell(monday.AddDate(0, 0, 7*i+4), 1, "website", 9000, 5, "", 0); err != nil {
				return err
			}
		}
		for i := 0; i < 12; i++ { // stays booked with SPRING15 and with WELCOME
			code := "SPRING15"
			if i%4 == 3 {
				code = "WELCOME"
			}
			if err := sell(monday.AddDate(0, 0, 7*(i%9)+2), 2, "website", 10000, 6+i, code, 1500); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update promo_code c set used = (select count(*) from promo_use u where u.promo_code_id = c.id) where property_id = $1`, property); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into yield_rule (id, organization_id, property_id, kind, room_type_id, value, percent, active) values ($1, $2, $3, 'auto_close', $4, $5, 0, true)`,
			ids.New(), org, property, typ, max(rooms-1, 1))
		return err
	})
}
