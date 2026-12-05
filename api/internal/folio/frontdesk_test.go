package folio_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

func today(h *hotel) string { return h.w.Now.Format("2006-01-02") }

func TestEndOfDayTotalsByMethodAndPerson(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":5000}`).Want(t, 201)
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"card_terminal","amount":3000}`).Want(t, 201)
	r := h.desk.Do("GET", "/api/end-of-day?day="+today(h), &h.prop, "").Want(t, 200)
	var v struct {
		Total        int64 `json:"total"`
		ExpectedCash int64 `json:"expectedCash"`
		ByMethod     []struct {
			Method string `json:"method"`
			Amount int64  `json:"amount"`
		} `json:"byMethod"`
		ByPerson []struct {
			Name   string `json:"name"`
			Amount int64  `json:"amount"`
		} `json:"byPerson"`
		Close *json.RawMessage `json:"close"`
	}
	must(t, json.Unmarshal([]byte(r.Body), &v))
	if v.Total != 8000 || v.ExpectedCash != 5000 || len(v.ByMethod) != 2 || len(v.ByPerson) != 1 || v.ByPerson[0].Amount != 8000 || v.Close != nil {
		t.Fatalf("end of day = %+v", v)
	}
}

func TestClosingTheDayLocksPaymentsUntilAManagerReopens(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	pay := func() testkit.Reply {
		return h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":1000}`)
	}
	pay().Want(t, 201)
	day := today(h)
	h.desk.Do("POST", "/api/end-of-day/close", &h.prop, fmt.Sprintf(`{"day":%q,"counted":900}`, day)).Want(t, 400, "note")
	h.desk.Do("POST", "/api/end-of-day/close", &h.prop, fmt.Sprintf(`{"day":%q,"counted":900,"note":"Change given from the tin"}`, day)).Want(t, 204)
	h.desk.Do("POST", "/api/end-of-day/close", &h.prop, fmt.Sprintf(`{"day":%q,"counted":1000}`, day)).Want(t, 409)
	pay().Want(t, 409, "closed")
	h.desk.Do("POST", "/api/end-of-day/reopen", &h.prop, fmt.Sprintf(`{"day":%q}`, day)).Want(t, 403)
	h.mgr.Do("POST", "/api/end-of-day/reopen", &h.prop, fmt.Sprintf(`{"day":%q,"reason":"Card payment missing"}`, day)).Want(t, 204)
	pay().Want(t, 201)
}

