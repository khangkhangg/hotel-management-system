package meals

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

type DishPick struct {
	DishID   uuid.UUID `json:"dishId"`
	Portions int       `json:"portions"`
}

// OrderInput asks for a package on some dates of a stay. Portions is how many of the package on each date,
// and Dishes says which dishes they chose from each "pick 1 of".
type OrderInput struct {
	Org, Property, Reservation uuid.UUID
	PackageID                  uuid.UUID   `json:"packageId"`
	Slot                       string      `json:"slot"`
	Dates                      []string    `json:"dates"`
	Portions                   int         `json:"portions"`
	Dishes                     []DishPick  `json:"dishes"`
	LateReason                 string      `json:"lateReason"`
	Included                   bool        `json:"included"` // a choice within what the stay includes, which is not charged
	Key                        string      `json:"key"`      // a repeat of the same key returns the first order
	Source                     string      `json:"-"`
	Role                       access.Role `json:"-"` // the owner's own orders never wait
	By                         uuid.UUID   `json:"-"` // nil for a guest
	Now                        time.Time   `json:"-"`
}

var errLargeGuest = refusal{http.StatusConflict, "ask_reception", "That is a large order. Please ask reception."}

var errLate = refusal{http.StatusBadRequest, "late", "Ordering has closed for this meal. Give a reason to add it anyway."}

type orderLine struct {
	dish     *uuid.UUID
	portions int
}

// taxShare is how much of the package price carries one tax rate, as a weight of price shares times portions.
type taxShare struct{ rate, weight int }

// split reads the package's parts for this order: the dishes to cook and the weight of each tax rate.
func split(ctx context.Context, tx pgx.Tx, in OrderInput, hotelRate int) (lines []orderLine, taxes []taxShare, chosen map[uuid.UUID]int, err error) {
	rows, err := tx.Query(ctx, `select dish_id, quantity, choice, price_share, coalesce(vat_percent, $2) from package_part where extra_id = $1 order by position`, in.PackageID, hotelRate)
	if err != nil {
		return nil, nil, nil, err
	}
	picks, used := map[uuid.UUID]int{}, map[uuid.UUID]bool{}
	for _, p := range in.Dishes {
		if p.Portions < 0 {
			return nil, nil, nil, bad("Choose how many of each dish.")
		}
		picks[p.DishID] += p.Portions
	}
	chosen = map[uuid.UUID]int{}
	groups := map[int]int{} // portions chosen in each "pick 1 of"
	var dish *uuid.UUID
	var quantity, choice, share, rate int
	_, err = pgx.ForEachRow(rows, []any{&dish, &quantity, &choice, &share, &rate}, func() error {
		count := in.Portions
		if choice > 0 {
			count = 0
			groups[choice] += 0
			if dish != nil {
				count, used[*dish] = picks[*dish], true
				chosen[*dish] = count
				groups[choice] += count
			}
		}
		if count == 0 {
			return nil
		}
		i := slices.IndexFunc(taxes, func(t taxShare) bool { return t.rate == rate })
		if i < 0 {
			i, taxes = len(taxes), append(taxes, taxShare{rate: rate})
		}
		taxes[i].weight += share * count
		if dish != nil {
			id := *dish
			lines = append(lines, orderLine{&id, count * quantity})
		}
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}
	for _, n := range groups {
		if n != in.Portions {
			return nil, nil, nil, bad("Choose 1 dish for each portion.")
		}
	}
	for dish := range picks {
		if !used[dish] {
			return nil, nil, nil, bad("That dish is not a choice in this package.")
		}
	}
	if len(lines) == 0 {
		lines = []orderLine{{nil, in.Portions}}
	}
	return lines, taxes, chosen, nil
}

// closes is when ordering for a meal ends: some hours before it starts, or at the midnight before it.
func closes(date time.Time, slot Slot, hours *int, zone *time.Location) time.Time {
	midnight := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, zone)
	if hours == nil {
		hours = slot.CutoffHours
	}
	if hours == nil {
		return midnight
	}
	start, _ := time.Parse("15:04", slot.From)
	return midnight.Add(time.Duration(start.Hour()-*hours)*time.Hour + time.Duration(start.Minute())*time.Minute)
}

