package meals

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/ids"
)

// Count is how many portions of a dish one room has on one date and meal time.
type Count struct {
	Date, Slot        string
	DishID            uuid.UUID
	Dish, Room        string
	Included, Ordered int
}

// copyPackage keeps the package as sold. prefer is the meal plan's default dish, nil for a room offer.
func copyPackage(ctx context.Context, tx pgx.Tx, reservation, room, extra uuid.UUID, source string, item int, offer, prefer *uuid.UUID, day string, perPerson bool) error {
	_, err := tx.Exec(ctx, `insert into reservation_meal (organization_id, property_id, reservation_id, reservation_room_id, source, item, offer_id, extra_id,
			position, dish_id, item_name, item_cost, quantity, choice, is_default, slot, day, per_person, ordered)
		select e.organization_id, e.property_id, $1, $2, $4, $5, $6, e.id, p.position, p.dish_id, p.item_name, p.item_cost, p.quantity, p.choice,
			case when p.choice > 0 and p.choice = (select x.choice from package_part x where x.extra_id = e.id and x.dish_id = $7 limit 1)
				then p.dish_id is not distinct from $7 else p.is_default end,
			coalesce(nullif(e.meal_slot, ''), case when e.category in ('breakfast', 'lunch') then e.category else 'dinner' end),
			$8, $9, $4 = 'offer' and e.category in ('birthday', 'anniversary')
		from package_part p join extra e on e.id = p.extra_id where e.id = $3`,
		reservation, room, extra, source, item, offer, prefer, day, perPerson)
	return err
}

// CopyPlan keeps the meals that the room's rate plan includes. A plan with no linked package includes none.
func CopyPlan(ctx context.Context, tx pgx.Tx, reservation, room, ratePlan uuid.UUID) error {
	var extra, dish uuid.UUID
	err := tx.QueryRow(ctx, `select l.extra_id, l.dish_id from meal_plan_package l join rate_plan p on p.property_id = l.property_id and p.meal_plan = l.meal_plan
		where p.id = $1`, ratePlan).Scan(&extra, &dish)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return copyPackage(ctx, tx, reservation, room, extra, "plan", 0, nil, &dish, "every", true)
}

// Sale is a room offer sold with 1 room of a booking.
type Sale struct {
	Org, Property, Reservation, Room uuid.UUID // Room is the reservation_room
	RatePlan, Offer, By              uuid.UUID
	Stay                             OfferStay
	Now                              time.Time
	LateReason                       string // needed for an occasion inside its notice
	Picks                            []Pick // dishes chosen from the "pick 1 of" groups
}

