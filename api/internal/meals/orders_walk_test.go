package meals_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/invoices"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

// ninetyNightOrderHotel is booked from Nov 23 for 90 nights and the guest is in the house on Dec 5.
func ninetyNightOrderHotel(t *testing.T) *orderHotel {
	t.Helper()
	w := testkit.New(t, meals.Mount, rooms.Mount, booking.Mount, folio.MountWith(nil), invoices.MountWith(invoices.Manual{}))
	h := &orderHotel{w: w, owner: w.Member(w.OrgA, nil, "owner"), desk: w.Member(w.OrgA, &w.A1, "front_desk")}
	kind := decode[made](t, h.owner.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201)).ID
	h.owner.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"305","floor":3}`, kind)).Want(t, 201)
	plan := decode[made](t, h.owner.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, kind)).Want(t, 201)).ID
	h.owner.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-03-01","price":8000}`, plan)).Want(t, 200)
	h.stay = decode[made](t, h.desk.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(
		`{"guest":{"name":"Kenji Mori"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-23","to":"2027-02-21","adults":2,"children":0}]}`, kind, plan)).Want(t, 201)).ID
	h.eggs, h.pho = dishAt(t, h.owner, w.A1, "Eggs and bread", 94), dishAt(t, h.owner, w.A1, "Pho bo", 210)
	h.brekky = h.add(t, fmt.Sprintf(`{"name":"Hotel breakfast","category":"breakfast","priceModel":"order","price":800,"active":true,"mealSlot":"breakfast","parts":[`+
		`{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100},`+
		`{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"priceShare":100}]}`, h.eggs, h.pho))
	return h
}

// TestFrontDeskOddMealOrdersOnA90NightStayNeverCrash sends the orders a desk really tries on a 90-night stay and fails on any 5xx.
func TestFrontDeskOddMealOrdersOnA90NightStayNeverCrash(t *testing.T) {
	h := ninetyNightOrderHotel(t)
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/check-in", &h.w.A1, "")
	h.w.Advance(12 * 24 * time.Hour) // Dec 5, 12:00
	lunch := h.add(t, onePart("Lunch set", h.eggs, ""))
	dinner := h.add(t, anniversary(dishAt(t, h.owner, h.w.A1, "Grilled sea bass", 446)))
	slot := func(id, s string, portions int, dates ...string) string {
		return fmt.Sprintf(`{"packageId":%q,"slot":%q,"dates":["%s"],"portions":%d,"dishes":[{"dishId":%q,"portions":%d}]}`, id, s, strings.Join(dates, `","`), portions, h.eggs, portions)
	}
	cases := map[string]string{
		"breakfast Dec 5, Jan 18": h.body("", "2026-12-05", "2027-01-18"),
		"breakfast last night":    h.body("", "2027-02-20"),
		"breakfast past date":     h.body("", "2026-11-30"),
		"breakfast today":         h.body("", "2026-12-05"),
		"same date twice":         h.body("", "2026-12-06", "2026-12-06"),
		"31 dates": h.body("", func() []string {
			d := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
			var o []string
			for i := 0; i < 31; i++ {
				o = append(o, d.AddDate(0, 0, i).Format("2006-01-02"))
			}
			return o
		}()...),
		"lunch today late":          slot(lunch, "lunch", 1, "2026-12-05"),
		"lunch with reason":         strings.Replace(slot(lunch, "lunch", 1, "2026-12-05"), `"portions":1,"dishes"`, `"lateReason":"guest asked","portions":1,"dishes"`, 1),
		"zero portion dish":         fmt.Sprintf(`{"packageId":%q,"slot":"breakfast","dates":["2026-12-08"],"portions":1,"dishes":[{"dishId":%q,"portions":0}]}`, h.brekky, h.eggs),
		"many portions":             strings.Replace(h.body("", "2026-12-09"), `"portions":1,`, `"portions":100,`, 1),
		"included package":          fmt.Sprintf(`{"packageId":%q,"slot":"dinner","dates":["2026-12-10"],"portions":2}`, dinner),
		"included package included": fmt.Sprintf(`{"packageId":%q,"slot":"dinner","dates":["2026-12-10"],"portions":2,"included":true}`, dinner),
		"unknown package":           fmt.Sprintf(`{"packageId":"00000000-0000-0000-0000-000000000000","slot":"dinner","dates":["2026-12-10"],"portions":2}`),
		"bad package id":            `{"packageId":"x","slot":"dinner","dates":["2026-12-10"],"portions":2}`,
		"no dishes field":           fmt.Sprintf(`{"packageId":%q,"slot":"breakfast","dates":["2026-12-11"],"portions":1}`, h.brekky),
		"empty body":                `{}`,
		"bad date":                  h.body("", "not-a-date"),
	}
	for name, body := range cases {
		r := h.desk.Do("POST", h.url(), &h.w.A1, body)
		t.Logf("%-28s %d %.140s", name, r.Status, r.Body)
		if r.Status >= 500 {
			t.Errorf("%s: status %d, body %s", name, r.Status, r.Body)
		}
	}
}

