package demoseed

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/rooms"
)

// SeedLongStay adds two long stay plans and three guests in the house: paid up, late, and one billed by meter.
// Amounts are whole VND. Running it twice changes nothing, and it removes nothing.
func SeedLongStay(ctx context.Context, pool *pgxpool.Pool, org, property, desk uuid.UUID, today time.Time) error {
	who := audit.WithWho(ctx, audit.Who{UserID: desk, OrgID: org, PropertyID: property, Role: "front_desk"})
	// Noon at the hotel (UTC+7) on the day n days from today.
	at := func(n int) time.Time { return today.AddDate(0, 0, n).Add(5 * time.Hour) }
	date := func(n int) string { return today.AddDate(0, 0, n).Format("2006-01-02") }
	return db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		var done bool
		if err := tx.QueryRow(who, `select exists (select 1 from rate_plan where property_id = $1 and name = 'Monthly all-in')`, property).Scan(&done); err != nil || done {
			return err
		}
		var typeID uuid.UUID
		if err := tx.QueryRow(who, `select id from room_type where property_id = $1 order by created_at, name limit 1`, property).Scan(&typeID); err != nil {
			return err
		}
		// Plans and meter prices have no function outside their HTTP handlers, so they are inserted as the handlers do.
		allIn, apartment := ids.New(), ids.New()
		for _, p := range []struct {
			id            uuid.UUID
			name, model   string
			rent, clean   int64
			includes      string
			monthlyExtras string
		}{
			{allIn, "Monthly all-in", "all_in", 11_000_000, 300_000, "Electricity, water, Wi-Fi and weekly cleaning", `[]`},
			{apartment, "Monthly apartment", "mini_apartment", 8_000_000, 300_000, "Weekly cleaning", `[{"name":"Internet","price":250000,"optional":false}]`},
		} {
			if _, err := tx.Exec(who, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, created_at) values ($1, $2, $3, $4, $5, $6)`,
				p.id, org, property, typeID, p.name, at(-60)); err != nil {
				return err
			}
			if _, err := tx.Exec(who, `insert into long_stay_plan (rate_plan_id, organization_id, model, monthly_rent, deposit_months, cleaning_fee, clean_every_days, due_days, includes, monthly_extras)
				values ($1, $2, $3, $4, 1, $5, 7, 5, $6, $7::jsonb)`, p.id, org, p.model, p.rent, p.clean, p.includes, p.monthlyExtras); err != nil {
				return err
			}
		}
		for kind, milli := range map[string]int64{"electricity": 3_500_000, "water": 18_000_000} {
			if _, err := tx.Exec(who, `insert into tariff (id, organization_id, property_id, meter_kind, effective_from, price_milli) values ($1, $2, $3, $4, $5::date, $6)
				on conflict (property_id, meter_kind, effective_from) do nothing`, ids.New(), org, property, kind, date(-90), milli); err != nil {
				return err
			}
		}
		// The highest numbered free rooms, away from the rooms the demo day uses.
		rows, err := tx.Query(who, `select r.id from room r where r.room_type_id = $1 and r.status = 'clean'
			and not exists (select 1 from reservation_room rr where rr.room_id = r.id and rr.active and upper(rr.stay) > $2::date) order by r.number desc limit 3`, typeID, date(-60))
		if err != nil {
			return err
		}
		free, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for i, g := range []struct {
			name, email string
			plan        uuid.UUID
			arrived     int // days from today
			paid        int // of the 2 months sent
		}{
			{"Kenji Mori", "kenji.mori@example.com", allIn, -45, 2},
			{"Sophie Martin", "sophie.martin@example.com", allIn, -38, 1},
			{"Park Ji-woo", "park.jiwoo@example.com", apartment, -33, 1},
		} {
			if i >= len(free) {
				break
			}
			arrived := at(g.arrived)
			if err := rooms.EnsureInventory(who, tx, org, typeID, today.AddDate(0, 0, g.arrived)); err != nil {
				return err
			}
			res, err := booking.Create(who, tx, org, property, booking.CreateInput{
				Guest: booking.GuestInput{Name: g.name, Email: g.email, Phone: "+84 90 000 0000"},
				Rooms: []booking.RoomRequest{{RoomTypeID: typeID, RatePlanID: g.plan, From: date(g.arrived), To: date(g.arrived + 90), Adults: 1}},
			}, arrived)
			if err != nil {
				return err
			}
			if err := booking.Assign(who, tx, property, res.ID, free[i], nil, false, ""); err != nil {
				return err
			}
			if err := booking.CheckIn(who, tx, org, property, res.ID, arrived); err != nil {
				return err
			}
			folioID, _, err := folio.Ensure(who, tx, org, property, res.ID, arrived)
			if err != nil {
				return err
			}
			var deposit int64
			if err := tx.QueryRow(who, `select deposit from long_stay where reservation_id = $1`, res.ID).Scan(&deposit); err != nil {
				return err
			}
			if _, err := folio.TakeDeposit(who, tx, org, property, res.ID, desk, "bank_transfer", deposit, "Deposit", arrived); err != nil {
				return err
			}
			if g.plan == apartment {
				// Readings at arrival and on the last night of month 1, which month 2 bills.
				for kind, values := range map[string][2]float64{"electricity": {1240, 1385}, "water": {312, 318.5}} {
					meter := ids.New()
					if err := tx.QueryRow(who, `insert into meter (id, organization_id, room_id, kind) values ($1, $2, $3, $4)
						on conflict (room_id, kind) do update set kind = excluded.kind returning id`, meter, org, free[i], kind).Scan(&meter); err != nil {
						return err
					}
					for n, day := range []int{g.arrived, g.arrived + 29} {
						if _, err := tx.Exec(who, `insert into meter_reading (id, organization_id, meter_id, read_on, value, taken_by, taken_at) values ($1, $2, $3, $4::date, $5, $6, $7)
							on conflict (meter_id, read_on) do nothing`, ids.New(), org, meter, date(day), values[n], desk, at(day)); err != nil {
							return err
						}
					}
				}
			}
			rows, err := tx.Query(who, `select id from billing_period where reservation_id = $1 order by seq limit 2`, res.ID)
			if err != nil {
				return err
			}
			months, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil {
				return err
			}
			// Each month is sent on its first day, the way the desk's send bill action does it.
			for n, month := range months {
				sent := at(g.arrived + 30*n)
				if err := longstay.Draft(who, tx, month); err != nil {
					return err
				}
				if _, err := longstay.PostMeterLines(who, tx, org, month, sent); err != nil {
					return err
				}
				if _, err := tx.Exec(who, `update billing_period set status = 'open', issued_at = $2 where id = $1`, month, sent); err != nil {
					return err
				}
				if n >= g.paid {
					continue
				}
				owed, err := longstay.Owed(who, tx, folioID, &month)
				if err != nil {
					return err
				}
				if _, err := folio.AddPayment(who, tx, org, property, folioID, desk, "bank_transfer", owed, "Monthly bill", sent); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
