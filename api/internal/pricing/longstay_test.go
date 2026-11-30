package pricing_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

// A long stay plan has no nightly prices, so it has no row in the price grid.
func TestThePriceGridLeavesLongStayPlansOut(t *testing.T) {
	h := newHotel(t)
	long := idOf(t, h.mgr.Do("POST", "/api/rate-plans", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Monthly stay"}`, h.rt)).Want(t, 201))
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into long_stay_plan (rate_plan_id, organization_id, model, monthly_rent) values ($1, $2, 'all_in', 140000)`, uuid.MustParse(long), h.w.OrgA)
		return err
	}))
	if body := h.mgr.Do("GET", "/api/price-grid?from=2026-12-09&to=2026-12-12", &h.w.A1, "").Want(t, 200, "Flexible").Body; strings.Contains(body, "Monthly stay") {
		t.Fatalf("the long stay plan is in the grid: %s", body)
	}
}
