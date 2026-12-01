package meals

import (
	"cmp"
	"context"
	"errors"
	"math"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/httpx"
)

// reportLine is 1 package or room offer. Cost and margin are nil while any part of them is unknown.
type reportLine struct {
	Name      string `json:"name"`
	Offer     bool   `json:"offer"`
	Sold      int    `json:"sold"`
	Sales     int64  `json:"sales"`
	Cost      *int64 `json:"cost"`
	Margin    *int64 `json:"margin"`
	MarginPct *int64 `json:"marginPct"`

	cost    float64
	unknown bool
}

type includedMeals struct {
	Portions int    `json:"portions"`
	Cost     *int64 `json:"cost"`
}

type foodReport struct {
	From      string        `json:"from"`
	To        string        `json:"to"`
	Currency  string        `json:"currency"`
	Meals     int           `json:"meals"`
	Closed    int           `json:"closed"`
	Counted   int           `json:"counted"`
	AsBooked  int           `json:"asBooked"`
	Lines     []*reportLine `json:"lines"`
	Sales     int64         `json:"sales"`
	SoldCost  *int64        `json:"soldCost"`
	Margin    *int64        `json:"margin"`
	MarginPct *int64        `json:"marginPct"`
	Included  includedMeals `json:"included"`
	Cost      *int64        `json:"cost"` // sold and included together
	Spend     int64         `json:"spend"`
	Purchases int           `json:"purchases"`
	// the budget as it is set now, for a month or a week
	Budget       *int64         `json:"budget"`
	BudgetPeriod string         `json:"budgetPeriod"`
	Previous     *previousMonth `json:"previous"`
}

type previousMonth struct {
	Sales  int64  `json:"sales"`
	Margin *int64 `json:"margin"`
	Spend  int64  `json:"spend"`
}

func (h *handler) mountFoodReport(mux *http.ServeMux) {
	mux.HandleFunc("/api/meals/food-report", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: httpx.Wrap(access.Require(h.Deps, access.BudgetView)(http.HandlerFunc(h.foodReport))),
	}))
}

func (h *handler) foodReport(w http.ResponseWriter, r *http.Request) {
	var out *foodReport
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		month, err := time.Parse("2006-01", r.URL.Query().Get("month"))
		if err != nil {
			return bad("Choose a month.")
		}
		today, err := hotelToday(ctx, tx, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		if out, err = monthReport(ctx, tx, a.PropertyID, month, today); err != nil {
			return err
		}
		before, err := monthReport(ctx, tx, a.PropertyID, month.AddDate(0, -1, 0), today)
		if err != nil {
			return err
		}
		if len(before.Lines) > 0 || before.Included.Portions > 0 || before.Purchases > 0 {
			out.Previous = &previousMonth{before.Sales, before.Margin, before.Spend}
		}
		return nil
	}, func() { httpx.JSON(w, http.StatusOK, out) })
}

// monthReport covers the month up to yesterday, because today's meals are still being served.
func monthReport(ctx context.Context, tx pgx.Tx, property uuid.UUID, month, today time.Time) (*foodReport, error) {
	end := month.AddDate(0, 1, -1)
	to := end
	if !to.Before(today) {
		to = today.AddDate(0, 0, -1)
	}
	out := &foodReport{From: month.Format(time.DateOnly), To: to.Format(time.DateOnly), Lines: []*reportLine{}}
	if err := tx.QueryRow(ctx, `select currency from property where id = $1`, property).Scan(&out.Currency); err != nil {
		return nil, err
	}
	// spend is what was paid, so a purchase of today counts
	if err := tx.QueryRow(ctx, `select coalesce(sum(total), 0)::bigint, count(*) from purchase where property_id = $1 and paid_on between $2 and $3`,
		property, month, end).Scan(&out.Spend, &out.Purchases); err != nil {
		return nil, err
	}
	budget, err := loadBudget(ctx, tx, property)
	if err != nil {
		return nil, err
	}
	out.Budget, out.BudgetPeriod = budget.Amount, budget.Period
	var included reportLine
	if !to.Before(month) {
		// shortcut: every past date counts 3 meals, also dates before the hotel served any, until a start date is stored
		out.Meals = (int(to.Sub(month)/(24*time.Hour)) + 1) * len(slotOrder)
		if err := tx.QueryRow(ctx, `select count(*), count(*) filter (where kind = 'counted') from meal_close where property_id = $1 and date between $2 and $3`,
			property, month, to).Scan(&out.Closed, &out.Counted); err != nil {
			return nil, err
		}
		out.AsBooked = out.Closed - out.Counted
		if err := out.sales(ctx, tx, property, month, to); err != nil {
			return nil, err
		}
		if err := out.served(ctx, tx, property, month, to, &included); err != nil {
			return nil, err
		}
	}
	var soldCost float64
	unknown := false
	for _, l := range out.Lines {
		out.Sales += l.Sales
		soldCost, unknown = soldCost+l.cost, unknown || l.unknown
		if !l.unknown {
			l.Cost = new(int64(math.Round(l.cost)))
			l.Margin, l.MarginPct = marginOf(l.Sales, *l.Cost)
		}
	}
	slices.SortFunc(out.Lines, func(x, y *reportLine) int { return cmp.Or(cmp.Compare(y.Sales, x.Sales), cmp.Compare(x.Name, y.Name)) })
	if !unknown {
		out.SoldCost = new(int64(math.Round(soldCost)))
		out.Margin, out.MarginPct = marginOf(out.Sales, *out.SoldCost)
	}
	if !included.unknown {
		out.Included.Cost = new(int64(math.Round(included.cost)))
		if out.SoldCost != nil {
			out.Cost = new(*out.SoldCost + *out.Included.Cost)
		}
	}
	return out, nil
}

