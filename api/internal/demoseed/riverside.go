package demoseed

import (
	"context"
	"fmt"
	"image/color"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/rooms"
)

type roomKind struct {
	test, name, desc string // test is the name the shared seed code looks for; name is what the visitor sees
	base, max        int
	price            int64
	size             int
	beds             string
	floor            int
	numbers          []string
	wall, floorC, ac color.RGBA
	look             string
}

func span(from, to int) (out []string) {
	for n := from; n <= to; n++ {
		out = append(out, fmt.Sprint(n))
	}
	return
}

var kinds = []roomKind{
	{"Deluxe", "Deluxe River View", "Corner room on the river side with a balcony, a king bed and a work desk.", 2, 3, 1_150_000, 32, "1 king bed", 1, span(101, 112),
		color.RGBA{236, 226, 208, 255}, color.RGBA{120, 90, 64, 255}, color.RGBA{54, 98, 118, 255}, "room"},
	{"Suite", "Riverside Suite", "Two rooms: a living room with a sofa and a bedroom with a king bed. Bath with a tub.", 2, 4, 2_250_000, 58, "1 king bed, 1 sofa bed", 2, span(201, 204),
		color.RGBA{228, 218, 224, 255}, color.RGBA{96, 70, 80, 255}, color.RGBA{140, 74, 96, 255}, "suite"},
	{"Standard", "Standard City View", "Quiet room facing the old town, with two single beds or one double, and a rain shower.", 2, 2, 780_000, 24, "2 single beds or 1 double", 3, span(301, 308),
		color.RGBA{232, 236, 232, 255}, color.RGBA{110, 100, 88, 255}, color.RGBA{86, 116, 96, 255}, "room"},
}

// Riverside builds the public demo hotel, Hotel Riverside Da Nang, in the demo organization and returns its ids. It reuses the sample
// data of the browser tests, so the demo shows the same screens filled in. Running it on a hotel that is already built changes nothing.
// It touches no other organization.
func Riverside(ctx context.Context, pool *pgxpool.Pool, now time.Time) (org, property uuid.UUID, err error) {
	if org, property, err = Accounts(ctx, pool); err != nil {
		return
	}
	var built bool
	if err = db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select exists (select 1 from room_type where property_id = $1)`, property).Scan(&built)
	}); err != nil || built {
		return
	}
	was := MailDomain
	MailDomain = DemoMailDomain
	defer func() { MailDomain = was }()

	local := now.In(time.FixedZone("ICT", 7*3600))
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	var owner, desk uuid.UUID
	if err = db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		o, e := account.ByEmail(ctx, tx, staffMail("owner"))
		if e != nil {
			return e
		}
		d, e := account.ByEmail(ctx, tx, staffMail("lan"))
		owner, desk = o.ID, d.ID
		return e
	}); err != nil {
		return
	}
	if err = structure(ctx, pool, org, property, today, now); err != nil {
		return
	}
	steps := []func() error{
		func() error { return PopulateDemo(ctx, pool, org, property, owner, desk, today, now) },
		func() error { return SeedMeals(ctx, pool, org, property) },
		func() error { return seedMealOrders(ctx, pool, org, property, owner, today) },
		func() error { return SeedSources(ctx, pool, org, property, owner, today) },
		func() error { return SeedLongStay(ctx, pool, org, property, desk, today) },
		func() error { return SeedHistory(ctx, pool, org, property, owner, today) },
		func() error { return PopulateSchedule(ctx, pool, org, property, today) },
		func() error { return SeedDuty(ctx, pool, org, property, now) },
		func() error { return futureBookings(ctx, pool, org, property, desk, today, now) },
		func() error { return presentation(ctx, pool, org, property, today) },
		func() error { return finishSite(ctx, pool, org, property) },
		func() error { return sharePayments(ctx, pool, org) },
	}
	for _, step := range steps {
		if err = step(); err != nil {
			return
		}
	}
	return
}

// structure makes the room types, rooms, prices and payment kinds, under the names the shared seed code looks for.
func structure(ctx context.Context, pool *pgxpool.Pool, org, property uuid.UUID, today, now time.Time) error {
	return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		for i, k := range kinds {
			typeID, planID := ids.New(), ids.New()
			if _, err := tx.Exec(ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, extra_adult_price, extra_child_price, size_m2, beds, amenities, created_at)
				values ($1, $2, $3, $4, $5, $6, 300000, 150000, $7, $8, array['Wi-Fi', 'Air conditioning', 'Minibar', 'Rain shower'], $9)`,
				typeID, org, property, k.test, k.base, k.max, k.size, k.beds, now.Add(time.Duration(i)*time.Millisecond)); err != nil {
				return err
			}
			for _, n := range k.numbers {
				if _, err := tx.Exec(ctx, `insert into room (id, organization_id, property_id, room_type_id, number, floor, created_at) values ($1, $2, $3, $4, $5, $6, $7)`,
					ids.New(), org, property, typeID, n, k.floor, now); err != nil {
					return err
				}
			}
			if err := rooms.EnsureInventory(ctx, tx, org, typeID, today); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, free_cancel_until_days, late_cancel_penalty, created_at)
				values ($1, $2, $3, $4, 'Flexible', 2, 'first_night', $5)`, planID, org, property, typeID, now); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into rate (rate_plan_id, date, organization_id, price)
				select $1, d::date, $2, $3 + case when extract(dow from d) in (5, 6) then $3 / 8 else 0 end from generate_series($4::date, $4::date + 200, interval '1 day') d`,
				planID, org, k.price, today); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `insert into payment_type (property_id, kind, organization_id, enabled, bank_details, deposit_percent)
			select $1, k, $2, true, case k when 'bank_transfer' then 'Vietcombank 0071 0012 3456, Hotel Riverside Da Nang Co., Ltd' else '' end, case k when 'bank_transfer' then 50 else 0 end from unnest(array['hotel', 'bank_transfer', 'card']) k on conflict do nothing`, property, org)
		return err
	})
}