// Order records meals for a stay, 1 row for each date and dish, and bills each date through the extras sale path.
// A package whose price model is "included" is billed by whatever includes it, so nothing is added here.
// A missing or closed stay or package is pgx.ErrNoRows.
func Order(ctx context.Context, tx pgx.Tx, in OrderInput) ([]uuid.UUID, error) {
	// The lock makes 2 taps or 2 people wait, so the second sees the first one's key.
	var status string
	if err := tx.QueryRow(ctx, `select status from reservation where id = $1 and property_id = $2 for update`, in.Reservation, in.Property).Scan(&status); err != nil {
		return nil, err
	}
	if in.Key != "" {
		rows, err := tx.Query(ctx, `select id from meal_order where reservation_id = $1 and idempotency_key = $2 order by id`, in.Reservation, in.Key)
		if err != nil {
			return nil, err
		}
		if first, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil || len(first) > 0 {
			return first, err
		}
	}
	if status != "pending" && status != "confirmed" && status != "checked_in" {
		return nil, bad("This stay is closed.")
	}
	var name, model, mealSlot, zoneName, category string
	var cutoff, notice *int
	var hotelRate int
	var from, to time.Time
	if err := tx.QueryRow(ctx, `select e.name, e.price_model, e.meal_slot, e.cutoff_hours, p.time_zone, p.vat_percent, e.notice_hours, e.category,
		(select min(lower(stay)) from reservation_room where reservation_id = $3), (select max(upper(stay)) from reservation_room where reservation_id = $3)
		from extra e join property p on p.id = e.property_id
		where e.id = $1 and e.property_id = $2 and e.active and e.category <> '' and (not exists (select 1 from extra_scope where extra_id = e.id)
			or exists (select 1 from extra_scope s join reservation_room rr on rr.reservation_id = $3 and (s.room_type_id = rr.room_type_id or s.room_id = rr.room_id) where s.extra_id = e.id))`,
		in.PackageID, in.Property, in.Reservation).Scan(&name, &model, &mealSlot, &cutoff, &zoneName, &hotelRate, &notice, &category, &from, &to); err != nil {
		return nil, err
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	rules, err := Settings(ctx, tx, in.Property)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == in.Slot })
	in.LateReason = strings.TrimSpace(in.LateReason)
	if i < 0 || (mealSlot != "" && mealSlot != in.Slot) || in.Portions < 1 || in.Portions > 100 || len(in.Dates) < 1 || len(in.Dates) > 31 ||
		utf8.RuneCountInString(in.LateReason) > 500 || len(in.Key) > 100 {
		return nil, bad("Choose the dates, the meal time and how many.")
	}
	slices.Sort(in.Dates)
	var limit *int
	var needsApproval bool
	// The lock makes 2 stays taking the last portion of a day wait for each other.
	if err := tx.QueryRow(ctx, `select daily_limit, needs_approval from extra where id = $1 for no key update`, in.PackageID).Scan(&limit, &needsApproval); err != nil {
		return nil, err
	}
	dates, late := make([]time.Time, len(in.Dates)), make([]string, len(in.Dates))
	for n, text := range in.Dates {
		if dates[n], err = time.Parse("2006-01-02", text); err != nil || dates[n].Before(from) || dates[n].After(to) || (n > 0 && text == in.Dates[n-1]) {
			return nil, bad("Choose dates inside the stay, each once.")
		}
		short := insideNotice(in.Now, dates[n], rules.Slots[i].From, notice, zone)
		if short && in.LateReason == "" {
			return nil, refusal{http.StatusBadRequest, "late", NoticeError(*notice).Error()}
		}
		if short || !in.Now.Before(closes(dates[n], rules.Slots[i], cutoff, zone)) {
			if in.LateReason == "" {
				return nil, errLate
			}
			late[n] = in.LateReason
		}
		if limit != nil && !in.Included {
			sold, err := soldOn(ctx, tx, in.PackageID, dates[n], "ordered", "served", "waiting")
			if err != nil {
				return nil, err
			}
			if sold+in.Portions > *limit && in.Source == "guest" {
				return nil, ErrSoldOut
			}
			if sold+in.Portions > *limit && in.LateReason == "" {
				return nil, refusal{http.StatusBadRequest, "late", "The daily limit is reached. Give a reason to add it anyway."}
			}
		}
	}
	lines, taxes, chosen, err := split(ctx, tx, in, hotelRate)
	if err != nil {
		return nil, err
	}
	var price extras.Priced
	var cost *int64 // nil while an ingredient has no price
	if model != "included" {
		var source string
		if err := tx.QueryRow(ctx, `select source_channel from reservation where id = $1`, in.Reservation).Scan(&source); err != nil {
			return nil, err
		}
		if price, err = extras.Resolve(ctx, tx, in.Property, in.PackageID, source); err != nil {
			return nil, err
		}
		switch c, err := packageCost(ctx, tx, in.Property, in.PackageID, chosen, in.Portions); {
		case err == nil:
			cost = &c
		case !errors.Is(err, ErrNoPrice):
			return nil, err
		}
	}
	if in.Included {
		if err := replaceChoices(ctx, tx, in, dates, lines); err != nil {
			return nil, err
		}
		model = "included"
	}
	hold, err := holdIfLarge(ctx, tx, in, model, dates, lines, price.Price)
	if err != nil {
		return nil, err
	}
	if hold != nil && in.Source == "guest" {
		return nil, errLargeGuest // a guest cannot ask an approver, so reception takes it
	}
	// A guest's request is held like a large order, and the desk answers it.
	asks := needsApproval && in.Source == "guest" && !in.Included
	if asks {
		hold = &holding{}
	}
	orderStatus := "ordered"
	if hold != nil {
		orderStatus = "waiting"
	}
	out := []uuid.UUID{}
	first := []uuid.UUID{}
	for n, date := range dates {
		if isOccasion(category) {
			if err := keepOccasion(ctx, tx, in.Org, in.Property, in.Reservation, in.PackageID, date, rules.Slots[i].From); err != nil {
				return nil, err
			}
		}
		billed := []uuid.UUID{}
		if model == "stay" && n > 0 {
			billed = first // 1 charge for the stay, shared by its dates so cancelling 1 takes off its part
		}
		// A price per stay is charged once, on the first date, and carries the cost of every date.
		if model != "included" && !(model == "stay" && n > 0) {
			dayCost := cost
			if model == "stay" && cost != nil {
				dayCost = new(*cost * int64(len(dates)))
			}
			if hold != nil {
				hold.change.Bills = append(hold.change.Bills, heldBill{Text: name + ", " + date.Format("Jan 2"), Cost: dayCost})
			} else if billed, err = bill(ctx, tx, in, name+", "+date.Format("Jan 2"), price, dayCost, taxes, hotelRate); err != nil {
				return nil, err
			}
		}
		if n == 0 {
			first = billed
		}
		for i, line := range lines {
			id := ids.New()
			var held int64
			if hold != nil && len(hold.change.Bills) > 0 {
				last := &hold.change.Bills[len(hold.change.Bills)-1]
				last.Orders = append(last.Orders, id)
				if i == 0 && (model != "stay" || n == 0) {
					held = price.Price * int64(in.Portions)
				}
			}
			var by *uuid.UUID
			if in.By != uuid.Nil {
				by = &in.By
			}
			if _, err := tx.Exec(ctx, `insert into meal_order (id, organization_id, property_id, reservation_id, extra_id, dish_id, date, slot, portions, source, folio_line_ids, entered_by, late_reason, idempotency_key, created_at, included, status, held_amount)
				values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
				id, in.Org, in.Property, in.Reservation, in.PackageID, line.dish, date, in.Slot, line.portions, in.Source, billed, by, late[n], in.Key, in.Now, in.Included, orderStatus, held); err != nil {
				return nil, err
			}
			out = append(out, id)
		}
	}
	if asks {
		hold.keep(in, taxes, hotelRate, price)
		if _, err := tx.Exec(ctx, `update meal_order set ask = $2 where id = any($1)`, out, hold.change); err != nil {
			return nil, err
		}
		if err := tellRequest(ctx, tx, in, name); err != nil {
			return nil, err
		}
	} else if hold != nil {
		if err := hold.ask(ctx, tx, in, name, taxes, hotelRate, price, cost, out); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(out, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	entry := audit.Entry{Action: "meal.ordered", TargetType: "reservation", TargetID: in.Reservation, TargetLabel: name, After: in}
	if in.By == uuid.Nil {
		return out, audit.RecordSystem(ctx, tx, in.Org, "website", entry)
	}
	return out, audit.Record(ctx, tx, entry)
}

// replaceChoices checks that the stay includes these dishes on these dates, and cancels the choice made before.
// A choice carries no money, so cancelling it reverses nothing.
func replaceChoices(ctx context.Context, tx pgx.Tx, in OrderInput, dates []time.Time, lines []orderLine) error {
	all, groups, err := included(ctx, tx, in.Property, dates[0], dates[len(dates)-1], &in.Reservation)
	if err != nil {
		return err
	}
	for _, date := range dates {
		left := map[int]int{} // portions of each "pick 1 of" included on the date
		for _, p := range all {
			if p.Date.Equal(date) && p.Slot == in.Slot && p.Extra == in.PackageID {
				left[groups[[2]uuid.UUID{p.Extra, p.Dish}]] += p.Included
			}
		}
		for _, line := range lines {
			if line.dish == nil {
				return bad("That meal is not included on that date.")
			}
			group, known := groups[[2]uuid.UUID{in.PackageID, *line.dish}]
			if group > 0 {
				left[group] -= line.portions
			}
			if !known || len(left) == 0 || left[group] < 0 {
				return bad("That many portions are not included on that date.")
			}
		}
		if _, err := tx.Exec(ctx, `update meal_order set status = 'cancelled' where reservation_id = $1 and extra_id = $2 and date = $3 and slot = $4
			and included and status = 'ordered'`, in.Reservation, in.PackageID, date, in.Slot); err != nil {
			return err
		}
		var served bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from meal_order where reservation_id = $1 and extra_id = $2 and date = $3 and slot = $4
			and included and status = 'served')`, in.Reservation, in.PackageID, date, in.Slot).Scan(&served); err != nil {
			return err
		}
		if served {
			return bad("That meal was already served.")
		}
	}
	return nil
}

