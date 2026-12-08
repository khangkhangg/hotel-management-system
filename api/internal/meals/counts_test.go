package meals_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

// mealHotel adds to the order hotel a plan with breakfast included (default Eggs) and 12 rooms.
type mealHotel struct {
	*orderHotel
	kind, flexible, included, breakfast, fruit string
}

func newMealHotel(t *testing.T, more ...string) *mealHotel {
	t.Helper()
	h := &mealHotel{orderHotel: newOrderHotel(t, guestbooking.Mount(nil, uuid.Nil), longstay.Mount, extras.Mount)}
	h.kind = h.one(t, `select id::text from room_type`)
	h.flexible = h.one(t, `select id::text from rate_plan`)
	for n := range 11 {
		h.owner.Do("POST", "/api/rooms", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"4%02d","floor":4}`, h.kind, n)).Want(t, 201)
	}
	h.included = decode[made](t, h.owner.Do("POST", "/api/rate-plans", &h.w.A1,
		fmt.Sprintf(`{"roomTypeId":%q,"name":"Breakfast included","mealPlan":"Breakfast included"}`, h.kind)).Want(t, 201)).ID
	h.owner.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":9000}`, h.included)).Want(t, 200)
	h.fruit = dishAt(t, h.owner, h.w.A1, "Fruit and yoghurt", 162)
	choice := func(dish, def string) string {
		return fmt.Sprintf(`{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":%s,"priceShare":100}`, dish, def)
	}
	h.breakfast = h.add(t, `{"name":"Breakfast","category":"breakfast","priceModel":"order","price":800,"active":true,"mealSlot":"breakfast","parts":[`+
		choice(h.eggs, "true")+","+choice(h.pho, "false")+","+choice(h.fruit, "false")+`]}`)
	h.owner.Do("PUT", "/api/meals/plan-packages", &h.w.A1,
		fmt.Sprintf(`{"links":[{"mealPlan":"Breakfast included","packageId":%q,"dishId":%q}]}`, h.breakfast, h.eggs)).Want(t, 204)
	return h
}

func (h *mealHotel) offer(t *testing.T, name, price, model, pkg, day string) string {
	t.Helper()
	return decode[made](t, h.owner.Do("POST", "/api/meals/offers", &h.w.A1, fmt.Sprintf(
		`{"name":%q,"ratePlanIds":[%q],"addedPrice":%s,"priceModel":%q,"minNights":1,"onSale":true,"items":[{"packageId":%q,"day":%q}]}`,
		name, h.flexible, price, model, pkg, day)).Want(t, 201)).ID
}

func (h *mealHotel) room(plan, from, to string, adults, children int, more string) string {
	return fmt.Sprintf(`{"guest":{"name":"Grace Wu","phone":"+84 901 234 567"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":%q,"to":%q,"adults":%d,"children":%d%s}]}`,
		h.kind, plan, from, to, adults, children, more)
}

func (h *mealHotel) book(t *testing.T, plan, from, to string, adults, children int, more string) string {
	t.Helper()
	return decode[made](t, h.desk.Do("POST", "/api/reservations", &h.w.A1, h.room(plan, from, to, adults, children, more)).Want(t, 201)).ID
}

