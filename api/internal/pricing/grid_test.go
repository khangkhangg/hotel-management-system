package pricing_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/pricing"
	"hotelpms/api/internal/testkit"
)

func TestASuggestionSaysWhenALimitHeldItAndHowManyRoomsAreSold(t *testing.T) {
	ceil, floor := int64(10800), int64(9800)
	if s, ok := pricing.Suggest(pricing.Input{Current: 10000, Occupancy: 0.9, DaysAhead: 30, Ceiling: &ceil}); !ok || s.Held != "max" {
		t.Fatalf("%+v %v", s, ok)
	}
	if s, ok := pricing.Suggest(pricing.Input{Current: 10000, Occupancy: 0.1, DaysAhead: 10, Floor: &floor}); !ok || s.Held != "min" {
		t.Fatalf("%+v %v", s, ok)
	}
	if s, ok := pricing.Suggest(pricing.Input{Current: 10000, Occupancy: 0.9, DaysAhead: 30}); !ok || s.Held != "" {
		t.Fatalf("%+v %v", s, ok)
	}
	h := newHotel(t)
	h.book(t, 4, "2026-12-10", "2026-12-11")
	h.mgr.Do("PUT", "/api/price-limits", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"floor":9000,"ceiling":10800}`, h.rt)).Want(t, 204)
	found := false
	for _, s := range h.suggestions(t) {
		if s.Date == "2026-12-10" {
			found = true
			if s.Held != "max" || s.Sold != 4 || s.Ceiling == nil || *s.Ceiling != 10800 || s.Floor == nil || *s.Floor != 9000 {
				t.Fatalf("%+v", s)
			}
		}
	}
	if !found {
		t.Fatal("no suggestion for the full night")
	}
}

func TestThePriceGridShowsEachRatePlanAndDayWithTheRoomsSold(t *testing.T) {
	h := newHotel(t)
	h.book(t, 3, "2026-12-10", "2026-12-11")
	h.mgr.Do("PUT", "/api/price-limits", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"floor":9000,"ceiling":18000}`, h.rt)).Want(t, 204)
	h.keeper.Do("GET", "/api/price-grid?from=2026-12-09&to=2026-12-12", &h.w.A1, "").Want(t, 403)
	h.mgr.Do("GET", "/api/price-grid?from=2026-12-12&to=2026-12-09", &h.w.A1, "").Want(t, 400)
	var grid []struct {
		RatePlanID string
		RoomType   string
		Floor      *int64
		Ceiling    *int64
		Days       []struct {
			Date        string
			Price       *int64
			Sold, Total int
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/price-grid?from=2026-12-09&to=2026-12-12", &h.w.A1, "").Want(t, 200).Body), &grid))
	if len(grid) != 1 || grid[0].RoomType != "Deluxe" || len(grid[0].Days) != 3 || grid[0].Ceiling == nil || *grid[0].Ceiling != 18000 {
		t.Fatalf("%+v", grid)
	}
	if d := grid[0].Days[1]; d.Date != "2026-12-10" || d.Sold != 3 || d.Total != 4 || d.Price == nil || *d.Price != 10000 {
		t.Fatalf("%+v", d)
	}
	if d := grid[0].Days[0]; d.Sold != 0 {
		t.Fatalf("%+v", d)
	}
}

func TestEditingTheGridSetsOnlyThePriceAndTheLimitsHold(t *testing.T) {
	h := newHotel(t)
	h.mgr.Do("PUT", "/api/price-limits", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"floor":9000,"ceiling":18000}`, h.rt)).Want(t, 204)
	h.mgr.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-11","price":10000,"minNights":2,"closed":true}`, h.rp)).Want(t, 200)
	edit := func(who *testkit.Person, plan, date string, price int) testkit.Reply {
		return who.Do("PUT", "/api/price-grid", &h.w.A1, fmt.Sprintf(`{"changes":[{"ratePlanId":%q,"date":%q,"price":%d}]}`, plan, date, price))
	}
	edit(h.mgr, h.rp, "2026-12-10", 14000).Want(t, 204)
	edit(h.mgr, h.rp, "2028-01-01", 12000).Want(t, 204) // a night with no rate yet is created
	h.mgr.Do("GET", "/api/rates?ratePlanId="+h.rp+"&from=2026-12-10&to=2026-12-11", &h.w.A1, "").Want(t, 200, `"price":14000`, `"minNights":2`, `"closed":true`)
	h.mgr.Do("GET", "/api/rates?ratePlanId="+h.rp+"&from=2028-01-01&to=2028-01-02", &h.w.A1, "").Want(t, 200, `"price":12000`)
	edit(h.mgr, h.rp, "2026-12-10", 18001).Want(t, 400)
	edit(h.mgr, h.rp, "2026-12-10", 8999).Want(t, 400)
	edit(h.mgr, h.rp, "2026-12-10", 0).Want(t, 400)
	edit(h.mgr, uuid.NewString(), "2026-12-10", 12000).Want(t, 404)
	edit(h.desk, h.rp, "2026-12-10", 12000).Want(t, 403)
	h.mgr.Do("PUT", "/api/price-grid", &h.w.A1, `{"changes":[]}`).Want(t, 400)
}

