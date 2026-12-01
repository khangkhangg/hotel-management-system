package meals_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/testkit"
)

// unprice takes the price off every ingredient, as when a cook adds one while costs are hidden from the kitchen.
func (h *orderHotel) unprice(t *testing.T) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update ingredient set unit_cost = null`)
		return err
	}))
}

func (h *orderHotel) wantUnknownCost(t *testing.T, amount int) {
	t.Helper()
	got := h.one(t, `select string_agg(distinct coalesce(cost::text, 'unknown'), ',') || ' ' || sum(amount) from extra_sale`)
	if want := fmt.Sprintf("unknown %d", amount); got != want {
		t.Errorf("sales cost and amount %q, want %q", got, want)
	}
}

func TestASaleWithAnUnpricedIngredientHasUnknownCost(t *testing.T) {
	h := newOrderHotel(t, extras.Mount)
	h.unprice(t)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201)
	h.wantUnknownCost(t, 1600)
	// Revenue is known. Cost, what was kept and the margin are not, so none of them is shown as a number.
	h.owner.Do("GET", "/api/extras/overview?from=2026-11-01&to=2026-11-30", &h.w.A1, "").Want(t, 200,
		`"revenue":1600,"cost":null,"commission":0,"kept":null,"keptPct":null`,
		`"sold":2,"revenue":1600,"cost":null,"kept":null,"marginPct":null`)
}

func TestAnOfferWithAnUnpricedIngredientHasUnknownCost(t *testing.T) {
	h := newMealHotel(t)
	night := h.offer(t, "Anniversary night", "6500", "stay", h.add(t, anniversary(dishAt(t, h.owner, h.w.A1, "Grilled sea bass", 446))), "arrival")
	h.unprice(t)
	h.book(t, h.flexible, "2026-12-05", "2026-12-06", 2, 0, fmt.Sprintf(`,"offerId":%q`, night))
	h.wantUnknownCost(t, 6500)
}
