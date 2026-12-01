package meals

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/notify"
)

// The kinds of approval_request. A purchase covers both budget rules.
const (
	purchaseAsk = "purchase"
	buyListName = "buy_list"
)

type asking struct {
	ID, Org, Property, By uuid.UUID
	Need                  Need
	Kind, Target          string
	Figures, Change       any
	Now                   time.Time
	Lapses                *time.Time
	Title                 string
}

// request stores what waits and tells the approver by email and on Today. It replaces an open request about the same thing.
func request(ctx context.Context, tx pgx.Tx, in asking) (uuid.UUID, error) {
	if err := withdraw(ctx, tx, in.Org, in.Property, in.Kind, in.Target); err != nil {
		return uuid.Nil, err
	}
	if in.ID == uuid.Nil {
		in.ID = ids.New()
	}
	standIn := in.Need.StandIn
	if standIn != nil && *standIn == in.By {
		standIn = nil
	}
	change := in.Change
	if change == nil {
		change = struct{}{}
	}
	if _, err := tx.Exec(ctx, `insert into approval_request (id, organization_id, property_id, kind, target, approver, stand_in, figures, change, requested_by, created_at, decide_by, lapses_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`, in.ID, in.Org, in.Property, in.Kind, cmp.Or(in.Target, in.ID.String()), in.Need.Approver, standIn,
		in.Figures, change, in.By, in.Now, in.Now.Add(time.Duration(in.Need.AnswerHours)*time.Hour), in.Lapses); err != nil {
		return uuid.Nil, err
	}
	users, err := approversFor(ctx, tx, in.Property, in.Need.Approver, in.By)
	if err != nil {
		return uuid.Nil, err
	}
	return in.ID, tell(ctx, tx, in.Org, in.Property, in.ID, users, in.Title, in.Now)
}

func tell(ctx context.Context, tx pgx.Tx, org, property, id uuid.UUID, users []uuid.UUID, title string, now time.Time) error {
	for _, user := range users {
		if err := notify.Send(ctx, tx, notify.Input{OrgID: org, PropertyID: property, ToUser: &user, Level: notify.ActionNeeded, Email: true,
			Key: "approval:" + id.String(), Title: title, Body: "Approve or reject it on Today.", ActionURL: "/today", Now: now}); err != nil {
			return err
		}
	}
	return nil
}

// approversFor is who is asked first: the people with the approver role, or the owners when no one else has it.
func approversFor(ctx context.Context, tx pgx.Tx, property uuid.UUID, role string, requester uuid.UUID) ([]uuid.UUID, error) {
	people, err := approvers(ctx, tx, property)
	if err != nil {
		return nil, err
	}
	var out []uuid.UUID
	for _, wanted := range []string{role, string(access.Owner)} {
		for _, p := range people {
			if p.Role == wanted && p.ID != requester {
				out = append(out, p.ID)
			}
		}
		if len(out) > 0 {
			break
		}
	}
	return out, nil
}

// withdraw closes the open request about something, because it was changed or cancelled.
func withdraw(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, kind, target string) error {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `update approval_request set status = 'withdrawn' where property_id = $1 and kind = $2 and target = $3 and status = 'pending' returning id`,
		property, kind, target).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	return notify.ResolveSystem(ctx, tx, org, "approval:"+id.String())
}

// buyChange is the list that was sent.
type buyChange struct {
	From  string           `json:"from"`
	To    string           `json:"to"`
	Shelf map[string]int64 `json:"shelf"`
}

type heldLine struct {
	Key      string `json:"key"`
	Now      int64  `json:"now"`
	Wait     int64  `json:"wait"`
	NowCost  *int64 `json:"nowCost,omitempty"`
	WaitCost *int64 `json:"waitCost,omitempty"`
}

