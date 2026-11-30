package longstay_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

type monthly struct {
	*flat
	plan string
}

const extraLines = `[{"name":"Internet","price":1500,"optional":false},{"name":"Parking","price":3000,"optional":true}]`

// newMonthly has an itemized plan with one required and one optional monthly line. Today is 23 Nov.
func newMonthly(t *testing.T, model string) *monthly {
	w := testkit.New(t, rooms.Mount, booking.Mount, longstay.Mount, folio.Mount, extras.Mount)
	f := &flat{w: w, owner: w.Member(w.OrgA, nil, "owner"), mgr: w.Member(w.OrgA, &w.A1, "manager"),
		desk: w.Member(w.OrgA, &w.A1, "front_desk"), keeper: w.Member(w.OrgA, &w.A1, "housekeeping")}
	f.rt = roomType(t, f.mgr, w.A1)
	f.mgr.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"210","floor":2}`, f.rt)).Want(t, 201)
	f.mgr.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"211","floor":2}`, f.rt)).Want(t, 201)
	body := planBody(f.rt, "Monthly", 140000)
	body = body[:len(body)-1] + `,"monthlyExtras":` + extraLines + `}`
	body = strings.Replace(body, "all_in", model, 1)
	m := &monthly{flat: f, plan: idFrom(t, f.mgr.Do("PUT", "/api/long-stay-plans/new", &w.A1, body).Want(t, 201))}
	f.res = m.book(t)
	return m
}

// book makes a 45 night stay, so two months: 23 Nov and 23 Dec to 7 Jan.
func (m *monthly) book(t *testing.T) string {
	t.Helper()
	res := idFrom(t, m.desk.Do("POST", "/api/reservations", &m.w.A1, fmt.Sprintf(
		`{"guest":{"name":"Hugo Tran"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-07","adults":1,"children":0}]}`, m.rt, m.plan)).Want(t, 201))
	m.desk.Do("GET", "/api/reservations/"+res+"/folio", &m.w.A1, "").Want(t, 200)
	return res
}

func (m *monthly) draftOn(t *testing.T, date string) {
	t.Helper()
	d, err := time.Parse("2006-01-02", date)
	testkit.Must(t, err)
	// Only the job sees the later date, so that signed in sessions do not run out.
	testkit.Must(t, longstay.Sweep(testkit.Ctx, m.w.Pool, d.Add(12*time.Hour)))
}

// billed lists the monthly lines of the stay as "month description amount".
func (m *monthly) billed(t *testing.T) (out []string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, m.w.Pool, m.w.OrgA, func(tx pgx.Tx) error {
		rows, err := tx.Query(testkit.Ctx, `select p.seq || ' ' || l.description || ' ' || l.quantity * l.unit_price from folio_line l
			join billing_period p on p.id = l.billing_period_id where p.reservation_id = $1 and l.kind = 'extra' order by p.seq, l.description`, m.res)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	}))
	return out
}

func (m *monthly) wantBilled(t *testing.T, want ...string) {
	t.Helper()
	if got := m.billed(t); !slices.Equal(got, want) {
		t.Fatalf("billed = %q, want %q", got, want)
	}
}

func (m *monthly) charges(t *testing.T) map[string]string {
	t.Helper()
	var got []struct{ ID, Description string }
	testkit.Must(t, json.Unmarshal([]byte(m.desk.Do("GET", "/api/reservations/"+m.res+"/recurring-charges", &m.w.A1, "").Want(t, 200).Body), &got))
	out := map[string]string{}
	for _, c := range got {
		out[c.Description] = c.ID
	}
	return out
}

func (m *monthly) add(t *testing.T, body string) testkit.Reply {
	return m.desk.Do("POST", "/api/reservations/"+m.res+"/recurring-charges", &m.w.A1, body)
}

func (m *monthly) end(t *testing.T, id string) testkit.Reply {
	return m.desk.Do("DELETE", "/api/reservations/"+m.res+"/recurring-charges/"+id, &m.w.A1, "")
}

func TestRequiredPlanLinesArePostedOncePerBill(t *testing.T) {
	m := newMonthly(t, "mini_apartment")
	m.draftOn(t, "2026-11-23")
	m.draftOn(t, "2026-11-23")
	m.wantBilled(t, "1 Internet 1500")
	// A later plan change leaves the booked stay alone.
	m.mgr.Do("PUT", "/api/long-stay-plans/"+m.plan, &m.w.A1, planBody(m.rt, "Monthly", 150000)).Want(t, 204)
	m.draftOn(t, "2026-12-23")
	m.wantBilled(t, "1 Internet 1500", "2 Internet 1500")
}

func TestAllInStaysTakeNoPlanLines(t *testing.T) {
	m := newMonthly(t, "all_in")
	m.draftOn(t, "2026-11-23")
	m.wantBilled(t)
}