// bill adds 1 date's sale to the folio, as 1 line for each tax rate in the package.
func bill(ctx context.Context, tx pgx.Tx, in OrderInput, text string, price extras.Priced, cost *int64, taxes []taxShare, hotelRate int) ([]uuid.UUID, error) {
	total, weight := price.Price*int64(in.Portions), 0
	for _, t := range taxes {
		weight += t.weight
	}
	if weight == 0 {
		taxes, weight = []taxShare{{hotelRate, 1}}, 1
	}
	out := []uuid.UUID{}
	left, spent := total, int64(0)
	for i, t := range taxes {
		amount := total * int64(t.weight) / int64(weight)
		if i == len(taxes)-1 { // the last line takes what rounding left over
			amount = left
		}
		left -= amount
		var part *int64
		if cost != nil {
			part = new(*cost * int64(t.weight) / int64(weight))
			if i == len(taxes)-1 {
				*part = *cost - spent
			}
			spent += *part
		}
		if amount == 0 {
			continue
		}
		sale := extras.Sale{Description: text, Quantity: in.Portions, Unit: price.Price, Cost: part, CommissionBP: price.CommissionBP, VATPercent: t.rate}
		if len(taxes) > 1 {
			sale.Quantity, sale.Unit = 1, amount
		}
		line, err := extras.AddSale(ctx, tx, in.Org, in.Property, in.Reservation, in.PackageID, in.By, in.Now, sale)
		if err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, nil
}

type orderedDish struct {
	Name     string `json:"name"`
	Portions int    `json:"portions"`
}

// orderOut is 1 date's order of a package. It carries what the guest pays and never what it costs.
type orderOut struct {
	Date        string        `json:"date"`
	Slot        string        `json:"slot"`
	PackageName string        `json:"packageName"`
	Status      string        `json:"status"`
	Source      string        `json:"source"`
	EnteredBy   string        `json:"enteredBy"`
	LateReason  string        `json:"lateReason"`
	Amount      int64         `json:"amount"`
	Dishes      []orderedDish `json:"dishes"`
	OrderIDs    []uuid.UUID   `json:"orderIds"`
}

func (h *handler) mountOrders(mux *http.ServeMux) {
	mux.HandleFunc("/api/reservations/{id}/meals/charge", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPost: httpx.Wrap(access.Require(h.Deps, access.OrdersEdit)(http.HandlerFunc(h.reviewCharge))),
	}))
	mux.HandleFunc("/api/reservations/{id}/meals/late", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: httpx.Wrap(access.Require(h.Deps, access.OrdersView)(http.HandlerFunc(h.lateCheck)))}))
	mux.HandleFunc("/api/reservations/{id}/meals", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  httpx.Wrap(access.Require(h.Deps, access.OrdersView)(http.HandlerFunc(h.listOrders))),
		http.MethodPost: httpx.Wrap(access.Require(h.Deps, access.OrdersEdit)(http.HandlerFunc(h.addOrder))),
	}))
}

