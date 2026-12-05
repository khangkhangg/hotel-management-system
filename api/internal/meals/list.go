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
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/httpx"
)

const pageSize = 50

var slotOrder = []string{"breakfast", "lunch", "dinner"}

type choiceOut struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type listDish struct {
	Name      string      `json:"name"`
	Portions  int         `json:"portions"`
	OrderID   *uuid.UUID  `json:"orderId,omitempty"`
	CanCancel bool        `json:"canCancel"`
	Choices   []choiceOut `json:"choices,omitempty"`
}

// listRow is what 1 stay has for 1 meal. It carries what the guest pays and never what it costs.
type listRow struct {
	Date          string     `json:"date"`
	Slot          string     `json:"slot"`
	ReservationID uuid.UUID  `json:"reservationId"`
	Room          string     `json:"room"`
	Guest         string     `json:"guest"`
	Status        string     `json:"status"`
	NotAsked      int        `json:"notAsked"`
	Dishes        []listDish `json:"dishes"`
	Included      []string   `json:"included"` // the packages the stay includes these meals through
	Ordered       bool       `json:"ordered"`
	Amount        int64      `json:"amount"`
	EnteredBy     string     `json:"enteredBy"`
	EnteredAt     *time.Time `json:"enteredAt"`
	Late          bool       `json:"late"`
}

type need struct {
	Kind          string     `json:"kind"`
	ReservationID uuid.UUID  `json:"reservationId"`
	Room          string     `json:"room"`
	Guest         string     `json:"guest"`
	Date          string     `json:"date"`
	Slot          string     `json:"slot"`
	Dish          string     `json:"dish,omitempty"`
	Person        int        `json:"person,omitempty"`
	Allergens     []string   `json:"allergens,omitempty"`
	Unrecorded    bool       `json:"unrecorded,omitempty"`
	Count         int        `json:"count,omitempty"`
	Reason        string     `json:"reason,omitempty"`
	OrderID       *uuid.UUID `json:"orderId,omitempty"` // a guest's request, answered through it
	Amount        int64      `json:"amount,omitempty"`
	SoldOut       bool       `json:"soldOut,omitempty"`
	CanAnswer     bool       `json:"canAnswer,omitempty"`
	ApprovalID    *uuid.UUID `json:"approvalId,omitempty"`
}

type total struct {
	Date     string `json:"date"`
	Slot     string `json:"slot"`
	Portions int    `json:"portions"`
}

type listStay struct {
	Room, Guest      string
	From, To         time.Time
	Guests, NotAsked int
	Allergic         bool
	NoPlan           bool // a channel booking with nothing included and nothing ordered
}

type orderRow struct {
	ID, Reservation, Extra      uuid.UUID
	Dish                        *uuid.UUID
	Date                        time.Time
	Slot, Source, Status        string
	Portions                    int
	Included                    bool
	EnteredBy, Reason           string
	EnteredAt                   time.Time
	Lines                       []uuid.UUID
	Category, Package, DishName string
}

// billed orders keep their dish choices, because the sale carries the cost of what was ordered.
func billed(lines int, source string) bool { return lines > 0 || source == "offer" }

