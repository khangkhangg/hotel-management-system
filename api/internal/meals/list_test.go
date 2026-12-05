package meals_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"

	"github.com/jackc/pgx/v5"
)

type listed struct {
	Total    int
	NeedsYou []struct{ Kind, ReservationID, Guest, Dish, Date string }
	Rows     []struct {
		ReservationID, Guest, Date, Slot, Status string
		Dishes                                   []struct {
			Name      string
			OrderID   string
			CanCancel bool
			Choices   []struct{ ID, Name string }
		}
	}
}

func (h *orderHotel) list(t *testing.T, query string) listed {
	t.Helper()
	return decode[listed](t, h.desk.Do("GET", "/api/meals/orders?"+query, &h.w.A1, "").Want(t, 200))
}

// needs is "kind guest date" for each thing the desk has to act on.
func needs(l listed) string {
	var out []string
	for _, n := range l.NeedsYou {
		out = append(out, n.Kind+" "+n.Guest+" "+n.Date)
	}
	return strings.Join(out, "; ")
}

func (h *orderHotel) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, sql, args...)
		return err
	}))
}

const nov24 = "from=2026-11-24&to=2026-11-24"

func TestOrdersListShowsEachStaysMeal(t *testing.T) {
	h := newOrderHotel(t)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201)
	res := h.desk.Do("GET", "/api/meals/orders?"+nov24, &h.w.A1, "").Want(t, 200, `"guest":"Grace Wu"`, `"slot":"breakfast"`, `"status":"not_asked"`,
		`"amount":1600`, `"name":"Pho bo","portions":1`, `"enteredBy":"`+h.desk.Name+`"`, `"total":1`, `"totals":[{"date":"2026-11-24","slot":"breakfast","portions":2}]`)
	if strings.Contains(res.Body, `"cost"`) || strings.Contains(res.Body, `"margin"`) {
		t.Errorf("the desk list carries cost or margin: %s", res.Body)
	}
	h.exec(t, `update reservation set status = 'cancelled' where id = $1`, h.stay)
	if l := h.list(t, nov24); l.Total != 0 || len(l.NeedsYou) != 0 {
		t.Errorf("a cancelled stay is still listed: %+v", l)
	}
	h.desk.Do("GET", "/api/meals/orders?from=2026-11-24&to=2027-01-24", &h.w.A1, "").Want(t, 400)
}

func TestOrdersListIncludesBookedMealsAndPages(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-11-24", "2026-12-22", 2, 0, "")
	h.book(t, h.included, "2026-11-24", "2026-12-22", 2, 0, "")
	const month = "from=2026-11-25&to=2026-12-25"
	first, second := h.list(t, month), h.list(t, month+"&page=2")
	if first.Total != 56 || len(first.Rows) != 50 || len(second.Rows) != 6 {
		t.Fatalf("total %d, page 1 %d, page 2 %d; want 56, 50, 6", first.Total, len(first.Rows), len(second.Rows))
	}
	if r := first.Rows[0]; r.Date != "2026-11-25" || len(r.Dishes) != 1 || r.Dishes[0].Name != "Eggs and bread" || r.Dishes[0].OrderID != "" {
		t.Errorf("first row %+v", r)
	}
	for query, want := range map[string]int{"q=grace": 56, "q=eggs": 56, "q=nobody": 0, "slot=lunch": 0, "source=ordered": 0, "source=included": 56, "status=conflict": 0, "status=not_asked": 56} {
		if got := h.list(t, month+"&"+query).Total; got != want {
			t.Errorf("%s gives %d rows, want %d", query, got, want)
		}
	}
}

func TestNeedsYouListsAChannelBookingWithNoMealPlan(t *testing.T) {
	h := newMealHotel(t)
	channel := h.book(t, h.flexible, "2026-11-28", "2026-11-29", 2, 0, "")
	h.book(t, h.flexible, "2026-11-28", "2026-11-29", 2, 0, "")
	h.exec(t, `update reservation set source_channel = 'booking_com', channel_booking_ref = 'B-1' where id = $1`, channel)
	l := h.list(t, "from=2026-11-28&to=2026-11-28")
	if len(l.NeedsYou) != 1 || l.NeedsYou[0].Kind != "no_plan" || l.NeedsYou[0].ReservationID != channel {
		t.Fatalf("needs you %+v, want only the channel booking", l.NeedsYou)
	}
}

func TestNeedsYouListsAllergyConflictsAndGuestsNotAsked(t *testing.T) {
	h := newDietHotel(t)
	h.diet(t, 2, "allergens", `"gluten"`)
	l := h.list(t, nov24)
	if got, want := needs(l), "allergy Grace Wu 2026-11-24; not_asked Grace Wu "; got != want {
		t.Fatalf("needs you %q, want %q", got, want)
	}
	if l.Rows[0].Status != "conflict" {
		t.Errorf("row status %q, want conflict", l.Rows[0].Status)
	}
	h.desk.Do("GET", "/api/meals/orders?"+nov24, &h.w.A1, "").Want(t, 200, `"person":2`, `"allergens":["gluten"]`, `"count":1`)
}

