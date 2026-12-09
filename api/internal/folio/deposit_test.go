package folio_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/testkit"
)

type depositView struct {
	FolioID              string
	Total, Paid, Balance int64
	Payments             []struct{ ID, Method string }
	LongStay             struct {
		Deposit struct{ Due, Held, Waiting, Applied, Returned, Back int64 }
	}
}

type dayView struct {
	Total, ExpectedCash, DepositsTaken, DepositsReturned int64
	PaymentCount                                         int
}

func (h *hotel) deposit(res string) (v depositView) {
	h.w.T.Helper()
	must(h.w.T, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(h.w.T, 200).Body), &v))
	return v
}

func (h *hotel) day() (v dayView) {
	h.w.T.Helper()
	must(h.w.T, json.Unmarshal([]byte(h.desk.Do("GET", "/api/end-of-day?day="+today(h), &h.prop, "").Want(h.w.T, 200).Body), &v))
	return v
}

func (h *hotel) held(res string) (held int64) {
	h.w.T.Helper()
	must(h.w.T, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) (err error) {
		held, err = longstay.Held(testkit.Ctx, tx, uuid.MustParse(res))
		return err
	}))
	return held
}

func (h *hotel) takeDeposit(res, method string, amount int64) string {
	h.w.T.Helper()
	return idOf(h.w.T, h.desk.Do("POST", "/api/reservations/"+res+"/deposit", &h.prop, fmt.Sprintf(`{"method":%q,"amount":%d}`, method, amount)).Want(h.w.T, 201))
}

func money(amount int64, reason string) string {
	return fmt.Sprintf(`{"amount":%d,"reason":%q}`, amount, reason)
}

func TestADepositNeverChangesTheBalanceOrTheTakenTotal(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-12-01", "2026-12-31")
	before := h.deposit(res)
	if before.LongStay.Deposit.Due != 140000 || before.LongStay.Deposit.Held != 0 {
		t.Fatalf("before: %+v", before.LongStay.Deposit)
	}
	h.takeDeposit(res, "cash", 140000)

	v := h.deposit(res)
	if v.Balance != before.Balance || v.Paid != 0 || len(v.Payments) != 0 || v.LongStay.Deposit.Held != 140000 || h.held(res) != 140000 {
		t.Fatalf("after: %+v held %d", v, h.held(res))
	}
	// Cash in the drawer is counted, but a deposit is not money taken.
	if d := h.day(); d.Total != 0 || d.PaymentCount != 0 || d.DepositsTaken != 140000 || d.ExpectedCash != 140000 {
		t.Fatalf("end of day: %+v", d)
	}
	var list struct {
		Payments []any
		Totals   map[string]int64
	}
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/payments?from="+today(h)+"&to=2026-11-24", &h.prop, "").Want(t, 200).Body), &list))
	if len(list.Payments) != 0 || list.Totals["cash"] != 0 {
		t.Fatalf("payments list: %+v", list)
	}
}

func TestApplyingADepositPaysTheBillAndCannotExceedWhatIsHeld(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-12-01", "2026-12-31")
	h.takeDeposit(res, "cash", 100000)
	url := "/api/reservations/" + res + "/deposit/apply"
	balance := h.deposit(res).Balance

	h.desk.Do("POST", url, &h.prop, `{"amount":40000,"reason":"Broken lamp","use":"damage"}`).Want(t, 403)
	h.mgr.Do("POST", url, &h.prop, money(40000, "")).Want(t, 400)
	h.mgr.Do("POST", url, &h.prop, money(100001, "Rent")).Want(t, 409, "deposit_too_large")
	h.mgr.Do("POST", url, &h.prop, money(40000, "Broken lamp")).Want(t, 201)

	v := h.deposit(res)
	if v.Balance != balance-40000 || h.held(res) != 60000 || v.LongStay.Deposit.Held != 60000 || v.LongStay.Deposit.Applied != 40000 {
		t.Fatalf("after apply: %+v held %d", v, h.held(res))
	}
	if d := h.day(); d.Total != 0 || d.PaymentCount != 0 || d.ExpectedCash != 100000 {
		t.Fatalf("end of day: %+v", d)
	}
	// The money was never in the drawer twice, so the applied payment cannot be refunded.
	h.mgr.Do("POST", "/api/payments/"+v.Payments[0].ID+"/refunds", &h.prop, money(1, "x")).Want(t, 400)

	// No more than the bill, even when more is held.
	pay(t, h, v.FolioID, int(v.Balance-1000))
	h.mgr.Do("POST", url, &h.prop, money(1001, "Rent")).Want(t, 409, "deposit_too_large")
	h.mgr.Do("POST", url, &h.prop, money(1000, "Rent")).Want(t, 201)
}

func TestWhoMayUseADepositFollowsTheLongStayRules(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-12-01", "2026-12-31")
	h.takeDeposit(res, "cash", 100000)
	url := "/api/reservations/" + res + "/deposit/apply"
	spend := func(use string) string { return `{"amount":1000,"reason":"Why","use":"` + use + `"}` }

	h.desk.Do("POST", url, &h.prop, spend("bill")).Want(t, 201)
	h.desk.Do("POST", url, &h.prop, spend("damage")).Want(t, 403)
	h.desk.Do("POST", url, &h.prop, spend("gift")).Want(t, 400)
	h.mgr.Do("POST", url, &h.prop, spend("damage")).Want(t, 201)
	h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200, `"uses":["bill"]`)
	h.mgr.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200, `"uses":["bill","damage"]`)

	h.owner.Do("PUT", "/api/long-stay/rules", &h.prop, `{"depositUseRoles":["owner"],"depositDamageRoles":["owner","front_desk"]}`).Want(t, 204)
	h.desk.Do("POST", url, &h.prop, spend("bill")).Want(t, 403)
	h.desk.Do("POST", url, &h.prop, spend("damage")).Want(t, 201)
	h.mgr.Do("POST", url, &h.prop, spend("damage")).Want(t, 403)
}