func stays(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time) (map[uuid.UUID]*listStay, error) {
	// shortcut: a hotel that links no meal plan to a package is never told about a missing plan, until stays record a chosen plan
	rows, err := tx.Query(ctx, `select r.id, g.name, coalesce(string_agg(x.number, ', ' order by x.number), ''), min(lower(rr.stay)), max(upper(rr.stay)),
			sum(rr.adults + rr.children)::int,
			(select count(*) from reservation_diet d where d.reservation_id = r.id and d.status <> 'not_asked')::int,
			exists (select 1 from reservation_diet d where d.reservation_id = r.id and d.status = 'allergens'),
			r.channel_booking_ref is not null and r.source_channel <> 'website'
				and exists (select 1 from meal_plan_package l where l.property_id = $1)
				and not exists (select 1 from reservation_meal m where m.reservation_id = r.id)
				and not exists (select 1 from meal_order o where o.reservation_id = r.id and o.status <> 'cancelled')
		from reservation r join guest g on g.id = r.guest_id
		join reservation_room rr on rr.reservation_id = r.id and rr.active
		left join room x on x.id = rr.room_id
		where r.property_id = $1 and r.status not in ('cancelled', 'no_show') and r.id in (
			select reservation_id from reservation_room where stay && daterange($2::date - 1, $3::date + 1)
			union select reservation_id from meal_order where property_id = $1 and date between $2 and $3)
		group by r.id, g.name`, property, from, to)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]*listStay{}
	var id uuid.UUID
	var s listStay
	var answered int
	_, err = pgx.ForEachRow(rows, []any{&id, &s.Guest, &s.Room, &s.From, &s.To, &s.Guests, &answered, &s.Allergic, &s.NoPlan}, func() error {
		kept := s
		kept.NotAsked = max(kept.Guests-answered, 0)
		out[id] = &kept
		return nil
	})
	return out, err
}

func storedOrders(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time) ([]orderRow, error) {
	rows, err := tx.Query(ctx, `select o.id, o.reservation_id, o.extra_id, o.dish_id, o.date, o.slot, o.source, o.status, o.portions, o.included,
			coalesce(u.name, ''), o.late_reason, o.created_at, o.folio_line_ids, e.category, e.name, coalesce(d.name, e.name)
		from meal_order o join extra e on e.id = o.extra_id left join dish d on d.id = o.dish_id left join app_user u on u.id = o.entered_by
		where o.property_id = $1 and o.date between $2 and $3 and o.status <> 'cancelled' order by o.created_at, o.id`, property, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[orderRow])
}

type partOf struct {
	Extra, Dish uuid.UUID
	Choice      int
	Rate        int // -1 is the hotel's rate
	Share       int
	Name        string
}

func choiceParts(ctx context.Context, tx pgx.Tx, property uuid.UUID) ([]partOf, error) {
	rows, err := tx.Query(ctx, `select p.extra_id, p.dish_id, p.choice, coalesce(p.vat_percent, -1), p.price_share, d.name
		from package_part p join extra e on e.id = p.extra_id join dish d on d.id = p.dish_id
		where e.property_id = $1 and p.choice > 0 order by p.extra_id, p.position`, property)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[partOf])
}

// swaps are the dishes that can stand in for this one. A billed order only takes dishes that split the price the same way.
func swaps(parts []partOf, extra, dish uuid.UUID, charged bool) []choiceOut {
	i := slices.IndexFunc(parts, func(p partOf) bool { return p.Extra == extra && p.Dish == dish })
	if i < 0 {
		return nil
	}
	now := parts[i]
	var out []choiceOut
	for _, p := range parts {
		if p.Extra == extra && p.Choice == now.Choice && p.Dish != dish && (!charged || p.Rate == now.Rate && p.Share == now.Share) {
			out = append(out, choiceOut{p.Dish, p.Name})
		}
	}
	return out
}

// misfitOrders are the orders whose package is only sold in other rooms, or whose room offer is not
// sold on the rate plan the stay moved to.
func misfitOrders(ctx context.Context, tx pgx.Tx, property uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := tx.Query(ctx, `select o.id from meal_order o where o.property_id = $1 and o.status = 'ordered' and (
			exists (select 1 from extra_scope s where s.extra_id = o.extra_id) and not exists (select 1 from extra_scope s join reservation_room rr
				on rr.reservation_id = o.reservation_id and rr.active and (s.room_type_id = rr.room_type_id or s.room_id = rr.room_id) where s.extra_id = o.extra_id)
			or o.source = 'offer' and exists (select 1 from reservation_meal m join reservation_room rr on rr.id = m.reservation_room_id
				where m.reservation_id = o.reservation_id and m.extra_id = o.extra_id and m.source = 'offer'
				and not exists (select 1 from room_offer_plan p where p.offer_id = m.offer_id and p.rate_plan_id = rr.rate_plan_id)))`, property)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	out := map[uuid.UUID]bool{}
	for _, id := range found {
		out[id] = true
	}
	return out, err
}

