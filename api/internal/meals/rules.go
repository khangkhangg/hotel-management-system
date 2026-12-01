package meals

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
)

// The kinds of Spend that Check reads.
const (
	PurchaseSpend   = "purchase"
	LargeOrderSpend = "large_order"
	DiscountSpend   = "discount"
	DishCostSpend   = "dish_cost"
	MarginSpend     = "margin"
)

// Meal is 1 date of the orders being added to a stay, with what they charge.
type Meal struct {
	Date     time.Time
	Portions int
	Amount   int64
}

// Spend is something about to be done. Call Check before writing it, so the running totals do not count it twice.
type Spend struct {
	Kind        string
	Date        time.Time // purchase: the day it is paid. discount: the day it is given
	Amount      int64     // purchase or discount
	Reservation uuid.UUID // large order
	Meals       []Meal    // large order
	// shortcut: no meal discount is recorded yet, so the caller adds up the earlier ones until it is.
	WeekSoFar, MonthSoFar int64
	Before, After         int64 // dish cost of 1 portion
	Price, Cost           int64 // margin of a package or room offer
}

// Need is who must approve a Spend and why. An empty Rule means nobody.
type Need struct {
	Rule        string // the approval rule: over_budget, within_budget, large_order, discount, dish_cost or margin
	Approver    string // owner or manager
	StandIn     *uuid.UUID
	AnswerHours int
	Period      string // week or month, empty for dish cost and margin
	// Total and Limit are the running total with this Spend and what it passed. For dish cost they are the new and
	// old cost, and for margin the cost and the price.
	Total, Limit int64
	Portions     bool // Total and Limit count portions and not money
}

// Check says whether a Spend needs approval. Limits are passed only when the total is above them.
func Check(ctx context.Context, tx pgx.Tx, property uuid.UUID, s Spend) (Need, error) {
	b, err := loadBudget(ctx, tx, property)
	if err != nil {
		return Need{}, err
	}
	need := func(r Rule, period string, total, limit int64) Need {
		standIn := b.OwnerStandIn
		if r.Approver == string(access.Manager) {
			standIn = b.ManagerStandIn
		}
		n := Need{Rule: r.Kind, Approver: r.Approver, AnswerHours: b.AnswerHours, Period: period, Total: total, Limit: limit}
		if id, err := uuid.Parse(standIn); err == nil {
			n.StandIn = &id
		}
		return n
	}
	over := func(r Rule, period string, total int64, limit *int64) (Need, bool) {
		if limit == nil || total <= *limit {
			return Need{}, false
		}
		return need(r, period, total, *limit), true
	}
	switch s.Kind {
	case PurchaseSpend:
		paid := func(period string) (total int64, err error) {
			from, to := span(period, s.Date)
			err = tx.QueryRow(ctx, `select coalesce(sum(total), 0)::bigint from purchase where property_id = $1 and paid_on between $2 and $3`,
				property, from, to).Scan(&total)
			return total + s.Amount, err
		}
		if b.Amount != nil {
			total, err := paid(b.Period)
			if err != nil {
				return Need{}, err
			}
			if n, ok := over(b.rule("over_budget"), b.Period, total, b.Amount); ok {
				return n, nil
			}
		}
		r := b.rule("within_budget")
		for _, p := range []struct {
			period string
			limit  *int64
		}{{"week", r.WeekLimit}, {"month", r.MonthLimit}} {
			total, err := paid(p.period)
			if err != nil {
				return Need{}, err
			}
			if n, ok := over(r, p.period, total, p.limit); ok {
				return n, nil
			}
		}
	case LargeOrderSpend:
		r := b.rule("large_order")
		for _, p := range []struct {
			period          string
			portions, money *int64
		}{{"week", r.WeekPortions, r.WeekLimit}, {"month", r.MonthPortions, r.MonthLimit}} {
			for _, m := range s.Meals {
				from, to := span(p.period, m.Date)
				var portions, amount int64
				if err := tx.QueryRow(ctx, `with o as (select portions, folio_line_ids, held_amount from meal_order where property_id = $1 and reservation_id = $2
						and date between $3 and $4 and status <> 'cancelled' and not included)
					select coalesce((select sum(portions) from o), 0)::bigint,
						coalesce((select sum(quantity * unit_price) from folio_line where id in (select unnest(folio_line_ids) from o)), 0)::bigint
						+ coalesce((select sum(held_amount) from o), 0)::bigint`,
					property, s.Reservation, from, to).Scan(&portions, &amount); err != nil {
					return Need{}, err
				}
				for _, added := range s.Meals {
					if at, _ := span(p.period, added.Date); at.Equal(from) {
						portions, amount = portions+int64(added.Portions), amount+added.Amount
					}
				}
				if n, ok := over(r, p.period, portions, p.portions); ok {
					n.Portions = true
					return n, nil
				}
				if n, ok := over(r, p.period, amount, p.money); ok {
					return n, nil
				}
			}
		}
	case DiscountSpend:
		r := b.rule("discount")
		if n, ok := over(r, "week", s.WeekSoFar+s.Amount, r.WeekLimit); ok {
			return n, nil
		}
		if n, ok := over(r, "month", s.MonthSoFar+s.Amount, r.MonthLimit); ok {
			return n, nil
		}
	case DishCostSpend:
		r := b.rule("dish_cost")
		if max(s.After-s.Before, s.Before-s.After)*100 > *r.Percent*s.Before && s.Before > 0 {
			return need(r, "", s.After, s.Before), nil
		}
	case MarginSpend:
		r := b.rule("margin")
		if (s.Price-s.Cost)*100 < *r.Percent*s.Price {
			return need(r, "", s.Cost, s.Price), nil
		}
	}
	return Need{}, nil
}

// span is the first and last date of the week, from Monday, or the month that holds a date.
func span(period string, date time.Time) (from, to time.Time) {
	y, m, d := date.Date()
	if period == "week" {
		from = time.Date(y, m, d-(int(date.Weekday())+6)%7, 0, 0, 0, 0, time.UTC)
		return from, from.AddDate(0, 0, 6)
	}
	from = time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	return from, from.AddDate(0, 1, -1)
}

// LapsesAt is when a large order nobody answered ends: noon on the last market day before the meal, or noon the
// day before for a hotel with no market days.
func LapsesAt(marketDays []int, meal time.Time, zone *time.Location) time.Time {
	y, m, d := meal.Date()
	at := time.Date(y, m, d-1, 12, 0, 0, 0, zone)
	for len(marketDays) > 0 && !slices.Contains(marketDays, int(at.Weekday())) {
		at = at.AddDate(0, 0, -1)
	}
	return at
}

// packApprovals is the country pack's budget settings, over the Generic ones.
func packApprovals(country string) (b Budget, err error) {
	for _, code := range []string{genericPack, country} {
		if raw := packs[code]; raw != nil {
			var p struct {
				Approvals json.RawMessage `json:"approvals"`
			}
			if err = json.Unmarshal(raw, &p); err == nil && p.Approvals != nil {
				err = json.Unmarshal(p.Approvals, &b)
			}
			if err != nil {
				return b, err
			}
		}
	}
	return b, nil
}