func (h *handler) listOrders(w http.ResponseWriter, r *http.Request) {
	var res struct {
		From      string      `json:"from"`
		To        string      `json:"to"`
		Orders    []orderOut  `json:"orders"`
		Diet      []dietOut   `json:"diet"`
		Conflicts []Conflict  `json:"conflicts"`
		Allergens []string    `json:"allergens"`
		Included  []uuid.UUID `json:"included"` // the packages this stay includes
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			return pgx.ErrNoRows
		}
		if err := tx.QueryRow(ctx, `select min(lower(rr.stay))::text, max(upper(rr.stay))::text from reservation r join reservation_room rr on rr.reservation_id = r.id
			where r.id = $1 and r.property_id = $2 group by r.id`, id, a.PropertyID).Scan(&res.From, &res.To); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `select o.date::text, o.slot, e.name, o.status, o.source, coalesce(u.name, ''), o.late_reason,
			coalesce(sum(c.on_bill), 0)::bigint,
			jsonb_agg(jsonb_build_object('name', coalesce(d.name, e.name), 'portions', o.portions) order by d.name), array_agg(o.id order by o.id)
			from meal_order o join extra e on e.id = o.extra_id left join dish d on d.id = o.dish_id left join app_user u on u.id = o.entered_by
			left join (select order_id, sum(share - back) as on_bill from (`+chargeSQL+`) x group by 1) c on c.order_id = o.id
			where o.reservation_id = $1
			group by o.date, o.slot, e.name, o.status, o.source, u.name, o.late_reason, o.folio_line_ids, o.created_at
			order by o.date, array_position(array['breakfast', 'lunch', 'dinner'], o.slot), o.created_at`, id)
		if err != nil {
			return err
		}
		if res.Orders, err = pgx.CollectRows(rows, pgx.RowToStructByPos[orderOut]); err != nil {
			return err
		}
		if res.Diet, err = dietOf(ctx, tx, id); err != nil {
			return err
		}
		if res.Conflicts, err = Conflicts(ctx, tx, id); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `select distinct extra_id from reservation_meal where reservation_id = $1 and not ordered order by 1`, id)
		if err != nil {
			return err
		}
		if res.Included, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
			return err
		}
		rules, err := Settings(ctx, tx, a.PropertyID)
		res.Allergens = rules.Allergens
		return err
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