// TestOwnerAddsMealsToAnInHouseStayThenEveryReadAndACancelStillAnswers is the owner's click: add meals to a long stay, then every read the panel makes.
func TestOwnerAddsMealsToAnInHouseStayThenEveryReadAndACancelStillAnswers(t *testing.T) {
	h := ninetyNightOrderHotel(t)
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/check-in", &h.w.A1, "")
	h.w.Advance(12 * 24 * time.Hour)
	reads := []string{"", "/charge", "/../diet", "/../folio"}
	step := func(name, method, path, body string) {
		r := h.owner.Do(method, path, &h.w.A1, body)
		t.Logf("%-30s %d %.150s", name, r.Status, r.Body)
		if r.Status >= 500 {
			t.Errorf("%s: status %d, body %s", name, r.Status, r.Body)
		}
	}
	for _, d := range []string{"2026-12-05", "2027-01-18"} {
		step("owner order "+d, "POST", h.url(), h.body("", d))
	}
	for _, r := range reads {
		step("GET "+r, "GET", "/api/reservations/"+h.stay+"/meals"+r, "")
	}
	step("diet allergens", "PUT", "/api/reservations/"+h.stay+"/diet", `{"people":[{"person":1,"status":"allergens","allergens":["peanut"]}]}`)
	step("diet none", "PUT", "/api/reservations/"+h.stay+"/diet", `{"people":[{"person":2,"status":"none"}]}`)
	step("GET after diet", "GET", h.url(), "")
	step("order after diet", "POST", h.url(), h.body("", "2026-12-20"))
	step("GET after order", "GET", h.url(), "")
	step("cancel stay", "POST", "/api/reservations/"+h.stay+"/cancel", `{}`)
	step("order on cancelled", "POST", h.url(), h.body("", "2026-12-21"))
	step("GET on cancelled", "GET", h.url(), "")
}

// TestEveryShapeOfPackageCanBeOrderedOnALongStay orders every shape of package a hotel sells on a 90-night stay.
func TestEveryShapeOfPackageCanBeOrderedOnALongStay(t *testing.T) {
	h := ninetyNightOrderHotel(t)
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/check-in", &h.w.A1, "")
	h.w.Advance(12 * 24 * time.Hour)
	sea := dishAt(t, h.owner, h.w.A1, "Grilled sea bass", 446)
	pkgs := map[string]string{
		"per stay":       fmt.Sprintf(`{"name":"Stay pass","category":"dining","priceModel":"stay","price":5000,"active":true,"mealSlot":"dinner","parts":[{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100}]}`, sea),
		"no parts":       `{"name":"Tea","category":"dining","priceModel":"order","price":300,"active":true,"mealSlot":"dinner","parts":[]}`,
		"no price":       fmt.Sprintf(`{"name":"Free","category":"dining","priceModel":"order","price":0,"active":true,"mealSlot":"dinner","parts":[{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100}]}`, sea),
		"no slot":        fmt.Sprintf(`{"name":"Any","category":"dining","priceModel":"order","price":900,"active":true,"parts":[{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100}]}`, sea),
		"inactive":       fmt.Sprintf(`{"name":"Old","category":"dining","priceModel":"order","price":900,"active":false,"mealSlot":"dinner","parts":[{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100}]}`, sea),
		"daily limit":    fmt.Sprintf(`{"name":"Limited","category":"dining","priceModel":"order","price":900,"active":true,"mealSlot":"dinner","dailyLimit":1,"parts":[{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100}]}`, sea),
		"needs approval": fmt.Sprintf(`{"name":"Gala","category":"dining","priceModel":"order","price":900,"active":true,"mealSlot":"dinner","needsApproval":true,"parts":[{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100}]}`, sea),
	}
	for name, body := range pkgs {
		r := h.owner.Do("POST", "/api/meals/packages", &h.w.A1, body)
		t.Logf("create %-16s %d %.120s", name, r.Status, r.Body)
		if r.Status >= 500 {
			t.Errorf("create %s: %d %s", name, r.Status, r.Body)
		}
		if r.Status != 201 {
			continue
		}
		id := decode[made](t, r).ID
		for _, who := range []*testkit.Person{h.owner, h.desk} {
			for _, dates := range [][]string{{"2026-12-20"}, {"2027-02-20"}, {"2026-12-20", "2026-12-21", "2026-12-22"}} {
				o := fmt.Sprintf(`{"packageId":%q,"slot":"dinner","dates":["%s"],"portions":2,"dishes":[{"dishId":%q,"portions":2}]}`, id, strings.Join(dates, `","`), sea)
				for _, u := range []string{h.url(), h.url() + "/charge"} {
					r := who.Do("POST", u, &h.w.A1, o)
					t.Logf("  %-14s %-6s %d dates %-60s %.100s", name, who.Name[:3], r.Status, u[len(u)-7:], r.Body)
					if r.Status >= 500 {
						t.Errorf("order %s: %d %s", name, r.Status, r.Body)
					}
				}
			}
		}
		for _, p := range []string{"", "/charge"} {
			if r := h.owner.Do("GET", h.url()+p, &h.w.A1, ""); r.Status >= 500 {
				t.Errorf("GET after %s%s: %d %s", name, p, r.Status, r.Body)
			}
		}
	}
}

