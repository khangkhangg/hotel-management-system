package invoices_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/invoices"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

func must(t *testing.T, err error) {
	t.Helper()
	testkit.Must(t, err)
}

type hotel struct {
	w                *testkit.World
	owner, mgr, desk *testkit.Person
	prop             uuid.UUID
	rt, rp           string
	next             int
	seller           bool
}

func newHotel(t *testing.T, p invoices.Provider) *hotel {
	return newHotelMount(t, invoices.MountWith(p))
}

func newHotelMount(t *testing.T, m httpx.Mount) *hotel {
	w := testkit.New(t, rooms.Mount, booking.Mount, folio.MountWith(nil), m)
	h := &hotel{w: w, prop: w.A1}
	h.owner = w.Member(w.OrgA, nil, "owner")
	h.mgr = w.Member(w.OrgA, &w.A1, "manager")
	h.desk = w.Member(w.OrgA, &w.A1, "front_desk")
	r := h.mgr.Do("POST", "/api/room-types", &h.prop, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201)
	h.rt = id(t, r.Body)
	for _, n := range []string{"101", "102", "103"} {
		h.mgr.Do("POST", "/api/rooms", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"number":%q,"floor":1}`, h.rt, n)).Want(t, 201)
	}
	r = h.mgr.Do("POST", "/api/rate-plans", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, h.rt)).Want(t, 201)
	h.rp = id(t, r.Body)
	h.mgr.Do("PUT", "/api/rates", &h.prop, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":10000}`, h.rp)).Want(t, 200)
	return h
}

func id(t *testing.T, body string) string {
	t.Helper()
	var b struct{ ID string }
	must(t, json.Unmarshal([]byte(body), &b))
	return b.ID
}

func (h *hotel) setSeller(t *testing.T) {
	h.owner.Do("PUT", "/api/invoice-settings", &h.prop, `{"legalName":"Sunrise Hotel Co","taxCode":"0312345678","address":"1 Le Loi, District 1","vatPercent":8}`).Want(t, 204)
}

// folioOf books two nights at 10000 (20000 in total) and returns the folio id.
func (h *hotel) folioOf(t *testing.T, name string) string {
	h.next++
	from := fmt.Sprintf("2026-12-%02d", 2*h.next)
	to := fmt.Sprintf("2026-12-%02d", 2*h.next+2)
	r := h.desk.Do("POST", "/api/reservations", &h.prop, fmt.Sprintf(`{"guest":{"name":%q,"email":"g%d@hotel.com"},
		"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":%q,"to":%q,"adults":2,"children":0}]}`, name, h.next, h.rt, h.rp, from, to)).Want(t, 201)
	res := id(t, r.Body)
	var f struct{ FolioID string }
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(t, 200).Body), &f))
	return f.FolioID
}

func (h *hotel) pay(t *testing.T, folioID string, amount int) {
	h.desk.Do("POST", "/api/folios/"+folioID+"/payments", &h.prop, fmt.Sprintf(`{"method":"cash","amount":%d}`, amount)).Want(t, 201)
}

const buyer = `{"buyerName":"Acme Travel Ltd","buyerTaxCode":"0101234567","buyerAddress":"9 Hai Ba Trung, Hanoi","externalNumber":"00000042","externalSeries":"C26TAA"}`

type invoice struct {
	ID              string
	Number          int
	Status          string
	BuyerName       string
	Seller          struct{ LegalName, TaxCode, Address string }
	VatPercent      int
	Currency        string
	Lines           []struct{ Amount, Net, Vat int64 }
	Net, Vat, Total int64
	ExternalNumber  string
	ExternalSeries  string
	VoidReason      string
	FolioID         string `json:"folioId"`
	RefusedReason   string
	ReplacedBy      int
}

func (h *hotel) issue(t *testing.T, folioID string) invoice {
	h.desk.Do("POST", "/api/folios/"+folioID+"/invoice", &h.prop, buyer).Want(t, 201)
	return h.active(t, folioID)
}

