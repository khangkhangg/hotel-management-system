package meals_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/testkit"
)

// newKitchen books 2 rooms with included breakfast for Dec 1: one of 2 guests who chose 1 Pho bo, and one of 1 guest.
func newKitchen(t *testing.T) (h *mealHotel, cook *testkit.Person, first string) {
	t.Helper()
	h = newMealHotel(t)
	first = h.book(t, h.included, "2026-11-30", "2026-12-02", 2, 0, "")
	second := h.book(t, h.included, "2026-11-30", "2026-12-02", 1, 0, "")
	h.assign(t, first, "401")
	h.assign(t, second, "402")
	h.choose(first, "2026-12-01", true, 1, 1, 0).Want(t, 201)
	return h, h.w.Member(h.w.OrgA, &h.w.A1, "kitchen"), first
}

func (h *mealHotel) kitchen(t *testing.T, p *testkit.Person, query string) string {
	t.Helper()
	return p.Do("GET", "/api/meals/kitchen?"+query, &h.w.A1, "").Want(t, 200).Body
}

func (h *mealHotel) roomOf(t *testing.T, stay string) string {
	t.Helper()
	return h.one(t, `select x.number from reservation_room rr join room x on x.id = rr.room_id where rr.reservation_id = $1`, stay)
}

func wantAll(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(body, part) {
			t.Errorf("no %s in %s", part, body)
		}
	}
}

const dec1 = "date=2026-12-01&slot=breakfast"

func TestKitchenResponseHasNoNamesContactsOrPrices(t *testing.T) {
	h, cook, first := newKitchen(t)
	h.one(t, `with g as (update guest set email = 'grace.wu.' || id || '@example.com' returning 1) select count(*)::text from g`)
	h.desk.Do("PUT", "/api/reservations/"+first+"/diet", &h.w.A1, `{"people":[{"person":2,"status":"allergens","allergens":["gluten"]}]}`).Want(t, 204)
	h.desk.Do("POST", "/api/reservations/"+first+"/meals", &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"breakfast","dates":["2026-12-01"],"portions":1,"lateReason":"Grace asked","dishes":[{"dishId":%q,"portions":1}]}`, h.breakfast, h.pho)).Want(t, 201)
	cooked := h.kitchen(t, cook, dec1+"&since=2026-11-01T00:00:00Z")
	booked := h.kitchen(t, cook, "from=2026-12-01&to=2026-12-02")
	wantAll(t, cooked, `"room":"4`, "Pho bo", `"allergies":[{`, `"changes":[{`)
	wantAll(t, booked, "Pho bo", `"portions":`)
	for _, body := range []string{cooked, booked} {
		for _, secret := range []string{"grace", `wu"`, "901 234", "901234", "example.com", "price", "amount", "cost", `guest":"`, "reason", "note"} {
			if strings.Contains(strings.ToLower(body), secret) {
				t.Errorf("the kitchen response has %q: %s", secret, body)
			}
		}
	}
}