func TestAChargeAddedMidMonthStartsNextMonthAndAnEndedOneStops(t *testing.T) {
	m := newMonthly(t, "mini_apartment")
	m.draftOn(t, "2026-11-23")
	m.w.Advance(48 * time.Hour)
	m.add(t, `{"description":"Parking","quantity":2,"price":3000}`).Want(t, 201)
	m.wantBilled(t, "1 Internet 1500")
	m.draftOn(t, "2026-12-19")
	m.wantBilled(t, "1 Internet 1500", "2 Internet 1500", "2 Parking 6000")
	// Ending takes the line off the draft of a month that has not started, and keeps the started one.
	internet := m.charges(t)["Internet"]
	m.end(t, internet).Want(t, 204)
	m.wantBilled(t, "1 Internet 1500", "2 Parking 6000")
	m.end(t, internet).Want(t, 404)
	m.draftOn(t, "2026-12-23")
	m.wantBilled(t, "1 Internet 1500", "2 Parking 6000")
}

func TestASentBillKeepsItsMonthlyLines(t *testing.T) {
	m := newMonthly(t, "mini_apartment")
	m.draftOn(t, "2026-12-19")
	var period string
	testkit.Must(t, db.WithOrg(testkit.Ctx, m.w.Pool, m.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id from billing_period where reservation_id = $1 and seq = 2`, m.res).Scan(&period)
	}))
	m.desk.Do("POST", "/api/billing-periods/"+period+"/statement", &m.w.A1, `{}`).Want(t, 204)
	m.w.Advance(48 * time.Hour) // month 1 has started
	m.end(t, m.charges(t)["Internet"]).Want(t, 204)
	m.add(t, `{"description":"Parking","quantity":1,"price":3000}`).Want(t, 201)
	m.draftOn(t, "2026-12-20")
	m.wantBilled(t, "1 Internet 1500", "2 Internet 1500")
}

func TestCancellingTakesUnsentMonthlyLinesOffTheFolio(t *testing.T) {
	m := newMonthly(t, "mini_apartment")
	m.draftOn(t, "2026-11-23")
	m.desk.Do("POST", "/api/reservations/"+m.res+"/cancel", &m.w.A1, `{}`).Want(t, 204)
	m.desk.Do("GET", "/api/reservations/"+m.res+"/folio", &m.w.A1, "").Want(t, 200)
	m.wantBilled(t)
}

func TestMonthlyChargesAreCheckedAndStayInTheirOrganization(t *testing.T) {
	m := newMonthly(t, "mini_apartment")
	for _, bad := range []string{`{"description":"","quantity":1,"price":1}`, `{"description":"x","quantity":0,"price":1}`, `{"description":"x","quantity":1,"price":0}`} {
		m.add(t, bad).Want(t, 400)
	}
	path := "/api/reservations/" + m.res + "/recurring-charges"
	m.keeper.Do("GET", path, &m.w.A1, "").Want(t, 403)
	m.keeper.Do("POST", path, &m.w.A1, `{"description":"x","quantity":1,"price":1}`).Want(t, 403)
	testkit.Must(t, db.WithOrg(testkit.Ctx, m.w.Pool, m.w.OrgB, func(tx pgx.Tx) error {
		var n int
		testkit.Must(t, tx.QueryRow(testkit.Ctx, `select count(*) from recurring_charge`).Scan(&n))
		if n != 0 {
			t.Errorf("another organization sees %d charges", n)
		}
		return nil
	}))
}

func TestAPerMonthExtraIsChargedOnEveryBillOfALongStay(t *testing.T) {
	m := newMonthly(t, "all_in")
	extra := idFrom(t, m.owner.Do("POST", "/api/extras", &m.w.A1, `{"name":"Laundry plan","kind":"service","unit":"per_month","price":2000,"cost":500}`).Want(t, 201))
	m.desk.Do("POST", "/api/reservations/"+m.res+"/extras", &m.w.A1, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, extra)).Want(t, 201)
	m.wantBilled(t)
	m.draftOn(t, "2026-11-23")
	m.draftOn(t, "2026-12-23")
	m.wantBilled(t, "1 Laundry plan 2000", "2 Laundry plan 2000")
	var sales, amount, cost int
	testkit.Must(t, db.WithOrg(testkit.Ctx, m.w.Pool, m.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*), sum(amount), sum(cost) from extra_sale where extra_id = $1`, extra).Scan(&sales, &amount, &cost)
	}))
	if sales != 2 || amount != 4000 || cost != 1000 {
		t.Fatalf("sales = %d, amount %d, cost %d", sales, amount, cost)
	}
}

func TestAPerMonthExtraNeedsALongStay(t *testing.T) {
	m := newMonthly(t, "all_in")
	w := m.w
	extra := idFrom(t, m.owner.Do("POST", "/api/extras", &w.A1, `{"name":"Parking","kind":"service","unit":"per_month","price":3000}`).Want(t, 201))
	rp := idFrom(t, m.owner.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, m.rt)).Want(t, 201))
	m.owner.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2026-12-01","price":10000}`, rp)).Want(t, 200)
	short := idFrom(t, m.desk.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(
		`{"guest":{"name":"Mai Pham"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-24","to":"2026-11-26","adults":1,"children":0}]}`, m.rt, rp)).Want(t, 201))
	m.desk.Do("POST", "/api/reservations/"+short+"/extras", &w.A1, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, extra)).Want(t, 400)
}
