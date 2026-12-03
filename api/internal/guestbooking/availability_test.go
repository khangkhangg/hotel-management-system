package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

func stayBody(from, to, more string) string {
	return fmt.Sprintf(`{"paymentKind":"hotel","rooms":[{"from":%q,"to":%q,"adults":2,"children":0}]%s}`, from, to, more)
}

func (h *hotel) plan(t *testing.T, name string, price int) string {
	t.Helper()
	id := idOf(t, h.mgr.Do("POST", "/api/rate-plans", h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":%q}`, h.rt, name)).Want(t, 201))
	if price > 0 {
		h.mgr.Do("PUT", "/api/rates", h.prop, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":%d}`, id, price)).Want(t, 200)
	}
	return id
}

func (h *hotel) availability(t *testing.T, body string) map[string]map[string]any {
	t.Helper()
	var out struct{ Plans map[string]map[string]any }
	r := h.w.Anon("POST", "/api/public/a1/availability", body).Want(t, 200)
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	return out.Plans
}

func TestAvailabilityQuotesEveryPlanLikeQuote(t *testing.T) {
	h := newHotel(t, 2)
	second := h.plan(t, "Saver", 8000)
	got := h.availability(t, stayBody("2026-12-10", "2026-12-12", ""))
	if len(got) != 2 {
		t.Fatalf("%v", got)
	}
	for _, id := range []string{h.rp, second} {
		r := h.w.Anon("POST", "/api/public/a1/quote", fmt.Sprintf(`{"paymentKind":"hotel","rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":2,"children":0}]}`, h.rt, id)).Want(t, 200)
		var want map[string]any
		testkit.Must(t, json.Unmarshal([]byte(r.Body), &want))
		if !reflect.DeepEqual(got[id], want) {
			t.Fatalf("availability %v, quote %v", got[id], want)
		}
	}
	if n := h.row(t, `select count(*)::text from reservation`); n != "0" {
		t.Fatalf("%s reservations", n)
	}
	if n := h.row(t, `select coalesce(sum(sold),0)::text from inventory`); n != "0" {
		t.Fatalf("%s nights sold", n)
	}
}

func TestAvailabilityLeavesAPlanWithoutPricesAsNull(t *testing.T) {
	h := newHotel(t, 1)
	empty := h.plan(t, "Unpriced", 0)
	got := h.availability(t, stayBody("2026-12-10", "2026-12-12", ""))
	if q, there := got[empty]; !there || q != nil || got[h.rp] == nil {
		t.Fatalf("%v", got)
	}
}

func TestAvailabilityRefusesABadPromoAsQuoteDoes(t *testing.T) {
	h := newHotel(t, 1)
	h.w.Anon("POST", "/api/public/a1/availability", stayBody("2026-12-10", "2026-12-12", `,"promo":"NOPE"`)).Want(t, 409, "promo_invalid")
}

func TestAvailabilityStopsAt20PlansAnd5Offers(t *testing.T) {
	h := newOfferGuest(t, true)
	for i := range 5 {
		h.post("/api/meals/offers", fmt.Sprintf(`{"name":"More %d","ratePlanIds":[%q],"addedPrice":100,"priceModel":"stay","minNights":1,"onSale":true,"items":[{"packageId":%q,"day":"every"}]}`, i, h.rp, h.brekky))
	}
	for i := range 21 {
		h.plan(t, fmt.Sprintf("Plan %02d", i), 0)
	}
	got := h.availability(t, stayBody("2026-12-05", "2026-12-06", ""))
	if offers, _ := got[h.rp]["offers"].([]any); len(got) != 20 || len(offers) != 5 {
		t.Fatalf("%d plans, %d offers", len(got), len(offers))
	}
}

func TestAvailabilityIsLimitedTo30PerMinute(t *testing.T) {
	h := newHotel(t, 1)
	for range 30 {
		h.availability(t, stayBody("2026-12-10", "2026-12-12", ""))
	}
	h.w.Anon("POST", "/api/public/a1/availability", stayBody("2026-12-10", "2026-12-12", "")).Want(t, 429, "slow_down")
}

func TestAPartyAboveEveryRoomIsRefusedByCodeNotAsAFailure(t *testing.T) {
	h := newHotel(t, 1)
	body := fmt.Sprintf(`{"paymentKind":"hotel","rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":40,"children":0}]}`, h.rt, h.rp)
	h.w.Anon("POST", "/api/public/a1/quote", body).Want(t, 409, `too_many_guests`)
	got := h.availability(t, strings.Replace(stayBody("2026-12-10", "2026-12-12", ""), `"adults":2`, `"adults":40`, 1))
	if q, there := got[h.rp]; !there || q != nil {
		t.Fatalf("%v", got)
	}
}

func TestTodayFollowsThePropertyTimeZone(t *testing.T) {
	h := newHotel(t, 1)
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update property set time_zone = 'Asia/Ho_Chi_Minh' where id = $1`, h.w.A1)
		return err
	}))
	h.w.Now = time.Date(2026, 11, 23, 23, 30, 0, 0, time.UTC)
	h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, `"today":"2026-11-24"`, `"theme":"classic"`, `"photos":[],"descriptions":{},"autoDescriptions":[]`)
}
