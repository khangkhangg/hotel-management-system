package pricingengine_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/pricingengine"
	"hotelpms/api/internal/suggest"
	"hotelpms/api/internal/testkit"
)

// The world clock is the Monday that day 0 stands for. The Friday of the week after next is 11 nights out.
type hotel struct {
	*testkit.World
	org, prop, deluxe, plan uuid.UUID
}

// The fixtures sit on a calendar that starts on the first Monday at least two days after the real
// today. The hotel clock is moved there, so the engine never sees a night that has already passed
// (the approve path reads the real clock). Offsets count days from that Monday.
var calBase = func() time.Time {
	t := time.Now().UTC().AddDate(0, 0, 2)
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	for t.Weekday() != time.Monday {
		t = t.AddDate(0, 0, 1)
	}
	return t
}()

func iso(n int) string { return calBase.AddDate(0, 0, n).Format("2006-01-02") }
func dl(n int) string  { return calBase.AddDate(0, 0, n).Format("2006-01-02") }

// moveClock puts the hotel clock at noon on the Monday that day 0 stands for.
func moveClock(w *testkit.World) { w.Advance(calBase.Add(12 * time.Hour).Sub(w.Now)) }

// seed makes a Deluxe room type with 10 rooms, 7 sold, a plan at 1.85m for the next 30 nights,
// limits 1.5m to 3m, four sold-out Fridays behind us, and 14 bookings this week for the Friday 11 nights out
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
		ex(`insert into rate (rate_plan_id, date, organization_id, price) select $1, d::date, $2, 1850000 from generate_series('`+iso(0)+`'::date, '`+iso(29)+`'::date, '1 day') d`, h.plan, org)
		ex(`insert into inventory (room_type_id, date, organization_id, total, sold) select $1, d::date, $2, 10, 7 from generate_series('`+iso(0)+`'::date, '`+iso(29)+`'::date, '1 day') d`, h.deluxe, org)
		for _, d := range []string{iso(-24), iso(-17), iso(-10), iso(-3)} {
			ex(`insert into inventory (room_type_id, date, organization_id, total, sold) values ($1,$2::date,$3,10,10)`, h.deluxe, d, org)
		}
		guest := uuid.New()
		ex(`insert into guest (id, organization_id, name, created_at) values ($1,$2,'Guest',now())`, guest, org)
		book := func(n int, ago time.Duration) {
			for i := 0; i < n; i++ {
				res, rr := uuid.New(), uuid.New()
				ex(`insert into reservation (id, organization_id, property_id, code, guest_id, total, currency, created_at) values ($1,$2,$3,$4,$5,0,'VND',$6)`,
					res, org, prop, res.String(), guest, w.Now.Add(-ago))
				ex(`insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults) values ($1,$2,$3,$4,$5,'[`+iso(11)+`,`+iso(12)+`)',2)`, rr, org, res, h.deluxe, h.plan)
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
	moveClock(w)
	h := seed(t, w, w.OrgA, w.A1)
	return h, w.Member(w.OrgA, nil, "owner")
}

func TestRunWritesReadableSuggestionsAndSkipsQuietNights(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200, `"written"`)
	got := h.open(t, owner)
	fri := got["Deluxe, "+dl(11)]
	if fri.Risk != "safe" || fri.Confidence != "high" || fri.ExpectedEffect != 388500 || fri.Change["from"] != 1850000.0 || fri.Change["to"] != 1979500.0 {
		t.Fatalf(dl(11)+": %+v", fri)
	}
	if parts, _ := fri.Change["parts"].([]any); len(parts) != 2 {
		t.Fatalf("build-up: %v", fri.Change["parts"])
	}
	if _, ok := got["Deluxe, "+dl(12)]; ok {
		t.Fatal("a quiet Saturday got a suggestion")
	}
	if _, ok := got["Deluxe, "+dl(4)]; !ok {
		t.Fatal("every Friday has sold out lately, so " + dl(4) + " should be suggested")
	}
}

