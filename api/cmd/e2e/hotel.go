package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/rooms"
)

// seedHotel gives the sample hotel two room types, six rooms, prices for the next 200 days and two bookings,
// dated from today so the browser tests always find them on the calendar.
func seedHotel(ctx context.Context, pool *pgxpool.Pool, org, property uuid.UUID) {
	must := func(err error) {
		if err != nil {
			log.Fatal(err)
		}
	}
	now := time.Now().UTC()
	// The sample hotel is in Ho Chi Minh City, so its day starts seven hours before the UTC day.
	local := now.In(time.FixedZone("ICT", 7*3600))
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	var owner, desk uuid.UUID
	must(db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		u, err := account.ByEmail(ctx, tx, "owner@hotel.com")
		owner = u.ID
		if err != nil {
			return err
		}
		l, err := account.ByEmail(ctx, tx, "lan@hotel.com")
		desk = l.ID
		return err
	}))
	who := audit.WithWho(ctx, audit.Who{UserID: owner, OrgID: org, PropertyID: property, Role: "owner"})

	type plan struct{ typeID, planID uuid.UUID }
	var plans []plan
	must(db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		for _, t := range []struct {
			name    string
			base    int
			max     int
			price   int64
			numbers []string
			floor   int
		}{
			{"Deluxe", 2, 3, 12000, []string{"101", "102", "103", "104", "105", "106", "107", "108", "109", "110", "111", "112", "113", "114", "115", "116", "117", "118", "119", "120", "121", "122", "123", "124", "125", "126", "127", "128", "129", "130", "131", "132", "133", "134", "135", "136", "137", "138", "139", "140", "141", "142", "143", "144", "145", "146", "147", "148", "149", "150", "151", "152", "153", "154", "155", "156", "157", "158", "159", "160"}, 1},
			{"Suite", 2, 4, 30000, []string{"201", "202"}, 2},
		} {
			typeID, planID := ids.New(), ids.New()
			if _, err := tx.Exec(ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, extra_adult_price, extra_child_price, created_at) values ($1, $2, $3, $4, $5, $6, 2000, 1000, $7)`,
				typeID, org, property, t.name, t.base, t.max, now); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update room_type set size_m2 = $2, beds = '1 king bed', amenities = array['Wi-Fi', 'Air conditioning'] where id = $1`, typeID, 8*t.max); err != nil {
				return err
			}
			for _, n := range t.numbers {
				if _, err := tx.Exec(ctx, `insert into room (id, organization_id, property_id, room_type_id, number, floor, created_at) values ($1, $2, $3, $4, $5, $6, $7)`, ids.New(), org, property, typeID, n, t.floor, now); err != nil {
					return err
				}
			}
			if err := rooms.EnsureInventory(ctx, tx, org, typeID, today); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into payment_type (property_id, kind, organization_id, enabled, bank_details) select $1, k, $2, true, 'IBAN VN00 0000' from unnest(array['hotel', 'bank_transfer', 'card']) k on conflict do nothing`, property, org); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, free_cancel_until_days, late_cancel_penalty, created_at) values ($1, $2, $3, $4, 'Flexible', 2, 'first_night', $5)`, planID, org, property, typeID, now); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx,
				`insert into rate (rate_plan_id, date, organization_id, price) select $1, d::date, $2, $3 from generate_series($4::date, $4::date + 200, interval '1 day') d`, planID, org, t.price, today); err != nil {
				return err
			}
			plans = append(plans, plan{typeID, planID})
		}
		return nil
	}))
	book := func(name, email string, from, to time.Time) {
		must(db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
			_, err := booking.Create(who, tx, org, property, booking.CreateInput{
				Guest: booking.GuestInput{Name: name, Email: email, Phone: "+84 90 000 0000"},
				Rooms: []booking.RoomRequest{{RoomTypeID: plans[0].typeID, RatePlanID: plans[0].planID, From: from.Format("2006-01-02"), To: to.Format("2006-01-02"), Adults: 2}},
			}, now)
			return err
		}))
	}
	book("Ana Reyes", "ana@example.com", today, today.AddDate(0, 0, 2))
	book("Ben Carter", "ben@example.com", today.AddDate(0, 0, 3), today.AddDate(0, 0, 5))
	// HOTEL_DEMO=1 adds a working day on top, so a person can judge every screen with data in it.
	if os.Getenv("HOTEL_DEMO") == "1" {
		must(populateDemo(ctx, pool, org, property, owner, desk, today, now))
		must(seedMeals(ctx, pool, org, property))
		must(seedSources(ctx, pool, org, property, owner, today))
		must(seedLongStay(ctx, pool, org, property, desk, today))
		must(seedHistory(ctx, pool, org, property, owner, today))
		must(populateSchedule(ctx, pool, org, property, today))
		fmt.Println("added the demo day")
	}
	fmt.Println("seeded the sample hotel")
}
