package meals_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/testkit"
)

// newServing is the kitchen on the morning of Dec 1: 1 room of 3 chose 1 of each dish, 1 room of 1 guest kept the default.
func newServing(t *testing.T) (h *mealHotel, cook *testkit.Person, three, one string) {
	t.Helper()
	h = newMealHotel(t)
	three = h.book(t, h.included, "2026-11-30", "2026-12-02", 3, 0, "")
	one = h.book(t, h.included, "2026-11-30", "2026-12-02", 1, 0, "")
	h.assign(t, three, "401")
	h.assign(t, one, "402")
	h.choose(three, "2026-12-01", true, 1, 1, 1).Want(t, 201)
	zone, err := time.LoadLocation(h.one(t, `select time_zone from property where id = $1`, h.w.A1))
	if err != nil {
		t.Fatal(err)
	}
	h.w.Now = time.Date(2026, 12, 1, 7, 0, 0, 0, zone)
	// the sessions of Nov 23 have run out by Dec 1
	h.owner, h.desk = h.w.Member(h.w.OrgA, nil, "owner"), h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	return h, h.w.Member(h.w.OrgA, &h.w.A1, "kitchen"), three, one
}

func (h *mealHotel) tick(p *testkit.Person, action, stay, more string) testkit.Reply {
	return p.Do("POST", "/api/meals/"+action, &h.w.A1, fmt.Sprintf(`{"date":"2026-12-01","slot":"breakfast","stay":%q%s}`, stay, more))
}

func (h *mealHotel) close(p *testkit.Person, kind string, pho, eggs, fruit int) testkit.Reply {
	return p.Do("POST", "/api/meals/close", &h.w.A1, fmt.Sprintf(
		`{"date":"2026-12-01","slot":"breakfast","kind":%q,"walkIns":1,"leftOver":2,"dishes":[{"dishId":%q,"served":%d},{"dishId":%q,"served":%d},{"dishId":%q,"served":%d}]}`,
		kind, h.pho, pho, h.eggs, eggs, h.fruit, fruit))
}

func (h *mealHotel) history(t *testing.T, p *testkit.Person) string {
	t.Helper()
	return p.Do("GET", "/api/meals/history?from=2026-12-01&to=2026-12-01", &h.w.A1, "").Want(t, 200).Body
}

func TestSaveCountedKeepsPho6Eggs3Fruit2(t *testing.T) {
	h, cook, _, _ := newServing(t)
	h.close(cook, "counted", 6, 3, 2).Want(t, 204)
	wantAll(t, h.history(t, cook), `"kind":"counted"`, `"walkIns":1`, `"leftOver":2`, `"booked":4`, `"served":11`,
		`"name":"Pho bo","included":1,"ordered":0,"served":6`,
		`"name":"Fruit and yoghurt","included":1,"ordered":0,"served":2`)
}

func TestACountedCloseNeedsEveryBookedDish(t *testing.T) {
	h, cook, _, _ := newServing(t)
	cook.Do("POST", "/api/meals/close", &h.w.A1, fmt.Sprintf(
		`{"date":"2026-12-01","slot":"breakfast","kind":"counted","dishes":[{"dishId":%q,"served":1}]}`, h.pho)).Want(t, 400)
	cook.Do("POST", "/api/meals/close", &h.w.A1, `{"date":"2026-12-02","slot":"breakfast","kind":"as_booked"}`).Want(t, 400, "not started")
	h.desk.Do("POST", "/api/meals/close", &h.w.A1, `{"date":"2026-12-01","slot":"breakfast","kind":"as_booked"}`).Want(t, 403)
}

func TestCloseAsBookedIsMarkedAnEstimate(t *testing.T) {
	h, cook, _, _ := newServing(t)
	cook.Do("POST", "/api/meals/close", &h.w.A1, `{"date":"2026-12-01","slot":"breakfast","kind":"as_booked"}`).Want(t, 204)
	wantAll(t, h.history(t, cook), `"kind":"as_booked"`, `"booked":4`, `"served":4`, `"leftOver":null`,
		`"name":"Eggs and bread","included":2,"ordered":0,"served":2`)
}

func TestUntickedRoomsStayNotRecorded(t *testing.T) {
	h, cook, three, one := newServing(t)
	h.tick(cook, "serve", three, `,"room":"401"`).Want(t, 204)
	cook.Do("POST", "/api/meals/close", &h.w.A1, `{"date":"2026-12-01","slot":"breakfast","kind":"as_booked"}`).Want(t, 204)
	if got := h.one(t, `select count(*)::text from meal_served where reservation_id = $1`, one); got != "0" {
		t.Errorf("closing recorded %s rows for a room nobody ticked", got)
	}
	meal := h.kitchen(t, cook, dec1)
	wantAll(t, meal, fmt.Sprintf(`"stay":%q,"room":"401","status":"served"`, three),
		fmt.Sprintf(`"stay":%q,"room":"402","status":"waiting"`, one), `"closed":{"kind":"as_booked"`)
}

func TestASecondCloseShowsWhoClosed(t *testing.T) {
	h, cook, _, _ := newServing(t)
	h.close(cook, "counted", 6, 3, 2).Want(t, 204)
	h.close(h.owner, "counted", 1, 1, 1).Want(t, 409, cook.Name+" closed this meal")
	wantAll(t, h.history(t, cook), `"served":11`)
}

