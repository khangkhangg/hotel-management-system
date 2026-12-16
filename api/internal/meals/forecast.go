package meals

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// showUp holds the counted closes of each dish and weekday, newest first, up to 8.
// The rate is what was eaten of what was included. Until 4 counted meals exist the owner's estimate stands in.
type showUp struct {
	rates    map[showUpKey]*showUpRate
	closes   map[string]map[string]int // date, then meal: the walk-ins of each closed meal, 0 when not counted
	estimate int // percent, 100 when the owner gave none
	margin   int // percent added on top, for the meal that runs short
	asked    bool
}

type showUpKey struct {
	slot    string
	dish    uuid.UUID
	weekday time.Weekday
}

// meals counts the closes, included and eaten are their sums.
type showUpRate struct{ meals, included, eaten int }

const minCounted, maxCounted = 4, 8

// minWeeks is how many same-weekday days a late-orders figure needs; below it no number is shown.
const minWeeks = 2

func newShowUp(ctx context.Context, tx pgx.Tx, property uuid.UUID, before time.Time, rules Rules) (showUp, error) {
	out := showUp{rates: map[showUpKey]*showUpRate{}, closes: map[string]map[string]int{}, estimate: rules.ShowUpPercent, margin: rules.SpareMarginPercent, asked: rules.ForecastWalkIns}
	if out.estimate == 0 {
		out.estimate = 100
	}
	rows, err := tx.Query(ctx, `select d.date, d.slot, d.dish_id, d.included, d.ordered, d.served from meal_close_dish d
		join meal_close c on c.property_id = d.property_id and c.date = d.date and c.slot = d.slot and c.organization_id = d.organization_id
		where d.property_id = $1 and d.date < $2 and c.kind = 'counted' order by d.date desc limit 2000`, property, before)
	if err != nil {
		return out, err
	}
	var date time.Time
	var slot string
	var dish uuid.UUID
	var included, ordered, served int
	_, err = pgx.ForEachRow(rows, []any{&date, &slot, &dish, &included, &ordered, &served}, func() error {
		r := out.rates[showUpKey{slot, dish, date.Weekday()}]
		if r == nil {
			r = &showUpRate{}
			out.rates[showUpKey{slot, dish, date.Weekday()}] = r
		}
		if r.meals < maxCounted && included > 0 {
			r.meals++
			r.included += included
			r.eaten += min(max(served-ordered, 0), included) // ordered portions were cooked on their own
		}
		return nil
	})
	if err != nil {
		return out, err
	}
	// The closes of the last 90 days, which reach 8 weeks back from any date in a range of up to 31 days.
	rows, err = tx.Query(ctx, `select date::text, slot, case when kind = 'counted' then walk_ins else 0 end from meal_close
		where property_id = $1 and date < $2 and date >= $2::date - 90`, property, before)
	if err != nil {
		return out, err
	}
	var day, closedSlot string
	var walk int
	_, err = pgx.ForEachRow(rows, []any{&day, &closedSlot, &walk}, func() error {
		if out.closes[day] == nil {
			out.closes[day] = map[string]int{}
		}
		out.closes[day][closedSlot] = walk
		return nil
	})
	return out, err
}

// apply is what to cook of the included portions of a booked row: times the show-up rate, plus the spare margin, rounded up so the kitchen never cooks short.
func (s showUp) apply(b kitchenBooked) int {
	pct := float64(s.estimate) / 100
	if r := s.counted(b); r != nil {
		pct = float64(r.eaten) / float64(r.included)
	}
	return int(math.Ceil(float64(b.included) * pct * (1 + float64(s.margin)/100)))
}

// counted is the rate of the last counted closes of the row's dish, nil while fewer than 4 are counted.
func (s showUp) counted(b kitchenBooked) *showUpRate {
	day, err := time.Parse(time.DateOnly, b.Date)
	if r := s.rates[showUpKey{b.Slot, b.dish, day.Weekday()}]; err == nil && r != nil && r.meals >= minCounted {
		return r
	}
	return nil
}

// usualWalkIns is the average walk-ins of that meal over the same weekday of the 8 weeks before the date, and how many weeks it rests on. Under minWeeks weeks the figure is 0.
// A week counts when any meal was closed that day, as 0 if this meal had no walk-ins, so weeks before the first closes and days with no close at all are skipped.
func (s showUp) usualWalkIns(date, slot string) (usual, weeks int) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return 0, 0
	}
	sum := 0
	for k := 1; k <= 8; k++ {
		if closed, ok := s.closes[day.AddDate(0, 0, -7*k).Format(time.DateOnly)]; ok {
			sum += closed[slot]
			weeks++
		}
	}
	if weeks < minWeeks {
		return 0, weeks
	}
	return int(math.Round(float64(sum) / float64(weeks))), weeks
}