// SellOffer copies the offer's meals, makes the orders for its occasions and bills the added price.
// An offer that is not sold for this stay and rate plan is ErrNotOffered.
func SellOffer(ctx context.Context, tx pgx.Tx, s Sale) error {
	quote, err := OfferQuote(ctx, tx, s.Offer, s.Stay)
	if err != nil {
		return err
	}
	var name, model string
	var price int64
	if err := tx.QueryRow(ctx, `select o.name, o.price_model, o.added_price from room_offer o join room_offer_plan p on p.offer_id = o.id
		where o.id = $1 and p.rate_plan_id = $2`, s.Offer, s.RatePlan).Scan(&name, &model, &price); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotOffered
	} else if err != nil {
		return err
	}
	items, err := offerItems(ctx, tx, s.Offer)
	if err != nil {
		return err
	}
	perPerson := model == "person_night"
	for i, item := range items {
		if err := copyPackage(ctx, tx, s.Reservation, s.Room, item.PackageID, "offer", i, &s.Offer, nil, item.Day, perPerson); err != nil {
			return err
		}
	}
	cooked, included, err := readPicks(ctx, tx, s)
	if err != nil {
		return err
	}
	if err := orderOccasions(ctx, tx, s, items, cooked); err != nil {
		return err
	}
	for _, in := range included {
		if _, err := Order(ctx, tx, in); errors.As(err, new(refusal)) {
			return ErrChoice
		} else if err != nil {
			return err
		}
	}
	// Each package's tax shares add up to 100, so the added price is split evenly between the packages.
	rows, err := tx.Query(ctx, `select coalesce(p.vat_percent, pr.vat_percent), sum(p.price_share)::int from reservation_meal m
		join package_part p on p.extra_id = m.extra_id and p.position = m.position join property pr on pr.id = m.property_id
		where m.reservation_room_id = $1 and m.source = 'offer' and (m.choice = 0 or m.is_default) group by 1 order by 1`, s.Room)
	if err != nil {
		return err
	}
	var taxes []taxShare
	var rate, weight, hotelRate int
	if _, err := pgx.ForEachRow(rows, []any{&rate, &weight}, func() error {
		taxes = append(taxes, taxShare{rate, weight})
		return nil
	}); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `select vat_percent from property where id = $1`, s.Property).Scan(&hotelRate); err != nil {
		return err
	}
	quantity := 1
	if perPerson {
		quantity = (s.Stay.Adults + s.Stay.Children) * int(s.Stay.To.Sub(s.Stay.From).Hours()/24)
	}
	billed, err := bill(ctx, tx, OrderInput{Org: s.Org, Property: s.Property, Reservation: s.Reservation, PackageID: items[0].PackageID, Portions: quantity, By: s.By, Now: s.Now},
		name, extras.Priced{Price: price}, quote.Cost, taxes, hotelRate)
	if err != nil {
		return err
	}
	nights := 0 // a price per stay does not follow the nights
	if perPerson {
		nights = int(s.Stay.To.Sub(s.Stay.From).Hours() / 24)
	}
	_, err = tx.Exec(ctx, `update folio_line set offer_room = $2, offer_nights = $3 where id = any($1)`, billed, s.Room, nights)
	return err
}

// orderOccasions makes the order rows of the offer's birthday and anniversary packages. They are not charged on their own.
func orderOccasions(ctx context.Context, tx pgx.Tx, s Sale, items []offerItem, cooked map[pickKey][]orderLine) error {
	rules, err := Settings(ctx, tx, s.Property)
	if err != nil {
		return err
	}
	var zoneName string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, s.Property).Scan(&zoneName); err != nil {
		return err
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	rows, err := tx.Query(ctx, `select extra_id, item, slot, day, per_person, dish_id, quantity from reservation_meal
		where reservation_room_id = $1 and ordered and (choice = 0 or is_default) order by item, position`, s.Room)
	if err != nil {
		return err
	}
	type line struct {
		Extra     uuid.UUID
		Item      int
		Slot, Day string
		PerPerson bool
		Dish      *uuid.UUID
		Quantity  int
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[line])
	if err != nil {
		return err
	}
	for len(all) > 0 {
		first := all[0]
		n := slices.IndexFunc(all, func(l line) bool { return l.Item != first.Item })
		if n < 0 {
			n = len(all)
		}
		parts := all[:n]
		all = all[n:]
		dishes := slices.DeleteFunc(slices.Clone(parts), func(l line) bool { return l.Dish == nil })
		if len(dishes) == 0 { // items only, such as a cake
			dishes = []line{{Quantity: 1}}
		}
		times := 1
		if first.PerPerson {
			times = s.Stay.Adults + s.Stay.Children
		}
		at := items[first.Item].Time
		if at == "" {
			at = rules.Slots[slices.IndexFunc(rules.Slots, func(x Slot) bool { return x.Slot == first.Slot })].From
		}
		var notice *int
		var category string
		if err := tx.QueryRow(ctx, `select notice_hours, category from extra where id = $1`, first.Extra).Scan(&notice, &category); err != nil {
			return err
		}
		for night := s.Stay.From; night.Before(s.Stay.To); night = night.AddDate(0, 0, 1) {
			date, late := served(night, first.Slot), ""
			if insideNotice(s.Now, date, at, notice, zone) {
				if late = strings.TrimSpace(s.LateReason); late == "" {
					return NoticeError(*notice)
				}
			}
			if isOccasion(category) {
				if err := keepOccasion(ctx, tx, s.Org, s.Property, s.Reservation, first.Extra, date, at); err != nil {
					return err
				}
			}
			lines, picked := cooked[pickKey{first.Extra, date.Format(time.DateOnly)}]
			if !picked {
				for _, d := range dishes {
					lines = append(lines, orderLine{d.Dish, d.Quantity * times})
				}
			}
			var by *uuid.UUID // nil for a guest
			if s.By != uuid.Nil {
				by = &s.By
			}
			for _, d := range lines {
				if _, err := tx.Exec(ctx, `insert into meal_order (id, organization_id, property_id, reservation_id, extra_id, dish_id, date, slot, portions, source, entered_by, created_at, late_reason)
					values ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'offer', $10, $11, $12)`, ids.New(), s.Org, s.Property, s.Reservation, first.Extra, d.dish,
					date, first.Slot, d.portions, by, s.Now, late); err != nil {
					return err
				}
			}
			if first.Day == "arrival" {
				break
			}
		}
	}
	return nil
}

