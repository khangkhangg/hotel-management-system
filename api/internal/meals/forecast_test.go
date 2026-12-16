package meals_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// counted writes n counted closes of Eggs and bread on the Tuesdays before Dec 1: 10 booked, `served` eaten.
func (h *mealHotel) counted(t *testing.T, cook uuid.UUID, n, served, walkIns int) {
	t.Helper()
	for i := 1; i <= n; i++ {
		d := fmt.Sprintf("date '2026-12-01' - %d", 7*i)
		h.exec(t, `insert into meal_close (organization_id, property_id, date, slot, kind, walk_ins, closed_by, closed_at) values ($1, $2, `+d+`, 'breakfast', 'counted', $4, $3, now())`, h.w.OrgA, h.w.A1, cook, walkIns)
		h.exec(t, `insert into meal_close_dish (organization_id, property_id, date, slot, dish_id, included, ordered, served) values ($1, $2, `+d+`, 'breakfast', $3, 10, 0, $4)`, h.w.OrgA, h.w.A1, h.eggs, served)
	}
}

func TestExpectedPortionsFollowTheShowUpRateOfCountedMeals(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.counted(t, cook.ID, 4, 5, 0)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"dish":"Eggs and bread","portions":2,"expected":1`, `"dish":"Pho bo","portions":1,"expected":1`)
}

func TestExpectedEqualsBookedWhileFewerThan4MealsAreCounted(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.counted(t, cook.ID, 3, 5, 0)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"dish":"Eggs and bread","portions":2,"expected":2`)
}

func TestTheOwnersEstimateIsUsedUntilFourMealsAreCounted(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"showUpPercent":50}`).Want(t, 204)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"dish":"Eggs and bread","portions":2,"expected":1`)
	h.counted(t, cook.ID, 4, 10, 0) // counted meals win over the estimate: everyone came
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"dish":"Eggs and bread","portions":2,"expected":2`)
}

func TestTheSpareMarginRaisesWhatIsExpected(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"spareMarginPercent":50}`).Want(t, 204)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"dish":"Eggs and bread","portions":2,"expected":3`)
}

func TestUsualWalkInsComeFromCountedMealsWhenTheHotelAsksForThem(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.counted(t, cook.ID, 4, 5, 6)
	if got := h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"); strings.Contains(got, "walkIns") && !strings.Contains(got, `"walkIns":[]`) {
		t.Fatalf("walk-ins are off until the hotel asks: %s", got)
	}
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"forecastWalkIns":true}`).Want(t, 204)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"walkIns":[{"date":"2026-12-01","slot":"breakfast","portions":6,"weeks":4}]`)
}

func TestForecastSettingsStayInsideTheirRange(t *testing.T) {
	h, _, _ := newKitchen(t)
	for _, bad := range []string{`{"showUpPercent":101}`, `{"showUpPercent":-1}`, `{"spareMarginPercent":101}`, `{"spareMarginPercent":-5}`} {
		h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, bad).Want(t, 400)
	}
}

func TestAnExpectedFigureThatRestsOnLittleDataSaysSo(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"showUpPercent":50}`).Want(t, 204)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"dish":"Eggs and bread","portions":2,"expected":1,"littleData":true`)
	h.counted(t, cook.ID, 4, 5, 0)
	if got := h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"); strings.Contains(got, "littleData") {
		t.Fatalf("4 counted meals are enough data: %s", got)
	}
}

// closeOn records a meal close with no dishes, so the hotel counts as open that day.
func (h *mealHotel) closeOn(t *testing.T, cook uuid.UUID, date, slot string, walkIns int) {
	t.Helper()
	h.exec(t, `insert into meal_close (organization_id, property_id, date, slot, kind, walk_ins, closed_by, closed_at) values ($1, $2, $3, $4, 'counted', $5, $6, now())`, h.w.OrgA, h.w.A1, date, slot, walkIns, cook)
}

func TestLateOrdersAreTheAverageOfTheSameWeekdayOverTheLast8Weeks(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"forecastWalkIns":true}`).Want(t, 204)
	h.counted(t, cook.ID, 8, 5, 6)
	h.closeOn(t, cook.ID, "2026-09-29", "breakfast", 60) // 2026-12-01 minus 63 days: the 9th Tuesday back is too old
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"walkIns":[{"date":"2026-12-01","slot":"breakfast","portions":6,"weeks":8}]`)
}

func TestAQuietOpenWeekCountsAsZeroButWeeksBeforeTheFirstOrdersDoNot(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"forecastWalkIns":true}`).Want(t, 204)
	// Nov 24 and Nov 17 have breakfast walk-ins, Nov 10 was open with lunch only.
	h.counted(t, cook.ID, 2, 5, 6)
	h.closeOn(t, cook.ID, "2026-11-10", "lunch", 9)
	// (6+6+0)/3, and Nov 3 and older are skipped because nothing was closed yet.
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"walkIns":[{"date":"2026-12-01","slot":"breakfast","portions":4,"weeks":3}]`)
}

func TestLateOrdersNeedTwoSameWeekdayDaysBeforeTheyShowANumber(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"forecastWalkIns":true}`).Want(t, 204)
	h.counted(t, cook.ID, 1, 5, 6) // one Tuesday is too little: the figure is held back
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"walkIns":[{"date":"2026-12-01","slot":"breakfast","portions":0,"weeks":1}]`)
	h.closeOn(t, cook.ID, "2026-11-17", "breakfast", 6) // two Tuesdays are enough
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"walkIns":[{"date":"2026-12-01","slot":"breakfast","portions":6,"weeks":2}]`)
}

func TestAskingForWalkInsBeforeAnyClosesStillSaysThereAreNotEnoughDays(t *testing.T) {
	h, cook, _ := newKitchen(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"forecastWalkIns":true}`).Want(t, 204)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-01"), `"walkIns":[{"date":"2026-12-01","slot":"breakfast","portions":0}]`)
}