// TestMealScreensAnswerAfterEachStepOfALongStayFromOrderToCheckOut orders on a long stay, then cancels, pays, moves on and checks out, reading each meal screen after every step.
func TestMealScreensAnswerAfterEachStepOfALongStayFromOrderToCheckOut(t *testing.T) {
	h := ninetyNightOrderHotel(t)
	reads := []string{"/api/meals/orders", "/api/meals/orders?from=2026-12-01&to=2026-12-31", "/api/meals/orders?from=2026-12-01&to=2027-02-21",
		"/api/meals/orders?from=bad", "/api/meals/kitchen", "/api/meals/kitchen?from=2026-12-05&to=2026-12-06", "/api/meals/kitchen?date=2026-12-05&slot=dinner",
		"/api/meals/today", "/api/meals/approvals", "/api/meals/reports", "/api/meals/food-report", "/api/meals/history", "/api/meals/buy", "/api/meals/budget",
		"/api/meals/setups", "/api/meals/settings", "/api/meals/offers", "/api/meals/packages", "/api/meals/plan-packages", "/api/meals/dishes",
		"/api/reservations/" + h.stay + "/meals", "/api/reservations/" + h.stay + "/folio"}
	sweep := func(step string) {
		for _, who := range []*testkit.Person{h.owner, h.desk} {
			for _, u := range reads {
				if r := who.Do("GET", u, &h.w.A1, ""); r.Status >= 500 {
					t.Errorf("after %s, %s reads %s: %d %s", step, who.Name, u, r.Status, r.Body)
				}
			}
		}
	}
	post := func(who *testkit.Person, name, path, body string) {
		if r := who.Do("POST", path, &h.w.A1, body); r.Status >= 500 {
			t.Errorf("%s: %d %s", name, r.Status, r.Body)
		}
	}
	sweep("booking")
	post(h.desk, "check in", "/api/reservations/"+h.stay+"/check-in", "")
	h.w.Advance(12 * 24 * time.Hour)
	ids := decode[struct{ IDs []string }](t, h.owner.Do("POST", h.url(), &h.w.A1, h.body("", "2027-01-18", "2027-02-20", "2026-12-24")).Want(t, 201)).IDs
	sweep("owner orders")
	post(h.desk, "desk waiting order", h.url(), strings.Replace(h.body("", "2026-12-30"), `"portions":1,`, `"portions":60,`, 1))
	sweep("large order")
	post(h.desk, "cancel a meal", "/api/meals/orders/"+ids[0]+"/cancel", `{"reason":"guest left early"}`)
	post(h.desk, "cancel same meal twice", "/api/meals/orders/"+ids[0]+"/cancel", `{}`)
	h.desk.Do("PUT", "/api/meals/orders/"+ids[1]+"/dish", &h.w.A1, fmt.Sprintf(`{"dishId":%q}`, h.pho))
	post(h.desk, "review charge", h.url()+"/charge", fmt.Sprintf(`{"orderIds":[%q],"reverse":true,"reason":"kept"}`, ids[0]))
	sweep("cancelled meal")
	f := decode[struct {
		FolioID string
		Balance int64
	}](t, h.owner.Do("GET", "/api/reservations/"+h.stay+"/folio", &h.w.A1, "").Want(t, 200))
	post(h.desk, "take payment", "/api/folios/"+f.FolioID+"/payments", fmt.Sprintf(`{"method":"cash","amount":%d}`, f.Balance))
	sweep("paid")
	post(h.desk, "order after paid", h.url(), h.body("", "2026-12-28"))
	post(h.desk, "check out", "/api/reservations/"+h.stay+"/check-out", "")
	sweep("checked out")
	post(h.desk, "order after check-out", h.url(), h.body("", "2027-01-05"))
	sweep("order after check-out")
}