// orderList is the stays' meals from one date to another, and what the desk has to act on.
func orderList(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time) ([]*listRow, []need, error) {
	byID, err := stays(ctx, tx, property, from, to)
	if err != nil {
		return nil, nil, err
	}
	planned, err := portions(ctx, tx, property, from, to, nil)
	if err != nil {
		return nil, nil, err
	}
	orders, err := storedOrders(ctx, tx, property, from, to)
	if err != nil {
		return nil, nil, err
	}
	parts, err := choiceParts(ctx, tx, property)
	if err != nil {
		return nil, nil, err
	}
	names, err := dishNames(ctx, tx, property)
	if err != nil {
		return nil, nil, err
	}
	extraRows, err := tx.Query(ctx, `select id, name from extra where property_id = $1`, property)
	if err != nil {
		return nil, nil, err
	}
	packages := map[uuid.UUID]string{}
	var extraID uuid.UUID
	var extraName string
	if _, err := pgx.ForEachRow(extraRows, []any{&extraID, &extraName}, func() error { packages[extraID] = extraName; return nil }); err != nil {
		return nil, nil, err
	}

	found := map[string]*listRow{}
	rows := []*listRow{}
	rowFor := func(reservation uuid.UUID, date time.Time, slot string) *listRow {
		day := date.Format(time.DateOnly)
		key := day + slot + reservation.String()
		if found[key] == nil {
			s := byID[reservation]
			found[key] = &listRow{Date: day, Slot: slot, ReservationID: reservation, Room: s.Room, Guest: s.Guest, NotAsked: s.NotAsked, Dishes: []listDish{}, Included: []string{}}
			rows = append(rows, found[key])
		}
		return found[key]
	}
	byOrder := map[uuid.UUID]orderRow{}
	for _, o := range orders {
		byOrder[o.ID] = o
	}
	dishOf := func(o orderRow, name string, n int) listDish {
		id := o.ID
		d := listDish{Name: name, Portions: n, OrderID: &id, CanCancel: (o.Status == "ordered" || o.Status == "waiting") && o.Source != "offer"}
		if o.Status == "ordered" && o.Dish != nil {
			d.Choices = swaps(parts, o.Extra, *o.Dish, billed(len(o.Lines), o.Source))
		}
		return d
	}
	entered := func(row *listRow, o orderRow) {
		row.EnteredBy, row.EnteredAt, row.Late = o.EnteredBy, &o.EnteredAt, row.Late || o.Reason != ""
	}
	for _, p := range planned {
		if p.Included == 0 || byID[p.Reservation] == nil {
			continue
		}
		row := rowFor(p.Reservation, p.Date, p.Slot)
		if name := packages[p.Extra]; !slices.Contains(row.Included, name) {
			row.Included = append(row.Included, name)
		}
		if o, ok := byOrder[p.Order]; ok {
			row.Dishes = append(row.Dishes, dishOf(o, names[p.Dish], p.Included))
			entered(row, o)
		} else if i := slices.IndexFunc(row.Dishes, func(d listDish) bool { return d.OrderID == nil && d.Name == names[p.Dish] }); i >= 0 {
			row.Dishes[i].Portions += p.Included
		} else {
			row.Dishes = append(row.Dishes, listDish{Name: names[p.Dish], Portions: p.Included})
		}
	}
	misfits, err := misfitOrders(ctx, tx, property)
	if err != nil {
		return nil, nil, err
	}
	paid := map[uuid.UUID]*listRow{} // 1 bill line is shared by the dishes of 1 sale, so it is added once
	waiting := map[*listRow]bool{}
	needs := []need{}
	about := func(kind string, reservation uuid.UUID, date, slot string) need {
		s := byID[reservation]
		return need{Kind: kind, ReservationID: reservation, Room: s.Room, Guest: s.Guest, Date: date, Slot: slot}
	}
	seen := map[string]bool{}
	for _, o := range orders {
		s := byID[o.Reservation]
		if s == nil {
			continue
		}
		day := o.Date.Format(time.DateOnly)
		flag := func(kind, dish, reason string) {
			if key := kind + day + o.Slot + o.Reservation.String(); !seen[key] {
				seen[key] = true
				n := about(kind, o.Reservation, day, o.Slot)
				n.Dish, n.Reason = dish, reason
				needs = append(needs, n)
			}
		}
		if o.Category == "birthday" || o.Category == "anniversary" {
			flag("occasion", o.Package, "")
		}
		if o.Reason != "" {
			flag("late", o.DishName, o.Reason)
		}
		if o.Date.Before(s.From) || o.Date.After(s.To) {
			flag("outside", o.DishName, "")
		}
		if misfits[o.ID] {
			flag("room", o.Package, "")
		}
		if o.Included {
			continue // already counted with the stay's included meals
		}
		row := rowFor(o.Reservation, o.Date, o.Slot)
		row.Dishes, row.Ordered = append(row.Dishes, dishOf(o, o.DishName, o.Portions)), true
		waiting[row] = waiting[row] || o.Status == "waiting"
		entered(row, o)
		for _, line := range o.Lines {
			paid[line] = row
		}
	}
	lines := make([]uuid.UUID, 0, len(paid))
	for line := range paid {
		lines = append(lines, line)
	}
	amounts, err := tx.Query(ctx, `select f.id, f.quantity * f.unit_price + coalesce((select sum(r.unit_price) from folio_line r where r.reverses = f.id), 0)::bigint
		from folio_line f where f.id = any($1)`, lines)
	if err != nil {
		return nil, nil, err
	}
	var line uuid.UUID
	var amount int64
	if _, err := pgx.ForEachRow(amounts, []any{&line, &amount}, func() error { paid[line].Amount += amount; return nil }); err != nil {
		return nil, nil, err
	}

	conflicted := map[string]bool{}
	checked := map[uuid.UUID]bool{}
	for _, row := range rows {
		s := byID[row.ReservationID]
		if checked[row.ReservationID] {
			continue
		}
		checked[row.ReservationID] = true
		if s.Allergic {
			list, err := Conflicts(ctx, tx, row.ReservationID)
			if err != nil {
				return nil, nil, err
			}
			for _, c := range list {
				if c.Date < from.Format(time.DateOnly) || c.Date > to.Format(time.DateOnly) {
					continue
				}
				conflicted[c.Date+c.Slot+row.ReservationID.String()] = true
				n := about("allergy", row.ReservationID, c.Date, c.Slot)
				n.Person, n.Dish, n.Allergens, n.Unrecorded = c.Person, c.DishName, c.Allergens, c.Unrecorded
				needs = append(needs, n)
			}
		}
		if s.NotAsked > 0 {
			n := about("not_asked", row.ReservationID, "", "")
			n.Count = s.NotAsked
			needs = append(needs, n)
		}
	}
	for id, s := range byID {
		if s.NoPlan && !s.From.After(to) {
			needs = append(needs, about("no_plan", id, s.From.Format(time.DateOnly), ""))
		}
	}
	// shortcut: 1 ticked room marks a stay of 2 rooms, split the row by room when group stays need it
	ticked := map[string]string{}
	var key, mark string
	marks, err := tx.Query(ctx, `select date::text || slot || reservation_id::text, case when bool_and(no_show) then 'no_show' else 'served' end
		from meal_served where property_id = $1 and date between $2 and $3 group by 1`, property, from, to)
	if err != nil {
		return nil, nil, err
	}
	if _, err := pgx.ForEachRow(marks, []any{&key, &mark}, func() error { ticked[key] = mark; return nil }); err != nil {
		return nil, nil, err
	}
	for _, row := range rows {
		switch {
		case ticked[row.Date+row.Slot+row.ReservationID.String()] != "":
			row.Status = ticked[row.Date+row.Slot+row.ReservationID.String()]
		case conflicted[row.Date+row.Slot+row.ReservationID.String()]:
			row.Status = "conflict"
		case waiting[row]:
			row.Status = "waiting"
		case row.NotAsked > 0:
			row.Status = "not_asked"
		case row.Ordered:
			row.Status = "ordered"
		default:
			row.Status = "booked"
		}
	}
	slices.SortFunc(rows, func(a, b *listRow) int {
		return cmp.Or(strings.Compare(a.Date, b.Date), slices.Index(slotOrder, a.Slot)-slices.Index(slotOrder, b.Slot),
			strings.Compare(a.Room, b.Room), strings.Compare(a.Guest, b.Guest))
	})
	// A meal the kitchen has closed is over, so its items leave the queue. A guest not asked stays while one of the stay's meals is still open.
	closedRows, err := tx.Query(ctx, `select date::text || slot from meal_close where property_id = $1 and date between $2 and $3`, property, from, to)
	if err != nil {
		return nil, nil, err
	}
	closedKeys, err := pgx.CollectRows(closedRows, pgx.RowTo[string])
	if err != nil {
		return nil, nil, err
	}
	closed := map[string]bool{}
	for _, k := range closedKeys {
		closed[k] = true
	}
	stillOpen := map[uuid.UUID]bool{}
	for _, o := range orders {
		if !closed[o.Date.Format(time.DateOnly)+o.Slot] {
			stillOpen[o.Reservation] = true
		}
	}
	needs = slices.DeleteFunc(needs, func(n need) bool {
		if n.Kind == "not_asked" {
			return !stillOpen[n.ReservationID]
		}
		return n.Date != "" && closed[n.Date+n.Slot]
	})
	ended, err := endedOrders(ctx, tx, property)
	if err != nil {
		return nil, nil, err
	}
	needs = append(needs, ended...)
	kinds := []string{"request", "rejected", "lapsed", "allergy", "not_asked", "occasion", "late", "outside", "room", "no_plan"}
	slices.SortStableFunc(needs, func(a, b need) int {
		return cmp.Or(slices.Index(kinds, a.Kind)-slices.Index(kinds, b.Kind), strings.Compare(a.Date, b.Date), strings.Compare(a.Room, b.Room))
	})
	return rows, needs, nil
}