// buySplit is what of a sent list may be bought now, which is what meals before the deadline need, and what waits.
// It counts from the time the list was sent, so a later deadline only adds meals.
func buySplit(ctx context.Context, tx pgx.Tx, property uuid.UUID, c buyChange, sent, decideBy time.Time) ([]heldLine, error) {
	from, errFrom := time.Parse(time.DateOnly, c.From)
	to, errTo := time.Parse(time.DateOnly, c.To)
	if err := errors.Join(errFrom, errTo); err != nil {
		return nil, err
	}
	all, err := buyList(ctx, tx, property, from, to, sent, c.Shelf, time.Time{})
	if err != nil {
		return nil, err
	}
	now, err := buyList(ctx, tx, property, from, to, sent, c.Shelf, decideBy)
	if err != nil {
		return nil, err
	}
	out := []heldLine{}
	for _, l := range all.Lines {
		line := heldLine{Key: l.Key, Wait: l.Buy, WaitCost: l.Cost}
		if i := slices.IndexFunc(now.Lines, func(n Line) bool { return n.Key == l.Key }); i >= 0 {
			n := now.Lines[i]
			line.Now, line.NowCost, line.Wait = n.Buy, n.Cost, l.Buy-n.Buy
			if l.Cost != nil && n.Cost != nil {
				rest := *l.Cost - *n.Cost
				line.WaitCost = &rest
			}
		}
		out = append(out, line)
	}
	return out, nil
}

func sums(lines []heldLine) (now, wait int64) {
	for _, l := range lines {
		if l.NowCost != nil {
			now += *l.NowCost
		}
		if l.Wait > 0 && l.WaitCost != nil {
			wait += *l.WaitCost
		}
	}
	return now, wait
}

type listRequest struct {
	ID                uuid.UUID
	Status, Approver  string
	Reason            string
	Change            buyChange
	Created, DecideBy time.Time
	Total             int64
}

// latestList is the buy list request that still says what may be bought: its dates have not passed.
func latestList(ctx context.Context, tx pgx.Tx, property uuid.UUID, today time.Time) (*listRequest, error) {
	var r listRequest
	err := tx.QueryRow(ctx, `select id, status, approver, reason, change, created_at, decide_by, (figures->>'total')::bigint from approval_request
		where property_id = $1 and kind = 'purchase' and status in ('pending', 'approved', 'rejected') and change->>'to' >= $2
		order by created_at desc, id desc limit 1`, property, today.Format(time.DateOnly)).
		Scan(&r.ID, &r.Status, &r.Approver, &r.Reason, &r.Change, &r.Created, &r.DecideBy, &r.Total)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

// checkBought runs before a recorded purchase commits. Amounts that wait need a reason, and the owner is told of those
// and of purchases past a limit that no approved list covers.
func checkBought(ctx context.Context, tx pgx.Tx, a access.Actor, purchase uuid.UUID, today time.Time, need Need, buyer, reason string, total int64, lines []purchaseLine, now time.Time) error {
	if a.Role == access.Owner {
		return nil
	}
	r, err := latestList(ctx, tx, a.PropertyID, today)
	if err != nil {
		return err
	}
	held, covered := false, false
	if r != nil && r.Status == "approved" {
		var since int64
		if err := tx.QueryRow(ctx, `select coalesce(sum(total), 0)::bigint from purchase where property_id = $1 and created_at >= $2 and id <> $3`,
			a.PropertyID, r.Created, purchase).Scan(&since); err != nil {
			return err
		}
		covered = since+total <= r.Total
	} else if r != nil {
		waits, err := buySplit(ctx, tx, a.PropertyID, r.Change, r.Created, r.DecideBy)
		if err != nil {
			return err
		}
		for _, l := range lines {
			i := slices.IndexFunc(waits, func(w heldLine) bool { return w.Key == strings.ToLower(l.Key) })
			if i < 0 || waits[i].Wait <= 0 {
				continue
			}
			var before int64
			if err := tx.QueryRow(ctx, `select coalesce(sum(l.quantity), 0)::bigint from purchase_line l join purchase p on p.id = l.purchase_id
				where p.property_id = $1 and p.created_at >= $2 and p.id <> $3 and coalesce(l.ingredient_id::text, 'item:' || lower(l.name)) = $4`,
				a.PropertyID, r.Created, purchase, waits[i].Key).Scan(&before); err != nil {
				return err
			}
			held = held || before+l.Quantity > waits[i].Now
		}
	}
	if held && reason == "" {
		return bad("That amount waits for approval. Say why it was bought now.")
	}
	if !held && (need.Rule == "" || covered) {
		return nil
	}
	body := "Bought by " + buyer + "."
	if reason != "" {
		body += " Reason: " + reason
	}
	title := "A purchase passed a food limit"
	if held {
		title = "Bought before approval"
	}
	if err := notify.Send(ctx, tx, notify.Input{OrgID: a.OrgID, PropertyID: a.PropertyID, ToRole: access.Owner, Level: notify.ActionNeeded,
		Key: "bought:" + purchase.String(), Title: title, Body: body, ActionURL: "/meals/buy", Now: now}); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "purchase.flagged", TargetType: "purchase", TargetID: purchase, Reason: reason})
}

