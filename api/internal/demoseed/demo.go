package demoseed

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/rooms"
)

// PopulateDemo gives a hotel that has room types, rooms and prices a working day to look at: arrivals with and
// without a room, guests in the house, balances owing, a waiting refund, guest messages, dirty rooms, tickets,
// a lost item and reviews. Every screen can then be judged with data in it. Running it twice changes nothing.
func PopulateDemo(ctx context.Context, pool *pgxpool.Pool, org, property, owner, desk uuid.UUID, today, now time.Time) error {
	who := audit.WithWho(ctx, audit.Who{UserID: owner, OrgID: org, PropertyID: property, Role: "owner"})
	deskWho := audit.WithWho(ctx, audit.Who{UserID: desk, OrgID: org, PropertyID: property, Role: "front_desk"})
	var done bool
	if err := db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(who, `select exists (select 1 from guest where name = 'Cy Dao')`).Scan(&done)
	}); err != nil || done {
		return err
	}
	type plan struct{ typeID, planID uuid.UUID }
	var plans []plan
	if err := db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		rows, err := tx.Query(who, `select rt.id, rp.id from room_type rt join rate_plan rp on rp.room_type_id = rt.id where rt.property_id = $1 order by rt.created_at, rt.name`, property)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p plan
			if err := rows.Scan(&p.typeID, &p.planID); err != nil {
				return err
			}
			plans = append(plans, p)
		}
		return rows.Err()
	}); err != nil {
		return err
	}
	if len(plans) == 0 {
		return fmt.Errorf("demo: the hotel has no room type with a rate plan")
	}
	// A late check-out fee, so the fee preview can be shown with the demo hotel.
	if err := db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		_, err := tx.Exec(who, `update property set late_checkout_fee = 3000 where id = $1`, property)
		return err
	}); err != nil {
		return err
	}
	day := func(n int) time.Time { return today.AddDate(0, 0, n) }
	run := func(f func(tx pgx.Tx) error) error { return db.WithOrg(who, pool, org, f) }
	// Bookings, payments, refunds, check-ins and check-outs are front desk work, so they are recorded as Lan's. Rooms, tickets and lost items stay with the owner.
	deskRun := func(f func(tx pgx.Tx) error) error { return db.WithOrg(deskWho, pool, org, f) }
	roomID := func(tx pgx.Tx, number string) (id uuid.UUID, err error) {
		err = tx.QueryRow(who, `select id from room where property_id = $1 and number = $2`, property, number).Scan(&id)
		return
	}

	// A working day needs more rooms than the bare sample hotel has, so the demo adds them and their inventory.
	for _, extra := range []struct {
		typ     int
		numbers []string
		floor   int
	}{{0, []string{"107", "108", "109", "110", "111", "112"}, 2}, {1, []string{"203", "204"}, 3}} {
		if err := run(func(tx pgx.Tx) error {
			for _, n := range extra.numbers {
				if _, err := tx.Exec(who, `insert into room (id, organization_id, property_id, room_type_id, number, floor, created_at)
					select $1, $2, $3, $4, $5, $6, $7 where not exists (select 1 from room where property_id = $3 and number = $5)`, ids.New(), org, property, plans[extra.typ%len(plans)].typeID, n, extra.floor, now); err != nil {
					return err
				}
			}
			return rooms.EnsureInventory(who, tx, org, plans[extra.typ%len(plans)].typeID, today)
		}); err != nil {
			return err
		}
	}

	// The guests who leave today arrived yesterday, so that night needs rooms and a price too.
	if err := run(func(tx pgx.Tx) error {
		for _, p := range plans {
			if err := rooms.EnsureInventory(who, tx, org, p.typeID, day(-1)); err != nil {
				return err
			}
			if _, err := tx.Exec(who, `insert into rate (rate_plan_id, date, organization_id, price) select rate_plan_id, $2, organization_id, price from rate where rate_plan_id = $1 and date = $3 on conflict do nothing`, p.planID, day(-1), today); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}

	// Every room starts clean; the day then makes some of them dirty.
	if err := run(func(tx pgx.Tx) error {
		_, err := tx.Exec(who, `update room set status = 'clean' where property_id = $1`, property)
		return err
	}); err != nil {
		return err
	}

	book := func(name, email string, typ, from, nights int) (id uuid.UUID, err error) {
		p := plans[typ%len(plans)]
		err = deskRun(func(tx pgx.Tx) error {
			r, e := booking.Create(deskWho, tx, org, property, booking.CreateInput{
				Guest: booking.GuestInput{Name: name, Email: email, Phone: "+84 90 000 0000"},
				Rooms: []booking.RoomRequest{{RoomTypeID: p.typeID, RatePlanID: p.planID, From: day(from).Format("2006-01-02"), To: day(from + nights).Format("2006-01-02"), Adults: 2}},
			}, now.AddDate(0, 0, min(from, 0))) // a stay that began earlier was also booked then
			id = r.ID
			return e
		})
		return
	}
	assign := func(id uuid.UUID, number string) error {
		return deskRun(func(tx pgx.Tx) error {
			rid, err := roomID(tx, number)
			if err != nil {
				return err
			}
			return booking.Assign(deskWho, tx, property, id, rid, nil, false, "")
		})
	}
	pay := func(id uuid.UUID, method string, percent int64) (payment uuid.UUID, err error) {
		err = deskRun(func(tx pgx.Tx) error {
			fid, _, e := folio.Ensure(deskWho, tx, org, property, id, now)
			if e != nil {
				return e
			}
			bal, _, e := folio.Balance(deskWho, tx, org, property, id, now)
			if e != nil {
				return e
			}
			payment, e = folio.AddPayment(deskWho, tx, org, property, fid, desk, method, bal*percent/100, "", now)
			return e
		})
		return
	}
	step := func(f func(ctx context.Context, tx pgx.Tx, org, property, id uuid.UUID, now time.Time) error, id uuid.UUID) error {
		return deskRun(func(tx pgx.Tx) error { return f(deskWho, tx, org, property, id, now) })
	}

	// these guests leave on their last night, so there is no rent to confirm
	checkOut := func(ctx context.Context, tx pgx.Tx, org, property, id uuid.UUID, now time.Time) error {
		_, _, err := booking.CheckOut(ctx, tx, org, property, id, booking.Leaving{Confirm: true}, now)
		return err
	}

	// Arriving today: one with no room and nothing paid, one ready and paid, one with a room that still owes.
	cy, err := book("Cy Dao", "cy.dao@example.com", 0, 0, 2)
	if err != nil {
		return err
	}
	dara, err := book("Dara Pham", "dara.pham@example.com", 0, 0, 2)
	if err != nil {
		return err
	}
	eli, err := book("Eli Tran", "eli.tran@example.com", 0, 0, 3)
	if err != nil {
		return err
	}
	if err := assign(dara, "104"); err != nil {
		return err
	}
	if _, err := pay(dara, "card_terminal", 100); err != nil {
		return err
	}
	if err := assign(eli, "103"); err != nil {
		return err
	}
	// In the house: one paid, one with half still owing.
	fay, err := book("Fay Nguyen", "fay.nguyen@example.com", 0, 0, 2)
	if err != nil {
		return err
	}
	hana, err := book("Hana Kim", "hana.kim@example.com", 1, 0, 3)
	if err != nil {
		return err
	}
	for _, g := range []struct {
		id     uuid.UUID
		number string
	}{{fay, "101"}, {hana, "201"}} {
		if err := assign(g.id, g.number); err != nil {
			return err
		}
		if err := step(booking.CheckIn, g.id); err != nil {
			return err
		}
	}
	if _, err := pay(fay, "cash", 100); err != nil {
		return err
	}
	if _, err := pay(hana, "cash", 50); err != nil {
		return err
	}
	// Later arrivals, and one booking that was cancelled.
	ivan, err := book("Ivan Petrov", "ivan.petrov@example.com", 0, 3, 2)
	if err != nil {
		return err
	}
	jun, err := book("Jun Park", "jun.park@example.com", 1, 7, 3)
	if err != nil {
		return err
	}
	if _, err := book("Kara Smith", "kara.smith@example.com", 0, 10, 4); err != nil {
		return err
	}
	mona, err := book("Mona Ali", "mona.ali@example.com", 0, 5, 2)
	if err != nil {
		return err
	}
	if err := step(booking.Cancel, mona); err != nil {
		return err
	}
	// A no-show, and three guests who already left, each with a payment.
	noor, err := book("Noor Haddad", "noor.haddad@example.com", 0, 0, 1)
	if err != nil {
		return err
	}
	if err := step(booking.NoShow, noor); err != nil {
		return err
	}
	var left, leftPay []uuid.UUID
	// Gone by 8 am hotel time, so a hotel seeded in the afternoon charges them no late fee.
	leftAt := today.Add(time.Hour)
	if now.Before(leftAt) {
		leftAt = now
	}
	for i, g := range []struct{ name, email, number string }{{"Liam Chen", "liam.chen@example.com", "102"}, {"Pia Novak", "pia.novak@example.com", "105"}, {"Quinn Ward", "quinn.ward@example.com", "106"}} {
		id, err := book(g.name, g.email, 0, -1, 1)
		if err != nil {
			return err
		}
		if err := assign(id, g.number); err != nil {
			return err
		}
		if err := step(booking.CheckIn, id); err != nil {
			return err
		}
		p, err := pay(id, []string{"cash", "card_terminal", "bank_transfer"}[i], 100)
		if err != nil {
			return err
		}
		if err := deskRun(func(tx pgx.Tx) error { return checkOut(deskWho, tx, org, property, id, leftAt) }); err != nil {
			return err
		}
		left, leftPay = append(left, id), append(leftPay, p)
	}
	// A small refund that was done at once, and a larger one that waits for a manager.
	if err := deskRun(func(tx pgx.Tx) error {
		if _, _, err := folio.Refund(deskWho, tx, org, property, leftPay[0], desk, access.FrontDesk, 3000, "extra night charged by mistake", now); err != nil {
			return err
		}
		_, _, err := folio.Refund(deskWho, tx, org, property, leftPay[1], desk, access.FrontDesk, 9000, "guest unhappy with the room", now)
		return err
	}); err != nil {
		return err
	}

	// Guest messages: two guests wait for an answer, one was answered, one thread is old.
	for _, m := range []struct {
		res    uuid.UUID
		sender string
		body   string
		ago    time.Duration
	}{
		{cy, "guest", "Can we check in early? Our flight lands at 9.", 40 * time.Minute},
		{eli, "guest", "Is there parking for a small car?", 3 * time.Hour},
		{eli, "staff", "Yes, there is free parking behind the hotel.", 2 * time.Hour},
		{ivan, "guest", "Could you add a baby cot to the room?", 2 * time.Hour},
		{jun, "guest", "We may arrive after midnight. Is that fine?", 50 * time.Hour},
	} {
		if err := run(func(tx pgx.Tx) error {
			_, err := tx.Exec(who, `insert into guest_message (id, organization_id, property_id, reservation_id, sender, body, created_at) values ($1, $2, $3, $4, $5, $6, $7)`, ids.New(), org, property, m.res, m.sender, m.body, now.Add(-m.ago))
			return err
		}); err != nil {
			return err
		}
	}
	// A note on a stay, reviews of the guests who left, and the rooms the day left in different states.
	if err := run(func(tx pgx.Tx) error {
		if _, err := tx.Exec(who, `insert into note (id, organization_id, property_id, reservation_id, author_id, body, created_at) values ($1, $2, $3, $4, $5, $6, $7)`,
			ids.New(), org, property, cy, owner, "Arriving on a night flight. Asked for a quiet room on a high floor.", now.Add(-26*time.Hour)); err != nil {
			return err
		}
		for i, r := range []struct {
			rating  int
			comment string
			reply   string
		}{{5, "Clean room, friendly desk, easy check-in.", ""}, {4, "Good stay. The air conditioner was loud at night.", "Thank you. We have asked our engineer to check it."}, {2, "The room was not ready when we arrived.", ""}} {
			name := []string{"Liam Chen", "Pia Novak", "Quinn Ward"}[i]
			if _, err := tx.Exec(who, `insert into review (id, organization_id, property_id, reservation_id, rating, comment, name, status, reply, created_at) values ($1, $2, $3, $4, $5, $6, $7, 'published', $8, $9)`,
				ids.New(), org, property, left[i], r.rating, r.comment, name, r.reply, now.Add(-time.Duration(i+1)*time.Hour)); err != nil {
				return err
			}
		}
		for _, s := range []struct{ number, status string }{{"101", "dirty"}, {"105", "dirty"}, {"106", "inspect"}, {"202", "out_of_order"}} {
			if _, err := tx.Exec(who, `update room set status = $2 where property_id = $1 and number = $3`, property, s.status, s.number); err != nil {
				return err
			}
		}
		for _, k := range []struct{ number, text, status string }{{"202", "Water leaking under the bathroom sink.", "open"}, {"104", "Bedside lamp flickers.", "in_progress"}, {"103", "Door lock was sticking, replaced.", "done"}} {
			if _, err := tx.Exec(who, `insert into maintenance_ticket (id, organization_id, property_id, room_id, description, status, created_by, created_at) select $1, $2, $3, id, $5, $6, $7, $8 from room where property_id = $3 and number = $4`,
				ids.New(), org, property, k.number, k.text, k.status, owner, now.Add(-24*time.Hour)); err != nil {
				return err
			}
		}
		_, err := tx.Exec(who, `insert into lost_item (id, organization_id, property_id, description, location, found_on, keep_until, status, owner_name, created_at, updated_at) values ($1, $2, $3, 'Black umbrella', 'Room 105', $4, ($4::date + 30), 'stored', 'Pia Novak', $5, $5)`, ids.New(), org, property, today, now)
		return err
	}); err != nil {
		return err
	}
	return seedPromoYield(ctx, pool, org, property, today, now)
}