// served is the date a night's meal is eaten: breakfast comes the morning after.
func served(night time.Time, slot string) time.Time {
	if slot == "breakfast" {
		return night.AddDate(0, 0, 1)
	}
	return night
}

// portion is what 1 stay has of 1 dish for 1 meal.
type portion struct {
	Reservation                uuid.UUID
	Date                       time.Time
	Slot                       string
	Extra, Dish                uuid.UUID
	Room                       string
	Included, Ordered, Waiting int
	Order                      uuid.UUID // the order behind these portions, nil for what the booking includes
}

// included is what the bookings include, before anyone chooses: the fixed parts and the defaults. reservation nil is every stay.
func included(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time, reservation *uuid.UUID) (out []portion, groups map[[2]uuid.UUID]int, err error) {
	rules, err := Settings(ctx, tx, property)
	if err != nil {
		return nil, nil, err
	}
	rows, err := tx.Query(ctx, `select m.reservation_id, coalesce(x.number, ''), lower(rr.stay), upper(rr.stay), rr.adults, rr.children,
			m.extra_id, m.dish_id, m.quantity, m.choice, m.is_default, m.slot, m.day, m.per_person
		from reservation_meal m
		join reservation_room rr on rr.id = m.reservation_room_id and rr.active
		join reservation r on r.id = m.reservation_id and r.status not in ('cancelled', 'no_show')
		left join room x on x.id = rr.room_id
		where m.property_id = $1 and m.dish_id is not null and not m.ordered and ($4::uuid is null or m.reservation_id = $4)
			and rr.stay && daterange($2::date - 1, $3::date + 1)
		order by m.reservation_id, x.number, rr.id, m.source, m.item, m.position`, property, from, to, reservation)
	if err != nil {
		return nil, nil, err
	}
	var p portion
	var in, until time.Time
	var adults, children, quantity, choice int
	var isDefault, perPerson bool
	var day string
	groups = map[[2]uuid.UUID]int{} // (package, dish) to its "pick 1 of" number
	_, err = pgx.ForEachRow(rows, []any{&p.Reservation, &p.Room, &in, &until, &adults, &children, &p.Extra, &p.Dish, &quantity, &choice, &isDefault, &p.Slot, &day, &perPerson}, func() error {
		groups[[2]uuid.UUID{p.Extra, p.Dish}] = choice
		if choice > 0 && !isDefault {
			return nil
		}
		times := 1
		if perPerson {
			times = adults + children
			if p.Slot == "breakfast" && !rules.ChildrenBreakfast {
				times = adults
			}
		}
		for night := in; night.Before(until); night = night.AddDate(0, 0, 1) {
			row := p
			row.Date, row.Included = served(night, p.Slot), quantity*times
			if !row.Date.Before(from) && !row.Date.After(to) {
				out = append(out, row)
			}
			if day == "arrival" {
				break
			}
		}
		return nil
	})
	return out, groups, err
}

