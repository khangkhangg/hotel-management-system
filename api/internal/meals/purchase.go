package meals

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// The kitchen's own response: what the buyer typed, never a selling price, a budget or a guest.
type purchaseOut struct {
	ID     uuid.UUID `json:"id"`
	PaidOn string    `json:"paidOn"`
	Buyer  string    `json:"buyer"`
	Total  int64     `json:"total"`
}

// purchaseLine is 1 bought line. Key is the buy list's key, and Name is read for package items only.
type purchaseLine struct {
	Key              string `json:"key"`
	Name             string `json:"name"`
	ExpectedQuantity int64  `json:"expectedQuantity"`
	Quantity         int64  `json:"quantity"`
	Paid             *int64 `json:"paid"`
	UsePrice         bool   `json:"usePrice"`
}

func (h *handler) mountPurchases(mux *http.ServeMux) {
	use := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.BuyingUse)(f))
	}
	mux.HandleFunc("/api/meals/purchases", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: use(h.postPurchase)}))
	mux.HandleFunc("/api/meals/purchases/{id}/photo", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: use(h.putPhoto("purchase"))}))
}

// postPurchase records what was paid. A repeat of the same key answers with the first purchase.
func (h *handler) postPurchase(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key    string         `json:"key"`
		Buyer  string         `json:"buyer"`
		Reason string         `json:"reason"`
		Lines  []purchaseLine `json:"lines"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	var res purchaseOut
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		if in.Key == "" || len(in.Key) > 100 || len(in.Reason) > 500 || len(in.Lines) == 0 || len(in.Lines) > 200 {
			return bad("Tick at least 1 line, and keep the reason short.")
		}
		var total int64
		seen := map[string]bool{}
		for _, l := range in.Lines {
			if seen[l.Key] || l.Quantity < 1 || l.Quantity > 1_000_000_000 || l.ExpectedQuantity < 0 || l.ExpectedQuantity > 1_000_000_000 ||
				l.Paid == nil || *l.Paid < 0 || *l.Paid > 1_000_000_000_000 {
				return bad("Give each line once, with an amount above 0 and what was paid.")
			}
			seen[l.Key] = true
			total += *l.Paid
		}
		rules, err := Settings(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		if !slices.Contains(rules.KitchenNames, in.Buyer) {
			return bad("Pick who bought from the kitchen names.")
		}
		show, err := showsCost(ctx, tx, a)
		if err != nil {
			return err
		}
		tomorrow, _, err := upcoming(ctx, tx, a.PropertyID, nil, h.Clock()) // no meal times, so tomorrow
		if err != nil {
			return err
		}
		res = purchaseOut{ID: ids.New(), PaidOn: tomorrow.AddDate(0, 0, -1).Format(time.DateOnly), Buyer: in.Buyer, Total: total}
		need, err := Check(ctx, tx, a.PropertyID, Spend{Kind: PurchaseSpend, Date: tomorrow.AddDate(0, 0, -1), Amount: total}) // before the insert, or it counts twice
		if err != nil {
			return err
		}
		// the insert waits for another one with this key, so 2 taps make 1 purchase
		tag, err := tx.Exec(ctx, `insert into purchase (id, organization_id, property_id, paid_on, buyer, reason, total, idempotency_key, recorded_by, created_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) on conflict (property_id, idempotency_key) do nothing`,
			res.ID, a.OrgID, a.PropertyID, res.PaidOn, in.Buyer, strings.TrimSpace(in.Reason), total, in.Key, a.UserID, h.Clock())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return tx.QueryRow(ctx, `select id, paid_on::text, buyer, total from purchase where property_id = $1 and idempotency_key = $2`,
				a.PropertyID, in.Key).Scan(&res.ID, &res.PaidOn, &res.Buyer, &res.Total)
		}
		if err := checkBought(ctx, tx, a, res.ID, tomorrow.AddDate(0, 0, -1), need, in.Buyer, strings.TrimSpace(in.Reason), total, in.Lines, h.Clock()); err != nil {
			return err
		}
		for position, l := range in.Lines {
			if err := recordLine(r, tx, a, res.ID, position, l, show, h.Clock()); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "purchase.recorded", TargetType: "purchase", TargetID: res.ID, After: in})
	}, func() { httpx.JSON(w, http.StatusCreated, res) })
}

// recordLine keeps the price expected today beside what was paid, so later price changes leave it alone.
func recordLine(r *http.Request, tx pgx.Tx, a access.Actor, purchase uuid.UUID, position int, l purchaseLine, show bool, now time.Time) error {
	ctx := r.Context()
	var ingredient *uuid.UUID
	var name, unit string
	var cost, before *int64
	if strings.HasPrefix(l.Key, "item:") {
		name, unit = strings.TrimSpace(l.Name), "each"
		if name == "" || len(name) > 200 || l.Key != "item:"+strings.ToLower(name) || l.UsePrice {
			return bad("That line cannot be recorded.")
		}
		// shortcut: 2 packages with different costs for 1 item name give either, until items have one price
		err := tx.QueryRow(ctx, `select p.item_cost from package_part p join extra e on e.id = p.extra_id
			where e.property_id = $1 and lower(p.item_name) = lower($2) limit 1`, a.PropertyID, name).Scan(&cost)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	} else {
		id, err := uuid.Parse(l.Key)
		if err == nil {
			err = tx.QueryRow(ctx, `select name, unit, unit_cost from ingredient where id = $1 and property_id = $2 for update`,
				id, a.PropertyID).Scan(&name, &unit, &cost)
		}
		if err != nil {
			return bad("That ingredient is not in this hotel.")
		}
		ingredient = &id
	}
	var expected *int64
	if cost != nil {
		sum := (l.ExpectedQuantity**cost + 500) / 1000
		expected = &sum
	}
	if l.UsePrice {
		if !show {
			return refusal{http.StatusForbidden, "forbidden", "A manager enters prices here."}
		}
		price := (*l.Paid*1000 + l.Quantity/2) / l.Quantity
		if price > 1_000_000_000 {
			return bad("That price is too large to use.")
		}
		dishes, err := dishesUsing(ctx, tx, *ingredient)
		if err != nil {
			return err
		}
		costs, err := dishCosts(ctx, tx, a.PropertyID, dishes)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update ingredient set unit_cost = $2 where id = $1`, ingredient, price); err != nil {
			return err
		}
		before = cost
		if err := askDishCosts(ctx, tx, a, costs, now); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{Action: "ingredient.saved", TargetType: "ingredient", TargetID: *ingredient,
			After: map[string]any{"unitCost": price}}); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `insert into purchase_line (organization_id, purchase_id, position, ingredient_id, name, unit, expected_quantity, expected, quantity, paid, price_used, unit_cost_before)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		a.OrgID, purchase, position, ingredient, name, unit, l.ExpectedQuantity, expected, l.Quantity, *l.Paid, l.UsePrice, before)
	return err
}