// dishCosts are today's costs of the dishes that have every price.
func dishCosts(ctx context.Context, tx pgx.Tx, property uuid.UUID, dishes []uuid.UUID) (map[uuid.UUID]int64, error) {
	out := map[uuid.UUID]int64{}
	for _, id := range dishes {
		cost, err := DishCost(ctx, tx, property, id)
		if errors.Is(err, ErrNoPrice) {
			continue
		} else if err != nil {
			return nil, err
		}
		out[id] = cost
	}
	return out, nil
}

func dishesUsing(ctx context.Context, tx pgx.Tx, ingredient uuid.UUID) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `select distinct dish_id from recipe_line where ingredient_id = $1`, ingredient)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

// askDishCosts runs after a recipe or price change. The new values apply at once, and a large move is shown to the owner.
// While a request is open the first old cost stays the one compared, so small steps do not get under the limit.
func askDishCosts(ctx context.Context, tx pgx.Tx, a access.Actor, before map[uuid.UUID]int64, now time.Time) error {
	for dish, was := range before {
		after, err := DishCost(ctx, tx, a.PropertyID, dish)
		if errors.Is(err, ErrNoPrice) {
			continue
		} else if err != nil {
			return err
		}
		if after == was {
			continue
		}
		var first int64
		err = tx.QueryRow(ctx, `select (figures->>'before')::bigint from approval_request where property_id = $1 and kind = 'dish_cost' and target = $2 and status = 'pending'`,
			a.PropertyID, dish.String()).Scan(&first)
		if err == nil {
			was = first
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		need, err := Check(ctx, tx, a.PropertyID, Spend{Kind: DishCostSpend, Before: was, After: after})
		if err != nil {
			return err
		}
		if a.Role == access.Owner || need.Rule == "" {
			if err := withdraw(ctx, tx, a.OrgID, a.PropertyID, DishCostSpend, dish.String()); err != nil {
				return err
			}
			continue
		}
		var name string
		if err := tx.QueryRow(ctx, `select name from dish where id = $1`, dish).Scan(&name); err != nil {
			return err
		}
		if _, err := request(ctx, tx, asking{Org: a.OrgID, Property: a.PropertyID, By: a.UserID, Need: need, Kind: DishCostSpend, Target: dish.String(), Now: now,
			Title:   "Dish cost change: " + name,
			Figures: map[string]any{"name": name, "before": was, "after": after, "percent": (after - was) * 100 / was}}); err != nil {
			return err
		}
	}
	return nil
}

// marginDishCost is the higher of today's cost and the cost before a change that still waits.
func marginDishCost(ctx context.Context, tx pgx.Tx, property, dish uuid.UUID) (int64, error) {
	cost, err := DishCost(ctx, tx, property, dish)
	if err != nil {
		return 0, err
	}
	var before int64
	err = tx.QueryRow(ctx, `select (figures->>'before')::bigint from approval_request where property_id = $1 and kind = 'dish_cost' and target = $2 and status = 'pending'`,
		property, dish.String()).Scan(&before)
	if errors.Is(err, pgx.ErrNoRows) {
		return cost, nil
	}
	return max(cost, before), err
}

// margin is what a package or room offer sells for and costs. checked is false when it has no price of its own or a cost is unknown.
type margin struct {
	price, cost     int64
	onSale, checked bool
}

type marginChange struct {
	Type string          `json:"type"` // package or offer
	Body json.RawMessage `json:"body"`
}

type gated struct {
	target uuid.UUID
	adding bool
	name   string
	kind   string
	body   any
	margin func(pgx.Tx) (margin, error)
	write  func(tx pgx.Tx, offSale bool) error
}

// keepMargin saves a package or room offer, unless the change takes its margin further below the floor.
// Then the old version stays on sale (a new one is kept off sale) and the change waits.
func keepMargin(ctx context.Context, tx pgx.Tx, a access.Actor, now time.Time, g gated) (waits bool, err error) {
	var old margin
	if !g.adding {
		if old, err = g.margin(tx); err != nil {
			return false, err
		}
	}
	sub, err := tx.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer sub.Rollback(ctx)
	if err := g.write(sub, false); err != nil {
		return false, err
	}
	next, err := g.margin(sub)
	if err != nil {
		return false, err
	}
	var need Need
	if a.Role != access.Owner && next.checked && next.onSale {
		if need, err = Check(ctx, sub, a.PropertyID, Spend{Kind: MarginSpend, Price: next.price, Cost: next.cost}); err != nil {
			return false, err
		}
	}
	worse := g.adding || !old.onSale || !old.checked || (next.price-next.cost)*old.price < (old.price-old.cost)*next.price
	if need.Rule == "" || !worse {
		if err := sub.Commit(ctx); err != nil {
			return false, err
		}
		return false, withdraw(ctx, tx, a.OrgID, a.PropertyID, MarginSpend, g.target.String())
	}
	if err := sub.Rollback(ctx); err != nil {
		return false, err
	}
	if g.adding {
		if err := g.write(tx, true); err != nil {
			return false, err
		}
	}
	body, err := json.Marshal(g.body)
	if err != nil {
		return false, err
	}
	figures := map[string]any{"name": g.name, "type": g.kind, "price": next.price, "cost": next.cost, "marginPct": (next.price - next.cost) * 100 / next.price}
	if old.onSale {
		figures["oldPrice"] = old.price
	}
	b, err := loadBudget(ctx, tx, a.PropertyID)
	if err != nil {
		return false, err
	}
	figures["floor"] = b.rule(MarginSpend).Percent
	_, err = request(ctx, tx, asking{Org: a.OrgID, Property: a.PropertyID, By: a.UserID, Need: need, Kind: MarginSpend, Target: g.target.String(), Now: now,
		Title: "Price below the margin floor: " + g.name, Figures: figures, Change: marginChange{g.kind, body}})
	return true, err
}

// heldBill is 1 sale that a waiting large order makes when approved.
type heldBill struct {
	Text   string      `json:"text"`
	Cost   *int64      `json:"cost"`
	Orders []uuid.UUID `json:"orders"`
}

type heldOrder struct {
	Reservation uuid.UUID     `json:"reservation"`
	Package     uuid.UUID     `json:"package"`
	By          uuid.UUID     `json:"by"`
	Portions    int           `json:"portions"`
	Price       extras.Priced `json:"price"`
	Taxes       [][2]int      `json:"taxes"`
	HotelRate   int           `json:"hotelRate"`
	Bills       []heldBill    `json:"bills"`
}

// chargeHeld posts an approved large order's sales and sends it to the kitchen.
// id is the approval the orders wait on, nil for a guest's request.
func chargeHeld(ctx context.Context, tx pgx.Tx, a access.Actor, id *uuid.UUID, o heldOrder, now time.Time) error {
	var open bool
	if err := tx.QueryRow(ctx, `select status in ('pending', 'confirmed', 'checked_in') from reservation where id = $1 for update`, o.Reservation).Scan(&open); err != nil {
		return err
	}
	gone := refusal{http.StatusConflict, "changed", "That order was cancelled or its stay is closed."}
	if !open {
		return gone
	}
	taxes := make([]taxShare, len(o.Taxes))
	for i, t := range o.Taxes {
		taxes[i] = taxShare{t[0], t[1]}
	}
	sold := 0
	for _, b := range o.Bills {
		var live bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from meal_order where id = any($1) and approval_id is not distinct from $2 and status = 'waiting')`, b.Orders, id).Scan(&live); err != nil {
			return err
		}
		if !live {
			continue
		}
		lines, err := bill(ctx, tx, OrderInput{Org: a.OrgID, Property: a.PropertyID, Reservation: o.Reservation, PackageID: o.Package, Portions: o.Portions, By: o.By, Now: now},
			b.Text, o.Price, b.Cost, taxes, o.HotelRate)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update meal_order set status = 'ordered', folio_line_ids = $2, held_amount = 0 where id = any($1) and status = 'waiting'`, b.Orders, lines); err != nil {
			return err
		}
		sold++
	}
	if sold == 0 {
		return gone
	}
	return nil
}

