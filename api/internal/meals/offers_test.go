package meals_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

type offerHotel struct {
	w              *testkit.World
	owner          *testkit.Person
	deluxe, plan   string // the Deluxe type and its Flexible plan at 80.00 a night
	dinner, brekky string // Anniversary dinner (costs 25.92) and Hotel breakfast (0.94)
}

func newOfferHotel(t *testing.T) *offerHotel {
	t.Helper()
	w := testkit.New(t, meals.Mount, rooms.Mount)
	h := &offerHotel{w: w, owner: w.Member(w.OrgA, nil, "owner")}
	h.deluxe = decode[made](t, h.owner.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201)).ID
	h.plan = decode[made](t, h.owner.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, h.deluxe)).Want(t, 201)).ID
	h.owner.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":8000}`, h.plan)).Want(t, 200)
	bass := dishAt(t, h.owner, w.A1, "Grilled sea bass", 446)
	h.dinner = decode[made](t, h.owner.Do("POST", "/api/meals/packages", &w.A1, anniversary(bass)).Want(t, 201)).ID
	eggs := dishAt(t, h.owner, w.A1, "Eggs and bread", 94)
	h.brekky = decode[made](t, h.owner.Do("POST", "/api/meals/packages", &w.A1, onePart("Hotel breakfast", eggs, "")).Want(t, 201)).ID
	return h
}

// anniversaryNight is the offer of facts.md: 65.00 per stay with the dinner on arrival at 19:00.
func (h *offerHotel) anniversaryNight(more string) string {
	return fmt.Sprintf(`{"name":"Anniversary night","ratePlanIds":[%q],"addedPrice":6500,"priceModel":"stay","minNights":1,"onSale":true,`+
		`"items":[{"packageId":%q,"day":"arrival","time":"19:00"}]%s}`, h.plan, h.dinner, more)
}

func (h *offerHotel) add(t *testing.T, body string) uuid.UUID {
	t.Helper()
	return uuid.MustParse(decode[made](t, h.owner.Do("POST", "/api/meals/offers", &h.w.A1, body).Want(t, 201)).ID)
}

func (h *offerHotel) quote(t *testing.T, offer uuid.UUID, from string, nights, adults int) (q meals.Quote, err error) {
	t.Helper()
	day, e := time.Parse("2006-01-02", from)
	testkit.Must(t, e)
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		q, err = meals.OfferQuote(testkit.Ctx, tx, offer, meals.OfferStay{
			Property: h.w.A1, RoomType: uuid.MustParse(h.deluxe), From: day, To: day.AddDate(0, 0, nights), Adults: adults,
		})
		return nil
	}))
	return q, err
}

func TestAnniversaryNightTotals14500For1Night(t *testing.T) {
	h := newOfferHotel(t)
	q, err := h.quote(t, h.add(t, h.anniversaryNight("")), "2026-12-05", 1, 2)
	testkit.Must(t, err)
	if q.Room != 8000 || q.Added != 6500 || q.Total != 14500 {
		t.Errorf("quote %+v, want room 8000, added 6500, total 14500", q)
	}
}

func TestOfferMarginIs60Percent(t *testing.T) {
	h := newOfferHotel(t)
	q, err := h.quote(t, h.add(t, h.anniversaryNight("")), "2026-12-05", 1, 2)
	testkit.Must(t, err)
	if q.Cost == nil || *q.Cost != 2592 || q.MarginPct == nil || *q.MarginPct != 60 {
		t.Fatalf("quote %+v, want cost 2592 and margin 60%%", q)
	}
	h.owner.Do("GET", "/api/meals/offers", &h.w.A1, "").Want(t, 200, `"cost":2592`, `"margin":3908`, `"marginPct":60`, `"price":8000`)
}

// A per person night offer counts the price and the breakfast cost once per guest and night.
func TestAPerPersonNightOfferScalesWithGuestsAndNights(t *testing.T) {
	h := newOfferHotel(t)
	id := h.add(t, fmt.Sprintf(`{"name":"Bed and breakfast","ratePlanIds":[%q],"addedPrice":800,"priceModel":"person_night","minNights":1,"onSale":true,`+
		`"items":[{"packageId":%q,"day":"every","time":""}]}`, h.plan, h.brekky))
	q, err := h.quote(t, id, "2026-12-05", 3, 2)
	testkit.Must(t, err)
	if q.Room != 24000 || q.Added != 4800 || q.Cost == nil || *q.Cost != 564 || *q.MarginPct != 88 {
		t.Errorf("quote %+v, want room 24000, added 4800, cost 564, margin 88", q)
	}
	h.owner.Do("GET", "/api/meals/offers", &h.w.A1, "").Want(t, 200, `"cost":94`, `"marginPct":88`)
}