// TestIncludedBreakfastPicksAllAlongA90NightStayNeverCrash picks included breakfasts all along a 90-night stay and reads every place the picks show.
func TestIncludedBreakfastPicksAllAlongA90NightStayNeverCrash(t *testing.T) {
	h := newMealHotel(t)
	h.owner.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2027-01-01","to":"2027-03-01","price":9000}`, h.included)).Want(t, 200)
	stay := h.book(t, h.included, "2026-11-23", "2027-02-21", 2, 1, "")
	h.desk.Do("POST", "/api/reservations/"+stay+"/check-in", &h.w.A1, "")
	h.w.Advance(12 * 24 * time.Hour)
	for _, d := range []string{"2026-12-05", "2026-12-06", "2027-01-18", "2027-02-20", "2027-02-21", "2026-12-06"} {
		for _, inc := range []bool{true, false} {
			for _, n := range [][3]int{{0, 3, 0}, {1, 1, 1}, {0, 0, 0}, {3, 0, 0}, {0, 100, 0}} {
				if r := h.choose(stay, d, inc, n[0], n[1], n[2]); r.Status >= 500 {
					t.Errorf("included=%v %s %v: %d %s", inc, d, n, r.Status, r.Body)
				}
			}
		}
	}
	for _, u := range []string{"/api/reservations/" + stay + "/meals", "/api/meals/orders", "/api/meals/kitchen", "/api/meals/today", "/api/meals/kitchen?from=2026-12-01&to=2026-12-30"} {
		if r := h.desk.Do("GET", u, &h.w.A1, ""); r.Status >= 500 {
			t.Errorf("GET %s: %d %s", u, r.Status, r.Body)
		}
	}
}

// TestMealsOnStaysBoughtThroughASalesChannelWithCommissionNeverCrash orders meals on stays bought through a channel with a commission and its own package price.
func TestMealsOnStaysBoughtThroughASalesChannelWithCommissionNeverCrash(t *testing.T) {
	h := ninetyNightOrderHotel(t)
	for _, c := range []struct {
		source, kind string
		bp           int
		price        string
		sold         bool
	}{
		{"website", "direct", 0, "null", true}, {"Booking.com", "booking_site", 1500, "null", true}, {"Booking.com", "booking_site", 1500, "5000", true},
		{"agoda", "booking_site", 10000, "null", false}, {"tour", "tour_agency", 0, "100", true}, {"ghost", "other", 0, "null", true},
	} {
		testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
			_, err := tx.Exec(testkit.Ctx, `update reservation set source_channel = $1 where id = $2`, c.source, h.stay)
			if err == nil {
				_, err = tx.Exec(testkit.Ctx, `insert into sales_channel (id, organization_id, property_id, name, kind, commission_bp)
					select gen_random_uuid(), $1, $2, $3, $4, $5 where not exists (select 1 from sales_channel where lower(name) = lower($3) and property_id = $2)`, h.w.OrgA, h.w.A1, c.source, c.kind, c.bp)
			}
			if err == nil {
				_, err = tx.Exec(testkit.Ctx, `insert into extra_channel_price (extra_id, sales_channel_id, organization_id, property_id, price, sold)
					select e.id, s.id, $1, $2, `+c.price+`, $4 from extra e, sales_channel s where e.property_id = $2 and lower(s.name) = lower($3) on conflict do nothing`, h.w.OrgA, h.w.A1, c.source, c.sold)
			}
			return err
		}))
		for _, who := range []*testkit.Person{h.owner, h.desk} {
			for _, d := range []string{"2026-12-20", "2027-02-20"} {
				if r := who.Do("POST", h.url(), &h.w.A1, h.body("", d)); r.Status >= 500 {
					t.Errorf("%s stay, %s orders %s: %d %s", c.source, who.Name, d, r.Status, r.Body)
				}
			}
		}
		for _, u := range []string{h.url(), h.url() + "/../folio", "/api/meals/orders"} {
			if r := h.desk.Do("GET", strings.Replace(u, "/../folio", "", 1), &h.w.A1, ""); r.Status >= 500 {
				t.Errorf("%s stay, GET %s: %d %s", c.source, u, r.Status, r.Body)
			}
		}
	}
}