// endLargeOrder cancels what waits. Nothing was cooked, bought or charged.
func endLargeOrder(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `update meal_order set status = 'cancelled', held_amount = 0 where approval_id = $1 and status = 'waiting'`, id)
	return err
}

// tellDesk asks the front desk to tell the guest. It carries the room only: no guest name and no typed reason.
func tellDesk(ctx context.Context, tx pgx.Tx, org, property, id uuid.UUID, status string, now time.Time) error {
	var room, name string
	err := tx.QueryRow(ctx, `select coalesce((select min(x.number) from reservation_room rr join room x on x.id = rr.room_id where rr.reservation_id = o.reservation_id and rr.active), ''), e.name
		from meal_order o join extra e on e.id = o.extra_id where o.approval_id = $1 limit 1`, id).Scan(&room, &name)
	if err != nil {
		return err
	}
	title := "Order " + status + ": " + name
	if room != "" {
		title += ", room " + room
	}
	return notify.Send(ctx, tx, notify.Input{OrgID: org, PropertyID: property, ToRole: access.FrontDesk, Level: notify.ActionNeeded,
		Key: "order:" + id.String(), Title: title, Body: "Tell the guest. Nothing is cooked or charged.", ActionURL: "/meals/orders", Now: now})
}

// answerLate lapses large orders past their time and passes other unanswered requests to the stand-in. Running it again changes nothing.
func answerLate(ctx context.Context, tx pgx.Tx, org uuid.UUID, now time.Time) error {
	rows, err := tx.Query(ctx, `update approval_request r set status = case when exists (select 1 from meal_order o where o.approval_id = r.id and o.status = 'waiting') then 'lapsed' else 'withdrawn' end
		where r.status = 'pending' and r.lapses_at <= $1 returning id, property_id, status`, now)
	if err != nil {
		return err
	}
	type ended struct {
		ID, Property uuid.UUID
		Status       string
	}
	over, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ended])
	if err != nil {
		return err
	}
	for _, r := range over {
		if err := notify.ResolveSystem(ctx, tx, org, "approval:"+r.ID.String()); err != nil {
			return err
		}
		if r.Status != "lapsed" {
			continue
		}
		if err := tellDesk(ctx, tx, org, r.Property, r.ID, r.Status, now); err != nil {
			return err
		}
		if err := endLargeOrder(ctx, tx, r.ID); err != nil {
			return err
		}
		if err := audit.RecordSystem(ctx, tx, org, "meals", audit.Entry{Action: "approval.lapsed", TargetType: "approval_request", TargetID: r.ID}); err != nil {
			return err
		}
	}
	rows, err = tx.Query(ctx, `update approval_request r set passed_at = $1, decide_by = $1::timestamptz + make_interval(hours => coalesce((select answer_hours from food_budget b where b.property_id = r.property_id), 24))
		where r.status = 'pending' and r.passed_at is null and r.stand_in is not null and r.decide_by <= $1 returning id, property_id, stand_in, kind`, now)
	if err != nil {
		return err
	}
	type passed struct {
		ID, Property, StandIn uuid.UUID
		Kind                  string
	}
	late, err := pgx.CollectRows(rows, pgx.RowToStructByPos[passed])
	if err != nil {
		return err
	}
	for _, r := range late {
		if err := notify.ResolveSystem(ctx, tx, org, "approval:"+r.ID.String()); err != nil {
			return err
		}
		if err := tell(ctx, tx, org, r.Property, r.ID, []uuid.UUID{r.StandIn}, "An unanswered food request passed to you", now); err != nil {
			return err
		}
	}
	return nil
}