func (h *handler) mountList(mux *http.ServeMux) {
	view := httpx.Wrap(access.Require(h.Deps, access.OrdersView)(http.HandlerFunc(h.orders)))
	edit := func(f http.HandlerFunc) http.Handler {
		return httpx.Wrap(access.Require(h.Deps, access.OrdersEdit)(f))
	}
	for path, yes := range map[string]bool{"accept": true, "decline": false} {
		mux.HandleFunc("/api/meals/orders/{id}/"+path, httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.answerRequest(yes)).ServeHTTP}))
	}
	mux.HandleFunc("/api/meals/orders", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: view.ServeHTTP}))
	mux.HandleFunc("/api/meals/orders/{id}/cancel", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.cancelOrder).ServeHTTP}))
	mux.HandleFunc("/api/meals/orders/{id}/dish", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: edit(h.replaceDish).ServeHTTP}))
}

func (h *handler) orders(w http.ResponseWriter, r *http.Request) {
	var res struct {
		From     string     `json:"from"`
		To       string     `json:"to"`
		Slots    []Slot     `json:"slots"`
		NeedsYou []need     `json:"needsYou"`
		Rows     []*listRow `json:"rows"`
		Totals   []total    `json:"totals"`
		Total    int        `json:"total"`
		PageSize int        `json:"pageSize"`
	}
	query := r.URL.Query()
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		// booking.HotelToday cannot be used here, because booking imports this package
		var zoneName string
		if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, a.PropertyID).Scan(&zoneName); err != nil {
			return err
		}
		zone, err := time.LoadLocation(zoneName)
		if err != nil {
			zone = time.UTC
		}
		today, err := time.Parse(time.DateOnly, h.Clock().In(zone).Format(time.DateOnly))
		if err != nil {
			return err
		}
		from, to := today, today
		if text := query.Get("from"); text != "" {
			from, err = time.Parse(time.DateOnly, text)
			to = from
		}
		if text := query.Get("to"); text != "" && err == nil {
			to, err = time.Parse(time.DateOnly, text)
		}
		if err != nil || to.Before(from) || to.Sub(from) > 31*24*time.Hour {
			return bad("Choose up to 31 days.")
		}
		rules, err := Settings(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		rows, needs, err := orderList(ctx, tx, a.PropertyID, from, to)
		if err != nil {
			return err
		}
		// requests are shown whatever dates are picked, because they wait for an answer
		requests, err := openRequests(ctx, tx, a.PropertyID, today, a.Role == access.Owner || a.Role == access.Manager || rules.DeskAcceptsRequests)
		if err != nil {
			return err
		}
		needs = append(requests, needs...)
		res.From, res.To, res.Slots, res.NeedsYou, res.PageSize = from.Format(time.DateOnly), to.Format(time.DateOnly), rules.Slots, needs, pageSize
		res.Totals = []total{}
		for _, row := range rows {
			if n := len(res.Totals); n == 0 || res.Totals[n-1].Date != row.Date || res.Totals[n-1].Slot != row.Slot {
				res.Totals = append(res.Totals, total{Date: row.Date, Slot: row.Slot})
			}
			for _, d := range row.Dishes {
				res.Totals[len(res.Totals)-1].Portions += d.Portions
			}
		}
		q := strings.ToLower(strings.TrimSpace(query.Get("q")))
		rows = slices.DeleteFunc(rows, func(row *listRow) bool {
			text := row.Room + " " + row.Guest
			for _, d := range row.Dishes {
				text += " " + d.Name
			}
			source := query.Get("source")
			return !strings.Contains(strings.ToLower(text), q) ||
				query.Get("slot") != "" && query.Get("slot") != row.Slot ||
				query.Get("status") != "" && query.Get("status") != row.Status ||
				source == "ordered" && !row.Ordered || source == "included" && len(row.Included) == 0
		})
		res.Total = len(rows)
		page, _ := strconv.Atoi(query.Get("page"))
		start := min((min(max(page, 1), 100000)-1)*pageSize, len(rows))
		res.Rows = rows[start:min(start+pageSize, len(rows))]
		return nil
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

type held struct {
	reservation, extra uuid.UUID
	dish               *uuid.UUID
	source             string
	lines              []uuid.UUID
	name               string
	waits              bool
}

// hold locks the order, so of 2 people acting on it the second is told what already happened.
func hold(ctx context.Context, tx pgx.Tx, r *http.Request, property uuid.UUID) (id uuid.UUID, o held, err error) {
	if id, err = uuid.Parse(r.PathValue("id")); err != nil {
		return id, o, pgx.ErrNoRows
	}
	var status string
	// The stay is locked first, as every change to its meals and bill does.
	if _, err = tx.Exec(ctx, `select 1 from reservation where id = (select reservation_id from meal_order where id = $1) for update`, id); err != nil {
		return id, o, err
	}
	if err = tx.QueryRow(ctx, `select o.reservation_id, o.extra_id, o.dish_id, o.source, o.folio_line_ids, o.status, e.name from meal_order o join extra e on e.id = o.extra_id
		where o.id = $1 and o.property_id = $2 for update of o`, id, property).Scan(&o.reservation, &o.extra, &o.dish, &o.source, &o.lines, &status, &o.name); err != nil {
		return id, o, err
	}
	if o.waits = status == "waiting"; status != "ordered" && !o.waits {
		return id, o, refusal{http.StatusConflict, "changed", "This order was already " + status + ". Load the list again."}
	}
	return id, o, nil
}

// cancelOrder takes an order off the kitchen and its charge off the bill. After the cut-off it needs a
// reason and the late charge stays.
func (h *handler) cancelOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reason string `json:"reason"`
	}
	if r.ContentLength != 0 && !httpx.Decode(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		id, o, err := hold(ctx, tx, r, a.PropertyID)
		if err != nil {
			return err
		}
		var request uuid.UUID
		if o.waits {
			if err := tx.QueryRow(ctx, `select coalesce(approval_id, $2) from meal_order where id = $1`, id, uuid.Nil).Scan(&request); err != nil {
				return err
			}
		}
		if request != uuid.Nil { // the whole large order goes, so an approval cannot charge a part of it
			if err := withdraw(ctx, tx, a.OrgID, a.PropertyID, LargeOrderSpend, request.String()); err != nil {
				return err
			}
			if err := endLargeOrder(ctx, tx, request); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Entry{Action: "meal.cancelled", TargetType: "reservation", TargetID: o.reservation, TargetLabel: o.name, Reason: in.Reason})
		}
		if o.source == "offer" {
			return refusal{http.StatusConflict, "offer", "This is part of a room offer, so it cannot be cancelled on its own."}
		}
		if len(o.lines) > 0 {
			if err := cancelCharge(ctx, tx, a, id, o.reservation, in.Reason, h.Clock()); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update meal_order set status = 'cancelled' where id = $1`, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "meal.cancelled", TargetType: "reservation", TargetID: o.reservation, TargetLabel: o.name, Reason: in.Reason})
	}, func() { w.WriteHeader(http.StatusNoContent) })
}

func (h *handler) replaceDish(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DishID uuid.UUID `json:"dishId"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		id, o, err := hold(ctx, tx, r, a.PropertyID)
		if err != nil {
			return err
		}
		parts, err := choiceParts(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		if o.waits || o.dish == nil || !slices.ContainsFunc(swaps(parts, o.extra, *o.dish, billed(len(o.lines), o.source)), func(c choiceOut) bool { return c.ID == in.DishID }) {
			return bad("That dish cannot replace this one.")
		}
		// shortcut: the sale keeps the cost of the first dish, until the food report needs the cost of the dish served
		if _, err := tx.Exec(ctx, `update meal_order set dish_id = $2 where id = $1`, id, in.DishID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "meal.dish_replaced", TargetType: "reservation", TargetID: o.reservation, TargetLabel: o.name,
			Before: map[string]any{"dishId": o.dish}, After: map[string]any{"dishId": in.DishID}})
	}, func() { w.WriteHeader(http.StatusNoContent) })
}

// endedOrders are the rejected and lapsed large orders the front desk has not told the guest about yet.
func endedOrders(ctx context.Context, tx pgx.Tx, property uuid.UUID) ([]need, error) {
	rows, err := tx.Query(ctx, `select q.id, q.status, q.reason, r.id, g.name,
		coalesce((select min(x.number) from reservation_room rr join room x on x.id = rr.room_id where rr.reservation_id = r.id and rr.active), ''),
		min(o.date)::text, min(o.slot), min(e.name)
		from approval_request q join meal_order o on o.approval_id = q.id join reservation r on r.id = o.reservation_id
		join guest g on g.id = r.guest_id join extra e on e.id = o.extra_id
		where q.property_id = $1 and q.status in ('rejected', 'lapsed') and q.told_at is null group by q.id, r.id, g.name order by min(o.date)`, property)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (n need, err error) {
		err = row.Scan(&n.ApprovalID, &n.Kind, &n.Reason, &n.ReservationID, &n.Guest, &n.Room, &n.Date, &n.Slot, &n.Dish)
		return n, err
	})
}