func (h *handler) addOrder(w http.ResponseWriter, r *http.Request) {
	var in OrderInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	var made []uuid.UUID
	var waiting bool
	h.in(w, r, func(tx pgx.Tx, a access.Actor) (err error) {
		if in.Reservation, err = uuid.Parse(r.PathValue("id")); err != nil {
			return pgx.ErrNoRows
		}
		// An included meal has no price of its own, so adding one here would give it away.
		var model string
		if err := tx.QueryRow(r.Context(), `select price_model from extra where id = $1 and property_id = $2`, in.PackageID, a.PropertyID).Scan(&model); err != nil {
			return err
		}
		if model == "included" && !in.Included {
			return bad("This package is only sold as part of a room offer.")
		}
		in.Org, in.Property, in.Source, in.By, in.Role, in.Now = a.OrgID, a.PropertyID, "staff", a.UserID, a.Role, h.Clock()
		made, err = Order(r.Context(), tx, in)
		if errors.Is(err, folio.ErrBad) {
			return bad("That meal cannot be added to this stay.")
		}
		if err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `select exists (select 1 from meal_order where id = any($1) and status = 'waiting')`, made).Scan(&waiting)
	}, func() { httpx.JSON(w, http.StatusCreated, map[string]any{"ids": made, "waiting": waiting}) })
}

type holding struct {
	need   Need
	change heldOrder
	sales  int64
	meals  []Meal
}