func TestRunTwiceKeepsOneOpenSuggestionPerNightAndRemembersARejection(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	id := h.open(t, owner)["Deluxe, "+dl(11)]
	_ = id
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, `+dl(11)+`' and state='open'`).Scan(&sid)
	}))
	owner.Do("POST", "/api/suggestions/"+sid+"/reject", &h.prop, "").Want(t, 200)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	var open, all int
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) filter (where state='open' and title='Deluxe, `+dl(4)+`'), count(*) filter (where title='Deluxe, `+dl(11)+`' and state='open') from suggestion`).Scan(&open, &all)
	}))
	if open != 1 || all != 0 {
		t.Fatalf("open "+dl(4)+" %d (want 1), open rejected night %d (want 0)", open, all)
	}
}

func TestApplyChangesTheRateAndUndoPutsItBack(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, `+dl(11)+`' and state='open'`).Scan(&sid)
	}))
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 200)
	if p := h.price(t, iso(11)); p != 1979500 {
		t.Fatalf("after apply %d", p)
	}
	owner.Do("POST", "/api/suggestions/"+sid+"/undo", &h.prop, "").Want(t, 200)
	if p := h.price(t, iso(11)); p != 1850000 {
		t.Fatalf("after undo %d", p)
	}
	var state string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select state from suggestion where id = $1`, sid).Scan(&state)
	}))
	if state != "open" {
		t.Fatalf("after undo the suggestion is %q, want open", state)
	}
}

func TestApplyRefusesWhenSomeoneChangedThePriceSince(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		if _, err := tx.Exec(testkit.Ctx, `update rate set price=1900000 where date='`+iso(11)+`'`); err != nil {
			return err
		}
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, `+dl(11)+`' and state='open'`).Scan(&sid)
	}))
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 409, "stale")
	if p := h.price(t, iso(11)); p != 1900000 {
		t.Fatalf("price moved to %d", p)
	}
}

func TestASeasonIsCheckedAgainstTheCeilingAndRevenueCannotApproveWhatNeedsAPerson(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/seasons", &h.prop, `{"name":"Tet","from":"`+iso(17)+`","to":"`+iso(18)+`","percent":18}`).Want(t, 201)
	owner.Do("POST", "/api/pricing/seasons", &h.prop, `{"name":"Fair","from":"`+iso(22)+`","to":"`+iso(22)+`","percent":80}`).Want(t, 201)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	got := h.open(t, owner)
	if tet := got["Deluxe, "+dl(17)]; tet.Risk != "safe" || tet.Change["to"] != 2183000.0 {
		t.Fatalf("Tet: %+v", tet)
	}
	fair := got["Deluxe, "+dl(22)]
	if fair.Risk != "check" || fair.Change["to"] != 3000000.0 || fair.Change["limit"] == "" {
		t.Fatalf("Fair: %+v", fair)
	}
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, `+dl(22)+`' and state='open'`).Scan(&sid)
	}))
	rita := h.Member(h.org, &h.prop, "revenue")
	rita.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 403)
	rita.Do("POST", "/api/pricing/engine/"+sid+"/ask-owner", &h.prop, "").Want(t, 204)
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 200)
	if p := h.price(t, iso(22)); p != 3000000 {
		t.Fatalf("price %d", p)
	}
}

func TestRolesAndOrganizations(t *testing.T) {
	h, owner := world(t)
	for role, want := range map[string]int{"owner": 200, "manager": 200, "revenue": 200, "front_desk": 403, "housekeeping": 403} {
		h.who(role).Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, want)
	}
	for role, want := range map[string]int{"owner": 201, "manager": 201, "revenue": 403, "front_desk": 403} {
		h.who(role).Do("POST", "/api/pricing/seasons", &h.prop, `{"name":"x","from":"`+iso(27)+`","to":"`+iso(28)+`","percent":5}`).Want(t, want)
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
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, `+dl(11)+`' and state='open'`).Scan(&sid)
	}))
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update suggestion set change = jsonb_set(change, '{date}', to_jsonb((current_date - 2)::text)) where id = $1`, sid) // two days back is over in every time zone
		return err
	}))
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 409, "past_night")
}

// setLowest gives the plan a lowest price.
func setLowest(t *testing.T, h hotel, price int64) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update rate_plan set lowest_price = $2 where id = $1`, h.plan, price)
		return err
	}))
}

func TestRunHoldsANightAtTheLowestPriceOfThePlan(t *testing.T) {
	h, owner := world(t)
	setLowest(t, h, 2000000)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	fri := h.open(t, owner)["Deluxe, "+dl(11)]
	if fri.Risk != "check" || fri.Change["to"] != 2000000.0 {
		t.Fatalf("the night was not held at the lowest price: %+v", fri)
	}
}

func TestApplyRefusesAPriceUnderTheLowestPriceSince(t *testing.T) {
	h, owner := world(t)
	owner.Do("POST", "/api/pricing/engine/run", &h.prop, "").Want(t, 200)
	var sid string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.Pool, h.org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id::text from suggestion where title='Deluxe, `+dl(11)+`' and state='open'`).Scan(&sid)
	}))
	setLowest(t, h, 2000000)
	owner.Do("POST", "/api/suggestions/"+sid+"/approve", &h.prop, "").Want(t, 409, "stale")
	if p := h.price(t, iso(11)); p != 1850000 {
		t.Fatalf("price moved to %d", p)
	}
}