func TestCancelPreviewShowsFeeAndRefund(t *testing.T) {
	h := newHotel(t)
	strict := idOf(t, h.mgr.Do("POST", "/api/rate-plans", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Strict","freeCancelUntilDays":2,"freeCancelUntilTime":"18:00","lateCancelPenalty":"first_night"}`, h.rt)).Want(t, 201))
	h.mgr.Do("PUT", "/api/rates", &h.prop, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":10000}`, strict)).Want(t, 200)
	res := idOf(t, h.desk.Do("POST", "/api/reservations", &h.prop, fmt.Sprintf(`{"guest":{"name":"Mai Pham","email":"mai@hotel.com"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-10","to":"2026-12-12","adults":1,"children":0}]}`, h.rt, strict)).Want(t, 201))
	type pv struct {
		Fee, Paid, Refund, Owed int64
		Free                    bool
	}
	get := func() pv {
		var v pv
		must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/cancel-preview", &h.prop, "").Want(t, 200).Body), &v))
		return v
	}
	if v := get(); !v.Free || v.Fee != 0 {
		t.Fatalf("early cancel should be free: %+v", v)
	}
	h.w.Advance(16*24*time.Hour + 2*time.Hour) // the 9th, after the 8th at 18:00
	f := h.folio(h.desk, res)
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":4000}`).Want(t, 201)
	if v := get(); v.Free || v.Fee != 10000 || v.Paid != 4000 || v.Owed != 6000 || v.Refund != 0 {
		t.Fatalf("late cancel, part paid: %+v", v)
	}
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":16000}`).Want(t, 201)
	if v := get(); v.Fee != 10000 || v.Refund != 10000 || v.Owed != 0 {
		t.Fatalf("late cancel, over paid: %+v", v)
	}
}

func TestLateCheckOutShowsAndChargesTheFee(t *testing.T) {
	h := newHotel(t)
	must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update property set late_checkout_fee = 3000 where id = $1`, h.prop)
		return err
	}))
	res := h.reservation()
	h.mgr.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, h.roomID())).Want(t, 204)
	h.w.Advance(17 * 24 * time.Hour)
	h.desk.Do("POST", "/api/reservations/"+res+"/check-in", &h.prop, "").Want(t, 204)
	preview := func() (late bool, fee int64) {
		var v struct {
			Late   bool
			Fee    int64
			Cutoff string
		}
		must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/check-out-preview", &h.prop, "").Want(t, 200).Body), &v))
		if v.Cutoff != "12:00" {
			t.Fatalf("cutoff %q", v.Cutoff)
		}
		return v.Late, v.Fee
	}
	h.w.Advance(2*24*time.Hour - 2*time.Hour) // the clock starts at 12:00, so this is the departure day at 10:00
	if late, _ := preview(); late {
		t.Fatal("10:00 is before the cut-off")
	}
	h.w.Advance(4 * time.Hour) // 14:00
	if late, fee := preview(); !late || fee != 3000 {
		t.Fatalf("late %v fee %d", late, fee)
	}
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	f := h.folio(h.desk, res)
	if len(f.Lines) != 3 || f.Lines[2].UnitPrice != 3000 || f.Total != 23000 {
		t.Fatalf("folio after late check-out: %+v", f)
	}
}

func TestCheckOutRulesAndPerBookingWaiver(t *testing.T) {
	h := newHotel(t)
	h.desk.Do("GET", "/api/checkout-rules", &h.prop, "").Want(t, 403)
	h.mgr.Do("PUT", "/api/checkout-rules", &h.prop, `{"cutoff":"25:00","fee":10}`).Want(t, 400)
	h.mgr.Do("PUT", "/api/checkout-rules", &h.prop, `{"cutoff":"11:00","fee":3000}`).Want(t, 204)
	var rules struct {
		Cutoff string `json:"cutoff"`
		Fee    int64  `json:"fee"`
	}
	must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/checkout-rules", &h.prop, "").Want(t, 200).Body), &rules))
	if rules.Cutoff != "11:00" || rules.Fee != 3000 {
		t.Fatalf("rules %+v", rules)
	}

	res := h.reservation()
	h.desk.Do("POST", "/api/reservations/"+res+"/waive-late-fee", &h.prop, `{"reason":"Flight delayed"}`).Want(t, 403)
	h.mgr.Do("POST", "/api/reservations/"+res+"/waive-late-fee", &h.prop, `{"reason":" "}`).Want(t, 400)
	h.mgr.Do("POST", "/api/reservations/"+res+"/waive-late-fee", &h.prop, `{"reason":"Flight delayed"}`).Want(t, 204)

	h.mgr.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, h.roomID())).Want(t, 204)
	h.w.Advance(17 * 24 * time.Hour)
	h.desk.Do("POST", "/api/reservations/"+res+"/check-in", &h.prop, "").Want(t, 204)
	h.w.Advance(2*24*time.Hour + 4*time.Hour) // well after the cut-off on the departure day
	var v struct{ Late, Waived bool }
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/check-out-preview", &h.prop, "").Want(t, 200).Body), &v))
	if v.Late || !v.Waived {
		t.Fatalf("preview %+v", v)
	}
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	if f := h.folio(h.desk, res); len(f.Lines) != 2 {
		t.Fatalf("a waived fee must not reach the folio: %+v", f)
	}
}

func TestEndOfDayPersonTotalsAreAfterRefundsLikeTheHeadline(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	p := idOf(t, h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":5000}`).Want(t, 201))
	idOf(t, h.desk.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":2000,"reason":"unhappy"}`).Want(t, 201))
	res := h.desk.Do("GET", "/api/end-of-day?day="+today(h), &h.prop, "").Want(t, 200)
	var v struct {
		Total    int64 `json:"total"`
		ByPerson []struct {
			Amount int64 `json:"amount"`
		} `json:"byPerson"`
	}
	must(t, json.Unmarshal([]byte(res.Body), &v))
	if v.Total != 3000 || len(v.ByPerson) != 1 || v.ByPerson[0].Amount != 3000 {
		t.Fatalf("end of day = %+v", v)
	}
}

func TestEndOfDayTotalsEqualPayments(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":5000}`).Want(t, 201)
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"card_terminal","amount":3000}`).Want(t, 201)
	p := idOf(t, h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":1000}`).Want(t, 201))
	h.desk.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":400,"reason":"unhappy"}`).Want(t, 201)

	day := today(h)
	to := h.w.Now.Add(24 * time.Hour).Format("2006-01-02")
	var eod struct {
		Total int64 `json:"total"`
	}
	var list struct{ Totals map[string]int64 }
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/end-of-day?day="+day, &h.prop, "").Want(t, 200).Body), &eod))
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/payments?from="+day+"&to="+to, &h.prop, "").Want(t, 200).Body), &list))
	var sum int64
	for _, v := range list.Totals {
		sum += v
	}
	if eod.Total != sum || sum != 8600 {
		t.Fatalf("End of day total %d, Payments total %d, want both 8600", eod.Total, sum)
	}
}