func (h *handler) mountApprovals(mux *http.ServeMux) {
	route := func(path, method string, p access.Permission, f http.HandlerFunc) {
		mux.HandleFunc(path, httpx.Methods(map[string]http.HandlerFunc{method: httpx.Wrap(access.Require(h.Deps, p)(f))}))
	}
	route("/api/meals/approvals", http.MethodGet, access.FoodApprove, h.listApprovals)
	route("/api/meals/approvals/buy-list", http.MethodPost, access.BuyingUse, h.sendBuyList)
	route("/api/meals/approvals/{id}/approve", http.MethodPost, access.FoodApprove, h.decide(true))
	route("/api/meals/approvals/{id}/reject", http.MethodPost, access.FoodApprove, h.decide(false))
	route("/api/meals/approvals/{id}/told", http.MethodPost, access.OrdersEdit, h.told)
}

// sendBuyList asks about a list before it is bought. A repeat tap answers with the request already open.
func (h *handler) sendBuyList(w http.ResponseWriter, r *http.Request) {
	var in buyChange
	if !httpx.Decode(w, r, &in) {
		return
	}
	var id uuid.UUID
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		from, errFrom := time.Parse(time.DateOnly, in.From)
		to, errTo := time.Parse(time.DateOnly, in.To)
		if errFrom != nil || errTo != nil || to.Before(from) || to.Sub(from) > 30*24*time.Hour || len(in.Shelf) > 500 {
			return bad("Choose up to 31 days.")
		}
		for _, n := range in.Shelf {
			if n < 0 || n > 1_000_000_000 {
				return bad("Give the shelf stock as a number of 0 or more.")
			}
		}
		if _, err := tx.Exec(ctx, `select pg_advisory_xact_lock(hashtextextended($1::text, 413))`, a.PropertyID); err != nil {
			return err
		}
		list, err := buyList(ctx, tx, a.PropertyID, from, to, h.Clock(), in.Shelf, time.Time{})
		if err != nil {
			return err
		}
		var total int64
		for _, l := range list.Lines {
			if l.Cost != nil {
				total += *l.Cost
			}
		}
		today, err := hotelToday(ctx, tx, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		need, err := Check(ctx, tx, a.PropertyID, Spend{Kind: PurchaseSpend, Date: today, Amount: total})
		if err != nil {
			return err
		}
		if a.Role == access.Owner || need.Rule == "" {
			return bad("This list needs no approval. Buy it.")
		}
		err = tx.QueryRow(ctx, `select id from approval_request where property_id = $1 and kind = 'purchase' and target = 'buy_list' and status = 'pending'
			and change = $2::jsonb and (figures->>'total')::bigint = $3`, a.PropertyID, in, total).Scan(&id)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		b, err := loadBudget(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		figures := map[string]any{"from": in.From, "to": in.To, "lines": len(list.Lines), "total": total,
			"rule": need.Rule, "period": need.Period, "spent": need.Total - total, "limit": need.Limit, "budget": b.Amount}
		id, err = request(ctx, tx, asking{Org: a.OrgID, Property: a.PropertyID, By: a.UserID, Need: need, Kind: purchaseAsk, Target: buyListName, Now: h.Clock(),
			Title: "A buy list needs approval", Figures: figures, Change: in})
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "approval.asked", TargetType: "approval_request", TargetID: id, After: figures})
	}, func() { httpx.JSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id}) })
}

