package channels_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

// longPlan stores a long stay plan row for a new rate plan of the room type.
func longPlan(t *testing.T, h *hotel) string {
	t.Helper()
	id := idOf(t, h.manager.Do("POST", "/api/rate-plans", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Monthly"}`, h.rt)).Want(t, 201))
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into long_stay_plan (rate_plan_id, organization_id, model, monthly_rent) values ($1, $2, 'all_in', 140000)`, uuid.MustParse(id), h.w.OrgA)
		return err
	}))
	return id
}

func TestALongStayPlanCannotBeMappedToAChannel(t *testing.T) {
	h := newHotel(t, 1)
	h.connect(t, "channel_manager", "fake", true)
	long := longPlan(t, h)
	h.manager.Do("PUT", "/api/channel/map", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"externalRoomId":"R2","externalRateId":"P2"}`, long)).Want(t, 409, "long_stay_plan")
}
