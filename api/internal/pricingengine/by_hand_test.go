package pricingengine_test

import (
	"fmt"
	"testing"

	"hotelpms/api/internal/pricing"
	"hotelpms/api/internal/pricingengine"
	"hotelpms/api/internal/suggest"
	"hotelpms/api/internal/testkit"
)

// A night the owner prices by hand is decided: its open suggestion leaves the list.
func TestAPriceSetByHandClosesTheOpenSuggestionForThatNight(t *testing.T) {
	w := testkit.New(t, pricingengine.Mount, suggest.Mount, pricing.Mount)
	moveClock(w)
	h := seed(t, w, w.OrgA, w.A1)
	owner := w.Member(w.OrgA, nil, "owner")
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	if _, ok := h.open(t, owner)["Deluxe, "+dl(11)]; !ok {
		t.Fatal("setup: " + dl(11) + " should have an open suggestion")
	}
	body := fmt.Sprintf(`{"changes":[{"ratePlanId":%q,"date":"`+iso(11)+`","price":1900000}]}`, h.plan)
	owner.Do("PUT", "/api/price-grid", &h.prop, body).Want(t, 204)
	if _, ok := h.open(t, owner)["Deluxe, "+dl(11)]; ok {
		t.Fatal("a night priced by hand still has an open suggestion")
	}
	if _, ok := h.open(t, owner)["Deluxe, "+dl(4)]; !ok {
		t.Fatal("other nights keep their suggestion")
	}
}