// choose orders breakfast dishes: included ones replace the default, the others are charged.
func (h *mealHotel) choose(stay, date string, included bool, eggs, pho, fruit int) testkit.Reply {
	return h.desk.Do("POST", "/api/reservations/"+stay+"/meals", &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"breakfast","dates":[%q],"portions":%d,"included":%t,"dishes":[{"dishId":%q,"portions":%d},{"dishId":%q,"portions":%d},{"dishId":%q,"portions":%d}]}`,
		h.breakfast, date, eggs+pho+fruit, included, h.eggs, eggs, h.pho, pho, h.fruit, fruit))
}

// counts is "date slot dish included+ordered" for each dish, with the rooms added up.
func (h *mealHotel) counts(t *testing.T, from, to string) string {
	t.Helper()
	var list []meals.Count
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) (err error) {
		a, _ := time.Parse("2006-01-02", from)
		b, _ := time.Parse("2006-01-02", to)
		list, err = meals.Counts(testkit.Ctx, tx, h.w.A1, a, b)
		return err
	}))
	var keys []string
	sums := map[string][2]int{}
	for _, c := range list {
		key := c.Date + " " + c.Slot + " " + c.Dish
		if _, ok := sums[key]; !ok {
			keys = append(keys, key)
		}
		sums[key] = [2]int{sums[key][0] + c.Included, sums[key][1] + c.Ordered}
	}
	for i, key := range keys {
		keys[i] = fmt.Sprintf("%s %d+%d", key, sums[key][0], sums[key][1])
	}
	return strings.Join(keys, "; ")
}

func (h *mealHotel) wantCounts(t *testing.T, from, to, want string) {
	t.Helper()
	if got := h.counts(t, from, to); got != want {
		t.Errorf("counts %s to %s:\n got %q\nwant %q", from, to, got, want)
	}
}

func TestBreakfastForTheNightOfDec3IsServedDec4(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-12-03", "2026-12-04", 2, 0, "")
	h.wantCounts(t, "2026-12-03", "2026-12-03", "")
	h.wantCounts(t, "2026-12-04", "2026-12-05", "2026-12-04 breakfast Eggs and bread 2+0")
}

func TestTuesdayBreakfastCounts14As752(t *testing.T) {
	h := newMealHotel(t)
	bb := h.offer(t, "Bed and breakfast", "800", "person_night", h.breakfast, "every")
	stay := func(plan string, adults, children int, more string) string {
		return h.book(t, plan, "2026-11-30", "2026-12-02", adults, children, more)
	}
	sold := fmt.Sprintf(`,"offerId":%q`, bb)
	h.choose(stay(h.flexible, 2, 0, sold), "2026-12-01", true, 0, 2, 0).Want(t, 201) // 201
	h.choose(stay(h.flexible, 2, 1, sold), "2026-12-01", true, 1, 1, 1).Want(t, 201) // 204
	h.choose(stay(h.included, 1, 0, ""), "2026-12-01", true, 0, 0, 1).Want(t, 201)   // 203
	h.choose(stay(h.included, 2, 0, ""), "2026-12-01", true, 0, 2, 0).Want(t, 201)   // 103
	stay(h.included, 2, 0, "")                                                       // 205
	stay(h.included, 1, 0, "")                                                       // 302
	h.choose(stay(h.flexible, 1, 0, ""), "2026-12-01", false, 0, 1, 0).Want(t, 201)  // 102
	h.choose(stay(h.flexible, 2, 0, ""), "2026-12-01", false, 1, 1, 0).Want(t, 201)  // 305
	h.wantCounts(t, "2026-12-01", "2026-12-01",
		"2026-12-01 breakfast Eggs and bread 4+1; 2026-12-01 breakfast Fruit and yoghurt 2+0; 2026-12-01 breakfast Pho bo 5+2")
}

func TestAnIncludedChoiceIsFreeAndReplacesTheEarlierOne(t *testing.T) {
	h := newMealHotel(t)
	stay := h.book(t, h.included, "2026-11-30", "2026-12-01", 2, 0, "")
	h.choose(stay, "2026-12-01", true, 0, 3, 0).Want(t, 400, "included")
	h.choose(stay, "2026-11-30", true, 0, 1, 0).Want(t, 400, "included") // no breakfast on the arrival day
	h.choose(h.stay, "2026-11-24", true, 0, 1, 0).Want(t, 400, "included")
	h.choose(stay, "2026-12-01", true, 0, 2, 0).Want(t, 201)
	h.choose(stay, "2026-12-01", true, 0, 0, 1).Want(t, 201)
	h.wantCounts(t, "2026-12-01", "2026-12-01", "2026-12-01 breakfast Eggs and bread 1+0; 2026-12-01 breakfast Fruit and yoghurt 1+0")
	if lines, sales, _, _ := h.sums(t); lines != 0 || sales != 0 {
		t.Errorf("an included choice was charged: lines %d, sales %d", lines, sales)
	}
	h.desk.Do("GET", "/api/reservations/"+stay+"/meals", &h.w.A1, "").Want(t, 200, `"included":["`+h.breakfast+`"]`)
}

func TestCancelledStaysAreNotCounted(t *testing.T) {
	h := newMealHotel(t)
	stay := h.book(t, h.included, "2026-11-30", "2026-12-01", 2, 0, "")
	h.choose(stay, "2026-12-01", false, 0, 1, 0).Want(t, 201)
	h.wantCounts(t, "2026-12-01", "2026-12-01", "2026-12-01 breakfast Eggs and bread 2+0; 2026-12-01 breakfast Pho bo 0+1")
	h.desk.Do("POST", "/api/reservations/"+stay+"/cancel", &h.w.A1, "").Want(t, 204)
	h.wantCounts(t, "2026-12-01", "2026-12-01", "")
}

func TestEditingAPlanLeavesSoldMealsUnchanged(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-11-30", "2026-12-01", 2, 0, "")
	h.owner.Do("PUT", "/api/meals/plan-packages", &h.w.A1,
		fmt.Sprintf(`{"links":[{"mealPlan":"Breakfast included","packageId":%q,"dishId":%q}]}`, h.breakfast, h.pho)).Want(t, 204)
	h.owner.Do("PUT", "/api/meals/packages/"+h.breakfast, &h.w.A1, fmt.Sprintf(`{"name":"Breakfast","category":"breakfast","priceModel":"order",
		"price":900,"active":true,"mealSlot":"lunch","parts":[{"dishId":%q,"quantity":3,"day":"chosen","priceShare":100}]}`, h.fruit)).Want(t, 204)
	h.wantCounts(t, "2026-12-01", "2026-12-01", "2026-12-01 breakfast Eggs and bread 2+0")
}

func TestSellingAnOfferCreatesItsOccasionOrder(t *testing.T) {
	h := newMealHotel(t)
	bass := dishAt(t, h.owner, h.w.A1, "Grilled sea bass", 446)
	night := h.offer(t, "Anniversary night", "6500", "stay", h.add(t, anniversary(bass)), "arrival")
	sold := fmt.Sprintf(`,"offerId":%q`, night)
	stay := h.book(t, h.flexible, "2026-12-05", "2026-12-06", 2, 0, sold)
	got := h.one(t, `select string_agg(source || ' ' || date || ' ' || slot || ' ' || portions || ' ' || cardinality(folio_line_ids), ';') from meal_order where reservation_id = $1`, stay)
	if want := "offer 2026-12-05 dinner 2 0"; got != want {
		t.Errorf("occasion order %q, want %q", got, want)
	}
	h.wantCounts(t, "2026-12-05", "2026-12-06", "2026-12-05 dinner Grilled sea bass 0+2")
	h.desk.Do("GET", "/api/reservations/"+stay+"/folio", &h.w.A1, "").Want(t, 200, `"total":14500`, "Anniversary night")
	if lines, sales, cost, _ := h.sums(t); lines != 6500 || sales != 6500 || cost != 2592 {
		t.Errorf("lines %d, sales %d, cost %d; want 6500, 6500, 2592", lines, sales, cost)
	}

	// Only the desk sells an offer, on its own plan and while it is on sale.
	h.desk.Do("POST", "/api/reservations", &h.w.A1, h.room(h.included, "2026-12-05", "2026-12-06", 2, 0, sold)).Want(t, 400, "offer")
	h.desk.Do("POST", "/api/reservations", &h.w.A1, h.room(h.flexible, "2026-12-05", "2026-12-06", 2, 0, `,"offerId":"`+uuid.NewString()+`"`)).Want(t, 400, "offer")
	_ = db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		var in booking.CreateInput
		if err := json.Unmarshal([]byte(h.room(h.flexible, "2026-12-05", "2026-12-06", 2, 0, sold)), &in); err != nil {
			return err
		}
		if _, err := booking.Create(testkit.Ctx, tx, h.w.OrgA, h.w.A1, in, h.w.Now); !errors.Is(err, booking.ErrBad) {
			t.Errorf("a booking with nobody at the desk sold an offer: %v", err)
		}
		return errors.New("roll back")
	})
}

func TestChildrenFollowTheSetting(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-11-30", "2026-12-01", 2, 1, "")
	h.wantCounts(t, "2026-12-01", "2026-12-01", "2026-12-01 breakfast Eggs and bread 3+0")
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"childrenBreakfast":false}`).Want(t, 204)
	h.wantCounts(t, "2026-12-01", "2026-12-01", "2026-12-01 breakfast Eggs and bread 2+0")
}

