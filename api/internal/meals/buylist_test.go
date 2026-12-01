package meals_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/testkit"
)

type buyList struct {
	From, To       string
	UntilMarketDay bool
	Lines          []buyLine
	Total          *int64
	Portions       int
	Covered        int
	NeedsRecipe    []string
}

type buyLine struct {
	Key, Name, Grade, Unit string
	Food                   bool
	Need, OnShelf, Buy     int64
	Cost                   *int64
}

func buy(t *testing.T, p *testkit.Person, h *mealHotel, query string) (buyList, string) {
	t.Helper()
	body := p.Do("GET", "/api/meals/buy?"+query, &h.w.A1, "").Want(t, 200).Body
	var out buyList
	testkit.Must(t, json.Unmarshal([]byte(body), &out))
	return out, body
}

// wantLines compares "name need buy cost" of each line.
func wantLines(t *testing.T, l buyList, want ...string) {
	t.Helper()
	var got []string
	for _, n := range l.Lines {
		cost := "-"
		if n.Cost != nil {
			cost = fmt.Sprint(*n.Cost)
		}
		got = append(got, fmt.Sprintf("%s %d %d %s", n.Name, n.Need, n.Buy, cost))
	}
	if !slices.Equal(got, want) {
		t.Errorf("buy list:\n got %q\nwant %q", got, want)
	}
}

// atNov30 moves the clock to Monday Nov 30 11:00 hotel time and signs a cook in.
func (h *mealHotel) atNov30(t *testing.T) *testkit.Person {
	t.Helper()
	zone, err := time.LoadLocation(h.one(t, `select time_zone from property where id = $1`, h.w.A1.String()))
	testkit.Must(t, err)
	h.w.Now = time.Date(2026, 11, 30, 11, 0, 0, 0, zone)
	return h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
}

// factsHotel books the sample week of facts.md. It returns the ids of the ingredients and of the lunch set.
func factsHotel(t *testing.T) (h *mealHotel, stock map[string]string, lunch string) {
	t.Helper()
	h = newMealHotel(t)
	h.owner.Do("PUT", "/api/meals/budget", &h.w.A1, `{"rules":[{"kind":"large_order","approver":"manager"}]}`).Want(t, 204) // the week orders more than 20 portions for 1 stay
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"marketDays":[1,4]}`).Want(t, 204)
	stock = map[string]string{}
	add := func(name, unit string, pack, cost int) {
		stock[name] = ingredient(t, h.owner, h.w.A1, name, unit, pack, cost)
	}
	for _, i := range []struct {
		name       string
		pack, cost int
	}{{"Beef brisket", 1000, 1100}, {"Rice noodles", 1000, 200}, {"Beef bones", 1000, 400}, {"Herbs", 500, 600}, {"Butter", 250, 1200},
		{"Yoghurt", 1000, 400}, {"Seasonal fruit", 1000, 350}, {"Peanut granola", 500, 800}, {"Sea bass fillet", 500, 1800},
		{"Vegetables", 1000, 250}, {"Chicken thigh", 1000, 500}, {"Jasmine rice", 5000, 160}} {
		add(i.name, "kg", i.pack, i.cost)
	}
	add("Eggs", "each", 30000, 15)
	add("Bread roll", "each", 10000, 40)
	add("Small cake", "each", 1000, 900)
	recipe := func(parts ...any) string {
		var lines []string
		for i := 0; i < len(parts); i += 2 {
			lines = append(lines, fmt.Sprintf(`{"ingredientId":%q,"quantity":%d}`, stock[parts[i].(string)], parts[i+1]))
		}
		return `"lines":[` + strings.Join(lines, ",") + `]`
	}
	h.recipe(t, h.pho, recipe("Beef brisket", 100, "Rice noodles", 150, "Beef bones", 100, "Herbs", 50))
	h.recipe(t, h.eggs, recipe("Eggs", 2000, "Bread roll", 1000, "Butter", 20))
	h.recipe(t, h.fruit, recipe("Yoghurt", 150, "Seasonal fruit", 200, "Peanut granola", 40))
	dish := func(name, lines string) string {
		return decode[made](t, h.owner.Do("POST", "/api/meals/dishes", &h.w.A1, fmt.Sprintf(`{"name":%q,%s}`, name, lines)).Want(t, 201)).ID
	}
	bass := dish("Grilled sea bass", recipe("Sea bass fillet", 200, "Vegetables", 200, "Butter", 30))
	rice := dish("Chicken rice", recipe("Chicken thigh", 200, "Jasmine rice", 100, "Vegetables", 100))
	lunch = h.add(t, fmt.Sprintf(`{"name":"Lunch set","category":"lunch","priceModel":"order","price":1200,"active":true,"mealSlot":"lunch","parts":[{"dishId":%q,"quantity":1,"day":"chosen","priceShare":100}]}`, rice))
	night := decode[made](t, h.owner.Do("POST", "/api/meals/offers", &h.w.A1, fmt.Sprintf(
		`{"name":"Anniversary night","ratePlanIds":[%q],"addedPrice":6500,"priceModel":"stay","minNights":1,"onSale":true,"items":[{"packageId":%q,"day":"arrival","time":"19:00"}]}`,
		h.flexible, h.add(t, anniversary(bass)))).Want(t, 201)).ID
	h.desk.Do("POST", "/api/reservations", &h.w.A1, h.room(h.flexible, "2026-11-30", "2026-12-01", 2, 0, fmt.Sprintf(`,"offerId":%q`, night))).Want(t, 201)

	stay := h.book(t, h.flexible, "2026-11-30", "2026-12-04", 2, 0, "")
	h.choose(stay, "2026-11-30", false, 1, 1, 1).Want(t, 201) // breakfast is over before the list is made
	h.choose(stay, "2026-12-01", false, 5, 7, 2).Want(t, 201)
	h.choose(stay, "2026-12-02", false, 6, 7, 2).Want(t, 201)
	h.choose(stay, "2026-12-03", false, 5, 6, 2).Want(t, 201)
	h.desk.Do("POST", "/api/reservations/"+stay+"/meals", &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"lunch","dates":["2026-12-02"],"portions":6}`, lunch)).Want(t, 201)
	return h, stock, lunch
}