func TestADepositRefundAboveTheRoleLimitWaits(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-12-01", "2026-12-31")
	first := h.takeDeposit(res, "cash", 5000)
	h.takeDeposit(res, "cash", 5000)
	url := "/api/reservations/" + res + "/deposit/refund"

	h.desk.Do("POST", url, &h.prop, money(10001, "Deposit return")).Want(t, 409, "deposit_too_large")
	// Each payment is within the desk limit of 5000, the deposit as a whole is not.
	h.desk.Do("POST", url, &h.prop, money(10000, "Deposit return")).Want(t, 201, `"status":"pending"`)
	v := h.deposit(res)
	if v.LongStay.Deposit.Held != 5000 || v.LongStay.Deposit.Waiting != 5000 || v.LongStay.Deposit.Returned != 5000 || h.held(res) != 0 {
		t.Fatalf("waiting: %+v held %d", v.LongStay.Deposit, h.held(res))
	}
	h.mgr.Do("POST", "/api/reservations/"+res+"/deposit/apply", &h.prop, money(1, "Rent")).Want(t, 409, "deposit_too_large")
	h.mgr.Do("POST", "/api/payments/"+first+"/refunds", &h.prop, money(1, "again")).Want(t, 409, "refund_too_large")

	var waiting struct {
		PendingRefunds []struct{ ID, AskedBy string }
	}
	must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/payments?from="+today(h)+"&to=2026-11-24", &h.prop, "").Want(t, 200).Body), &waiting))
	if waiting.PendingRefunds[0].AskedBy == "" {
		t.Fatal("the waiting refund does not say who asked")
	}
	h.mgr.Do("POST", "/api/refunds/"+waiting.PendingRefunds[0].ID+"/reject", &h.prop, `{"reason":"The guest agreed to a credit"}`).Want(t, 204)
	if h.count(`select count(*) from audit_log where action = 'refund.rejected' and reason = $1`, "The guest agreed to a credit") != 1 {
		t.Fatal("the reason for the rejection was not recorded")
	}
	if h.held(res) != 5000 {
		t.Fatalf("a rejected refund frees the deposit, held %d", h.held(res))
	}
	h.mgr.Do("POST", url, &h.prop, money(5000, "Deposit return")).Want(t, 201, `"status":"done"`)
	if d := h.day(); d.Total != 0 || d.DepositsReturned != 10000 || d.ExpectedCash != 0 || h.held(res) != 0 {
		t.Fatalf("end of day: %+v held %d", d, h.held(res))
	}
}

func TestMoveOutDoesNotRefundTheDeposit(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-11-23", "2026-12-23")
	h.takeDeposit(res, "cash", 140000)
	var room struct{ ID []struct{ ID string } }
	must(t, json.Unmarshal([]byte(`{"ID":`+h.desk.Do("GET", "/api/rooms", &h.prop, "").Want(t, 200).Body+`}`), &room))
	h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, room.ID[0].ID)).Want(t, 204)
	h.desk.Do("POST", "/api/reservations/"+res+"/check-in", &h.prop, `{}`).Want(t, 204)
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, `{"confirm":true}`).Want(t, 204)

	v := h.deposit(res)
	if v.LongStay.Deposit.Held != 140000 || v.LongStay.Deposit.Returned != 0 || v.LongStay.Deposit.Waiting != 0 {
		t.Fatalf("after move out: %+v", v.LongStay.Deposit)
	}
}

// Every other figure of money paid leaves the deposit out too.
func TestADepositIsNotMoneyPaidAnywhereElse(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-11-23", "2026-12-23")
	h.takeDeposit(res, "cash", 140000)

	h.desk.Do("GET", "/api/reservations/"+res+"/stay-state", &h.prop, "").Want(t, 200, `"paid":0`)
	h.desk.Do("GET", "/api/reservations/"+res+"/cancel-preview", &h.prop, "").Want(t, 200, `"paid":0`)
	csv := h.mgr.Do("GET", "/api/reports/reservations.csv?from=2026-11-01&to=2026-12-31", &h.prop, "").Want(t, 200).Body
	if !strings.Contains(csv, ",1400.00,0.00,USD") {
		t.Fatalf("csv: %s", csv)
	}
	h.owner.Do("GET", "/api/group", &h.prop, "").Want(t, 200, `"paid30":0`)
}

func TestAnotherOrganizationCannotReachADeposit(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-12-01", "2026-12-31")
	h.takeDeposit(res, "cash", 100000)
	other := h.w.Member(h.w.OrgB, nil, "owner")
	other.Do("POST", "/api/reservations/"+res+"/deposit", &h.w.B1, `{"method":"cash","amount":1}`).Want(t, 404)
	other.Do("POST", "/api/reservations/"+res+"/deposit/apply", &h.w.B1, money(1, "x")).Want(t, 404)
	other.Do("POST", "/api/reservations/"+res+"/deposit/refund", &h.w.B1, money(1, "x")).Want(t, 404)
	must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgB, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(testkit.Ctx, `select count(*) from deposit_entry`).Scan(&n); err != nil || n != 0 {
			t.Fatalf("org B sees %d entries, %v", n, err)
		}
		return nil
	}))
}
