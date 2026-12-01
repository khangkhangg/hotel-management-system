package meals_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

type approvalRow struct {
	ID, Kind, Approver, DecideBy, ThenTo string
	Passed                               bool
}

func waiting(t *testing.T, w *testkit.World, p *testkit.Person) []approvalRow {
	t.Helper()
	return decode[struct{ Approvals []approvalRow }](t, p.Do("GET", "/api/meals/approvals", &w.A1, "").Want(t, 200)).Approvals
}

func decide(w *testkit.World, p *testkit.Person, id, action, reason string) testkit.Reply {
	return p.Do("POST", "/api/meals/approvals/"+id+"/"+action, &w.A1, fmt.Sprintf(`{"reason":%q}`, reason))
}

func sweep(t *testing.T, w *testkit.World) {
	t.Helper()
	testkit.Must(t, meals.Sweep(testkit.Ctx, w.Pool, w.Now))
}

type shop struct {
	*mealHotel
	cook, manager *testkit.Person
	shelf         string
}

// shopHotel is the sample Monday: 70.00 of the November budget is left and Daniel stands in for the owner.
func shopHotel(t *testing.T) shop {
	t.Helper()
	h, stock, _ := factsHotel(t)
	s := shop{mealHotel: h, shelf: fmt.Sprintf(`{%q:10000,%q:5000}`, stock["Eggs"], stock["Jasmine rice"])}
	s.cook = h.atNov30(t)
	h.owner = h.w.Member(h.w.OrgA, nil, "owner") // the clock jumped past the first sign-in
	s.manager = h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"kitchenNames":["Hoa"]}`).Want(t, 204)
	h.owner.Do("PUT", "/api/meals/budget", &h.w.A1, fmt.Sprintf(`{"amount":100000,"ownerStandIn":%q}`, s.manager.ID)).Want(t, 204)
	h.one(t, `with p as (insert into purchase (id, organization_id, property_id, paid_on, buyer, total, idempotency_key, created_at)
		values (gen_random_uuid(), $1, $2, '2026-11-20', 'Hoa', 93000, 'earlier', '2026-11-20') returning 1) select count(*)::text from p`, h.w.OrgA, h.w.A1)
	return s
}

func (s shop) send(t *testing.T, p *testkit.Person) string {
	t.Helper()
	return decode[made](t, p.Do("POST", "/api/meals/approvals/buy-list", &s.w.A1,
		`{"from":"2026-11-30","to":"2026-12-03","shelf":`+s.shelf+`}`).Want(t, 201)).ID
}

type buyApproval struct {
	Approval *struct {
		Status, Approver, DecideBy, Reason string
		BuyNow, Wait                       *int64
	}
}

func (s shop) seen(t *testing.T, p *testkit.Person) (buyApproval, string) {
	t.Helper()
	r := p.Do("GET", "/api/meals/buy?from=2026-11-30&to=2026-12-03", &s.w.A1, "").Want(t, 200)
	return decode[buyApproval](t, r), r.Body
}

func (s shop) emails(t *testing.T, p *testkit.Person) string {
	t.Helper()
	return s.one(t, `select count(*)::text from notification where user_id = $1 and email_due_at is not null`, p.ID)
}

func TestBuyNowIs6900WhileTheOwnerDecides(t *testing.T) {
	s := shopHotel(t)
	id := s.send(t, s.cook)
	got, _ := s.seen(t, s.cook)
	if a := got.Approval; a == nil || a.Status != "pending" || a.Approver != "owner" || *a.BuyNow != 6900 || *a.Wait != 4500 || !strings.HasPrefix(a.DecideBy, "2026-12-01T") {
		t.Fatalf("approval = %+v", got.Approval)
	}
	if list := waiting(t, s.w, s.owner); len(list) != 1 || list[0].ID != id || list[0].Kind != "purchase" {
		t.Errorf("owner's list = %+v", list)
	}
	if n := s.emails(t, s.owner); n != "1" {
		t.Errorf("owner emails = %s", n)
	}
	if again := s.send(t, s.cook); again != id {
		t.Errorf("a second tap made request %s beside %s", again, id)
	}
}

func TestUnansweredPassesToTheStandInAndBuyNowGrows(t *testing.T) {
	s := shopHotel(t)
	s.send(t, s.cook)
	if list := waiting(t, s.w, s.manager); len(list) != 0 {
		t.Fatalf("the stand-in is asked before the deadline: %+v", list)
	}
	s.w.Advance(24*time.Hour + time.Minute)
	sweep(t, s.w)
	sweep(t, s.w)
	got, _ := s.seen(t, s.w.Member(s.w.OrgA, &s.w.A1, "kitchen"))
	if a := got.Approval; a == nil || a.Status != "pending" || *a.BuyNow <= 6900 || !strings.HasPrefix(a.DecideBy, "2026-12-02T") {
		t.Fatalf("after passing = %+v", got.Approval)
	}
	if list := waiting(t, s.w, s.manager); len(list) != 1 || !list[0].Passed {
		t.Errorf("stand-in's list = %+v", list)
	}
	if n := s.emails(t, s.manager); n != "1" {
		t.Errorf("stand-in emails = %s", n)
	}
}

func TestARequesterCannotBeTheStandIn(t *testing.T) {
	s := shopHotel(t)
	id := s.send(t, s.manager)
	s.w.Advance(24*time.Hour + time.Minute)
	sweep(t, s.w)
	if n := s.one(t, `select count(*)::text from approval_request where passed_at is not null or stand_in is not null`); n != "0" {
		t.Errorf("%s requests went to their own sender", n)
	}
	decide(s.w, s.manager, id, "approve", "").Want(t, 403)
	decide(s.w, s.cook, id, "approve", "").Want(t, 403)
	decide(s.w, s.owner, id, "reject", " ").Want(t, 400)
	decide(s.w, s.owner, id, "approve", "").Want(t, 204)
	decide(s.w, s.owner, id, "approve", "").Want(t, 409)
}

func TestKitchenSeesDecideByButNoBudgetFigure(t *testing.T) {
	s := shopHotel(t)
	id := s.send(t, s.cook)
	_, body := s.seen(t, s.cook)
	wantAll(t, body, `"decideBy":"2026-12-01T`)
	for _, secret := range []string{"budget", "93000", "100000", "7000", "spent", "limit"} {
		if strings.Contains(strings.ToLower(body), secret) {
			t.Errorf("the kitchen buy list has %q: %s", secret, body)
		}
	}
	s.cook.Do("GET", "/api/meals/approvals", &s.w.A1, "").Want(t, 403)
	decide(s.w, s.owner, id, "reject", "Buy only for the first meals.").Want(t, 204)
	got, _ := s.seen(t, s.cook)
	if a := got.Approval; a == nil || a.Status != "rejected" || a.Reason != "Buy only for the first meals." || *a.BuyNow != 6900 {
		t.Errorf("after rejection = %+v", got.Approval)
	}
}