func hotelToday(ctx context.Context, tx pgx.Tx, property uuid.UUID, now time.Time) (day time.Time, err error) {
	err = tx.QueryRow(ctx, `select ($2::timestamptz at time zone time_zone)::date from property where id = $1`, property, now).Scan(&day)
	return day, err
}

type approvalOut struct {
	ID       uuid.UUID      `json:"id"`
	Kind     string         `json:"kind"`
	Approver string         `json:"approver"`
	AskedBy  string         `json:"askedBy"`
	AskedAt  time.Time      `json:"askedAt"`
	DecideBy time.Time      `json:"decideBy"`
	LapsesAt *time.Time     `json:"lapsesAt"`
	ThenTo   string         `json:"thenTo"` // the stand-in who is asked next
	Passed   bool           `json:"passed"`
	Figures  map[string]any `json:"figures"`
	change   []byte
	by       uuid.UUID
	standIn  *uuid.UUID
}

// listApprovals is what waits for the caller to answer now.
func (h *handler) listApprovals(w http.ResponseWriter, r *http.Request) {
	out := []*approvalOut{}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		rows, err := tx.Query(ctx, `select q.id, q.kind, q.approver, u.name, q.created_at, q.decide_by, q.lapses_at, coalesce(s.name, ''), q.passed_at is not null, q.figures, q.change, q.requested_by, q.stand_in
			from approval_request q join app_user u on u.id = q.requested_by left join app_user s on s.id = q.stand_in
			where q.property_id = $1 and q.status = 'pending'
			and (q.kind <> 'large_order' or exists (select 1 from meal_order o where o.approval_id = q.id and o.status = 'waiting'))
			order by q.decide_by, q.id`, a.PropertyID)
		if err != nil {
			return err
		}
		all, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*approvalOut, error) {
			var x approvalOut
			err := row.Scan(&x.ID, &x.Kind, &x.Approver, &x.AskedBy, &x.AskedAt, &x.DecideBy, &x.LapsesAt, &x.ThenTo, &x.Passed, &x.Figures, &x.change, &x.by, &x.standIn)
			return &x, err
		})
		if err != nil {
			return err
		}
		for _, x := range all {
			first, err := approversFor(ctx, tx, a.PropertyID, x.Approver, x.by)
			if err != nil {
				return err
			}
			if x.by == a.UserID || !(slices.Contains(first, a.UserID) || x.Passed && x.standIn != nil && *x.standIn == a.UserID) {
				continue
			}
			switch x.Kind {
			case purchaseAsk:
				var c buyChange
				if err := json.Unmarshal(x.change, &c); err != nil {
					return err
				}
				lines, err := buySplit(ctx, tx, a.PropertyID, c, x.AskedAt, x.DecideBy)
				if err != nil {
					return err
				}
				x.Figures["buyNow"], x.Figures["wait"] = sums(lines)
			case LargeOrderSpend:
				var room, guest, date string
				if err := tx.QueryRow(ctx, `select coalesce((select min(n.number) from reservation_room rr join room n on n.id = rr.room_id where rr.reservation_id = r.id and rr.active), ''), g.name, min(o.date)::text
					from meal_order o join reservation r on r.id = o.reservation_id join guest g on g.id = r.guest_id where o.approval_id = $1 group by r.id, g.name`, x.ID).Scan(&room, &guest, &date); err != nil {
					return err
				}
				x.Figures["room"], x.Figures["guest"], x.Figures["date"] = room, guest, date
			}
			out = append(out, x)
		}
		return nil
	}, func() { httpx.JSON(w, http.StatusOK, map[string]any{"approvals": out}) })
}