func TestWaitingPortionsAreNotInTheCookTotal(t *testing.T) {
	h, cook, first := newKitchen(t)
	h.desk.Do("POST", "/api/reservations/"+first+"/meals", &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"breakfast","dates":["2026-12-01"],"portions":3,"dishes":[{"dishId":%q,"portions":3}]}`, h.breakfast, h.fruit)).Want(t, 201)
	h.one(t, `with w as (update meal_order set status = 'waiting' where portions = 3 returning 1) select count(*)::text from w`)
	wantAll(t, h.kitchen(t, cook, dec1), `"total":3,"included":3,"ordered":0,"waiting":3`,
		`"name":"Fruit and yoghurt","allergens":[],"allergensRecorded":false,"included":0,"ordered":0,"waiting":3`,
		`"name":"Eggs and bread","allergens":[],"allergensRecorded":false,"included":2,"ordered":0,"waiting":0,"rooms":[{"room":"4`)
}

func TestTheNextMealIsPreselectedInHotelTime(t *testing.T) {
	h := newMealHotel(t)
	zone, err := time.LoadLocation(h.one(t, `select time_zone from property where id = $1`, h.w.A1))
	testkit.Must(t, err)
	for _, c := range []struct {
		hour       int
		date, slot string
	}{{6, "2026-11-23", "breakfast"}, {10, "2026-11-23", "lunch"}, {15, "2026-11-23", "dinner"}, {22, "2026-11-24", "breakfast"}} {
		h.w.Now = time.Date(2026, 11, 23, c.hour, 0, 0, 0, zone)
		cook := h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
		wantAll(t, h.kitchen(t, cook, ""), fmt.Sprintf(`"date":%q,"slot":%q`, c.date, c.slot))
	}
}

func TestKitchenListsAllergiesByRoomAndGuestNumber(t *testing.T) {
	h, cook, first := newKitchen(t)
	h.recipe(t, h.eggs, `"allergens":["eggs","gluten"]`)
	h.recipe(t, h.pho, `"allergensRecorded":true`)
	h.desk.Do("PUT", "/api/reservations/"+first+"/diet", &h.w.A1, `{"people":[{"person":2,"status":"allergens","allergens":["gluten"]}]}`).Want(t, 204)
	wantAll(t, h.kitchen(t, cook, dec1),
		fmt.Sprintf(`"allergies":[{"room":%q,"guest":2,"allergens":["gluten"],"has":["Pho bo"],"conflicts":[{"dish":"Eggs and bread","allergens":["gluten"]}],"unrecorded":[],"changed":false}]`, h.roomOf(t, first)),
		fmt.Sprintf(`{"room":%q,"guests":1}`, h.roomOf(t, first)), `"asked":1`)
}

func TestKitchenListsChangesSinceATime(t *testing.T) {
	h, cook, first := newKitchen(t)
	h.desk.Do("PUT", "/api/reservations/"+first+"/diet", &h.w.A1, `{"people":[{"person":1,"status":"allergens","allergens":["fish"]}]}`).Want(t, 204)
	before := h.w.Now.Add(-time.Minute).UTC().Format(time.RFC3339)
	after := h.w.Now.Add(time.Minute).UTC().Format(time.RFC3339)
	wantAll(t, h.kitchen(t, cook, dec1+"&since="+before), `"changed":true`, `"dish":"Pho bo","portions":1`)
	wantAll(t, h.kitchen(t, cook, dec1+"&since="+after), `"changed":false`, `"changes":[]`)
	cook.Do("GET", "/api/meals/kitchen?since=yesterday", &h.w.A1, "").Want(t, 400)
}

func TestAnEmptyMealNamesTheNextOne(t *testing.T) {
	h, cook, _ := newKitchen(t)
	wantAll(t, h.kitchen(t, cook, "date=2026-11-30&slot=lunch"), `"total":0`, `"next":{"date":"2026-12-01","slot":"breakfast","portions":3,"expected":3}`)
}

func TestKitchenRangeAddsUpTheRooms(t *testing.T) {
	h, cook, _ := newKitchen(t)
	wantAll(t, h.kitchen(t, cook, "from=2026-12-01&to=2026-12-02"),
		`{"date":"2026-12-01","slot":"breakfast","dish":"Eggs and bread","portions":2,"expected":2}`, `{"date":"2026-12-02","slot":"breakfast","dish":"Eggs and bread","portions":3,"expected":3}`)
	cook.Do("GET", "/api/meals/kitchen?from=2026-12-01&to=2027-02-01", &h.w.A1, "").Want(t, 400)
}

func TestStaysWithNoRoomAreAskedAsOneLine(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-11-30", "2026-12-02", 2, 0, "")
	h.book(t, h.included, "2026-11-30", "2026-12-02", 1, 0, "")
	cook := h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
	wantAll(t, h.kitchen(t, cook, dec1), `"notAsked":[{"room":"","guests":3}]`)
}

func (h *mealHotel) assign(t *testing.T, stay, number string) {
	t.Helper()
	h.one(t, `with r as (update reservation_room set room_id = (select id from room where number = $2) where reservation_id = $1 returning 1) select count(*)::text from r`, stay, number)
}