// A meal the kitchen has closed is over, so its allergy and not-asked items leave the queue.
func TestNeedsYouDropsAMealThatIsClosed(t *testing.T) {
	h := newDietHotel(t)
	h.diet(t, 2, "allergens", `"gluten"`)
	if l := h.list(t, nov24); len(l.NeedsYou) == 0 {
		t.Fatal("the open meal should need you")
	}
	h.w.Now = time.Date(2026, 11, 24, 12, 0, 0, 0, time.FixedZone("", 7*3600))
	h.desk = h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	h.w.Member(h.w.OrgA, nil, "owner").Do("POST", "/api/meals/close", &h.w.A1, `{"date":"2026-11-24","slot":"breakfast","kind":"as_booked"}`).Want(t, 204)
	if l := h.list(t, nov24); len(l.NeedsYou) != 0 {
		t.Fatalf("closed meal still needs you: %+v", l.NeedsYou)
	}
}

func TestNeedsYouListsOccasionsLateAndOutsideStayOrders(t *testing.T) {
	h := newMealHotel(t)
	dinner := h.add(t, anniversary(h.eggs))
	offer := h.offer(t, "Anniversary night", "6500", "stay", dinner, "arrival")
	stay := h.book(t, h.flexible, "2026-11-28", "2026-11-29", 2, 0, fmt.Sprintf(`,"offerId":%q`, offer))
	got := h.list(t, "from=2026-11-28&to=2026-11-28")
	if want := "occasion Grace Wu 2026-11-28"; !strings.Contains(needs(got), want) {
		t.Fatalf("needs you %q, want %q", needs(got), want)
	}
	h.exec(t, `update meal_order set late_reason = 'Arrived early' where reservation_id = $1`, stay)
	if want := "late Grace Wu 2026-11-28"; !strings.Contains(needs(h.list(t, "from=2026-11-28&to=2026-11-28")), want) {
		t.Errorf("no late order")
	}
	h.exec(t, `update meal_order set date = '2026-12-05' where reservation_id = $1`, stay)
	if want := "outside Grace Wu 2026-12-05"; !strings.Contains(needs(h.list(t, "from=2026-12-05&to=2026-12-05")), want) {
		t.Errorf("no order outside the stay")
	}
}

func TestKitchenGets403OnOrders(t *testing.T) {
	h := newOrderHotel(t)
	cook := h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
	cook.Do("GET", "/api/meals/orders?"+nov24, &h.w.A1, "").Want(t, 403)
	cook.Do("POST", "/api/meals/orders/"+h.stay+"/cancel", &h.w.A1, "").Want(t, 403)
	cook.Do("PUT", "/api/meals/orders/"+h.stay+"/dish", &h.w.A1, `{}`).Want(t, 403)
}

// An offer's price is for the whole offer, so 1 of its orders cannot be taken off on its own.
func TestAnOrderOfARoomOfferCannotBeCancelledAlone(t *testing.T) {
	h := newOrderHotel(t)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201)
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update meal_order set source = 'offer'`)
		return err
	}))
	dish := h.list(t, nov24).Rows[0].Dishes[0]
	if dish.CanCancel {
		t.Errorf("an offer order says it can be cancelled")
	}
	h.desk.Do("POST", "/api/meals/orders/"+dish.OrderID+"/cancel", &h.w.A1, "").Want(t, 409, "room offer")
	h.wantBill(t, 1600)
}

func TestCancellingAChoiceTwiceIsRefused(t *testing.T) {
	h := newMealHotel(t)
	stay := h.book(t, h.included, "2026-11-23", "2026-11-25", 2, 0, "")
	h.choose(stay, "2026-11-24", true, 0, 1, 0).Want(t, 201)
	var order string
	for _, d := range h.list(t, nov24).Rows[0].Dishes {
		if d.Name == "Pho bo" && d.CanCancel {
			order = d.OrderID
		}
	}
	if order == "" {
		t.Fatalf("no cancellable Pho bo in %+v", h.list(t, nov24).Rows)
	}
	url := "/api/meals/orders/" + order + "/cancel"
	h.desk.Do("POST", url, &h.w.A1, "").Want(t, 204)
	h.desk.Do("POST", url, &h.w.A1, "").Want(t, 409, "already")
	h.wantCounts(t, "2026-11-24", "2026-11-24", "2026-11-24 breakfast Eggs and bread 2+0")
}

func TestReplacingADishStaysInItsPickOneOf(t *testing.T) {
	h := newMealHotel(t)
	stay := h.book(t, h.included, "2026-11-23", "2026-11-25", 1, 0, "")
	h.desk.Do("POST", "/api/reservations/"+stay+"/meals", &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"breakfast","dates":["2026-11-24"],"portions":1,"dishes":[{"dishId":%q,"portions":1}]}`, h.breakfast, h.pho)).Want(t, 201)
	var order string
	for _, d := range h.list(t, nov24).Rows[0].Dishes {
		if d.Name == "Pho bo" {
			order = d.OrderID
			b, _ := json.Marshal(d.Choices)
			if len(d.Choices) != 2 {
				t.Errorf("choices %s, want the other 2 dishes", b)
			}
		}
	}
	lines, sales, cost, rows := h.sums(t)
	url := "/api/meals/orders/" + order + "/dish"
	other := dishAt(t, h.owner, h.w.A1, "Chicken rice", 141)
	h.desk.Do("PUT", url, &h.w.A1, fmt.Sprintf(`{"dishId":%q}`, other)).Want(t, 400)
	h.desk.Do("PUT", url, &h.w.A1, fmt.Sprintf(`{"dishId":%q}`, h.fruit)).Want(t, 204)
	h.wantCounts(t, "2026-11-24", "2026-11-24", "2026-11-24 breakfast Eggs and bread 1+0; 2026-11-24 breakfast Fruit and yoghurt 0+1")
	if l, s, c, r := h.sums(t); l != lines || s != sales || c != cost || r != rows {
		t.Errorf("replacing a dish changed the money or the order count")
	}
}