// decide answers a request. Nobody answers their own, and the second of 2 answers is told it was taken.
func (h *handler) decide(approve bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Reason string `json:"reason"`
		}
		if r.ContentLength != 0 && !httpx.Decode(w, r, &in) {
			return
		}
		in.Reason = strings.TrimSpace(in.Reason)
		h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
			ctx := r.Context()
			id, err := uuid.Parse(r.PathValue("id"))
			if err != nil {
				return pgx.ErrNoRows
			}
			// the stay is locked before its request, in the order that every change to its meals takes
			if _, err := tx.Exec(ctx, `select 1 from reservation where id in (select reservation_id from meal_order where approval_id = $1) for update`, id); err != nil {
				return err
			}
			var kind, approver, status, answeredBy string
			var by uuid.UUID
			var standIn *uuid.UUID
			var passed bool
			var change []byte
			if err := tx.QueryRow(ctx, `select kind, approver, status, requested_by, stand_in, passed_at is not null, change,
				coalesce((select name from app_user where id = decided_by), '') from approval_request where id = $1 and property_id = $2 for update`, id, a.PropertyID).
				Scan(&kind, &approver, &status, &by, &standIn, &passed, &change, &answeredBy); err != nil {
				return err
			}
			switch {
			case by == a.UserID:
				return refusal{http.StatusForbidden, "own_request", "Nobody approves their own request."}
			case a.Role != access.Owner && string(a.Role) != approver && !(passed && standIn != nil && *standIn == a.UserID):
				return refusal{http.StatusForbidden, "forbidden", "The owner answers this request."}
			case status != "pending":
				if answeredBy != "" {
					status += " by " + answeredBy
				}
				return refusal{http.StatusConflict, "answered", "This request was already " + status + "."}
			case !approve && (in.Reason == "" || len(in.Reason) > 500):
				return bad("Give a reason to reject it.")
			}
			result := "rejected"
			if approve {
				result = "approved"
				switch kind {
				case LargeOrderSpend:
					var o heldOrder
					if err := json.Unmarshal(change, &o); err != nil {
						return err
					}
					if err := chargeHeld(ctx, tx, a, &id, o, h.Clock()); err != nil {
						return err
					}
				case MarginSpend:
					if err := h.applyMargin(ctx, tx, a, id, change); err != nil {
						return err
					}
				}
			}
			if _, err := tx.Exec(ctx, `update approval_request set status = $2, decided_by = $3, decided_at = $4, reason = $5 where id = $1`,
				id, result, a.UserID, h.Clock(), in.Reason); err != nil {
				return err
			}
			if !approve && kind == LargeOrderSpend {
				if err := tellDesk(ctx, tx, a.OrgID, a.PropertyID, id, result, h.Clock()); err != nil {
					return err
				}
				if err := endLargeOrder(ctx, tx, id); err != nil {
					return err
				}
			}
			if err := notify.ResolveSystem(ctx, tx, a.OrgID, "approval:"+id.String()); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Entry{Action: "approval." + result, TargetType: "approval_request", TargetID: id, Reason: in.Reason})
		}, func() { w.WriteHeader(http.StatusNoContent) })
	}
}