func TestSecondPriceSaveIsRefusedAndNamesTheFirstEditor(t *testing.T) {
	h := newHotel(t)
	owner := h.w.Member(h.w.OrgA, nil, "owner")
	save := func(who *testkit.Person, price, seen int) testkit.Reply {
		return who.Do("PUT", "/api/price-grid", &h.w.A1, fmt.Sprintf(
			`{"changes":[{"ratePlanId":%q,"date":"2026-12-10","price":%d,"expected":{"price":%d,"closed":false,"minStay":1}}]}`, h.rp, price, seen))
	}
	save(h.mgr, 14000, 10000).Want(t, 204)
	save(owner, 12000, 10000).Want(t, 409, "changed", h.mgr.Name)
	h.mgr.Do("GET", "/api/rates?ratePlanId="+h.rp+"&from=2026-12-10&to=2026-12-11", &h.w.A1, "").Want(t, 200, `"price":14000`)
	save(owner, 12000, 14000).Want(t, 204)
	// a price set for a whole range also names who set it
	owner.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-12-01","to":"2026-12-20","price":11000}`, h.rp)).Want(t, 200)
	save(h.mgr, 13000, 12000).Want(t, 409, "changed", owner.Name)
}

func TestEditingTheGridCanCloseAndReopenANightAndKeepsItsPrice(t *testing.T) {
	h := newHotel(t)
	h.mgr.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-11","price":10000,"minNights":2}`, h.rp)).Want(t, 200)
	put := func(closed string) testkit.Reply {
		return h.mgr.Do("PUT", "/api/price-grid", &h.w.A1, fmt.Sprintf(`{"changes":[{"ratePlanId":%q,"date":"2026-12-10","price":12000,"closed":%s}]}`, h.rp, closed))
	}
	get := func() string {
		return h.mgr.Do("GET", "/api/rates?ratePlanId="+h.rp+"&from=2026-12-10&to=2026-12-11", &h.w.A1, "").Want(t, 200).Body
	}
	put("true").Want(t, 204)
	if b := get(); !strings.Contains(b, `"price":12000`) || !strings.Contains(b, `"closed":true`) || !strings.Contains(b, `"minNights":2`) {
		t.Fatal(b)
	}
	put("false").Want(t, 204)
	if b := get(); !strings.Contains(b, `"closed":false`) {
		t.Fatal(b)
	}
}

func TestEditingTheGridSetsMinimumStayForOneNightAndARange(t *testing.T) {
	h := newHotel(t)
	h.mgr.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-13","price":10000,"minNights":1}`, h.rp)).Want(t, 200)
	put := func(body string) testkit.Reply {
		return h.mgr.Do("PUT", "/api/price-grid", &h.w.A1, body)
	}
	one := fmt.Sprintf(`{"changes":[{"ratePlanId":%q,"date":"2026-12-10","price":10000,"minStay":2}]}`, h.rp)
	put(one).Want(t, 204)
	rng := fmt.Sprintf(`{"changes":[{"ratePlanId":%q,"date":"2026-12-11","price":10000,"minStay":3},{"ratePlanId":%q,"date":"2026-12-12","price":10000,"minStay":3}]}`, h.rp, h.rp)
	put(rng).Want(t, 204)
	body := h.mgr.Do("GET", "/api/price-grid?from=2026-12-10&to=2026-12-13", &h.w.A1, "").Want(t, 200).Body
	if !strings.Contains(string(body), `"minStay":2`) || strings.Count(string(body), `"minStay":3`) != 2 {
		t.Fatal(string(body))
	}
	put(fmt.Sprintf(`{"changes":[{"ratePlanId":%q,"date":"2026-12-10","price":10000,"minStay":0}]}`, h.rp)).Want(t, 400)
}

func TestAPriceTheOwnerSetsByHandIsNotSuggestedAgain(t *testing.T) {
	h := newHotel(t)
	h.book(t, 4, "2026-12-10", "2026-12-11")
	has := func() bool {
		for _, s := range h.suggestions(t) {
			if s.Date == "2026-12-10" {
				return true
			}
		}
		return false
	}
	if !has() {
		t.Fatal("a full night should get a suggestion before the owner sets a price")
	}
	h.mgr.Do("PUT", "/api/price-grid", &h.prop, fmt.Sprintf(`{"changes":[{"ratePlanId":%q,"date":"2026-12-10","price":10000}]}`, h.rp)).Want(t, 204)
	if has() {
		t.Fatal("a night the owner just priced by hand was suggested again")
	}
}