func TestBuyListForNov30MatchesFacts(t *testing.T) {
	h, stock, _ := factsHotel(t)
	got, _ := buy(t, h.atNov30(t), h, "shelf="+stock["Eggs"]+":10000&shelf="+stock["Jasmine rice"]+":5000")
	if got.From != "2026-11-30" || got.To != "2026-12-03" || !got.UntilMarketDay {
		t.Errorf("range: %s to %s, %v", got.From, got.To, got.UntilMarketDay)
	}
	wantLines(t, got,
		"Beef bones 2000 2000 800", "Beef brisket 2000 2000 2200", "Bread roll 16000 20000 800", "Butter 380 500 600",
		"Chicken thigh 1200 2000 1000", "Eggs 32000 30000 450", "Herbs 1000 1000 600", "Jasmine rice 600 0 0",
		"Peanut granola 240 500 400", "Rice noodles 3000 3000 600", "Sea bass fillet 400 500 900", "Seasonal fruit 1200 2000 700",
		"Small cake 1000 1000 900", "Vegetables 1000 1000 250", "Yoghurt 900 1000 400", "Flowers 1000 1000 800")
	if got.Total == nil || *got.Total != 11400 || got.Covered != 50 || got.Portions != 50 || len(got.NeedsRecipe) != 0 {
		t.Errorf("total %v, covers %d of %d, needs %v", got.Total, got.Covered, got.Portions, got.NeedsRecipe)
	}
	if len(got.Lines) == 16 && (!got.Lines[12].Food || got.Lines[12].Grade != "A" || got.Lines[15].Food) {
		t.Errorf("cake %+v, flowers %+v", got.Lines[12], got.Lines[15])
	}
}

func TestShelfStockLowersThePacks(t *testing.T) {
	h := newMealHotel(t)
	eggs := ingredient(t, h.owner, h.w.A1, "Eggs", "each", 30000, 15)
	h.recipe(t, h.eggs, fmt.Sprintf(`"lines":[{"ingredientId":%q,"quantity":2000}]`, eggs))
	for _, adults := range []int{3, 3, 3, 3, 3, 1} {
		h.book(t, h.included, "2026-11-30", "2026-12-01", adults, 0, "")
	}
	cook := h.atNov30(t)
	day := "from=2026-12-01&to=2026-12-01"
	all, _ := buy(t, cook, h, day)
	wantLines(t, all, "Eggs 32000 60000 900")
	some, _ := buy(t, cook, h, day+"&shelf="+eggs+":10000")
	wantLines(t, some, "Eggs 32000 30000 450")
	plenty, _ := buy(t, cook, h, day+"&shelf="+eggs+":40000")
	wantLines(t, plenty, "Eggs 32000 0 0")
	for _, bad := range []string{day + "&shelf=" + eggs, day + "&shelf=" + eggs + ":-1", "from=2026-12-02&to=2026-12-01", "from=2026-12-01&to=2027-03-01"} {
		cook.Do("GET", "/api/meals/buy?"+bad, &h.w.A1, "").Want(t, 400)
	}
}