func marginOf(sales, cost int64) (margin, pct *int64) {
	margin = new(sales - cost)
	if sales > 0 {
		pct = new(int64(math.Round(float64(*margin) * 100 / float64(sales))))
	}
	return margin, pct
}

func (r *foodReport) line(name string, offer bool) *reportLine {
	i := slices.IndexFunc(r.Lines, func(l *reportLine) bool { return l.Name == name && l.Offer == offer })
	if i < 0 {
		i, r.Lines = len(r.Lines), append(r.Lines, &reportLine{Name: name, Offer: offer})
	}
	return r.Lines[i]
}

// sales adds the money of food packages and offers by the date of the meal, with the cost kept at the sale.
func (r *foodReport) sales(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time) error {
	// shortcut: a sale split over 2 tax rates counts 1 sold for each rate, until extra_sale keeps the quantity of a split sale
	// shortcut: an offer counts on its arrival date, until its price is split over the nights
	rows, err := tx.Query(ctx, `select coalesce(ro.name, e.name), ro.id is not null, s.quantity, s.amount, s.cost
		from extra_sale s join folio_line l on l.id = s.folio_line_id join folio_line first on first.id = coalesce(l.reverses, l.id)
		join extra e on e.id = s.extra_id and e.category <> '' join property p on p.id = s.property_id
		left join lateral (select m.offer_id from reservation_meal m where m.reservation_room_id = first.offer_room and m.extra_id = s.extra_id and m.offer_id is not null limit 1) om on true
		left join room_offer ro on ro.id = om.offer_id
		where s.property_id = $1 and coalesce((select min(o.date) from meal_order o where o.reservation_id = s.reservation_id and first.id = any(o.folio_line_ids)),
			(select lower(stay) from reservation_room where id = first.offer_room), (s.sold_at at time zone p.time_zone)::date) between $2 and $3`, property, from, to)
	if err != nil {
		return err
	}
	var name string
	var offer bool
	var quantity int
	var amount int64
	var cost *int64
	_, err = pgx.ForEachRow(rows, []any{&name, &offer, &quantity, &amount, &cost}, func() error {
		l := r.line(name, offer)
		l.Sold += quantity
		l.Sales += amount
		if cost == nil {
			l.unknown = true
		} else {
			l.cost += float64(*cost)
		}
		return nil
	})
	return err
}

// served moves cost from booked to served portions for closed meals, and adds up what the meals inside room prices cost.
// shortcut: portions are priced at today's recipes, and items in a meal plan package are left out, until a close keeps its cost
func (r *foodReport) served(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time, included *reportLine) error {
	type dishMeal struct {
		date, slot string
		dish       uuid.UUID
	}
	shares := map[dishMeal]float64{} // served over booked, for closed meals
	rows, err := tx.Query(ctx, `select date::text, slot, dish_id, served::float8 / (included + ordered) from meal_close_dish
		where property_id = $1 and date between $2 and $3 and included + ordered > 0`, property, from, to)
	if err != nil {
		return err
	}
	var key dishMeal
	var share float64
	if _, err := pgx.ForEachRow(rows, []any{&key.date, &key.slot, &key.dish, &share}, func() error { shares[key] = share; return nil }); err != nil {
		return err
	}
	// what each portion was sold as: a charged order by its id, an offer by its stay and package
	charged, offers := map[uuid.UUID]string{}, map[[2]uuid.UUID]string{}
	rows, err = tx.Query(ctx, `select o.id, e.name from meal_order o join extra e on e.id = o.extra_id
		where o.property_id = $1 and o.date between $2 and $3 and cardinality(o.folio_line_ids) > 0`, property, from, to)
	if err != nil {
		return err
	}
	var order, stay, extra uuid.UUID
	var name string
	if _, err := pgx.ForEachRow(rows, []any{&order, &name}, func() error { charged[order] = name; return nil }); err != nil {
		return err
	}
	rows, err = tx.Query(ctx, `select m.reservation_id, m.extra_id, ro.name from reservation_meal m join room_offer ro on ro.id = m.offer_id where m.property_id = $1`, property)
	if err != nil {
		return err
	}
	if _, err := pgx.ForEachRow(rows, []any{&stay, &extra, &name}, func() error { offers[[2]uuid.UUID{stay, extra}] = name; return nil }); err != nil {
		return err
	}
	all, err := portions(ctx, tx, property, from, to, nil)
	if err != nil {
		return err
	}
	var plan float64
	units := map[uuid.UUID]*int64{}
	for _, p := range all {
		n := p.Included + p.Ordered
		share, closed := shares[dishMeal{p.Date.Format(time.DateOnly), p.Slot, p.Dish}]
		if !closed {
			share = 1
		}
		var sold *reportLine
		if title, ok := charged[p.Order]; ok {
			sold = r.line(title, false)
		} else if title, ok := offers[[2]uuid.UUID{p.Reservation, p.Extra}]; ok {
			sold = r.line(title, true)
		}
		counted, line := share-1, sold // the sale already carries the booked cost
		if sold == nil {
			counted, line = share, included
			plan += float64(n) * share
		}
		if n == 0 || counted == 0 {
			continue
		}
		unit, known := units[p.Dish]
		if !known {
			cost, err := DishCost(ctx, tx, property, p.Dish)
			if err == nil {
				unit = &cost
			} else if !errors.Is(err, ErrNoPrice) {
				return err
			}
			units[p.Dish] = unit
		}
		if unit == nil {
			line.unknown = true
		} else {
			line.cost += float64(n) * counted * float64(*unit)
		}
	}
	r.Included.Portions = int(math.Round(plan))
	return nil
}
