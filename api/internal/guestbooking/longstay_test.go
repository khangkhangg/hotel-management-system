package guestbooking_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

// Long stays come to the booking site in a later task. Until then guests neither see nor book their plans.
func TestTheBookingSiteLeavesLongStayPlansOut(t *testing.T) {
	h := newHotel(t, 1)
	long := idOf(t, h.mgr.Do("POST", "/api/rate-plans", h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Monthly stay"}`, h.rt)).Want(t, 201))
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into long_stay_plan (rate_plan_id, organization_id, model, monthly_rent) values ($1, $2, 'all_in', 140000)`, uuid.MustParse(long), h.w.OrgA)
		return err
	}))
	if body := h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, "Flexible").Body; strings.Contains(body, "Monthly stay") {
		t.Fatalf("the long stay plan is listed: %s", body)
	}
	h.rp = long
	h.w.Anon("POST", "/api/public/a1/quote", h.booking("hotel", "2026-12-01", "2026-12-31")).Want(t, 404)
	h.w.Anon("POST", "/api/public/a1/bookings", h.booking("hotel", "2026-12-01", "2026-12-31")).Want(t, 404)
}
