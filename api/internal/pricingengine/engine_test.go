package pricingengine_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/pricingengine"
	"hotelpms/api/internal/suggest"
	"hotelpms/api/internal/testkit"
)

// The world clock is Monday 23 Nov 2026. Friday 4 Dec is 11 nights out.
type hotel struct {
	*testkit.World
	org, prop, deluxe, plan uuid.UUID
}

func day(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }

// seed makes a Deluxe room type with 10 rooms, 7 sold, a plan at 1.85m for the next 30 nights,
// limits 1.5m to 3m, four sold-out Fridays behind us, and 14 bookings this week for Fri 4 Dec
// against 27 in the three weeks before (usually 9 a week).
func seed(t *testing.T, w *testkit.World, org, prop uuid.UUID) hotel {
	t.Helper()
	h := hotel{w, org, prop, uuid.New(), uuid.New()}
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, org, func(tx pgx.Tx) error {
		tpl := uuid.New()
		ex := func(sql string, a ...any) {
			if _, err := tx.Exec(testkit.Ctx, sql, a...); err != nil {
				t.Fatalf("%s: %v", sql, err)
			}
		}
		ex(`insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, created_at) values ($1,$2,$3,'Deluxe',2,3,now())`, h.deluxe, org, prop)
		ex(`insert into rate_plan_template (id, organization_id, name, free_cancel_until_days, created_at) values ($1,$2,'Flexible',1,now())`, tpl, org)
		ex(`insert into rate_plan (id, organization_id, property_id, room_type_id, template_id, name, free_cancel_until_days, created_at) values ($1,$2,$3,$4,$5,'Flexible',1,now())`, h.plan, org, prop, h.deluxe, tpl)
		ex(`insert into price_limit (organization_id, property_id, room_type_id, floor_price, ceiling_price) values ($1,$2,$3,1500000,3000000)`, org, prop, h.deluxe)
		ex(`insert into rate (rate_plan_id, date, organization_id, price) select $1, d::date, $2, 1850000 from generate_series('2026-11-23'::date, '2026-12-22'::date, '1 day') d`, h.plan, org)
		ex(`insert into inventory (room_type_id, date, organization_id, total, sold) select $1, d::date, $2, 10, 7 from generate_series('2026-11-23'::date, '2026-12-22'::date, '1 day') d`, h.deluxe, org)
		for _, d := range []string{"2026-10-30", "2026-11-06", "2026-11-13", "2026-11-20"} {
			ex(`insert into inventory (room_type_id, date, organization_id, total, sold) values ($1,$2::date,$3,10,10)`, h.deluxe, d, org)
		}
		guest := uuid.New()
		ex(`insert into guest (id, organization_id, name, created_at) values ($1,$2,'Guest',now())`, guest, org)
		book := func(n int, ago time.Duration) {
			for i := 0; i < n; i++ {
				res, rr := uuid.New(), uuid.New()
				ex(`insert into reservation (id, organization_id, property_id, code, guest_id, total, currency, created_at) values ($1,$2,$3,$4,$5,0,'VND',$6)`,
					res, org, prop, res.String(), guest, w.Now.Add(-ago))
				ex(`insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults) values ($1,$2,$3,$4,$5,'[2026-12-04,2026-12-05)',2)`, rr, org, res, h.deluxe, h.plan)
			}
		}
		book(14, 48*time.Hour)
		book(27, 14*24*time.Hour)
		return nil
	}))
	return h
}

type row struct {
	Title, Risk, Confidence, State string
	ExpectedEffect                 int64
	Change                         map[string]any
}

func (h hotel) open(t *testing.T, p *testkit.Person) map[string]row {
	t.Helper()
	r := p.Do("GET", "/api/suggestions", &h.prop, "")
	r.Want(t, 200)
	var all []row
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &all))
	out := map[string]row{}
	for _, s := range all {
		out[s.Title] = s
	}
	return out
}

func (h hotel) who(role string) *testkit.Person {
	if role == "owner" {
		return h.Member(h.org, nil, role)
	}
	return h.Member(h.org, &h.prop, role)
}