func TestClosingChangesNoFolio(t *testing.T) {
	h, cook, three, _ := newServing(t)
	h.desk.Do("POST", "/api/reservations/"+three+"/meals", &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"breakfast","dates":["2026-12-01"],"portions":1,"lateReason":"Asked","dishes":[{"dishId":%q,"portions":1}]}`,
		h.breakfast, h.pho)).Want(t, 201)
	bill := func() string {
		return h.one(t, `select count(*) || ' ' || coalesce(sum(quantity * unit_price), 0) from folio_line`)
	}
	before := bill()
	h.tick(cook, "serve", three, `,"room":"401"`).Want(t, 204)
	cook.Do("POST", "/api/meals/close", &h.w.A1, `{"date":"2026-12-01","slot":"breakfast","kind":"as_booked"}`).Want(t, 204)
	if after := bill(); after != before {
		t.Errorf("the bill went from %s to %s", before, after)
	}
}

func TestServingARoomTwiceNamesWhoDidIt(t *testing.T) {
	h, cook, three, _ := newServing(t)
	h.tick(cook, "serve", three, `,"room":"401"`).Want(t, 204)
	h.tick(h.desk, "serve", three, `,"room":"401"`).Want(t, 409, cook.Name+" already marked")
	h.tick(h.desk, "no-show", three, "").Want(t, 409)
	if got := h.one(t, `select sum(portions)::text from meal_served`); got != "3" {
		t.Errorf("served %s portions, want 3", got)
	}
}

func TestPartServedNoShowAndUndo(t *testing.T) {
	h, cook, three, one := newServing(t)
	part := func(n int) string {
		return fmt.Sprintf(`,"room":"401","dishes":[{"dishId":%q,"portions":%d}]`, h.pho, n)
	}
	h.tick(cook, "serve", three, part(2)).Want(t, 400)
	h.tick(cook, "serve", three, part(0)).Want(t, 400)
	h.tick(cook, "serve", three, part(1)).Want(t, 204)
	h.tick(h.desk, "no-show", one, `,"room":"402"`).Want(t, 204)
	h.desk.Do("GET", "/api/meals/orders?from=2026-12-01", &h.w.A1, "").Want(t, 200, `"status":"no_show"`)
	meal := h.kitchen(t, cook, dec1)
	wantAll(t, meal, `"name":"Pho bo","portions":1,"served":1`, `"name":"Eggs and bread","portions":1,"served":0`, `"status":"no_show"`)
	h.tick(cook, "undo", three, `,"room":"401"`).Want(t, 204)
	h.tick(cook, "undo", one, "").Want(t, 204)
	if meal := h.kitchen(t, cook, dec1); strings.Contains(meal, `"status":"served"`) || strings.Contains(meal, `"status":"no_show"`) {
		t.Errorf("undo left a tick: %s", meal)
	}
	h.tick(cook, "serve", "00000000-0000-0000-0000-000000000000", "").Want(t, 400)
}

func TestServingMarksTheOrderServedAndUndoTakesItBack(t *testing.T) {
	h, _, three, _ := newServing(t)
	status := func() string { return h.one(t, `select string_agg(distinct status, ',') from meal_order`) }
	h.tick(h.desk, "serve", three, "").Want(t, 204)
	if got := status(); got != "served" {
		t.Errorf("after serving the orders are %s", got)
	}
	list := h.desk.Do("GET", "/api/meals/orders?from=2026-12-01", &h.w.A1, "").Want(t, 200).Body
	wantAll(t, list, `"status":"served"`)
	h.desk.Do("POST", "/api/reservations/"+three+"/meals", &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"breakfast","dates":["2026-12-01"],"portions":1,"included":true,"lateReason":"Asked","dishes":[{"dishId":%q,"portions":1}]}`,
		h.breakfast, h.pho)).Want(t, 400, "already served")
	h.tick(h.desk, "undo", three, "").Want(t, 204)
	if got := status(); got != "ordered" {
		t.Errorf("after undo the orders are %s", got)
	}
}

func TestKitchenServeAndHistoryHaveNoNamesContactsOrPrices(t *testing.T) {
	h, cook, three, one := newServing(t)
	h.one(t, `with g as (update guest set email = 'grace.wu.' || id || '@example.com' returning 1) select count(*)::text from g`)
	h.desk.Do("PUT", "/api/reservations/"+three+"/diet", &h.w.A1, `{"people":[{"person":2,"status":"allergens","allergens":["gluten"]}]}`).Want(t, 204)
	h.tick(cook, "serve", three, "").Want(t, 204)
	h.tick(cook, "no-show", one, "").Want(t, 204)
	h.close(cook, "counted", 1, 2, 1).Want(t, 204)
	meal, history := h.kitchen(t, cook, dec1), h.history(t, cook)
	wantAll(t, meal, `"serving":[{`, `"guest":2`)
	wantAll(t, history, `"noShows":["402"]`)
	for _, body := range []string{meal, history} {
		for _, secret := range []string{"grace", "wu\"", "901 234", "901234", "example.com", "price", "amount", "cost", `guest":"`, "reason", "note"} {
			if strings.Contains(strings.ToLower(body), secret) {
				t.Errorf("the kitchen response has %q: %s", secret, body)
			}
		}
	}
}

func TestMealCloseOtherOrganizationSeesNothing(t *testing.T) {
	h, cook, three, _ := newServing(t)
	h.tick(cook, "serve", three, "").Want(t, 204)
	h.close(cook, "counted", 1, 2, 1).Want(t, 204)
	for table, own := range map[string]int{"meal_served": 3, "meal_close": 1, "meal_close_dish": 3} {
		if a, b := rowsSeen(t, h.w, h.w.OrgA, table), rowsSeen(t, h.w, h.w.OrgB, table); a != own || b != 0 {
			t.Errorf("%s: own organization sees %d, the other %d", table, a, b)
		}
	}
}
