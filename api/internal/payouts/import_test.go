package payouts_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/payouts"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

type day struct {
	Date                    string
	Gross, Refunds, Net     int64
	Fees, StillToCome, Late int64
	Imported                bool
}

// stripeDay takes 20000 by card on the fixed day 2026-11-23 and refunds 3000, so the net is 17000.
func stripeDay(t *testing.T) (w *testkit.World, mgr, desk *testkit.Person, prop uuid.UUID) {
	w = testkit.New(t, rooms.Mount, booking.Mount, folio.Mount, payouts.Mount)
	prop = w.A1
	mgr = w.Member(w.OrgA, &w.A1, "manager")
	desk = w.Member(w.OrgA, &w.A1, "front_desk")
	rt := idOf(t, mgr.Do("POST", "/api/room-types", &prop, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	mgr.Do("POST", "/api/rooms", &prop, fmt.Sprintf(`{"roomTypeId":%q,"number":"101","floor":1}`, rt)).Want(t, 201)
	rp := idOf(t, mgr.Do("POST", "/api/rate-plans", &prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, rt)).Want(t, 201))
	mgr.Do("PUT", "/api/rates", &prop, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":10000}`, rp)).Want(t, 200)
	res := idOf(t, desk.Do("POST", "/api/reservations", &prop, fmt.Sprintf(`{"guest":{"name":"Mai"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":2,"children":0}]}`, rt, rp)).Want(t, 201))
	var view struct{ FolioID string }
	testkit.Must(t, json.Unmarshal([]byte(desk.Do("GET", "/api/reservations/"+res+"/folio", &prop, "").Want(t, 200).Body), &view))
	pay := idOf(t, desk.Do("POST", "/api/folios/"+view.FolioID+"/payments", &prop, `{"method":"card_terminal","amount":20000}`).Want(t, 201))
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update payment set provider = 'stripe' where id = $1`, pay)
		return err
	}))
	desk.Do("POST", "/api/payments/"+pay+"/refunds", &prop, `{"amount":3000,"reason":"wrong amount"}`).Want(t, 201)
	return
}

func days(t *testing.T, mgr *testkit.Person, prop *uuid.UUID) []day {
	t.Helper()
	var rows []day
	testkit.Must(t, json.Unmarshal([]byte(mgr.Do("GET", "/api/payouts?from=2026-11-01&to=2026-12-31", prop, "").Want(t, 200).Body), &rows))
	return rows
}

func TestImportedPayoutsFillFeesStillToComeAndLate(t *testing.T) {
	_, mgr, _, prop := stripeDay(t)
	if r := days(t, mgr, &prop); len(r) != 1 || r[0].Imported || r[0].Fees != 0 {
		t.Fatalf("before an import the row has no settlement figures: %+v", r)
	}
	line := `{"provider":"stripe","currency":"USD","lines":[{"reference":"po_1","forDate":"2026-11-23","expectedOn":"2026-11-20","amount":16000,"fee":1000}]}`
	mgr.Do("POST", "/api/payouts/import", &prop, line).Want(t, 200)
	r := days(t, mgr, &prop)
	if len(r) != 1 || !r[0].Imported || r[0].Fees != 1000 || r[0].StillToCome != 16000 || r[0].Late != 16000 {
		t.Fatalf("an unpaid payout past its date is still to come and late: %+v", r)
	}
	// the same report again, now marked paid, replaces the line and does not count twice
	paid := `{"provider":"stripe","currency":"USD","lines":[{"reference":"po_1","forDate":"2026-11-23","expectedOn":"2026-11-20","paidOn":"2026-11-22","amount":16000,"fee":1000}]}`
	mgr.Do("POST", "/api/payouts/import", &prop, paid).Want(t, 200)
	r = days(t, mgr, &prop)
	if r[0].Fees != 1000 || r[0].StillToCome != 0 || r[0].Late != 0 {
		t.Fatalf("a paid payout is neither still to come nor late: %+v", r)
	}
	// a payout not due yet is still to come but not late
	soon := `{"provider":"stripe","currency":"USD","lines":[{"reference":"po_2","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":500,"fee":10}]}`
	mgr.Do("POST", "/api/payouts/import", &prop, soon).Want(t, 200)
	r = days(t, mgr, &prop)
	if r[0].Fees != 1010 || r[0].StillToCome != 500 || r[0].Late != 0 {
		t.Fatalf("a payout not due yet: %+v", r)
	}
}

func TestImportRefusesBadReports(t *testing.T) {
	_, mgr, desk, prop := stripeDay(t)
	ok := `{"provider":"stripe","currency":"USD","lines":[{"reference":"po_1","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":1,"fee":0}]}`
	desk.Do("POST", "/api/payouts/import", &prop, ok).Want(t, 403)
	for _, bad := range []string{
		`{"provider":"stripe","currency":"USD","lines":[]}`,
		`{"provider":"","currency":"USD","lines":[{"reference":"a","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":1,"fee":0}]}`,
		`{"provider":"stripe","currency":"USD","lines":[{"reference":"","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":1,"fee":0}]}`,
		`{"provider":"stripe","currency":"USD","lines":[{"reference":"a","forDate":"nope","expectedOn":"2026-11-25","amount":1,"fee":0}]}`,
		`{"provider":"stripe","currency":"USD","lines":[{"reference":"a","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":-1,"fee":0}]}`,
		`{"provider":"stripe","currency":"USD","lines":[{"reference":"a","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":1.5,"fee":0}]}`,
		`{"provider":"stripe","currency":"USD","lines":[{"reference":"a","kind":"gift","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":1,"fee":0}]}`,
	} {
		mgr.Do("POST", "/api/payouts/import", &prop, bad).Want(t, 400)
	}
	// one bad line saves nothing from the report
	mixed := `{"provider":"stripe","currency":"USD","lines":[{"reference":"a","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":1,"fee":0},{"reference":"b","forDate":"x","expectedOn":"2026-11-25","amount":1,"fee":0}]}`
	mgr.Do("POST", "/api/payouts/import", &prop, mixed).Want(t, 400)
	if r := days(t, mgr, &prop); r[0].Imported {
		t.Fatalf("a refused report left a line behind: %+v", r)
	}
}

func TestCommissionBillsListUnpaidAlwaysAndPaidInRange(t *testing.T) {
	_, mgr, _, prop := stripeDay(t)
	rep := `{"provider":"booking.com","currency":"USD","lines":[
	 {"reference":"inv_oct","kind":"commission","forDate":"2026-10-31","expectedOn":"2026-11-15","amount":45000,"fee":0},
	 {"reference":"inv_nov","kind":"commission","forDate":"2026-11-30","expectedOn":"2026-12-15","amount":52000,"fee":0},
	 {"reference":"inv_sep","kind":"commission","forDate":"2026-09-30","expectedOn":"2026-10-15","paidOn":"2026-10-14","amount":40000,"fee":0}]}`
	mgr.Do("POST", "/api/payouts/import", &prop, rep).Want(t, 200)
	var bills []struct {
		Provider, Reference, DueOn, PaidOn string
		Amount                             int64
		Late                               bool
	}
	testkit.Must(t, json.Unmarshal([]byte(mgr.Do("GET", "/api/payouts/bills?from=2026-11-01&to=2026-12-31", &prop, "").Want(t, 200).Body), &bills))
	if len(bills) != 2 || bills[0].Reference != "inv_oct" || !bills[0].Late || bills[1].Reference != "inv_nov" || bills[1].Late {
		t.Fatalf("an old unpaid bill is late, a bill due next month is not, a paid bill out of range is hidden: %+v", bills)
	}
	// commission lines are not card payouts, so they never change the day rows
	if r := days(t, mgr, &prop); len(r) != 1 || r[0].Fees != 0 || r[0].Imported {
		t.Fatalf("commission leaked into the payout rows: %+v", r)
	}
}

func TestPayoutRowsStayInTheirOwnHotel(t *testing.T) {
	w, mgr, _, prop := stripeDay(t)
	mgr.Do("POST", "/api/payouts/import", &prop, `{"provider":"stripe","currency":"USD","lines":[{"reference":"po_1","forDate":"2026-11-23","expectedOn":"2026-11-25","amount":1,"fee":0}]}`).Want(t, 200)
	other := w.Member(w.OrgB, &w.B1, "manager")
	if rows := days(t, other, &w.B1); len(rows) != 0 {
		t.Fatalf("another organization sees these rows: %+v", rows)
	}
}
