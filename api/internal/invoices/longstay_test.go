package invoices_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/invoices"
	"hotelpms/api/internal/longstay"
)

type month struct {
	ID    string
	Total int64
	Owed  int64
}

type monthsFolio struct {
	FolioID  string
	LongStay struct {
		Periods               []month
		OtherTotal, OtherOwed int64
	}
}

// flat books 60 nights at 140000 a month, so the stay has two monthly bills.
func flat(t *testing.T, p invoices.Provider) (*hotel, string) {
	t.Helper()
	h := newHotelMount(t, func(mux *http.ServeMux, d httpx.Deps) {
		invoices.MountWith(p)(mux, d)
		longstay.Mount(mux, d)
	})
	h.setSeller(t)
	var plan struct{ RatePlanID string }
	body := h.mgr.Do("PUT", "/api/long-stay-plans/new", &h.prop, fmt.Sprintf(
		`{"roomTypeId":%q,"name":"Monthly","model":"all_in","monthlyRent":140000,"deposit":0,"depositMonths":0,"cleaningFee":0,"cleanEveryDays":0,"cleanVisitPrice":0,"dueDays":0,"includes":""}`, h.rt)).Want(t, 201).Body
	must(t, json.Unmarshal([]byte(body), &plan))
	r := h.desk.Do("POST", "/api/reservations", &h.prop, fmt.Sprintf(`{"guest":{"name":"Ana Reyes","email":"ana@hotel.com"},
		"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-22","adults":2,"children":0}]}`, h.rt, plan.RatePlanID)).Want(t, 201)
	return h, id(t, r.Body)
}

func (h *hotel) months(t *testing.T, res string) (f monthsFolio) {
	t.Helper()
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200).Body), &f))
	return f
}

func (h *hotel) send(t *testing.T, period string) {
	t.Helper()
	h.desk.Do("POST", "/api/billing-periods/"+period+"/statement", &h.prop, `{}`).Want(t, 204)
}

func forMonth(period string) string { return `{"billingPeriodId":"` + period + `",` + buyer[1:] }

func (h *hotel) invoiceOf(t *testing.T, folio, period string) invoice {
	t.Helper()
	var out struct{ Invoice *invoice }
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/folios/"+folio+"/invoice?billingPeriodId="+period, &h.prop, "").Want(t, 200).Body), &out))
	if out.Invoice == nil {
		t.Fatalf("no invoice for period %q", period)
	}
	return *out.Invoice
}

func TestEachPaidMonthGetsItsOwnInvoice(t *testing.T) {
	h, res := flat(t, invoices.Manual{})
	f := h.months(t, res)
	url := "/api/folios/" + f.FolioID + "/invoice"
	one, two := f.LongStay.Periods[0].ID, f.LongStay.Periods[1].ID
	h.pay(t, f.FolioID, 140000)
	h.desk.Do("POST", url, &h.prop, forMonth(one)).Want(t, 409, "month_not_settled") // not sent yet
	h.send(t, one)
	h.send(t, two)
	h.desk.Do("POST", url, &h.prop, forMonth(two)).Want(t, 409, "month_not_settled") // month 1 takes the money
	h.desk.Do("POST", url, &h.prop, forMonth(one)).Want(t, 201)
	h.desk.Do("POST", url, &h.prop, forMonth(one)).Want(t, 409, "already_invoiced")
	h.pay(t, f.FolioID, 140000)
	h.desk.Do("POST", url, &h.prop, forMonth(two)).Want(t, 201)
	first, second := h.invoiceOf(t, f.FolioID, one), h.invoiceOf(t, f.FolioID, two)
	if first.Number != 1 || second.Number != 2 || first.Total != 140000 || second.Total != 140000 || len(first.Lines) != 1 || len(second.Lines) != 1 {
		t.Fatalf("%+v %+v", first, second)
	}
	h.mgr.Do("POST", "/api/invoices/"+first.ID+"/fix", &h.prop, buyer).Want(t, 201)
	if fixed := h.invoiceOf(t, f.FolioID, one); fixed.Number != 3 || fixed.Total != 140000 || len(fixed.Lines) != 1 {
		t.Fatalf("the fix must stay on its month: %+v", fixed)
	}
	h.desk.Do("POST", url, &h.prop, forMonth(h.prop.String())).Want(t, 404)
}

// Payments settle the oldest bill first even when the desk took the money for an extra, so an
// invoice also needs every charge outside the monthly bills to be paid.
func TestMoneyPaidForAnExtraDoesNotPayAMonth(t *testing.T) {
	h, res := flat(t, invoices.Manual{})
	f := h.months(t, res)
	url := "/api/folios/" + f.FolioID + "/invoice"
	one, two := f.LongStay.Periods[0].ID, f.LongStay.Periods[1].ID
	h.send(t, one)
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/lines", &h.prop, `{"kind":"extra","description":"Airport car","quantity":1,"unitPrice":30000}`).Want(t, 201)
	h.pay(t, f.FolioID, 140000)
	h.desk.Do("POST", url, &h.prop, forMonth(one)).Want(t, 409, "month_not_settled")
	if g := h.months(t, res).LongStay; g.Periods[0].Owed != 30000 || g.OtherTotal != 30000 || g.OtherOwed != 30000 {
		t.Fatalf("owed %+v", g)
	}
	h.pay(t, f.FolioID, 30000)
	h.desk.Do("POST", url, &h.prop, forMonth(one)).Want(t, 201)
	// The other charges have their own invoice, with no month on it.
	h.desk.Do("POST", url, &h.prop, buyer).Want(t, 201)
	if other := h.invoiceOf(t, f.FolioID, ""); other.Total != 30000 || len(other.Lines) != 1 {
		t.Fatalf("other charges: %+v", other)
	}
	h.send(t, two)
	h.desk.Do("POST", url, &h.prop, forMonth(two)).Want(t, 409, "month_not_settled")
	h.pay(t, f.FolioID, 140000)
	h.desk.Do("POST", url, &h.prop, forMonth(two)).Want(t, 201)
}

func TestARefusedMonthStaysListedWithItsOwnTotal(t *testing.T) {
	p := &flaky{}
	h, res := flat(t, p)
	f := h.months(t, res)
	url := "/api/folios/" + f.FolioID + "/invoice"
	one, two := f.LongStay.Periods[0].ID, f.LongStay.Periods[1].ID
	h.send(t, one)
	h.send(t, two)
	h.pay(t, f.FolioID, 280000)
	p.fails = 1
	h.desk.Do("POST", url, &h.prop, forMonth(one)).Want(t, 502)
	h.desk.Do("POST", url, &h.prop, forMonth(two)).Want(t, 201)
	var list []struct {
		Total           int64
		BillingPeriodID string
	}
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/invoices?status=refused", &h.prop, "").Want(t, 200).Body), &list))
	if len(list) != 1 || list[0].Total != 140000 || list[0].BillingPeriodID != one {
		t.Fatalf("refused = %+v", list)
	}
}