func TestAnIncludedBreakfastIsCheckedForAllergies(t *testing.T) {
	h := newMealHotel(t)
	h.stay = h.book(t, h.included, "2026-11-23", "2026-11-25", 1, 0, "")
	h.recipe(t, h.eggs, `"allergens":["gluten"]`)
	*h.desk = *h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	h.diet(t, 1, "allergens", `"gluten"`)
	if got, want := h.conflicts(t), "1 2026-11-24 Eggs and bread [gluten] unrecorded=false;1 2026-11-25 Eggs and bread [gluten] unrecorded=false;"; got != want {
		t.Errorf("conflicts %q, want %q", got, want)
	}
	h.w.Now = time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC)
	*h.desk = *h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	h.diet(t, 1, "allergens", `"gluten","milk"`)
	if got := h.one(t, `select count(*)::text from notification where user_id = $1 and key like 'diet:%'`, h.desk.ID); got != "1" {
		t.Errorf("the desk got %s alerts about a late allergy for an included breakfast", got)
	}
}

func TestReservationMealOtherOrganizationSeesNothing(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-11-30", "2026-12-01", 2, 0, "")
	if a, b := rowsSeen(t, h.w, h.w.OrgA, "reservation_meal"), rowsSeen(t, h.w, h.w.OrgB, "reservation_meal"); a != 3 || b != 0 {
		t.Errorf("reservation_meal: own organization sees %d, the other %d", a, b)
	}
}

