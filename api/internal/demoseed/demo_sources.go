package demoseed

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
)

// SeedSources gives the sales screens three months of bookings from six sources, in the numbers of the design
// (revenue in millions of dong by month, nights over the period, cancelled bookings). Running it twice changes nothing.
func SeedSources(ctx context.Context, pool *pgxpool.Pool, org, property, owner uuid.UUID, today time.Time) error {
	who := audit.WithWho(ctx, audit.Who{UserID: owner, OrgID: org, PropertyID: property, Role: "owner"})
	return db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		var done bool
		if err := tx.QueryRow(who, `select exists (select 1 from reservation where property_id = $1 and code like 'SRC-%')`, property).Scan(&done); err != nil || done {
			return err
		}
		var typeID, planID uuid.UUID
		if err := tx.QueryRow(who, `select rt.id, rp.id from room_type rt join rate_plan rp on rp.room_type_id = rt.id where rt.property_id = $1 order by rt.created_at limit 1`, property).Scan(&typeID, &planID); err != nil {
			return err
		}
		for _, c := range []struct {
			name, kind string
			bp         int
		}{{"Booking.com", "booking_site", 1800}, {"Agoda", "booking_site", 1500}, {"Saigon Tours", "tour_agency", 1200}, {"Acme Travel", "corporate", 0}} {
			if _, err := tx.Exec(who, `insert into sales_channel (id, organization_id, property_id, name, kind, commission_bp) values ($1, $2, $3, $4, $5, $6)`, uuid.New(), org, property, c.name, c.kind, c.bp); err != nil {
				return err
			}
		}
		first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
		for _, s := range []struct {
			code, source string
			month        [3]int64 // revenue in millions of dong, two months back to this month
			nights       int
			cancelled    int
		}{
			{"BKG", "booking_com", [3]int64{290, 282, 250}, 445, 3},
			{"WEB", "website", [3]int64{185, 218, 232}, 365, 0},
			{"AGO", "agoda", [3]int64{150, 146, 129}, 250, 4},
			{"DSK", "direct", [3]int64{123, 127, 121}, 210, 0},
			{"ACM", "acme_travel", [3]int64{70, 82, 86}, 145, 1},
			{"SGT", "saigon_tours", [3]int64{62, 55, 43}, 105, 3},
		} {
			for m := 0; m < 3; m++ {
				for i, day := range []int{3, 9, 14, 19} {
					campaign := ""
					if s.source == "website" && i%2 == 0 {
						campaign = "welcome10"
					}
					err := seedBooking(who, tx, org, property, typeID, planID, fmt.Sprintf("SRC-%s%d%d", s.code, m, i), s.source, "confirmed", campaign,
						s.month[m]*1_000_000/4, s.nights/12+b2i(m*4+i < s.nights%12), first.AddDate(0, m-2, day-1), today)
					if err != nil {
						return err
					}
				}
			}
			for i := 0; i < s.cancelled; i++ {
				if err := seedBooking(who, tx, org, property, typeID, planID, fmt.Sprintf("SRC-%sX%d", s.code, i), s.source, "cancelled", "", 3_000_000, 1, first.AddDate(0, i%3-2, 7), today); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func seedBooking(ctx context.Context, tx pgx.Tx, org, property, typeID, planID uuid.UUID, code, source, status, campaign string, total int64, nights int, at, today time.Time) error {
	rate := total / int64(max(1, nights)) / 1000 * 1000 // before a running stay is cut short, so its nights keep a room's price
	// A stay with no room cannot be checked in: one that has begun is a past stay, so it must not wait at the desk or be due out today.
	if status == "confirmed" && !at.After(today) {
		status = "checked_out"
		nights = max(1, min(nights, int(today.Sub(at).Hours()/24)-1))
		if latest := today.AddDate(0, 0, -1-nights); at.After(latest) {
			at = latest
		}
	}
	var n int // imported stays so far
	if err := tx.QueryRow(ctx, `select count(*) from reservation where property_id = $1 and code like 'SRC-%'`, property).Scan(&n); err != nil {
		return err
	}
	guest, res := uuid.New(), uuid.New()
	if _, err := tx.Exec(ctx, `insert into guest (id, organization_id, name, created_at) values ($1, $2, $3, $4)`, guest, org, sourceFirst[n%12]+" "+sourceLast[(n+n/12)%12], today); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `insert into reservation (id, organization_id, property_id, code, guest_id, source_channel, status, total, currency, created_at, utm_campaign)
		values ($1, $2, $3, $4, $5, $6, $7, $8, 'VND', $9, $10)`, res, org, property, code, guest, source, status, total, today, campaign); err != nil {
		return err
	}
	room := uuid.New()
	if _, err := tx.Exec(ctx, `insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults, active)
		values ($1, $2, $3, $4, $5, daterange($6::date, $7::date), 2, $8)`, room, org, res, typeID, planID, at, at.AddDate(0, 0, nights), status != "cancelled"); err != nil {
		return err
	}
	// The reports add up room nights, not stay totals.
	_, err := tx.Exec(ctx, `insert into reservation_night (reservation_room_id, organization_id, date, price) select $1, $2, d::date, $3 from generate_series($4::date, $5::date, '1 day') d`,
		room, org, rate, at, at.AddDate(0, 0, nights-1))
	return err
}

var sourceFirst = []string{"Anna", "Minh", "Lucas", "Yuki", "Emma", "Hoa", "David", "Mina", "Carlos", "Linh", "Oliver", "Chen"}
var sourceLast = []string{"Schmidt", "Tran", "Martin", "Sato", "Wilson", "Nguyen", "Cohen", "Kim", "Ruiz", "Pham", "Brown", "Wei"}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