func (h *hotel) active(t *testing.T, folioID string) invoice {
	var out struct{ Invoice *invoice }
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/folios/"+folioID+"/invoice", &h.prop, "").Want(t, 200).Body), &out))
	if out.Invoice == nil {
		t.Fatal("no active invoice")
	}
	return *out.Invoice
}

func TestAnInvoiceNeedsASettledFolioAndSellerDetails(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	f := h.folioOf(t, "Mai Pham")
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 409, "seller_missing")
	h.setSeller(t)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 409, "not_settled")
	h.pay(t, f, 20000)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 201)
}

// A night inside a VAT period (Tet) carries the period's rate, the others carry the hotel's.
func TestANightInAVatPeriodCarriesThePeriodRateOnTheInvoice(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham") // nights 2026-12-02 and 2026-12-03 at 10000
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into vat_period (id, organization_id, property_id, from_date, to_date, percent) values ($1, $2, $3, '2026-12-02', '2026-12-02', 10)`, uuid.New(), h.w.OrgA, h.w.A1)
		return err
	}))
	h.pay(t, f, 20000)
	h.issue(t, f)
	var out struct {
		Invoice struct {
			Net, Vat   int64
			VatPercent int
			Lines      []struct {
				Net, Vat   int64
				VatPercent int `json:"vatPercent"`
			}
		}
	}
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/folios/"+f+"/invoice", &h.prop, "").Want(t, 200).Body), &out))
	l := out.Invoice.Lines
	if len(l) != 2 || l[0].VatPercent != 10 || l[0].Vat != 909 || l[1].VatPercent != 8 || l[1].Vat != 741 || out.Invoice.Vat != 1650 || out.Invoice.Net != 18350 || out.Invoice.VatPercent != 8 {
		t.Fatalf("%+v", out)
	}
}

func TestTheInvoiceCopiesTheFolioAndShowsTheVatApart(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	inv := h.issue(t, f)
	// Each 10000 line includes 8 percent VAT: 9259 before VAT and 741 of VAT. The totals are the sums of the lines.
	if inv.Number != 1 || inv.Status != "issued" || inv.Total != 20000 || inv.Net != 18518 || inv.Vat != 1482 || inv.VatPercent != 8 || inv.Currency != "USD" {
		t.Fatalf("%+v", inv)
	}
	if inv.Seller.LegalName != "Sunrise Hotel Co" || inv.BuyerName != "Acme Travel Ltd" || inv.ExternalNumber != "00000042" || inv.ExternalSeries != "C26TAA" {
		t.Fatalf("%+v", inv)
	}
	var net, vat int64
	for _, l := range inv.Lines {
		if l.Net+l.Vat != l.Amount {
			t.Fatalf("a line does not add up: %+v", l)
		}
		net, vat = net+l.Net, vat+l.Vat
	}
	if len(inv.Lines) != 2 || net != inv.Net || vat != inv.Vat {
		t.Fatalf("lines %+v", inv.Lines)
	}
	// A later change of the seller details does not rewrite an invoice that was issued.
	h.owner.Do("PUT", "/api/invoice-settings", &h.prop, `{"legalName":"Other Co","taxCode":"1","address":"x","vatPercent":10}`).Want(t, 204)
	if again := h.active(t, f); again.Seller.LegalName != "Sunrise Hotel Co" || again.VatPercent != 8 {
		t.Fatalf("%+v", again)
	}
	h.desk.Do("GET", "/api/invoices/"+inv.ID, &h.prop, "").Want(t, 200, "Acme Travel Ltd")
}

func TestOneActiveInvoicePerFolioAndNumbersFollowOnWithoutGaps(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	h.setSeller(t)
	f1, f2 := h.folioOf(t, "Mai Pham"), h.folioOf(t, "Lan Tran")
	h.pay(t, f1, 20000)
	h.pay(t, f2, 20000)
	h.issue(t, f1)
	h.desk.Do("POST", "/api/folios/"+f1+"/invoice", &h.prop, buyer).Want(t, 409, "already_invoiced")
	if n := h.issue(t, f2).Number; n != 2 {
		t.Fatalf("second invoice is number %d", n)
	}
}

func TestTheManualProviderNeedsTheNumberFromThePortal(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, `{"buyerName":"Acme","buyerAddress":"x"}`).Want(t, 400)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, `{"buyerName":"","buyerAddress":"x","externalNumber":"1"}`).Want(t, 400)
}

type flaky struct{ fails int }

func (p *flaky) Issue(ctx context.Context, inv invoices.Invoice) (invoices.Receipt, error) {
	if p.fails > 0 {
		p.fails--
		return invoices.Receipt{}, errors.New("portal down")
	}
	return invoices.Receipt{Number: "EXT-1"}, nil
}
func (p *flaky) Void(context.Context, invoices.Invoice, string) error { return nil }

func TestAProviderThatFailsLeavesNoGapInTheNumbers(t *testing.T) {
	h := newHotel(t, &flaky{fails: 1})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 502)
	if inv := h.issue(t, f); inv.Number != 1 || inv.ExternalNumber != "EXT-1" {
		t.Fatalf("%+v", inv)
	}
}

func TestOnlyAManagerOrOwnerVoidsAndTheNumberIsNotReused(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	inv := h.issue(t, f)
	h.desk.Do("POST", "/api/invoices/"+inv.ID+"/void", &h.prop, `{"reason":"Wrong buyer"}`).Want(t, 403)
	h.mgr.Do("POST", "/api/invoices/"+inv.ID+"/void", &h.prop, `{"reason":" "}`).Want(t, 400)
	h.mgr.Do("POST", "/api/invoices/"+inv.ID+"/void", &h.prop, `{"reason":"Wrong buyer"}`).Want(t, 204)
	h.mgr.Do("POST", "/api/invoices/"+inv.ID+"/void", &h.prop, `{"reason":"Again"}`).Want(t, 409, "already_voided")
	var out struct{ Invoice *invoice }
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/folios/"+f+"/invoice", &h.prop, "").Want(t, 200).Body), &out))
	if out.Invoice != nil {
		t.Fatal("a voided invoice is not the active one")
	}
	if n := h.issue(t, f).Number; n != 2 {
		t.Fatalf("a new invoice is number %d, want 2", n)
	}
	h.desk.Do("GET", "/api/invoices/"+inv.ID, &h.prop, "").Want(t, 200, "Wrong buyer", `"voided"`)
}

func TestTheListSearchesAndFilters(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	h.setSeller(t)
	f1, f2 := h.folioOf(t, "Mai Pham"), h.folioOf(t, "Lan Tran")
	h.pay(t, f1, 20000)
	h.pay(t, f2, 20000)
	first := h.issue(t, f1)
	h.issue(t, f2)
	h.mgr.Do("POST", "/api/invoices/"+first.ID+"/void", &h.prop, `{"reason":"Wrong buyer"}`).Want(t, 204)
	count := func(q string) int {
		var rows []invoice
		must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/invoices"+q, &h.prop, "").Want(t, 200).Body), &rows))
		return len(rows)
	}
	if count("") != 2 || count("?status=voided") != 1 || count("?status=issued") != 1 || count("?q=lan") != 1 || count("?q=nobody") != 0 || count("?q=00000042") != 2 {
		t.Fatal("the list does not match its search and filters")
	}
}

func TestSellerDetailsAreTheOwnersToChange(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	body := `{"legalName":"Sunrise Hotel Co","taxCode":"0312345678","address":"1 Le Loi","vatPercent":8}`
	h.desk.Do("PUT", "/api/invoice-settings", &h.prop, body).Want(t, 403)
	h.owner.Do("PUT", "/api/invoice-settings", &h.prop, `{"legalName":"","taxCode":"1","address":"x","vatPercent":8}`).Want(t, 400)
	h.owner.Do("PUT", "/api/invoice-settings", &h.prop, `{"legalName":"A","taxCode":"1","address":"x","vatPercent":101}`).Want(t, 400)
	h.owner.Do("PUT", "/api/invoice-settings", &h.prop, body).Want(t, 204)
	h.desk.Do("GET", "/api/invoice-settings", &h.prop, "").Want(t, 200, "Sunrise Hotel Co", `"vatPercent":8`)
}

func TestInvoiceReissueKeepsOriginal(t *testing.T) {
	h := newHotel(t, invoices.Manual{})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	old := h.issue(t, f)
	fix := `{"buyerName":"Acme Travel Ltd","buyerTaxCode":"0312345678","buyerAddress":"9 Hai Ba Trung","externalNumber":"00000043","externalSeries":"C26TAA"}`

	h.desk.Do("POST", "/api/invoices/"+old.ID+"/fix", &h.prop, fix).Want(t, 403)
	h.mgr.Do("POST", "/api/invoices/"+old.ID+"/fix", &h.prop, `{"buyerName":"Acme Travel Ltd"}`).Want(t, 400)
	h.mgr.Do("POST", "/api/invoices/"+old.ID+"/fix", &h.prop, fix).Want(t, 201)
	h.mgr.Do("POST", "/api/invoices/"+old.ID+"/fix", &h.prop, fix).Want(t, 409, "already_fixed")

	if n := h.active(t, f).Number; n != 2 {
		t.Fatalf("the fix is invoice %d, want 2", n)
	}
	var kept invoice
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/invoices/"+old.ID, &h.prop, "").Want(t, 200).Body), &kept))
	if kept.Number != 1 || kept.Status != "fixed" || kept.BuyerName != old.BuyerName || kept.ReplacedBy != 2 {
		t.Fatalf("the original must stay as issued and point at its replacement: %+v", kept)
	}
	h.desk.Do("GET", "/api/invoices?status=fixed", &h.prop, "").Want(t, 200, old.ID)
}

func TestARefusedInvoiceIsListedUntilItIsIssued(t *testing.T) {
	h := newHotel(t, &flaky{fails: 1})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 502)
	list := func() []invoice {
		var out []invoice
		must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/invoices?status=refused", &h.prop, "").Want(t, 200).Body), &out))
		return out
	}
	if l := list(); len(l) != 1 || l[0].Number != 0 || l[0].Status != "refused" || l[0].Total != 20000 {
		t.Fatalf("refused = %+v", l)
	}
	if inv := h.issue(t, f); inv.Number != 1 {
		t.Fatalf("%+v", inv)
	}
	if l := list(); len(l) != 0 {
		t.Fatalf("a refused invoice stays listed after the fix: %+v", l)
	}
}

func TestARefusedInvoiceShowsTheProvidersAnswerAndTheFolioToSendAgain(t *testing.T) {
	h := newHotel(t, &flaky{fails: 1})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 502)
	var list []invoice
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/invoices?status=refused", &h.prop, "").Want(t, 200).Body), &list))
	if len(list) != 1 || list[0].RefusedReason != "portal down" || list[0].FolioID != f {
		t.Fatalf("list = %+v", list)
	}
	var one invoice
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/invoices/"+list[0].ID, &h.prop, "").Want(t, 200).Body), &one))
	if one.Status != "refused" || one.RefusedReason != "portal down" || one.BuyerName != "Acme Travel Ltd" {
		t.Fatalf("detail = %+v", one)
	}
}

func TestSendingARefusedInvoiceAgainAndBeingRefusedAgainKeepsOneRow(t *testing.T) {
	h := newHotel(t, &flaky{fails: 2})
	h.setSeller(t)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 502)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 502)
	var list []invoice
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/invoices?status=refused", &h.prop, "").Want(t, 200).Body), &list))
	if len(list) != 1 {
		t.Fatalf("two refusals of one folio are listed as %d rows", len(list))
	}
}
