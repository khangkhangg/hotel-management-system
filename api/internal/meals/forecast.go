package meals

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// showUp holds the counted closes of each dish and weekday, newest first, up to 8.
// The rate is what was eaten of what was included. Until 4 counted meals exist it is 100%.
type showUp map[showUpKey]*showUpRate

type showUpKey struct {
	slot    string
	dish    uuid.UUID
	weekday time.Weekday
}

type showUpRate struct{ meals, included, eaten int }

// shortcut: the owner's own estimate and a spare margin are not settings yet, 100% and 0 are fixed, replace when the owner asks.
func newShowUp(ctx context.Context, tx pgx.Tx, property uuid.UUID, before time.Time) (showUp, error) {
	rows, err := tx.Query(ctx, `select d.date, d.slot, d.dish_id, d.included, d.ordered, d.served from meal_close_dish d
		join meal_close c on c.property_id = d.property_id and c.date = d.date and c.slot = d.slot and c.organization_id = d.organization_id
		where d.property_id = $1 and d.date < $2 and c.kind = 'counted' order by d.date desc limit 2000`, property, before)
	if err != nil {
		return nil, err
	}
	out := showUp{}
	var date time.Time
	var slot string
	var dish uuid.UUID
	var included, ordered, served int
	_, err = pgx.ForEachRow(rows, []any{&date, &slot, &dish, &included, &ordered, &served}, func() error {
		r := out[showUpKey{slot, dish, date.Weekday()}]
		if r == nil {
			r = &showUpRate{}
			out[showUpKey{slot, dish, date.Weekday()}] = r
		}
		if r.meals < 8 && included > 0 {
			r.meals++
			r.included += included
			r.eaten += min(max(served-ordered, 0), included) // ordered portions were cooked on their own
		}
		return nil
	})
	return out, err
}

// apply is the included portions of a booked row times the rate, rounded up so the kitchen never cooks short.
func (s showUp) apply(b kitchenBooked) int {
	day, err := time.Parse(time.DateOnly, b.Date)
	r := s[showUpKey{b.Slot, b.dish, day.Weekday()}]
	if err != nil || r == nil || r.meals < 4 {
		return b.included
	}
	return int(math.Ceil(float64(b.included) * float64(r.eaten) / float64(r.included)))
}
