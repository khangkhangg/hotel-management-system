package meals_test

import (
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

type recorded struct {
	ID, PaidOn, Buyer string
	Total             int64
}

// shopping has the kitchen names Hoa and Minh saved and Pho bo's recipe, at 2.10 a portion.
func shopping(t *testing.T) *mealHotel {
	t.Helper()
	h := newMealHotel(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"kitchenNames":["Hoa"," Minh "]}`).Want(t, 204)
	var lines []string
	for _, i := range []struct {
		name        string
		cost, grams int
	}{{"Beef brisket", 1100, 100}, {"Rice noodles", 200, 150}, {"Beef bones", 400, 100}, {"Herbs", 600, 50}} {
		lines = append(lines, fmt.Sprintf(`{"ingredientId":%q,"quantity":%d}`, ingredient(t, h.owner, h.w.A1, i.name, "kg", 1000, i.cost), i.grams))
	}
	h.recipe(t, h.pho, `"lines":[`+strings.Join(lines, ",")+`]`)
	return h
}

// buyer is the same hotel with a cook signed in on Monday Nov 30.
func buyer(t *testing.T) (*mealHotel, *testkit.Person) {
	t.Helper()
	h := shopping(t)
	return h, h.atNov30(t)
}

func (h *mealHotel) record(p *testkit.Person, key, name string, lines ...string) testkit.Reply {
	return p.Do("POST", "/api/meals/purchases", &h.w.A1,
		fmt.Sprintf(`{"key":%q,"buyer":%q,"reason":"Market price","lines":[%s]}`, key, name, strings.Join(lines, ",")))
}

func bought(key string, expected, quantity, paid int, more string) string {
	return fmt.Sprintf(`{"key":%q,"expectedQuantity":%d,"quantity":%d,"paid":%d%s}`, key, expected, quantity, paid, more)
}

// brisket is the id of the ingredient the meal hotel's Pho bo uses.
func (h *mealHotel) brisket(t *testing.T) string {
	t.Helper()
	return h.one(t, `select id::text from ingredient where name = 'Beef brisket'`)
}

func TestRecordingBrisketAt1400Totals7200(t *testing.T) {
	h := shopping(t)
	h.add(t, `{"name":"Flower set","category":"other","priceModel":"order","price":2000,"active":true,"mealSlot":"dinner","parts":[{"name":"Flowers","cost":800,"quantity":1,"day":"chosen","priceShare":100}]}`)
	lines := []string{bought(h.brisket(t), 1000, 1000, 1400, "")}
	for _, l := range []struct {
		name, unit             string
		cost, quantity, amount int
	}{{"Rice noodles", "kg", 200, 2000, 400}, {"Beef bones", "kg", 400, 1000, 400},
		{"Herbs", "kg", 600, 500, 300}, {"Bread roll", "each", 40, 10000, 400}, {"Butter", "kg", 1200, 250, 300},
		{"Yoghurt", "kg", 400, 1000, 400}, {"Seasonal fruit", "kg", 350, 1000, 350}, {"Peanut granola", "kg", 800, 500, 400},
		{"Sea bass fillet", "kg", 1800, 500, 900}, {"Vegetables", "kg", 250, 1000, 250}, {"Small cake", "each", 900, 1000, 900}} {
		// the meal hotel already has some of these under the same name
		id := h.one(t, `select coalesce((select id::text from ingredient where name = $1), '')`, l.name)
		if id == "" {
			id = ingredient(t, h.owner, h.w.A1, l.name, l.unit, 1000, l.cost)
		} else {
			h.one(t, `with i as (update ingredient set unit_cost = $2, unit = $3 where id = $1 returning 1) select count(*)::text from i`, id, l.cost, l.unit)
		}
		lines = append(lines, bought(id, l.quantity, l.quantity, l.amount, ""))
	}
	lines = append(lines, bought("item:flowers", 1000, 1000, 800, `,"name":"Flowers"`))

	cook := h.atNov30(t)
	got := decode[recorded](t, h.record(cook, "k1", "Hoa", lines...).Want(t, 201))
	if got.Total != 7200 || got.PaidOn != "2026-11-30" || got.Buyer != "Hoa" {
		t.Errorf("recorded %+v", got)
	}
	if sums := h.one(t, `select count(*) || ' ' || sum(expected) || ' ' || sum(paid) from purchase_line where purchase_id = $1`, got.ID); sums != "13 6900 7200" {
		t.Errorf("lines, expected and paid = %s", sums)
	}
	if line := h.one(t, `select name || ' ' || unit || ' ' || expected || ' ' || paid from purchase_line where purchase_id = $1 and position = 0`, got.ID); line != "Beef brisket kg 1100 1400" {
		t.Errorf("brisket line = %s", line)
	}
}

func TestUseThisPriceMovesPhoFrom210To240(t *testing.T) {
	h, cook := buyer(t)
	brisket := h.brisket(t)
	dishes := func() string { return cook.Do("GET", "/api/meals/dishes", &h.w.A1, "").Want(t, 200).Body }
	wantAll(t, dishes(), `"cost":210`)
	h.record(cook, "k1", "Hoa", bought(brisket, 1000, 1000, 1400, `,"usePrice":true`)).Want(t, 201)
	wantAll(t, dishes(), `"cost":240`)
	// what the approval step compares: the price before and the line's own price
	if line := h.one(t, `select price_used::text || ' ' || unit_cost_before from purchase_line`); line != "true 1100" {
		t.Errorf("line = %s", line)
	}
}

func TestAPastPurchaseKeepsItsCost(t *testing.T) {
	h, cook := buyer(t)
	brisket := h.brisket(t)
	h.record(cook, "k1", "Hoa", bought(brisket, 2000, 2000, 2200, "")).Want(t, 201)
	h.record(cook, "k2", "Minh", bought(brisket, 1000, 1000, 1400, `,"usePrice":true`)).Want(t, 201)
	if first := h.one(t, `select l.expected || ' ' || l.paid || ' ' || p.total from purchase_line l join purchase p on p.id = l.purchase_id where p.buyer = 'Hoa'`); first != "2200 2200 2200" {
		t.Errorf("first purchase = %s", first)
	}
}

func TestTheSameKeyTwiceRecordsOnePurchase(t *testing.T) {
	h, cook := buyer(t)
	brisket := h.brisket(t)
	first := h.record(cook, "k1", "Hoa", bought(brisket, 1000, 1000, 1400, "")).Want(t, 201).Body
	again := h.record(cook, "k1", "Hoa", bought(brisket, 1000, 1000, 1500, `,"usePrice":true`)).Want(t, 201).Body
	if again != first {
		t.Errorf("the repeat answered %s, not %s", again, first)
	}
	if rows := h.one(t, `select (select count(*) from purchase) || ' ' || (select count(*) from purchase_line) || ' ' || (select unit_cost from ingredient where id = $1)`, brisket); rows != "1 1 1100" {
		t.Errorf("purchases, lines and price = %s", rows)
	}
}

func TestANameOutsideTheListIsRefused(t *testing.T) {
	h, cook := buyer(t)
	brisket := h.brisket(t)
	line := bought(brisket, 1000, 1000, 1400, "")
	for _, name := range []string{"", "Linh", "hoa"} {
		h.record(cook, "k1", name, line).Want(t, 400, "kitchen names")
	}
	h.record(cook, "k1", "Minh", line).Want(t, 201)
	for _, bad := range [][]string{{}, {line, line}, {bought(brisket, 1000, 0, 1400, "")}, {bought(brisket, 1000, 1000, -1, "")},
		{`{"key":"` + brisket + `","quantity":1000}`}, {bought("item:", 1000, 1000, 5, "")}, {bought(h.w.A1.String(), 1000, 1000, 5, "")},
		{bought("item:candles", 1000, 1000, 5, `,"name":"Candles","usePrice":true`)}} {
		h.record(cook, "k2", "Hoa", bad...).Want(t, 400)
	}
	h.record(cook, "", "Hoa", line).Want(t, 400)
	h.w.Member(h.w.OrgA, &h.w.A1, "front_desk").Do("POST", "/api/meals/purchases", &h.w.A1, `{}`).Want(t, 403)
	if n := h.one(t, `select count(*)::text from purchase`); n != "1" {
		t.Errorf("%s purchases", n)
	}
}

func TestKitchenPurchaseResponsesHaveNoGuestDataAndHideCost(t *testing.T) {
	h := shopping(t)
	stay := h.book(t, h.included, "2026-11-30", "2026-12-02", 2, 0, "")
	h.one(t, `with g as (update guest set email = 'grace.wu.' || id || '@example.com' returning 1) select count(*)::text from g`)
	h.choose(stay, "2026-12-01", false, 1, 1, 0).Want(t, 201)
	cook := h.atNov30(t)
	brisket := h.brisket(t)

	wantAll(t, cook.Do("GET", "/api/meals/buy", &h.w.A1, "").Want(t, 200).Body, `"names":["Hoa","Minh"]`)
	body := h.record(cook, "k1", "Hoa", bought(brisket, 1000, 1000, 1400, "")).Want(t, 201).Body
	for _, secret := range []string{"grace", "901 234", "901234", "example.com", "price", "margin", "budget", "guest", "expected"} {
		if strings.Contains(strings.ToLower(body), secret) {
			t.Errorf("the purchase response has %q: %s", secret, body)
		}
	}

	h.w.Member(h.w.OrgA, nil, "owner").Do("PUT", "/api/meals/settings", &h.w.A1, `{"kitchenSeesCost":false}`).Want(t, 204)
	h.record(cook, "k2", "Hoa", bought(brisket, 1000, 1000, 1500, `,"usePrice":true`)).Want(t, 403)
	h.record(cook, "k2", "Hoa", bought(brisket, 1000, 1000, 1500, "")).Want(t, 201)
}

func TestAReceiptPhotoIsKeptWithThePurchase(t *testing.T) {
	h, cook := buyer(t)
	got := decode[recorded](t, h.record(cook, "k1", "Hoa", bought(h.brisket(t), 1000, 1000, 1400, "")).Want(t, 201))
	cook.Do("POST", "/api/meals/purchases/"+got.ID+"/photo", &h.w.A1, "\x89PNG\r\n\x1a\nreceipt").Want(t, 204)
	if kind := h.one(t, `select photo_type from purchase where id = $1`, got.ID); kind != "image/png" {
		t.Errorf("photo type = %s", kind)
	}
}

func purchaseOtherOrganizationSeesNothing(t *testing.T, table string) {
	h, cook := buyer(t)
	h.record(cook, "k1", "Hoa", bought(h.brisket(t), 1000, 1000, 1400, "")).Want(t, 201)
	if a, b := rowsSeen(t, h.w, h.w.OrgA, table), rowsSeen(t, h.w, h.w.OrgB, table); a != 1 || b != 0 {
		t.Errorf("%s: own organization sees %d, the other %d", table, a, b)
	}
}

func TestPurchaseOtherOrganizationSeesNothing(t *testing.T) {
	purchaseOtherOrganizationSeesNothing(t, "purchase")
}

func TestPurchaseLineOtherOrganizationSeesNothing(t *testing.T) {
	purchaseOtherOrganizationSeesNothing(t, "purchase_line")
}
