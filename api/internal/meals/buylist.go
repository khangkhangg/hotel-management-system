package meals

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/httpx"
)

// Use is why a line is on the list: the portions of 1 dish for 1 meal, and how much each takes.
type Use struct {
	Date     string `json:"date"`
	Slot     string `json:"slot"`
	Dish     string `json:"dish"`
	Portions int    `json:"portions"`
	Quantity int64  `json:"quantity"`
}

// Line is 1 thing to buy. Amounts are thousandths of the unit. Key is the ingredient's id, or "item:name" for a package item.
type Line struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Food        bool   `json:"food"`
	Grade       string `json:"grade"`
	QualityNote string `json:"qualityNote"`
	Unit        string `json:"unit"`
	PackSize    int64  `json:"packSize"`
	Need        int64  `json:"need"`
	OnShelf     int64  `json:"onShelf"`
	Buy         int64  `json:"buy"`
	UnitCost    *int64 `json:"unitCost,omitempty"`
	Cost        *int64 `json:"cost,omitempty"` // nil while there is no price
	Uses        []Use  `json:"uses"`
}

// Buying is the list with how many booked dish portions it covers, and the dishes that have no recipe yet.
type Buying struct {
	Lines       []Line   `json:"lines"`
	Portions    int      `json:"portions"`
	Covered     int      `json:"covered"`
	NeedsRecipe []string `json:"needsRecipe"`
}

type stock struct {
	ID                             uuid.UUID
	Name, Grade, QualityNote, Unit string
	Kind                           string
	PackSize                       int64
	UnitCost                       *int64
	Quantity                       int64
}

type item struct {
	Date       time.Time
	Slot, Name string
	Cost       int64
	Count      int
}

// BuyList is what the booked meals from one date to another take, less the shelf stock, rounded up to packs.
// Meals that are over or closed at now are left out. onShelf is keyed as Line.Key.
func BuyList(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to, now time.Time, onShelf map[string]int64) (*Buying, error) {
	return buyList(ctx, tx, property, from, to, now, onShelf, time.Time{})
}

