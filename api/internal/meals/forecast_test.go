package meals_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// counted writes n counted closes of Eggs and bread on the Tuesdays before Dec 1: 10 booked, `served` eaten.
func (h *mealHotel) counted(t *testing.T, cook uuid.UUID, n, served int) {
	t.Helper()
	for i := 1; i <= n; i++ {
		d := fmt.Sprintf("date '2026-12-01' - %d", 7*i)
		h.exec(t, `insert into meal_close (organization_id, property_id, date, slot, kind, walk_ins, closed_by, closed_at) values ($1, $2, `+d+`, 'breakfast', 'counted', 0, $3, now())`, h.w.OrgA, h.w.A1, cook)
		h.exec(t, `insert into meal_close_dish (organization_id, property_id, date, slot, dish_id, included, ordered, served) values ($1, $2, `+d+`, 'breakfast', $3, 10, 0, $4)`, h.w.OrgA, h.w.A1, h.eggs, served)
	}
}

func TestExpectedPortionsFollowTheShowUpRateOfCountedMeals(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.counted(t, cook.ID, 4, 5)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"dish":"Eggs and bread","portions":2,"expected":1`, `"dish":"Pho bo","portions":1,"expected":1`)
}

func TestExpectedEqualsBookedWhileFewerThan4MealsAreCounted(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.counted(t, cook.ID, 3, 5)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"dish":"Eggs and bread","portions":2,"expected":2`)
}