func TestAPastNightCannotBePricedAndNothingIsWritten(t *testing.T) {
	h := newHotel(t) // the test hotel's today is 23 Nov
	good := fmt.Sprintf(`{"ratePlanId":%q,"date":"2026-11-25","price":12345}`, h.rp)
	old := fmt.Sprintf(`{"ratePlanId":%q,"date":"2026-11-22","price":12345}`, h.rp)
	h.mgr.Do("PUT", "/api/price-grid", &h.w.A1, `{"changes":[`+good+`,`+old+`]}`).Want(t, 409, "past_night")
	h.mgr.Do("POST", "/api/price-suggestions/apply", &h.w.A1, `{"changes":[`+old+`]}`).Want(t, 409, "past_night")
	var n int
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from rate where price=12345`).Scan(&n)
	}))
	if n != 0 {
		t.Fatalf("a refused save still wrote %d nights", n)
	}
	h.mgr.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-22","to":"2026-11-24","price":12345}`, h.rp)).Want(t, 409, "past_night")
	h.mgr.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2026-11-24","price":12345}`, h.rp)).Want(t, 200)
}

func TestAPriceOutsideTheLimitsNeedsAnOwnerOrManagerAndAReason(t *testing.T) {
	h := newHotel(t)
	rev := h.w.Member(h.w.OrgA, &h.w.A1, "revenue")
	h.mgr.Do("PUT", "/api/price-limits", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"floor":9000,"ceiling":18000}`, h.rt)).Want(t, 204)
	grid := func(extra string) string {
		return fmt.Sprintf(`{%s"changes":[{"ratePlanId":%q,"date":"2026-12-01","price":7000},{"ratePlanId":%q,"date":"2026-12-02","price":7000}]}`, extra, h.rp, h.rp)
	}
	rates := func(extra string) string {
		return fmt.Sprintf(`{%s"ratePlanId":%q,"from":"2026-12-01","to":"2026-12-04","price":7000}`, extra, h.rp)
	}
	ov := func(reason string) string { return fmt.Sprintf(`"override":{"reason":%q},`, reason) }
	for _, c := range []struct{ route, method string }{{"/api/price-grid", "PUT"}, {"/api/rates", "PUT"}} {
		body := func(extra string) string {
			if c.route == "/api/rates" {
				return rates(extra)
			}
			return grid(extra)
		}
		why, ok := "Flood on "+c.route, 204
		if c.route == "/api/rates" {
			ok = 200
		}
		h.mgr.Do(c.method, c.route, &h.w.A1, body("")).Want(t, 400, "Floor is 9,000, you entered 7,000.")
		rev.Do(c.method, c.route, &h.w.A1, body(ov("event"))).Want(t, 403, "forbidden")
		h.mgr.Do(c.method, c.route, &h.w.A1, body(ov("  "))).Want(t, 400, "reason_required")
		h.mgr.Do(c.method, c.route, &h.w.A1, body(ov(strings.Repeat("x", 301)))).Want(t, 400, "reason_required")
		h.mgr.Do(c.method, c.route, &h.w.A1, body(ov(why))).Want(t, ok)
		var reason string
		var audits int
		testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
			if err := tx.QueryRow(testkit.Ctx, `select limit_override_reason from rate where rate_plan_id=$1 and date='2026-12-02'`, h.rp).Scan(&reason); err != nil {
				return err
			}
			return tx.QueryRow(testkit.Ctx, `select count(*) from audit_log where after::text like '%'||$1||'%'`, why).Scan(&audits)
		}))
		if reason != why || audits != 1 {
			t.Fatalf("%s: reason %q, audit rows %d", c.route, reason, audits)
		}
		// a later save inside the limits clears the reason
		h.mgr.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-12-01","to":"2026-12-04","price":10000}`, h.rp)).Want(t, 200)
		testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
			return tx.QueryRow(testkit.Ctx, `select count(*) from rate where rate_plan_id=$1 and limit_override_reason is not null`, h.rp).Scan(&audits)
		}))
		if audits != 0 {
			t.Fatalf("%s: %d nights keep a reason after a save inside the limits", c.route, audits)
		}
	}
}

func TestThePlanLowestPriceCannotBeOverriddenByHand(t *testing.T) {
	h := newHotel(t)
	h.mgr.Do("PATCH", "/api/rate-plans/"+h.rp, &h.w.A1, `{"lowestPrice":8000}`).Want(t, 204)
	ov := `,"override":{"reason":"Flood on the street"}`
	grid := func(price int) string {
		return fmt.Sprintf(`{"changes":[{"ratePlanId":%q,"date":"2026-12-01","price":%d}]%s}`, h.rp, price, ov)
	}
	rates := func(price int) string {
		return fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-12-01","to":"2026-12-04","price":%d%s}`, h.rp, price, ov)
	}
	h.mgr.Do("PUT", "/api/price-grid", &h.w.A1, grid(7000)).Want(t, 400, "below_lowest")
	h.mgr.Do("PUT", "/api/rates", &h.w.A1, rates(7000)).Want(t, 400, "below_lowest")
	h.mgr.Do("PUT", "/api/price-grid", &h.w.A1, grid(8000)).Want(t, 204)
	h.mgr.Do("PUT", "/api/rates", &h.w.A1, rates(8000)).Want(t, 200)
}