func TestUnchosenPortionsUseTheDefaultDish(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-11-30", "2026-12-01", 2, 0, "")
	chose := h.book(t, h.included, "2026-11-30", "2026-12-01", 2, 0, "")
	h.choose(chose, "2026-12-01", true, 1, 1, 0).Want(t, 201)
	got, _ := buy(t, h.atNov30(t), h, "from=2026-12-01&to=2026-12-01")
	// Eggs is the default: 3 portions at 0.94, and 1 chosen Pho bo at 2.10
	wantLines(t, got, "Eggs and bread base 3000 3000 282", "Pho bo base 1000 1000 210")
}

func TestStaffOrderedItemsAreBoughtAndCancelledStaysAreNot(t *testing.T) {
	h := newMealHotel(t)
	cake := h.add(t, `{"name":"Birthday cake","category":"birthday","priceModel":"order","price":2000,"active":true,"mealSlot":"dinner","parts":[{"name":"Candle cake","cost":900,"quantity":1,"day":"chosen","priceShare":100}]}`)
	stay := h.book(t, h.included, "2026-11-30", "2026-12-02", 2, 0, "")
	h.desk.Do("POST", "/api/reservations/"+stay+"/meals", &h.w.A1, fmt.Sprintf(
		`{"packageId":%q,"slot":"dinner","dates":["2026-12-01"],"portions":2}`, cake)).Want(t, 201)
	cook := h.atNov30(t)
	got, _ := buy(t, cook, h, "from=2026-12-01&to=2026-12-01")
	wantLines(t, got, "Eggs and bread base 2000 2000 188", "Candle cake 2000 2000 1800")
	h.one(t, `with c as (update reservation set status = 'cancelled' where id = $1 returning 1) select count(*)::text from c`, stay)
	gone, _ := buy(t, cook, h, "from=2026-12-01&to=2026-12-01")
	wantLines(t, gone)
}

func TestKitchenBuyListHasNoBudgetOrPrice(t *testing.T) {
	h := newMealHotel(t)
	stay := h.book(t, h.included, "2026-11-30", "2026-12-02", 2, 0, "")
	h.one(t, `with g as (update guest set email = 'grace.wu.' || id || '@example.com' returning 1) select count(*)::text from g`)
	h.choose(stay, "2026-12-01", false, 1, 1, 0).Want(t, 201)
	cook := h.atNov30(t)
	_, body := buy(t, cook, h, "from=2026-12-01&to=2026-12-01")
	wantAll(t, body, `"cost":`, `"costShown":true`)
	for _, secret := range []string{"grace", "wu", "901 234", "901234", "example.com", "price", "margin", "budget", "amount", "guest"} {
		if strings.Contains(strings.ToLower(body), secret) {
			t.Errorf("the kitchen buy list has %q: %s", secret, body)
		}
	}
	h.w.Member(h.w.OrgA, nil, "owner").Do("PUT", "/api/meals/settings", &h.w.A1, `{"kitchenSeesCost":false}`).Want(t, 204)
	_, hidden := buy(t, cook, h, "from=2026-12-01&to=2026-12-01")
	for _, money := range []string{`"cost":`, `"unitCost"`, `"total"`} {
		if strings.Contains(hidden, money) {
			t.Errorf("cost is switched off but the list has %s: %s", money, hidden)
		}
	}
	h.w.Member(h.w.OrgA, &h.w.A1, "front_desk").Do("GET", "/api/meals/buy", &h.w.A1, "").Want(t, 403)
}

func TestBuyListAsksForRecipesOnDishesWithNone(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-11-30", "2026-12-02", 2, 0, "")
	h.recipe(t, h.eggs, `"lines":[]`)
	got, _ := buy(t, h.atNov30(t), h, "from=2026-12-01&to=2026-12-02")
	if !slices.Equal(got.NeedsRecipe, []string{"Eggs and bread"}) || got.Covered != 0 || got.Portions != 4 || len(got.Lines) != 0 {
		t.Errorf("needs %v, covers %d of %d, lines %v", got.NeedsRecipe, got.Covered, got.Portions, got.Lines)
	}
}
