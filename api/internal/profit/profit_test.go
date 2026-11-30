package profit_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/channelpricing"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/profit"
	"hotelpms/api/internal/promo"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

// fakeHours stands in for the duty and schedule packages.
type fakeHours struct{ clocked, planned map[uuid.UUID]int64 }

func (f fakeHours) Minutes(_ context.Context, _ pgx.Tx, _ uuid.UUID, _, _ time.Time, clocked bool) (map[uuid.UUID]int64, error) {
	if clocked {
		return f.clocked, nil
	}
	return f.planned, nil
}

type report struct {
	Estimate bool     `json:"estimate"`
	Missing  []string `json:"missing"`
	Cur      struct {
		Revenue, Commission, Discounts, Kept, Staff, RoomCosts, Gross, Fixed, OccupiedNights, AvailableNights int64
		Profit                                                                                                *int64
	} `json:"current"`
	Last    *struct{ Revenue int64 } `json:"last"`
	StaffBP int64                    `json:"targetBp"`
}

func idOf(t *testing.T, r testkit.Reply) string {
	t.Helper()
	var b struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &b))
	return b.ID
}

// seed books 2 nights at 10000 in December from the Booking.com seller (18%) and returns the room type.
func seed(t *testing.T, w *testkit.World, o *testkit.Person) string {
	rt := idOf(t, o.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	o.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"101","floor":1}`, rt)).Want(t, 201)
	rp := idOf(t, o.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flex"}`, rt)).Want(t, 201))
	o.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":10000}`, rp)).Want(t, 200)
	o.Do("POST", "/api/sales-channels", &w.A1, `{"name":"Booking.com","kind":"booking_site","priceRuleKind":"percent","priceRuleValue":0,"commissionBp":1800,"allotmentPerNight":0,"active":true}`).Want(t, 201)
	res := idOf(t, o.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(
		`{"guest":{"name":"Mai","email":"mai@hotel.com"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":2,"children":0}]}`, rt, rp)).Want(t, 201))
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update reservation set source_channel = 'Booking.com' where id = $1`, res)
		return err
	}))
	return rt
}

func get(t *testing.T, p *testkit.Person, w *testkit.World, path string) report {
	var r report
	testkit.Must(t, json.Unmarshal([]byte(p.Do("GET", path, &w.A1, "").Want(t, 200).Body), &r))
	return r
}

const dec = "/api/profit/report?from=2026-12-01&to=2026-12-31"

func TestOnlyTheOwnerCanSeeOrSetProfit(t *testing.T) {
	w := testkit.New(t, profit.Mount(fakeHours{}))
	for _, role := range []string{"manager", "front_desk", "revenue", "housekeeping"} {
		p := w.Member(w.OrgA, &w.A1, role)
		p.Do("GET", dec, &w.A1, "").Want(t, 403)
		p.Do("GET", "/api/profit/setup", &w.A1, "").Want(t, 403)
		p.Do("PUT", "/api/profit/setup", &w.A1, `{}`).Want(t, 403)
	}
}

func TestReportWorksOutProfitFromRevenueCostsAndStaffHours(t *testing.T) {
	hours := fakeHours{planned: map[uuid.UUID]int64{}}
	w := testkit.New(t, rooms.Mount, booking.Mount, folio.Mount, channelpricing.Mount, profit.Mount(hours))
	o := w.Member(w.OrgA, nil, "owner")
	rt := seed(t, w, o)
	staff := w.Member(w.OrgA, &w.A1, "front_desk").ID

	// nothing set up yet: revenue and commission show, the missing inputs are named, the figure is an estimate
	r := get(t, o, w, dec)
	if r.Cur.Revenue != 20000 || r.Cur.Commission != 3600 || r.Cur.Kept != 16400 || r.Cur.OccupiedNights != 2 || r.Cur.AvailableNights != 31 {
		t.Fatalf("revenue part wrong: %+v", r)
	}
	if !r.Estimate || len(r.Missing) == 0 || r.Last != nil {
		t.Fatalf("want estimate with missing inputs and no last year: %+v", r)
	}

	// owner sets costs and a pay rate; the other staff member has hours but no rate
	hours.planned[o.ID] = 600
	hours.planned[staff] = 60
	o.Do("PUT", "/api/profit/setup", &w.A1, fmt.Sprintf(
		`{"staffTargetBp":2800,"extrasCostBp":0,"roomCosts":[{"roomTypeId":%q,"cost":1500}],"payRates":[{"userId":%q,"rate":2000}],"fixedCosts":[{"name":"Rent","monthly":31000}]}`,
		rt, o.ID)).Want(t, 200)
	r = get(t, o, w, dec)
	if r.Cur.Staff != 20000 || r.Cur.RoomCosts != 3000 || r.Cur.Fixed != 31000 || r.Cur.Gross != 16400-20000-3000 || r.Cur.Profit == nil || *r.Cur.Profit != 16400-20000-3000-31000 {
		t.Fatalf("cost part wrong: %+v", r)
	}
	if !r.Estimate || len(r.Missing) != 1 || r.StaffBP != 2800 {
		t.Fatalf("want one missing pay rate: %+v", r)
	}

	// everyone has a rate: nothing missing, but December is still in the future, so still an estimate
	o.Do("PUT", "/api/profit/setup", &w.A1, fmt.Sprintf(
		`{"staffTargetBp":2800,"extrasCostBp":0,"roomCosts":[{"roomTypeId":%q,"cost":1500}],"payRates":[{"userId":%q,"rate":2000},{"userId":%q,"rate":1000}],"fixedCosts":[{"name":"Rent","monthly":31000}]}`,
		rt, o.ID, staff)).Want(t, 200)
	r = get(t, o, w, dec)
	if len(r.Missing) != 0 || r.Cur.Staff != 21000 || !r.Estimate {
		t.Fatalf("want no missing: %+v", r)
	}

	// a half month of fixed costs is prorated by days
	if h := get(t, o, w, "/api/profit/report?from=2026-12-01&to=2026-12-10"); h.Cur.Fixed != 10000 {
		t.Fatalf("prorated fixed cost %d, want 10000", h.Cur.Fixed)
	}

	// the forecast gives one row per month
	var f []struct {
		Month   string
		Revenue int64
	}
	testkit.Must(t, json.Unmarshal([]byte(o.Do("GET", "/api/profit/forecast?from=2026-12-01&months=2", &w.A1, "").Want(t, 200).Body), &f))
	if len(f) != 2 || f[0].Month != "2026-12" || f[0].Revenue != 20000 || f[1].Revenue != 0 {
		t.Fatalf("forecast: %+v", f)
	}
}

func TestDiscountsAreThePromoMoneyOfTheNightsInRange(t *testing.T) {
	w := testkit.New(t, rooms.Mount, booking.Mount, folio.Mount, channelpricing.Mount, profit.Mount(fakeHours{}))
	o := w.Member(w.OrgA, nil, "owner")
	seed(t, w, o)
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		var res uuid.UUID
		if err := tx.QueryRow(testkit.Ctx, `select id from reservation`).Scan(&res); err != nil {
			return err
		}
		if _, err := tx.Exec(testkit.Ctx, `insert into promo_code (id, organization_id, property_id, code, kind, value) values ($1, $2, $3, 'TEN', 'percent', 10)`, uuid.New(), w.OrgA, w.A1); err != nil {
			return err
		}
		day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
		return promo.Apply(testkit.Ctx, tx, w.OrgA, w.A1, res, "TEN", 20000, 2, day, w.Now, "")
	}))
	if r := get(t, o, w, dec); r.Cur.Discounts != 2000 || r.Cur.Kept != 20000-3600-2000 {
		t.Fatalf("discounts %+v", r.Cur)
	}
	// one of the two nights is in range, so half the discount
	if r := get(t, o, w, "/api/profit/report?from=2026-12-01&to=2026-12-10"); r.Cur.Discounts != 1000 {
		t.Fatalf("one night: discounts %d, want 1000", r.Cur.Discounts)
	}
}

func TestAnotherOrganizationSeesNoneOfIt(t *testing.T) {
	w := testkit.New(t, rooms.Mount, booking.Mount, folio.Mount, channelpricing.Mount, profit.Mount(fakeHours{}))
	o := w.Member(w.OrgA, nil, "owner")
	seed(t, w, o)
	b := w.Member(w.OrgB, nil, "owner")
	r := b.Do("GET", dec, &w.B1, "").Want(t, 200)
	var got report
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &got))
	if got.Cur.Revenue != 0 {
		t.Fatalf("other organization saw revenue %d", got.Cur.Revenue)
	}
	b.Do("GET", dec, &w.A1, "").Want(t, 403)
}