// buyList also leaves out meals that start at or after before, unless it is zero.
func buyList(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to, now time.Time, onShelf map[string]int64, before time.Time) (*Buying, error) {
	rules, err := Settings(ctx, tx, property)
	if err != nil {
		return nil, err
	}
	today, next, err := upcoming(ctx, tx, property, rules.Slots, now)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `select date::text || slot from meal_close where property_id = $1 and date between $2 and $3`, property, from, to)
	if err != nil {
		return nil, err
	}
	closed, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var zoneName string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, property).Scan(&zoneName); err != nil {
		return nil, err
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	toCook := func(date time.Time, slot string) bool {
		if i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == slot }); !before.IsZero() && i >= 0 && !closes(date, rules.Slots[i], new(int), zone).Before(before) {
			return false
		}
		d, first := date.Format(time.DateOnly), today.Format(time.DateOnly)
		return (d > first || d == first && slices.Index(slotOrder, slot) >= slices.Index(slotOrder, next)) && !slices.Contains(closed, d+slot)
	}

	// the recipes, the dish names and the ingredients that a package item can be named after
	recipes := map[uuid.UUID][]stock{}
	rows, err = tx.Query(ctx, `select l.dish_id, i.id, i.name, i.grade, i.quality_note, i.unit, i.kind, i.pack_size, i.unit_cost, l.quantity
		from recipe_line l join ingredient i on i.id = l.ingredient_id where i.property_id = $1`, property)
	if err != nil {
		return nil, err
	}
	var dish uuid.UUID
	var p stock
	if _, err := pgx.ForEachRow(rows, []any{&dish, &p.ID, &p.Name, &p.Grade, &p.QualityNote, &p.Unit, &p.Kind, &p.PackSize, &p.UnitCost, &p.Quantity}, func() error {
		recipes[dish] = append(recipes[dish], p)
		return nil
	}); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `select id, name, grade, quality_note, unit, kind, pack_size, unit_cost, 0::bigint from ingredient where property_id = $1 and unit = 'each'`, property)
	if err != nil {
		return nil, err
	}
	counted, err := pgx.CollectRows(rows, pgx.RowToStructByPos[stock])
	if err != nil {
		return nil, err
	}
	names, err := dishNames(ctx, tx, property)
	if err != nil {
		return nil, err
	}

	lines := map[string]*Line{}
	line := func(key string, l Line) *Line {
		if lines[key] == nil {
			l.Key, l.OnShelf, l.Uses = key, onShelf[key], []Use{}
			lines[key] = &l
		}
		return lines[key]
	}
	ingredientLine := func(p stock) *Line {
		return line(p.ID.String(), Line{Name: p.Name, Food: p.Kind == "food", Grade: p.Grade, QualityNote: p.QualityNote, Unit: p.Unit,
			PackSize: p.PackSize, UnitCost: p.UnitCost})
	}

	out := &Buying{Lines: []Line{}, NeedsRecipe: []string{}}
	booked, err := portions(ctx, tx, property, from, to, nil)
	if err != nil {
		return nil, err
	}
	uses := map[Use]int{} // portions of a dish for a meal, with Portions and Quantity left 0
	for _, b := range booked {
		if n := b.Included + b.Ordered; n > 0 && toCook(b.Date, b.Slot) {
			uses[Use{Date: b.Date.Format(time.DateOnly), Slot: b.Slot, Dish: b.Dish.String()}] += n
		}
	}
	for u, n := range uses {
		id := uuid.MustParse(u.Dish)
		out.Portions += n
		if len(recipes[id]) == 0 {
			if !slices.Contains(out.NeedsRecipe, names[id]) {
				out.NeedsRecipe = append(out.NeedsRecipe, names[id])
			}
			continue
		}
		out.Covered += n
		for _, p := range recipes[id] {
			l := ingredientLine(p)
			l.Need += int64(n) * p.Quantity
			l.Uses = append(l.Uses, Use{u.Date, u.Slot, names[id], n, p.Quantity})
		}
	}

	items, err := packageItems(ctx, tx, property, from, to, rules.ChildrenBreakfast)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if !toCook(it.Date, it.Slot) {
			continue
		}
		// an item named like an ingredient counted in pieces is that ingredient, so it keeps its grade and price
		i := slices.IndexFunc(counted, func(p stock) bool { return strings.EqualFold(p.Name, it.Name) })
		var l *Line
		if i >= 0 {
			l = ingredientLine(counted[i])
		} else {
			cost := it.Cost
			l = line("item:"+strings.ToLower(it.Name), Line{Name: it.Name, Unit: "each", PackSize: 1000, UnitCost: &cost})
		}
		l.Need += int64(it.Count) * 1000
	}

	for _, l := range lines {
		packs := (max(l.Need-l.OnShelf, 0) + l.PackSize - 1) / l.PackSize
		l.Buy = packs * l.PackSize
		if l.UnitCost != nil {
			cost := (l.Buy**l.UnitCost + 500) / 1000
			l.Cost = &cost
		}
		slices.SortFunc(l.Uses, func(a, b Use) int {
			return cmp.Or(strings.Compare(a.Date, b.Date), slices.Index(slotOrder, a.Slot)-slices.Index(slotOrder, b.Slot), strings.Compare(a.Dish, b.Dish))
		})
		out.Lines = append(out.Lines, *l)
	}
	// food and ingredients first, then the package items that are not food
	slices.SortFunc(out.Lines, func(a, b Line) int {
		aItem, bItem := strings.HasPrefix(a.Key, "item:"), strings.HasPrefix(b.Key, "item:")
		if aItem != bItem {
			if aItem {
				return 1
			}
			return -1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	slices.Sort(out.NeedsRecipe)
	return out, nil
}

// packageItems are the parts that are not dishes, such as flowers, of the booked and ordered packages.
func packageItems(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time, childrenBreakfast bool) ([]item, error) {
	// what the booking includes, on the same nights as its dishes
	rows, err := tx.Query(ctx, `select s.date, m.slot, m.item_name, m.item_cost,
			(m.quantity * case when not m.per_person then 1 when m.slot = 'breakfast' and not $4 then rr.adults else rr.adults + rr.children end)::int
		from reservation_meal m join reservation r on r.id = m.reservation_id and r.status not in ('cancelled', 'no_show')
		join reservation_room rr on rr.id = m.reservation_room_id and rr.active
		cross join lateral generate_series(lower(rr.stay)::timestamp,
			case when m.day = 'arrival' then lower(rr.stay) else upper(rr.stay) - 1 end::timestamp, '1 day') night
		cross join lateral (select night::date + (m.slot = 'breakfast')::int as date) s
		where m.property_id = $1 and m.item_name is not null and not m.ordered and (m.choice = 0 or m.is_default) and s.date between $2 and $3`,
		property, from, to, childrenBreakfast)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[item])
	if err != nil {
		return nil, err
	}
	// what was ordered: a room offer's items come from its copy, a staff order's from the package.
	// per is how many dish portions 1 package makes, so portions / per is how many were ordered.
	rows, err = tx.Query(ctx, `with live as (
			select o.reservation_id, o.extra_id, o.date, o.slot, o.source = 'offer' as offer, sum(o.portions) as portions
			from meal_order o join reservation r on r.id = o.reservation_id and r.status not in ('cancelled', 'no_show')
			where o.property_id = $1 and o.date between $2 and $3 and o.status not in ('cancelled', 'waiting') and not o.included
				and exists (select 1 from reservation_room s where s.reservation_id = o.reservation_id and o.date between lower(s.stay) and upper(s.stay))
			group by 1, 2, 3, 4, 5)
		select l.date, l.slot, m.item_name, m.item_cost,
			(m.quantity * case when m.per_person then rr.adults + rr.children else 1 end)::int
		from live l join reservation_meal m on m.reservation_id = l.reservation_id and m.extra_id = l.extra_id and m.ordered
		join reservation_room rr on rr.id = m.reservation_room_id and rr.active
		where l.offer and m.item_name is not null and (m.choice = 0 or m.is_default)
		union all
		select l.date, l.slot, p.item_name, p.item_cost, (p.quantity * l.portions / coalesce(nullif(
			(select coalesce(sum(quantity) filter (where choice = 0), 0) from package_part where extra_id = l.extra_id and dish_id is not null)
			+ (select coalesce(sum(q), 0) from (select min(quantity) as q from package_part
				where extra_id = l.extra_id and dish_id is not null and choice > 0 group by choice) c), 0), 1))::int
		from live l join package_part p on p.extra_id = l.extra_id and p.item_name is not null and p.choice = 0
		where not l.offer`, property, from, to)
	if err != nil {
		return nil, err
	}
	ordered, err := pgx.CollectRows(rows, pgx.RowToStructByPos[item])
	return append(out, ordered...), err
}

// buyApproval is what the kitchen reads about a list that was sent. It never carries the budget.
type buyApproval struct {
	Status   string     `json:"status"`
	Approver string     `json:"approver"`
	DecideBy time.Time  `json:"decideBy"`
	Reason   string     `json:"reason"`
	BuyNow   *int64     `json:"buyNow,omitempty"`
	Wait     *int64     `json:"wait,omitempty"`
	Lines    []heldLine `json:"lines"`
}

// endedOrder is a large order that must not be cooked.
type endedOrder struct {
	Name     string `json:"name"`
	Portions int    `json:"portions"`
	Date     string `json:"date"`
	Room     string `json:"room"`
	Status   string `json:"status"`
}

// The kitchen's own response: food and ingredient cost only, never a selling price, a budget or anything about a guest.
type buyOut struct {
	From           string   `json:"from"`
	To             string   `json:"to"`
	UntilMarketDay bool     `json:"untilMarketDay"`
	CostShown      bool     `json:"costShown"`
	Total          *int64   `json:"total,omitempty"`
	MissingCost    int      `json:"missingCost"`
	Names          []string `json:"names"` // who can be picked as the buyer
	*Buying
	NeedsApproval string       `json:"needsApproval,omitempty"` // who must approve this list before it is all bought
	Approval      *buyApproval `json:"approval,omitempty"`
	Orders        []endedOrder `json:"orders"`
}

func (h *handler) mountBuy(mux *http.ServeMux) {
	mux.HandleFunc("/api/meals/buy", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: httpx.Wrap(access.Require(h.Deps, access.BuyingUse)(http.HandlerFunc(h.getBuy))),
	}))
}