// portions is included, as changed by the choices, plus what was ordered.
func portions(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time, reservation *uuid.UUID) ([]portion, error) {
	out, groups, err := included(ctx, tx, property, from, to, reservation)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `select o.id, o.reservation_id, o.date, o.slot, o.extra_id, o.dish_id,
			coalesce((select min(x.number) from reservation_room rr join room x on x.id = rr.room_id where rr.reservation_id = o.reservation_id and rr.active), ''),
			o.portions, o.included, o.status = 'waiting'
		from meal_order o join reservation r on r.id = o.reservation_id and r.status not in ('cancelled', 'no_show')
		where o.property_id = $1 and o.date between $2 and $3 and o.dish_id is not null
			and exists (select 1 from reservation_room s where s.reservation_id = o.reservation_id and o.date between lower(s.stay) and upper(s.stay)) and o.status <> 'cancelled' and ($4::uuid is null or o.reservation_id = $4)
		order by o.created_at, o.id`, property, from, to, reservation)
	if err != nil {
		return nil, err
	}
	var o portion
	var n int
	var choice, waiting bool
	_, err = pgx.ForEachRow(rows, []any{&o.Order, &o.Reservation, &o.Date, &o.Slot, &o.Extra, &o.Dish, &o.Room, &n, &choice, &waiting}, func() error {
		row := o
		switch {
		case waiting:
			row.Waiting = n
			out = append(out, row)
		case !choice:
			row.Ordered = n
			out = append(out, row)
		default:
			group := groups[[2]uuid.UUID{o.Extra, o.Dish}]
			if group == 0 {
				return nil // a fixed part is already counted
			}
			for i, left := 0, n; i < len(out) && left > 0; i++ {
				d := out[i]
				if d.Reservation != o.Reservation || !d.Date.Equal(o.Date) || d.Slot != o.Slot || d.Extra != o.Extra || d.Included == 0 ||
					d.Dish == o.Dish || groups[[2]uuid.UUID{d.Extra, d.Dish}] != group {
					continue
				}
				take := min(left, d.Included)
				out[i].Included -= take
				left -= take
				d.Dish, d.Included, d.Order = o.Dish, take, o.Order
				out = append(out, d)
			}
		}
		return nil
	})
	return out, err
}

func dishNames(ctx context.Context, tx pgx.Tx, property uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := tx.Query(ctx, `select id, name from dish where property_id = $1`, property)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]string{}
	var id uuid.UUID
	var name string
	_, err = pgx.ForEachRow(rows, []any{&id, &name}, func() error { out[id] = name; return nil })
	return out, err
}

// Counts is what to cook from one date to another. Cancelled and no-show stays and waiting orders are left out.
func Counts(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time) ([]Count, error) {
	all, err := portions(ctx, tx, property, from, to, nil)
	if err != nil {
		return nil, err
	}
	names, err := dishNames(ctx, tx, property)
	if err != nil {
		return nil, err
	}
	sums := map[Count][2]int{}
	for _, p := range all {
		key := Count{Date: p.Date.Format(time.DateOnly), Slot: p.Slot, DishID: p.Dish, Dish: names[p.Dish], Room: p.Room}
		sums[key] = [2]int{sums[key][0] + p.Included, sums[key][1] + p.Ordered}
	}
	var out []Count
	for key, n := range sums {
		if n != [2]int{} {
			key.Included, key.Ordered = n[0], n[1]
			out = append(out, key)
		}
	}
	order := func(c Count) string {
		return c.Date + string(rune('a'+slices.Index([]string{"breakfast", "lunch", "dinner"}, c.Slot))) + c.Dish + "\x00" + c.Room
	}
	slices.SortFunc(out, func(a, b Count) int { return strings.Compare(order(a), order(b)) })
	return out, nil
}