func TestOfferOutsideSaleDatesOrMinimumNightsIsNotOffered(t *testing.T) {
	h := newOfferHotel(t)
	id := h.add(t, strings.Replace(h.anniversaryNight(`,"saleFrom":"2026-12-01","saleTo":"2026-12-10"`), `"minNights":1`, `"minNights":2`, 1))
	for _, c := range []struct {
		from    string
		nights  int
		offered bool
	}{{"2026-12-01", 2, true}, {"2026-12-10", 2, true}, {"2026-11-30", 2, false}, {"2026-12-11", 2, false}, {"2026-12-05", 1, false}} {
		if _, err := h.quote(t, id, c.from, c.nights, 2); errors.Is(err, meals.ErrNotOffered) == c.offered || (c.offered && err != nil) {
			t.Errorf("%s for %d nights: %v, want offered %v", c.from, c.nights, err, c.offered)
		}
	}
	h.owner.Do("PUT", "/api/meals/offers/"+id.String(), &h.w.A1, strings.Replace(h.anniversaryNight(""), `"onSale":true`, `"onSale":false`, 1)).Want(t, 204)
	if _, err := h.quote(t, id, "2026-12-05", 1, 2); !errors.Is(err, meals.ErrNotOffered) {
		t.Errorf("an offer that is off sale: %v", err)
	}
}

func TestAnOfferRefusesWrongParts(t *testing.T) {
	h := newOfferHotel(t)
	good := h.anniversaryNight("")
	for _, bad := range [][2]string{
		{`"name":"Anniversary night"`, `"name":" "`}, {`"addedPrice":6500`, `"addedPrice":0`}, {`"priceModel":"stay"`, `"priceModel":"order"`},
		{`"minNights":1`, `"minNights":0`}, {`"day":"arrival"`, `"day":"chosen"`}, {`"time":"19:00"`, `"time":"late"`},
		{h.dinner, uuid.NewString()}, {h.plan, uuid.NewString()},
		{`"minNights":1`, `"minNights":1,"saleFrom":"2026-12-10","saleTo":"2026-12-01"`},
	} {
		h.owner.Do("POST", "/api/meals/offers", &h.w.A1, strings.Replace(good, bad[0], bad[1], 1)).Want(t, 400)
	}
}

func TestFrontDeskSeesOfferPricesButNoCost(t *testing.T) {
	h := newOfferHotel(t)
	h.add(t, h.anniversaryNight(""))
	desk := h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	body := desk.Do("GET", "/api/meals/offers", &h.w.A1, "").Want(t, 200, `"addedPrice":6500`).Body
	for _, secret := range []string{`"cost"`, `"margin`, "2592"} {
		if strings.Contains(body, secret) {
			t.Errorf("the desk sees %s: %s", secret, body)
		}
	}
	desk.Do("POST", "/api/meals/offers", &h.w.A1, h.anniversaryNight("")).Want(t, 403)
	h.w.Member(h.w.OrgA, &h.w.A1, "kitchen").Do("GET", "/api/meals/offers", &h.w.A1, "").Want(t, 403)
}

func offerTableOtherOrganizationSeesNothing(t *testing.T, table string) {
	t.Helper()
	h := newOfferHotel(t)
	h.add(t, h.anniversaryNight(""))
	if a, b := rowsSeen(t, h.w, h.w.OrgA, table), rowsSeen(t, h.w, h.w.OrgB, table); a != 1 || b != 0 {
		t.Errorf("%s: own organization sees %d, the other %d", table, a, b)
	}
}

func TestRoomOfferOtherOrganizationSeesNothing(t *testing.T) {
	offerTableOtherOrganizationSeesNothing(t, "room_offer")
}

func TestRoomOfferItemOtherOrganizationSeesNothing(t *testing.T) {
	offerTableOtherOrganizationSeesNothing(t, "room_offer_item")
}

func TestRoomOfferPlanOtherOrganizationSeesNothing(t *testing.T) {
	offerTableOtherOrganizationSeesNothing(t, "room_offer_plan")
}