func TestBuyingAHeldLineNeedsAReasonAndFlagsTheOwner(t *testing.T) {
	s := shopHotel(t)
	s.send(t, s.cook)
	brisket := s.brisket(t)
	record := func(key, reason string) testkit.Reply {
		return s.cook.Do("POST", "/api/meals/purchases", &s.w.A1, fmt.Sprintf(`{"key":%q,"buyer":"Hoa","reason":%q,"lines":[%s]}`,
			key, reason, bought(brisket, 1000, 1000, 1100, "")))
	}
	flags := func() string {
		return s.one(t, `select count(*)::text from notification where user_id = $1 and key like 'bought:%'`, s.owner.ID)
	}
	record("k1", "").Want(t, 201)
	if n := flags(); n != "0" {
		t.Fatalf("buying the Buy now amount flagged the owner %s times", n)
	}
	record("k2", "").Want(t, 400, "waits for approval")
	record("k2", "Guests arrive early").Want(t, 201)
	record("k2", "").Want(t, 201) // a repeat tap answers with the first purchase
	if n := flags(); n != "1" {
		t.Errorf("flags = %s", n)
	}
}

// largeOrder asks for breakfasts on 1 date. The Generic rules allow 20 portions a week.
func (h *orderHotel) largeOrder(p *testkit.Person, key string, portions int) testkit.Reply {
	return p.Do("POST", h.url(), &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"breakfast","dates":["2026-11-25"],"portions":%d,"key":%q,"dishes":[{"dishId":%q,"portions":%d}]}`,
		h.brekky, portions, key, h.eggs, portions))
}

func (h *orderHotel) needs(t *testing.T) string {
	t.Helper()
	return h.desk.Do("GET", "/api/meals/orders?from=2026-11-25", &h.w.A1, "").Want(t, 200).Body
}

func (h *orderHotel) state(t *testing.T) string {
	t.Helper()
	return h.one(t, `select coalesce(string_agg(status || ' ' || portions || ' ' || cardinality(folio_line_ids), ', ' order by status, portions), '') from meal_order`)
}

func TestLargeOrderWaitingIsNotCookedBoughtOrCharged(t *testing.T) {
	h := newOrderHotel(t)
	h.largeOrder(h.desk, "a", 12).Want(t, 201, `"waiting":false`)
	h.largeOrder(h.desk, "b", 12).Want(t, 201, `"waiting":true`) // splitting does not help
	h.largeOrder(h.desk, "b", 12).Want(t, 201, `"waiting":true`)
	if got := h.state(t); got != "ordered 12 1, waiting 12 0" {
		t.Fatalf("orders = %s", got)
	}
	lines, sales, _, rows := h.sums(t)
	if lines != 9600 || sales != 9600 || rows != 2 {
		t.Errorf("charged %d, sold %d in %d rows", lines, sales, rows)
	}
	cook := h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
	wantAll(t, cook.Do("GET", "/api/meals/kitchen?date=2026-11-25&slot=breakfast", &h.w.A1, "").Want(t, 200).Body, `"total":12`)
	wantAll(t, cook.Do("GET", "/api/meals/buy?from=2026-11-25&to=2026-11-25", &h.w.A1, "").Want(t, 200).Body, `"portions":12`)
	manager := h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	list := waiting(t, h.w, manager)
	if len(list) != 1 || list[0].Kind != "large_order" {
		t.Fatalf("manager's list = %+v", list)
	}
	decide(h.w, h.desk, list[0].ID, "approve", "").Want(t, 403)
	decide(h.w, manager, list[0].ID, "approve", "").Want(t, 204)
	if got := h.state(t); got != "ordered 12 1, ordered 12 1" {
		t.Errorf("after approval = %s", got)
	}
	if lines, sales, _, rows := h.sums(t); lines != 19200 || sales != 19200 || rows != 2 {
		t.Errorf("charged %d, sold %d in %d rows", lines, sales, rows)
	}
}

func TestARejectedLargeOrderIsNeverChargedAndNeedsTheDesk(t *testing.T) {
	h := newOrderHotel(t)
	h.largeOrder(h.desk, "a", 24).Want(t, 201, `"waiting":true`)
	manager := h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	id := waiting(t, h.w, manager)[0].ID
	decide(h.w, manager, id, "reject", "Too many for the kitchen").Want(t, 204)
	if lines, _, _, _ := h.sums(t); lines != 0 || h.state(t) != "cancelled 24 0" {
		t.Errorf("charged %d, orders %s", lines, h.state(t))
	}
	wantAll(t, h.needs(t), `"kind":"rejected"`, `"reason":"Too many for the kitchen"`)
	h.desk.Do("POST", "/api/meals/approvals/"+id+"/told", &h.w.A1, "").Want(t, 204)
	if body := h.needs(t); strings.Contains(body, `"kind":"rejected"`) {
		t.Errorf("still needs the desk: %s", body)
	}
}

func TestLapsedLargeOrderGoesToNeedsYou(t *testing.T) {
	h := newOrderHotel(t) // Nov 23, 12:00, no market days, so it lapses at noon on Nov 24
	h.largeOrder(h.desk, "a", 24).Want(t, 201)
	id := waiting(t, h.w, h.w.Member(h.w.OrgA, &h.w.A1, "manager"))[0].ID
	h.w.Advance(25 * time.Hour)
	sweep(t, h.w)
	if h.state(t) != "cancelled 24 0" {
		t.Errorf("orders = %s", h.state(t))
	}
	h.desk = h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	wantAll(t, h.needs(t), `"kind":"lapsed"`)
	decide(h.w, h.w.Member(h.w.OrgA, &h.w.A1, "manager"), id, "approve", "").Want(t, 409)
}

func TestCancellingAWaitingOrderWithdrawsItsRequest(t *testing.T) {
	h := newOrderHotel(t)
	h.largeOrder(h.desk, "a", 24).Want(t, 201)
	order := h.one(t, `select id::text from meal_order`)
	h.desk.Do("POST", "/api/meals/orders/"+order+"/cancel", &h.w.A1, "").Want(t, 204)
	if got := h.state(t); got != "cancelled 24 0" {
		t.Errorf("orders = %s", got)
	}
	if list := waiting(t, h.w, h.owner); len(list) != 0 {
		t.Errorf("still asked: %+v", list)
	}
}

func TestOldOfferPriceStaysOnSaleBelowTheFloor(t *testing.T) {
	h := newMealHotel(t)
	set := h.add(t, fmt.Sprintf(`{"name":"Lunch set","category":"lunch","priceModel":"order","price":1200,"active":true,"mealSlot":"lunch","parts":[{"dishId":%q,"quantity":1,"day":"chosen","priceShare":100}]}`,
		dishAt(t, h.owner, h.w.A1, "Chicken rice", 141)))
	body := func(price int) string {
		return fmt.Sprintf(`{"name":"Stay with lunch","ratePlanIds":[%q],"addedPrice":%d,"priceModel":"person_night","minNights":1,"onSale":true,"items":[{"packageId":%q,"day":"every"}]}`, h.flexible, price, set)
	}
	manager := h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	id := decode[made](t, manager.Do("POST", "/api/meals/offers", &h.w.A1, body(1200)).Want(t, 201)).ID
	manager.Do("PUT", "/api/meals/offers/"+id, &h.w.A1, body(200)).Want(t, 202, `"waiting":true`)
	stored := func() string {
		return h.one(t, `select added_price || ' ' || on_sale from room_offer where id = $1`, id)
	}
	if got := stored(); got != "1200 true" {
		t.Fatalf("offer = %s", got)
	}
	list := waiting(t, h.w, h.owner)
	if len(list) != 1 || list[0].Kind != "margin" {
		t.Fatalf("owner's list = %+v", list)
	}
	decide(h.w, manager, list[0].ID, "approve", "").Want(t, 403)
	decide(h.w, h.owner, list[0].ID, "approve", "").Want(t, 204)
	if got := stored(); got != "200 true" {
		t.Errorf("after approval = %s", got)
	}
	// a new offer below the floor is kept off sale, and the owner's own change needs no approval
	cheap := decode[made](t, manager.Do("POST", "/api/meals/offers", &h.w.A1, strings.Replace(body(200), "Stay with lunch", "Cheap stay", 1)).Want(t, 202))
	if got := h.one(t, `select on_sale::text from room_offer where id = $1`, cheap.ID); got != "false" {
		t.Errorf("new offer on sale = %s", got)
	}
	h.owner.Do("PUT", "/api/meals/offers/"+id, &h.w.A1, body(190)).Want(t, 204)
}

func TestAPackageBelowTheFloorKeepsItsOldPrice(t *testing.T) {
	h := newMealHotel(t)
	dish := dishAt(t, h.owner, h.w.A1, "Chicken rice", 141)
	body := func(price int) string {
		return fmt.Sprintf(`{"name":"Lunch set","category":"lunch","priceModel":"order","price":%d,"active":true,"mealSlot":"lunch","parts":[{"dishId":%q,"quantity":1,"day":"chosen","priceShare":100}]}`, price, dish)
	}
	manager := h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	id := decode[made](t, manager.Do("POST", "/api/meals/packages", &h.w.A1, body(1200)).Want(t, 201)).ID
	manager.Do("PUT", "/api/meals/packages/"+id, &h.w.A1, body(200)).Want(t, 202)
	if got := h.one(t, `select price::text from extra where id = $1`, id); got != "1200" {
		t.Errorf("price = %s", got)
	}
}

func TestADishCostChangeAppliesAtOnceAndAsksTheOwner(t *testing.T) {
	h, cook := buyer(t)
	h.record(cook, "k1", "Hoa", bought(h.brisket(t), 1000, 1000, 1400, `,"usePrice":true`)).Want(t, 201)
	wantAll(t, cook.Do("GET", "/api/meals/dishes", &h.w.A1, "").Want(t, 200).Body, `"cost":240`)
	list := waiting(t, h.w, h.w.Member(h.w.OrgA, nil, "owner"))
	if len(list) != 1 || list[0].Kind != "dish_cost" {
		t.Fatalf("owner's list = %+v", list)
	}
	if got := h.one(t, `select (figures->>'before') || ' ' || (figures->>'after') from approval_request`); got != "210 240" {
		t.Errorf("figures = %s", got)
	}
}

func TestApprovalRequestOtherOrganizationSeesNothing(t *testing.T) {
	h := newOrderHotel(t)
	h.largeOrder(h.desk, "a", 24).Want(t, 201)
	if a, b := rowsSeen(t, h.w, h.w.OrgA, "approval_request"), rowsSeen(t, h.w, h.w.OrgB, "approval_request"); a != 1 || b != 0 {
		t.Errorf("own organization sees %d, the other %d", a, b)
	}
}