func TestCashCountDifferenceNeedsReason(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":1000}`).Want(t, 201)
	day := today(h)
	h.desk.Do("POST", "/api/end-of-day/close", &h.prop, fmt.Sprintf(`{"day":%q,"counted":900,"note":"  "}`, day)).Want(t, 400)
	h.desk.Do("POST", "/api/end-of-day/close", &h.prop, fmt.Sprintf(`{"day":%q,"counted":900,"note":"Change from the tin"}`, day)).Want(t, 204)

	// A closed day opens again only with a reason, and the close stays in the audit log.
	h.mgr.Do("POST", "/api/end-of-day/reopen", &h.prop, fmt.Sprintf(`{"day":%q}`, day)).Want(t, 400)
	h.mgr.Do("POST", "/api/end-of-day/reopen", &h.prop, fmt.Sprintf(`{"day":%q,"reason":"Late card payment missing"}`, day)).Want(t, 204)
	var n int
	must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from audit_log where action in ('day.closed','day.reopened')`).Scan(&n)
	}))
	if n != 2 {
		t.Fatalf("audit entries for close and reopen: %d, want 2", n)
	}
}

func TestPaymentListSaysHowMuchWasRefunded(t *testing.T) {
	h := newHotel(t)
	f := h.folio(h.desk, h.reservation())
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":5000}`).Want(t, 201)
	p := idOf(t, h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.prop, `{"method":"cash","amount":3000}`).Want(t, 201))
	h.desk.Do("POST", "/api/payments/"+p+"/refunds", &h.prop, `{"amount":400,"reason":"unhappy"}`).Want(t, 201)
	day := today(h)
	var list struct {
		Payments []struct {
			Amount, Refunded int64
		}
	}
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/payments?from="+day+"&to="+h.w.Now.Add(24*time.Hour).Format("2006-01-02"), &h.prop, "").Want(t, 200).Body), &list))
	var got []int64
	for _, x := range list.Payments {
		got = append(got, x.Refunded)
	}
	if len(got) != 2 || got[0]+got[1] != 400 {
		t.Fatalf("refunded per payment = %v, want 400 on one of two payments", got)
	}
}