func (h hotel) price(t *testing.T, d string) (p int64) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select price from rate where rate_plan_id=$1 and date=$2::date`, h.plan, d).Scan(&p)
	}))
	return
}

func world(t *testing.T) (hotel, *testkit.Person) {
	w := testkit.New(t, pricingengine.Mount, suggest.Mount)
	h := seed(t, w, w.OrgA, w.A1)
	return h, w.Member(w.OrgA, nil, "owner")
}

func TestRunWritesReadableSuggestionsAndSkipsQuietNights(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200, `"written"`)
	got := h.open(t, owner)
	fri := got["Deluxe, Fri 4 Dec"]
	if fri.Risk != "safe" || fri.Confidence != "high" || fri.ExpectedEffect != 388500 || fri.Change["from"] != 1850000.0 || fri.Change["to"] != 1979500.0 {
		t.Fatalf("Fri 4 Dec: %+v", fri)
	}
	if parts, _ := fri.Change["parts"].([]any); len(parts) != 2 {
		t.Fatalf("build-up: %v", fri.Change["parts"])
	}
	if _, ok := got["Deluxe, Sat 5 Dec"]; ok {
		t.Fatal("a quiet Saturday got a suggestion")
	}
	if _, ok := got["Deluxe, Fri 27 Nov"]; !ok {
		t.Fatal("every Friday has sold out lately, so Fri 27 Nov should be suggested")
	}
}

func TestRunTwiceKeepsOneOpenSuggestionPerNightAndRemembersARejection(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	id := h.open(t, owner)["Deluxe, Fri 4 Dec"]
	_ = id
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, Fri 4 Dec' and state='open'`).Scan(&sid)
	}))
	owner.Do("POST", "/api/suggestions/"+sid+"/reject", &h.prop, "").Want(t, 200)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	var open, all int
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) filter (where state='open' and title='Deluxe, Fri 27 Nov'), count(*) filter (where title='Deluxe, Fri 4 Dec' and state='open') from suggestion`).Scan(&open, &all)
	}))
	if open != 1 || all != 0 {
		t.Fatalf("open Fri 27 Nov %d (want 1), open rejected night %d (want 0)", open, all)
	}
}

func TestApplyChangesTheRateAndUndoPutsItBack(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, Fri 4 Dec' and state='open'`).Scan(&sid)
	}))
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 200)
	if p := h.price(t, "2026-12-04"); p != 1979500 {
		t.Fatalf("after apply %d", p)
	}
	owner.Do("POST", "/api/suggestions/"+sid+"/undo", &h.prop, "").Want(t, 200)
	if p := h.price(t, "2026-12-04"); p != 1850000 {
		t.Fatalf("after undo %d", p)
	}
}

func TestApplyRefusesWhenSomeoneChangedThePriceSince(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		if _, err := tx.Exec(testkit.Ctx, `update rate set price=1900000 where date='2026-12-04'`); err != nil {
			return err
		}
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, Fri 4 Dec' and state='open'`).Scan(&sid)
	}))
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 409, "stale")
	if p := h.price(t, "2026-12-04"); p != 1900000 {
		t.Fatalf("price moved to %d", p)
	}
}

func TestASeasonIsCheckedAgainstTheCeilingAndRevenueCannotApproveWhatNeedsAPerson(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/seasons", &h.prop, fmt.Sprintf(`{"name":"Tet","from":"2026-12-10","to":"2026-12-11","percent":18}`)).Want(t, 201)
	owner.Do("POST", "/api/pricing/seasons", &h.prop, `{"name":"Fair","from":"2026-12-15","to":"2026-12-15","percent":80}`).Want(t, 201)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	got := h.open(t, owner)
	if tet := got["Deluxe, Thu 10 Dec"]; tet.Risk != "safe" || tet.Change["to"] != 2183000.0 {
		t.Fatalf("Tet: %+v", tet)
	}
	fair := got["Deluxe, Tue 15 Dec"]
	if fair.Risk != "check" || fair.Change["to"] != 3000000.0 || fair.Change["limit"] == "" {
		t.Fatalf("Fair: %+v", fair)
	}
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, Tue 15 Dec' and state='open'`).Scan(&sid)
	}))
	rita := h.Member(h.org, &h.prop, "revenue")
	rita.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 403)
	rita.Do("POST", "/api/pricing/engine/"+sid+"/ask-owner", &h.prop, "").Want(t, 204)
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 200)
	if p := h.price(t, "2026-12-15"); p != 3000000 {
		t.Fatalf("price %d", p)
	}
}

func TestRolesAndOrganizations(t *testing.T) {
	h, owner := world(t)
	for role, want := range map[string]int{"owner": 200, "manager": 200, "revenue": 200, "front_desk": 403, "housekeeping": 403} {
		h.who(role).Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, want)
	}
	for role, want := range map[string]int{"owner": 201, "manager": 201, "revenue": 403, "front_desk": 403} {
		h.who(role).Do("POST", "/api/pricing/seasons", &h.prop, `{"name":"x","from":"2026-12-20","to":"2026-12-21","percent":5}`).Want(t, want)
	}
	other := h.Member(h.OrgB, nil, "owner")
	other.Do("POST", "/api/pricing/engine/run", &h.B1, "").Want(t, 200, `"written":0`)
	other.Do("GET", "/api/pricing/seasons", &h.B1, "").Want(t, 200, "[]")
	owner.Do("POST", "/api/pricing/engine/"+uuid.NewString()+"/ask-owner", &h.prop, "").Want(t, 404)
	var n int
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.OrgB, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select (select count(*) from suggestion) + (select count(*) from pricing_season) + (select count(*) from pricing_engine_run where written>0)`).Scan(&n)
	}))
	if n != 0 {
		t.Fatalf("row level security leaked %d rows to org B", n)
	}
}

func TestApprovingASuggestionForANightThatHasPassedSaysSo(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		if _, err := tx.Exec(testkit.Ctx, `update suggestion set expires_at = now() + interval '5 years'`); err != nil {
			return err
		}
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, Fri 4 Dec' and state='open'`).Scan(&sid)
	}))
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update property set time_zone = 'Pacific/Kiritimati' where id = $1`, h.prop) // far east, so 4 Dec is over in the hotel whatever the hour here
		return err
	}))
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 409, "past_night")
}