func TestAnExtraKeepsItsMealLinkAndItsArrangingFlag(t *testing.T) {
	h := newMealHotel(t)
	id := decode[made](t, h.owner.Do("POST", "/api/extras", &h.w.A1, fmt.Sprintf(`{"name":"Breakfast buffet","kind":"service","unit":"per_person_night","price":1200,"needsArranging":true,"mealSlot":"breakfast","mealDishId":%q}`, h.eggs)).Want(t, 201)).ID
	list := func() string { return h.owner.Do("GET", "/api/extras", &h.w.A1, "").Want(t, 200).Body }
	if got := list(); !strings.Contains(got, `"needsArranging":true`) || !strings.Contains(got, `"mealSlot":"breakfast"`) || !strings.Contains(got, h.eggs) {
		t.Fatalf("saved: %s", got)
	}
	h.owner.Do("PATCH", "/api/extras/"+id, &h.w.A1, `{"needsArranging":false,"mealSlot":"","mealDishId":""}`).Want(t, 200)
	if got := list(); strings.Contains(got, `"needsArranging":true`) || strings.Contains(got, h.eggs) {
		t.Fatalf("cleared: %s", got)
	}
	h.owner.Do("POST", "/api/extras", &h.w.A1, `{"name":"Odd","kind":"service","unit":"each","price":10,"mealSlot":"brunch"}`).Want(t, 400)
}

func TestABookedExtraThatIsAMealCountsAsPortions(t *testing.T) {
	h := newMealHotel(t)
	buffet := decode[made](t, h.owner.Do("POST", "/api/extras", &h.w.A1, fmt.Sprintf(`{"name":"Breakfast buffet","kind":"service","unit":"per_person_night","price":1200,"mealSlot":"breakfast","mealDishId":%q}`, h.eggs)).Want(t, 201)).ID
	stay := h.book(t, h.flexible, "2026-12-03", "2026-12-04", 2, 0, "")
	h.owner.Do("POST", "/api/reservations/"+stay+"/extras", &h.w.A1, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, buffet)).Want(t, 201)
	h.wantCounts(t, "2026-12-04", "2026-12-04", "2026-12-04 breakfast Eggs and bread 2+0")
	h.owner.Do("POST", "/api/reservations/"+stay+"/cancel", &h.w.A1, "").Want(t, 204)
	h.wantCounts(t, "2026-12-04", "2026-12-04", "")
}
