// Package rooms holds a property's room types, rooms, rate plans, rates and the inventory per night (spec 03).
package rooms

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/longstay"
)

var (
	ErrNoRate        = errors.New("rooms: a night has no rate")
	ErrTooManyGuests = errors.New("rooms: more guests than the room holds")
	ErrNoAdult       = errors.New("rooms: a room needs at least one adult")
)

// Night is one night's price.
type Night struct {
	Date  time.Time
	Price int64
}

// LengthError refuses a long stay shorter or longer than the rules allow.
type LengthError struct{ Min, Max int }

func (e LengthError) Error() string {
	return fmt.Sprintf("A long stay runs from %d to %d nights.", e.Min, e.Max)
}

// Guests checks the party against the plan's room type, and returns what extra guests pay.
func Guests(ctx context.Context, tx pgx.Tx, ratePlanID uuid.UUID, adults, children int) (base int, extraAdult, extraChild int64, err error) {
	var max int
	err = tx.QueryRow(ctx,
		`select t.base_guests, t.max_guests, t.extra_adult_price, t.extra_child_price
		 from rate_plan p join room_type t on t.id = p.room_type_id where p.id = $1`, ratePlanID).Scan(&base, &max, &extraAdult, &extraChild)
	switch {
	case err != nil:
	case adults < 1:
		err = ErrNoAdult
	case adults+children > max:
		err = ErrTooManyGuests
	}
	return base, extraAdult, extraChild, err
}

// LongStayNights prices each night of a long stay from the monthly rent. Extra guests pay nothing on top.
func LongStayNights(rent int64, from, to time.Time, partPeriod string) (nights []Night, total int64) {
	for i, p := range longstay.NightPrices(rent, from, to, partPeriod) {
		nights = append(nights, Night{Date: from.AddDate(0, 0, i), Price: p})
		total += p
	}
	return nights, total
}

// Price returns the price of each night from (inclusive) to (exclusive) and their total, for the guests given.
// A room price covers up to the room type's base guests; each guest above that adds the room type's extra price
// per night, up to its maximum. Adults fill the base places first.
func Price(ctx context.Context, tx pgx.Tx, ratePlanID uuid.UUID, from, to time.Time, adults, children int) ([]Night, int64, error) {
	base, extraAdult, extraChild, err := Guests(ctx, tx, ratePlanID, adults, children)
	if err != nil {
		return nil, 0, err
	}
	var property uuid.UUID
	var rent *int64
	if err := tx.QueryRow(ctx, `select p.property_id, l.monthly_rent from rate_plan p left join long_stay_plan l on l.rate_plan_id = p.id where p.id = $1`, ratePlanID).Scan(&property, &rent); err != nil {
		return nil, 0, err
	}
	if rent != nil {
		rules, err := longstay.Rules(ctx, tx, property)
		if err != nil {
			return nil, 0, err
		}
		if n := int(to.Sub(from).Hours() / 24); n < rules.MinNights || n > rules.MaxNights {
			return nil, 0, LengthError{rules.MinNights, rules.MaxNights}
		}
		nights, total := LongStayNights(*rent, from, to, rules.PartPeriodPrice)
		return nights, total, nil
	}
	extraAdults := max0(adults - base)
	extraChildren := max0(children - max0(base-adults))
	extra := int64(extraAdults)*extraAdult + int64(extraChildren)*extraChild

	rows, err := tx.Query(ctx, `select date, price from rate where rate_plan_id = $1 and date >= $2 and date < $3 order by date`, ratePlanID, from, to)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var nights []Night
	var total int64
	for rows.Next() {
		var n Night
		if err := rows.Scan(&n.Date, &n.Price); err != nil {
			return nil, 0, err
		}
		n.Price += extra
		total += n.Price
		nights = append(nights, n)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if want := int(to.Sub(from).Hours() / 24); len(nights) != want || want < 1 {
		return nil, 0, ErrNoRate
	}
	return nights, total, nil
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// InventoryDays is how far ahead of today inventory rows exist, so a 365 night stay can start over a year out.
const InventoryDays = 800

// EnsureInventory makes sure today and the InventoryDays after it have an inventory row for the room type, and that
// each one counts the rooms the type has now.
func EnsureInventory(ctx context.Context, tx pgx.Tx, orgID, roomTypeID uuid.UUID, today time.Time) error {
	if _, err := tx.Exec(ctx,
		`insert into inventory (organization_id, room_type_id, date, total)
		 select $1, $2, d::date, 0 from generate_series($3::date, $3::date + $4::int, interval '1 day') d
		 on conflict do nothing`, orgID, roomTypeID, today, InventoryDays); err != nil {
		return err
	}
	_, err := tx.Exec(ctx,
		// Only changed rows: a rewrite locks every night and marks the channels, which deadlocks with bookings.
		`with n as (select count(*) as rooms from room where room_type_id = $1 and status <> 'out_of_order')
		 update inventory set total = n.rooms from n where room_type_id = $1 and date >= $2 and total <> n.rooms`, roomTypeID, today)
	return err
}
