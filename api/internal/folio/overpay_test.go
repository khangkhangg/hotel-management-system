package folio_test

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/testkit"
)

// The test folio totals 20000, so 25000 is 5000 too much.
func pay2(h *hotel, folioID, body string) testkit.Reply {
	return h.desk.Do("POST", "/api/folios/"+folioID+"/payments", &h.prop, body)
}

func TestAPaymentAboveTheBillIsRefusedUntilTheDeskAcceptsCredit(t *testing.T) {
	h := newHotel(t)
	res := h.reservation()
	f := h.folio(h.desk, res)
	pay2(h, f.FolioID, `{"method":"cash","amount":25000}`).Want(t, 409, `"over_balance"`, `"balance":20000`, `"amount":25000`)
	if v := h.folio(h.desk, res); v.Paid != 0 || v.Balance != 20000 {
		t.Fatalf("refused payment left a trace: %+v", v)
	}
}

func TestAPaymentOfExactlyTheBillOrLessGoesThrough(t *testing.T) {
	h := newHotel(t)
	res := h.reservation()
	f := h.folio(h.desk, res)
	pay2(h, f.FolioID, `{"method":"cash","amount":5000}`).Want(t, 201)
	pay2(h, f.FolioID, `{"method":"cash","amount":15000}`).Want(t, 201)
	if v := h.folio(h.desk, res); v.Balance != 0 {
		t.Fatalf("balance %d", v.Balance)
	}
}

func TestAcceptedCreditIsKeptAsAStayPaymentAndAuditedThenRefundable(t *testing.T) {
	h := newHotel(t)
	res := h.reservation()
	f := h.folio(h.desk, res)
	p := idOf(t, pay2(h, f.FolioID, `{"method":"cash","amount":25000,"acceptCredit":true}`).Want(t, 201))
	if v := h.folio(h.desk, res); v.Balance != -5000 {
		t.Fatalf("balance %d, want -5000", v.Balance)
	}
	var purpose, credit, label, code string
	must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		if err := tx.QueryRow(testkit.Ctx, `select purpose from payment where id = $1`, p).Scan(&purpose); err != nil {
			return err
		}
		if err := tx.QueryRow(testkit.Ctx, `select code from reservation where id = $1`, res).Scan(&code); err != nil {
			return err
		}
		return tx.QueryRow(testkit.Ctx, `select after->>'credit', target_label from audit_log where action = 'payment.recorded' and after->>'paymentId' = $1`, p).Scan(&credit, &label)
	}))
	if label != code {
		t.Fatalf("activity label %q, want the booking code %q", label, code)
	}
	if purpose != "stay" || credit != "5000" {
		t.Fatalf("purpose %q credit %q", purpose, credit)
	}
	h.mgr.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":5000,"reason":"extra back"}`).Want(t, 201)
	if v := h.folio(h.desk, res); v.Balance != 0 {
		t.Fatalf("balance after refund %d", v.Balance)
	}
}

func TestADepositAndDirectAddPaymentStayUnguarded(t *testing.T) {
	h := newHotel(t)
	res := h.reservation()
	h.takeDeposit(res, "cash", 60000)
	f := h.folio(h.desk, res)
	must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := folio.AddPayment(audit.WithWho(testkit.Ctx, audit.Who{UserID: h.desk.ID, OrgID: h.w.OrgA, PropertyID: h.prop, Role: "front_desk"}), tx, h.w.OrgA, h.prop, uuid.MustParse(f.FolioID), h.desk.ID, "cash", 90000, "", time.Now())
		return err
	}))
}

func TestTwoPaymentsAtOnceCannotBothFitTheBill(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	codes := make(chan int, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- pay2(h, f.FolioID, `{"method":"cash","amount":12000}`).Status
		}()
	}
	wg.Wait()
	a, b := <-codes, <-codes
	if !(a == 201 && b == 409 || a == 409 && b == 201) {
		t.Fatalf("statuses %d and %d, want one 201 and one 409", a, b)
	}
}