// futureBookings adds bookings for the weeks to come, with deposits on some, so the calendar is not empty after the first week.
func futureBookings(ctx context.Context, pool *pgxpool.Pool, org, property, desk uuid.UUID, today, now time.Time) error {
	who := audit.WithWho(ctx, audit.Who{UserID: desk, OrgID: org, PropertyID: property, Role: "front_desk"})
	var plans []struct{ typ, plan uuid.UUID }
	if err := db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		rows, err := tx.Query(who, `select rt.id, rp.id from room_type rt join rate_plan rp on rp.room_type_id = rt.id where rt.property_id = $1 and rp.name = 'Flexible' order by rt.created_at, rt.name`, property)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p struct{ typ, plan uuid.UUID }
			if err := rows.Scan(&p.typ, &p.plan); err != nil {
				return err
			}
			plans = append(plans, p)
		}
		return rows.Err()
	}); err != nil || len(plans) == 0 {
		return err
	}
	for i, g := range []struct {
		name, email string
		in, nights  int
		deposit     int64
	}{
		{"Nguyen Thi Hanh", "hanh.nguyen@example.com", 4, 3, 50}, {"James Whitaker", "james.whitaker@example.com", 6, 5, 30},
		{"Sakura Tanaka", "sakura.tanaka@example.com", 9, 4, 100}, {"Pham Quoc Bao", "bao.pham@example.com", 12, 2, 0},
		{"Elena Rossi", "elena.rossi@example.com", 15, 6, 50}, {"Tran Minh Chau", "chau.tran@example.com", 18, 2, 0},
		{"Oliver Schmidt", "oliver.schmidt@example.com", 22, 7, 30}, {"Le Thu Ha", "ha.le@example.com", 27, 3, 50},
		{"Kim Min-jun", "minjun.kim@example.com", 33, 4, 100}, {"Sophie Laurent", "sophie.laurent@example.com", 41, 5, 0},
		{"Do Van Long", "long.do@example.com", 48, 2, 30}, {"Hannah Brooks", "hannah.brooks@example.com", 55, 6, 0},
	} {
		p := plans[(i*2+1)%len(plans)]
		err := db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
			r, err := booking.Create(who, tx, org, property, booking.CreateInput{
				Guest: booking.GuestInput{Name: g.name, Email: g.email, Phone: "+84 90 000 0000"},
				Rooms: []booking.RoomRequest{{RoomTypeID: p.typ, RatePlanID: p.plan, From: today.AddDate(0, 0, g.in).Format("2006-01-02"), To: today.AddDate(0, 0, g.in+g.nights).Format("2006-01-02"), Adults: 2}},
			}, now)
			if err != nil || g.deposit == 0 {
				return err
			}
			fid, _, err := folio.Ensure(who, tx, org, property, r.ID, now)
			if err != nil {
				return err
			}
			bal, _, err := folio.Balance(who, tx, org, property, r.ID, now)
			if err != nil {
				return err
			}
			_, err = folio.AddPayment(who, tx, org, property, fid, desk, "bank_transfer", bal*g.deposit/100, "", now)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// presentation renames the room types, adds the extras, the guest site, the texts, the photos, the channels and the other settings.
func presentation(ctx context.Context, pool *pgxpool.Pool, org, property uuid.UUID, today time.Time) error {
	return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		exec := func(q string, args ...any) error { _, err := tx.Exec(ctx, q, args...); return err }
		for _, k := range kinds {
			var typeID uuid.UUID
			if err := tx.QueryRow(ctx, `select id from room_type where property_id = $1 and name = $2`, property, k.test).Scan(&typeID); err != nil {
				return err
			}
			if err := exec(`update room_type set name = $2 where id = $1`, typeID, k.name); err != nil {
				return err
			}
			if err := exec(`insert into room_type_text (organization_id, property_id, room_type_id, locale, body) values ($1, $2, $3, 'en', $4)`, org, property, typeID, k.desc); err != nil {
				return err
			}
			if err := exec(`insert into property_photo (id, organization_id, property_id, kind, content_type, caption, data, room_type_id, width, height, cover)
				values ($1, $2, $3, 'room', 'image/jpeg', $4, $5, $6, 960, 640, true)`, ids.New(), org, property, k.name, scene(k.look, k.wall, k.floorC, k.ac), typeID); err != nil {
				return err
			}
			// A second rate plan: cheaper, no refund.
			planID := ids.New()
			if err := exec(`insert into rate_plan (id, organization_id, property_id, room_type_id, name, late_cancel_penalty, created_at)
				values ($1, $2, $3, $4, 'Non-refundable', 'full', now())`, planID, org, property, typeID); err != nil {
				return err
			}
			if err := exec(`insert into rate (rate_plan_id, date, organization_id, price) select $1, date, $2, price * 9 / 10 from rate
				where rate_plan_id = (select id from rate_plan where room_type_id = $3 and name = 'Flexible')`, planID, org, typeID); err != nil {
				return err
			}
		}
		for i, g := range []struct {
			kind, caption string
			wall, fl, ac  color.RGBA
		}{
			{"exterior", "Hotel Riverside on the Han River", color.RGBA{240, 232, 214, 255}, color.RGBA{60, 90, 120, 255}, color.RGBA{150, 110, 70, 255}},
			{"lobby", "The lobby", color.RGBA{232, 222, 200, 255}, color.RGBA{110, 84, 60, 255}, color.RGBA{160, 120, 70, 255}},
			{"restaurant", "Breakfast at the river restaurant", color.RGBA{238, 228, 210, 255}, color.RGBA{100, 76, 56, 255}, color.RGBA{120, 90, 60, 255}},
		} {
			if err := exec(`insert into property_photo (id, organization_id, property_id, kind, content_type, caption, data, width, height, cover)
				values ($1, $2, $3, 'gallery', 'image/jpeg', $4, $5, 960, 640, $6)`, ids.New(), org, property, g.caption, scene(g.kind, g.wall, g.fl, g.ac), i == 0); err != nil {
				return err
			}
		}
		for _, x := range []struct {
			name, kind, unit string
			price            int64
		}{
			{"Airport transfer", "service", "each", 350_000}, {"Spa massage, 60 minutes", "service", "per_person", 450_000},
			{"Hoi An old town tour", "tour", "per_person", 900_000}, {"Late check-out until 4 pm", "service", "each", 300_000},
			{"Breakfast buffet", "service", "per_person_night", 120_000},
		} {
			if err := exec(`insert into extra (id, organization_id, property_id, name, kind, unit, price, created_at) values ($1, $2, $3, $4, $5, $6, $7, now())`, ids.New(), org, property, x.name, x.kind, x.unit, x.price); err != nil {
				return err
			}
		}
		for _, a := range []string{"wifi", "breakfast", "airport_shuttle", "spa", "restaurant", "air_conditioning", "front_desk_24h", "pool", "bar", "laundry"} {
			if err := exec(`insert into property_amenity (property_id, organization_id, code) values ($1, $2, $3) on conflict do nothing`, property, org, a); err != nil {
				return err
			}
		}
		for f, body := range map[string]string{
			"tagline":        "A quiet riverside hotel, ten minutes from the beach.",
			"description":    "Hotel Riverside Da Nang has 24 rooms on the Han River, a restaurant that serves breakfast until 10:30 and a front desk that is open all night. The dragon bridge and the night market are a short walk away.",
			"policies":       "Free cancellation up to 2 days before arrival. Later cancellations pay the first night. Children under 6 stay free in existing beds.",
			"checkIn":        "Check-in from 2 pm. Early check-in on request.",
			"checkOut":       "Check-out by 11 am. Late check-out until 4 pm is available for a fee.",
			"children":       "Children are welcome. Cots are free, extra beds cost 150,000 VND a night.",
			"pets":           "Small pets are welcome in Standard rooms for 200,000 VND a night.",
			"smoking":        "All rooms are non-smoking. There is a smoking area on the terrace.",
			"houseRules":     "Quiet hours are from 10 pm to 7 am. Visitors are asked to leave by 10 pm.",
			"paymentDeposit": "We ask for 50 percent as a deposit by bank transfer. The rest is paid at check-out.",
		} {
			if err := exec(`insert into property_text (organization_id, property_id, locale, field, body) values ($1, $2, 'en', $3, $4)`, org, property, f, body); err != nil {
				return err
			}
		}
		if err := exec(`insert into property_brand (organization_id, property_id, color, theme) values ($1, $2, '#36627A', 'elegant')
			on conflict (property_id) do update set theme = 'elegant', color = '#36627A'`, org, property); err != nil {
			return err
		}
		if err := exec(`insert into kiosk_settings (property_id, organization_id, enabled, rules, key_text, wifi_name, wifi_password, breakfast)
			values ($1, $2, false, 'Quiet hours 10 pm to 7 am. No smoking in rooms. Please keep the balcony door closed when the air conditioning is on.',
			'Your key card is at the front desk. Room doors open with the card. The lift needs the card too.', 'Riverside Guest', 'riverside2026',
			'Breakfast is served from 6:30 to 10:30 in the restaurant on the ground floor.')
			on conflict (property_id) do nothing`, property, org); err != nil {
			return err
		}
		if err := exec(`insert into meal_slot (property_id, organization_id, slot, starts, ends) values ($1, $2, 'breakfast', '06:30', '10:30')
			on conflict (property_id, slot) do update set starts = excluded.starts, ends = excluded.ends`, property, org); err != nil {
			return err
		}
		if err := exec(`update property set late_checkout_fee = 300000, check_out_time = '11:00', checkout_cutoff = '11:00' where id = $1`, property); err != nil {
			return err
		}
		if err := exec(`insert into hotel_rules (property_id, organization_id, country, vat_percent) select id, organization_id, 'VN', vat_percent from property where id = $1 on conflict (property_id) do nothing`, property); err != nil {
			return err
		}
		// Channels show as connected. The "fake" provider never calls anything outside.
		conn := ids.New()
		if err := exec(`insert into channel_connection (id, organization_id, property_id, mode, provider, external_hotel_id, enabled, created_at)
			values ($1, $2, $3, 'channel_manager', 'fake', 'DEMO-RIVERSIDE', true, now())`, conn, org, property); err != nil {
			return err
		}
		return exec(`insert into channel_map (connection_id, organization_id, room_type_id, rate_plan_id, external_room_id, external_rate_id)
			select $1, $2, rt.id, rp.id, 'R' || row_number() over (order by rt.created_at), 'P1' from room_type rt join rate_plan rp on rp.room_type_id = rt.id and rp.name = 'Flexible' where rt.property_id = $3`, conn, org, property)
	})
}

// sharePayments credits about a third of the seeded payments to the manager, as a hotel's desk and manager both take money.
func sharePayments(ctx context.Context, pool *pgxpool.Pool, org uuid.UUID) error {
	var mai uuid.UUID
	if err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		m, e := account.ByEmail(ctx, tx, staffMail("mai"))
		mai = m.ID
		return e
	}); err != nil {
		return err
	}
	return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update payment set taken_by = $1 where get_byte(decode(substr(md5(id::text), 1, 2), 'hex'), 0) % 3 = 0`, mai)
		return err
	})
}