// holdIfLarge is nil when the order can go to the kitchen at once.
func holdIfLarge(ctx context.Context, tx pgx.Tx, in OrderInput, model string, dates []time.Time, lines []orderLine, price int64) (*holding, error) {
	if model == "included" || in.Role == access.Owner {
		return nil, nil
	}
	h := &holding{}
	portions := 0
	for _, l := range lines {
		portions += l.portions
	}
	for n, date := range dates {
		amount := price * int64(in.Portions)
		if model == "stay" && n > 0 {
			amount = 0
		}
		h.meals = append(h.meals, Meal{Date: date, Portions: portions, Amount: amount})
		h.sales += amount
	}
	var err error
	if h.need, err = Check(ctx, tx, in.Property, Spend{Kind: LargeOrderSpend, Reservation: in.Reservation, Meals: h.meals}); err != nil || h.need.Rule == "" {
		return nil, err
	}
	return h, nil
}

// keep notes what a waiting order will charge once someone says yes.
func (h *holding) keep(in OrderInput, taxes []taxShare, hotelRate int, price extras.Priced) {
	h.change.Reservation, h.change.Package, h.change.By, h.change.Portions, h.change.Price, h.change.HotelRate = in.Reservation, in.PackageID, in.By, in.Portions, price, hotelRate
	for _, t := range taxes {
		h.change.Taxes = append(h.change.Taxes, [2]int{t.rate, t.weight})
	}
}

// ask stores the request of a waiting order, with what it will charge once approved.
func (h *holding) ask(ctx context.Context, tx pgx.Tx, in OrderInput, name string, taxes []taxShare, hotelRate int, price extras.Priced, cost *int64, orders []uuid.UUID) error {
	var zoneName string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, in.Property).Scan(&zoneName); err != nil {
		return err
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	rules, err := Settings(ctx, tx, in.Property)
	if err != nil {
		return err
	}
	first := h.meals[0].Date
	lapses := LapsesAt(rules.MarketDays, first, zone)
	if i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == in.Slot }); !lapses.After(in.Now) && i >= 0 {
		lapses = closes(first, rules.Slots[i], new(int), zone) // ordered after that noon, so it lapses when the meal starts
	}
	h.keep(in, taxes, hotelRate, price)
	total := 0
	for _, m := range h.meals {
		total += m.Portions
	}
	figures := map[string]any{"name": name, "slot": in.Slot, "portions": total, "dates": len(h.meals), "price": price.Price, "sales": h.sales,
		"period": h.need.Period, "total": h.need.Total, "limit": h.need.Limit, "byPortions": h.need.Portions}
	if cost != nil {
		figures["cost"] = *cost * int64(len(h.meals))
	}
	id, err := request(ctx, tx, asking{Org: in.Org, Property: in.Property, By: in.By, Need: h.need, Kind: LargeOrderSpend, Now: in.Now, Lapses: &lapses,
		Title: "A large order needs approval: " + name, Figures: figures, Change: h.change})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `update meal_order set approval_id = $2 where id = any($1)`, orders, id)
	return err
}

// lateCheck tells the desk, before it adds a meal, whether ordering has closed, so the reason is asked for up front.
func (h *handler) lateCheck(w http.ResponseWriter, r *http.Request) {
	var late bool
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx, q := r.Context(), r.URL.Query()
		pkg, err := uuid.Parse(q.Get("packageId"))
		date, derr := time.Parse("2006-01-02", q.Get("date"))
		if err != nil || derr != nil {
			return bad("Choose a package and a date.")
		}
		var cutoff, notice *int
		var zoneName string
		if err := tx.QueryRow(ctx, `select e.cutoff_hours, e.notice_hours, p.time_zone from extra e join property p on p.id = e.property_id where e.id = $1 and e.property_id = $2`,
			pkg, a.PropertyID).Scan(&cutoff, &notice, &zoneName); err != nil {
			return err
		}
		zone, err := time.LoadLocation(zoneName)
		if err != nil {
			zone = time.UTC
		}
		rules, err := Settings(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == q.Get("slot") })
		if i < 0 {
			return nil
		}
		now := h.Clock()
		late = insideNotice(now, date, rules.Slots[i].From, notice, zone) || !now.Before(closes(date, rules.Slots[i], cutoff, zone))
		return nil
	}, func() { httpx.JSON(w, http.StatusOK, map[string]bool{"late": late}) })
}