// getBuy lists from today to the next market day, or the dates given. Each shelf is "key:thousandths".
func (h *handler) getBuy(w http.ResponseWriter, r *http.Request) {
	var res buyOut
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx, q := r.Context(), r.URL.Query()
		rules, err := Settings(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		today, _, err := upcoming(ctx, tx, a.PropertyID, nil, h.Clock()) // no meal times, so tomorrow
		if err != nil {
			return err
		}
		today = today.AddDate(0, 0, -1)
		from, to := today, today.AddDate(0, 0, 6)
		if q.Has("from") || q.Has("to") {
			var errFrom, errTo error
			from, errFrom = time.Parse(time.DateOnly, q.Get("from"))
			to, errTo = time.Parse(time.DateOnly, q.Get("to"))
			if errFrom != nil || errTo != nil || to.Before(from) || to.Sub(from) > 30*24*time.Hour {
				return bad("Choose up to 31 days.")
			}
		} else {
			for day := 1; day <= 7; day++ {
				if d := today.AddDate(0, 0, day); slices.Contains(rules.MarketDays, int(d.Weekday())) {
					to, res.UntilMarketDay = d, true
					break
				}
			}
		}
		res.Names = rules.KitchenNames
		onShelf := map[string]int64{}
		for _, text := range q["shelf"] {
			i := strings.LastIndex(text, ":")
			if i < 0 {
				return bad("Give the shelf stock as a number of 0 or more.")
			}
			n, err := strconv.ParseInt(text[i+1:], 10, 64)
			if err != nil || n < 0 || n > 1_000_000_000 {
				return bad("Give the shelf stock as a number of 0 or more.")
			}
			onShelf[text[:i]] = n
		}
		res.From, res.To = from.Format(time.DateOnly), to.Format(time.DateOnly)
		if res.CostShown, err = showsCost(ctx, tx, a); err != nil {
			return err
		}
		if res.Buying, err = BuyList(ctx, tx, a.PropertyID, from, to, h.Clock(), onShelf); err != nil {
			return err
		}
		var total int64
		for i, l := range res.Lines {
			switch {
			case !res.CostShown:
				res.Lines[i].UnitCost, res.Lines[i].Cost = nil, nil
			case l.Cost == nil:
				res.MissingCost++
			default:
				total += *l.Cost
			}
		}
		if res.CostShown {
			res.Total = &total
		}
		return waits(ctx, tx, a, &res, total, h.Clock())
		return nil
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

// waits adds what the list is waiting for, and the large orders that ended without being approved.
func waits(ctx context.Context, tx pgx.Tx, a access.Actor, res *buyOut, total int64, now time.Time) error {
	today, err := hotelToday(ctx, tx, a.PropertyID, now)
	if err != nil {
		return err
	}
	r, err := latestList(ctx, tx, a.PropertyID, today)
	if err != nil {
		return err
	}
	if r != nil {
		out := &buyApproval{Status: r.Status, Approver: r.Approver, DecideBy: r.DecideBy.UTC(), Reason: r.Reason, Lines: []heldLine{}}
		if r.Status != "approved" {
			if out.Lines, err = buySplit(ctx, tx, a.PropertyID, r.Change, r.Created, r.DecideBy); err != nil {
				return err
			}
			if res.CostShown {
				buyNow, wait := sums(out.Lines)
				out.BuyNow, out.Wait = &buyNow, &wait
			} else {
				for i := range out.Lines {
					out.Lines[i].NowCost, out.Lines[i].WaitCost = nil, nil
				}
			}
		}
		res.Approval = out
	}
	if a.Role != access.Owner && (r == nil || r.Status == "approved" && total > r.Total || r.Status == "rejected") {
		need, err := Check(ctx, tx, a.PropertyID, Spend{Kind: PurchaseSpend, Date: today, Amount: total})
		if err != nil {
			return err
		}
		res.NeedsApproval = need.Approver
	}
	rows, err := tx.Query(ctx, `select e.name, sum(o.portions)::int, o.date::text,
		coalesce((select min(x.number) from reservation_room rr join room x on x.id = rr.room_id where rr.reservation_id = o.reservation_id and rr.active), ''), q.status
		from approval_request q join meal_order o on o.approval_id = q.id join extra e on e.id = o.extra_id
		where q.property_id = $1 and q.status in ('rejected', 'lapsed') and o.date >= $2 group by q.id, e.name, o.date, o.reservation_id, q.status order by o.date, e.name`, a.PropertyID, today)
	if err != nil {
		return err
	}
	res.Orders, err = pgx.CollectRows(rows, pgx.RowToStructByPos[endedOrder])
	return err
}