// applyMargin writes the package or room offer that waited.
func (h *handler) applyMargin(ctx context.Context, tx pgx.Tx, a access.Actor, request uuid.UUID, change []byte) error {
	var c marginChange
	var target uuid.UUID
	if err := json.Unmarshal(change, &c); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `select target::uuid from approval_request where id = $1`, request).Scan(&target); err != nil {
		return err
	}
	if c.Type == "offer" {
		var in offerFields
		if err := json.Unmarshal(c.Body, &in); err != nil {
			return err
		}
		return h.writeOffer(ctx, tx, a, target, false, &in)
	}
	var in packageFields
	if err := json.Unmarshal(c.Body, &in); err != nil {
		return err
	}
	return h.writePackage(ctx, tx, a, target, false, &in)
}

// told records that the front desk told the guest about a rejected or lapsed order.
func (h *handler) told(w http.ResponseWriter, r *http.Request) {
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			return pgx.ErrNoRows
		}
		if err := tx.QueryRow(ctx, `update approval_request set told_at = coalesce(told_at, $3) where id = $1 and property_id = $2 and kind = 'large_order'
			and status in ('rejected', 'lapsed') returning id`, id, a.PropertyID, h.Clock()).Scan(&id); err != nil {
			return err
		}
		if err := notify.ResolveSystem(ctx, tx, a.OrgID, "order:"+id.String()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "approval.guest_told", TargetType: "approval_request", TargetID: id})
	}, func() { w.WriteHeader(http.StatusNoContent) })
}
