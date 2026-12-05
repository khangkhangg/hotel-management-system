package invoices

import (
	"unicode/utf8"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type handler struct {
	httpx.Deps
	provider Provider // when set it overrides the property's choice (tests)
	key      []byte   // seals the provider secrets
}

// MountWith adds the invoice routes for a server that uses another provider.
func MountWith(p Provider) httpx.Mount { return mount(p, nil) }

func mount(p Provider, key []byte) httpx.Mount {
	return func(mux *http.ServeMux, d httpx.Deps) {
		h := &handler{d, p, key}
		route := func(path string, perms map[string]access.Permission, fs map[string]http.HandlerFunc) {
			m := map[string]http.HandlerFunc{}
			for method, f := range fs {
				m[method] = httpx.Wrap(access.RequireAny(d, perms[method])(f))
			}
			mux.HandleFunc(path, httpx.Methods(m))
		}
		take := access.PaymentsTake
		route("/api/folios/{id}/invoice", map[string]access.Permission{http.MethodGet: take, http.MethodPost: take},
			map[string]http.HandlerFunc{http.MethodGet: h.forFolio, http.MethodPost: h.issue})
		route("/api/invoices", map[string]access.Permission{http.MethodGet: take}, map[string]http.HandlerFunc{http.MethodGet: h.list})
		route("/api/invoices/{id}", map[string]access.Permission{http.MethodGet: take}, map[string]http.HandlerFunc{http.MethodGet: h.get})
		route("/api/invoices/{id}/void", map[string]access.Permission{http.MethodPost: access.RefundsApprove}, map[string]http.HandlerFunc{http.MethodPost: h.void})
		route("/api/invoices/{id}/fix", map[string]access.Permission{http.MethodPost: access.RefundsApprove}, map[string]http.HandlerFunc{http.MethodPost: h.fix})
		route("/api/invoice-provider", map[string]access.Permission{http.MethodGet: access.PaymentsConfigure, http.MethodPut: access.PaymentsConfigure},
			map[string]http.HandlerFunc{http.MethodGet: h.getProvider, http.MethodPut: h.putProvider})
		route("/api/invoice-provider/test", map[string]access.Permission{http.MethodPost: access.PaymentsConfigure}, map[string]http.HandlerFunc{http.MethodPost: h.testProvider})
		route("/api/invoice-settings", map[string]access.Permission{http.MethodGet: take, http.MethodPut: access.PaymentsConfigure},
			map[string]http.HandlerFunc{http.MethodGet: h.getSettings, http.MethodPut: h.putSettings})
	}
}

func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

func bad(w http.ResponseWriter, msg string) {
	httpx.Error(w, http.StatusBadRequest, "bad_request", msg)
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	}
	return id, err == nil
}

// fail answers for an error and returns true, or returns false when there was none.
func fail(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrNotFound), errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.Is(err, ErrSellerMissing):
		httpx.Error(w, http.StatusConflict, "seller_missing", "Fill in the seller details first: legal name, tax code and address.")
	case errors.Is(err, ErrNotSettled):
		httpx.Error(w, http.StatusConflict, "not_settled", "The folio must be paid in full before it is invoiced.")
	case errors.Is(err, ErrMonthNotSettled):
		httpx.Error(w, http.StatusConflict, "month_not_settled", "Send this monthly bill, then take payment for it, the months before it and the other charges. Then invoice it.")
	case errors.Is(err, ErrAlreadyInvoiced):
		httpx.Error(w, http.StatusConflict, "already_invoiced", "This already has an invoice. Void it to issue another.")
	case errors.Is(err, ErrAlreadyFixed):
		httpx.Error(w, http.StatusConflict, "already_fixed", "That invoice was already fixed or voided.")
	case errors.Is(err, ErrAlreadyVoided):
		httpx.Error(w, http.StatusConflict, "already_voided", "That invoice was already voided.")
	case errors.Is(err, ErrNeedsNumber):
		bad(w, "Type the invoice number from your provider.")
	case errors.Is(err, ErrPending):
		httpx.Error(w, http.StatusConflict, "provider_pending", "The provider is still making the invoice. Nothing was recorded. Trying again is safe: the provider will not make a second invoice for the same stay.")
	case errors.Is(err, ErrProvider):
		httpx.Error(w, http.StatusBadGateway, "provider_refused", "The invoice provider did not accept the invoice. Nothing was recorded.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong on our side. Try again.")
	}
	return true
}

func (h *handler) issue(w http.ResponseWriter, r *http.Request) { h.issueWith(w, r, false) }

func (h *handler) fix(w http.ResponseWriter, r *http.Request) { h.issueWith(w, r, true) }

func (h *handler) issueWith(w http.ResponseWriter, r *http.Request, fix bool) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		BuyerName, BuyerTaxCode, BuyerAddress, ExternalNumber, ExternalSeries string
		BillingPeriodID *uuid.UUID
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	b := Buyer{strings.TrimSpace(in.BuyerName), strings.TrimSpace(in.BuyerTaxCode), strings.TrimSpace(in.BuyerAddress), strings.TrimSpace(in.ExternalNumber), strings.TrimSpace(in.ExternalSeries)}
	if b.Name == "" || len(b.Name) > 200 || len(b.TaxCode) > 40 || len(b.Address) > 300 || len(b.ExternalNumber) > 40 || len(b.ExternalSeries) > 40 {
		bad(w, "Give the buyer's name, with a tax code of 40 characters or fewer.")
		return
	}
	var inv Invoice
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		p, e := h.resolve(r.Context(), tx, a.PropertyID)
		if e != nil {
			return e
		}
		if fix {
			inv, e = Fix(r.Context(), tx, p, a, id, b, h.Clock())
		} else {
			inv, e = Issue(r.Context(), tx, p, a, id, in.BillingPeriodID, b, h.Clock())
		}
		return e
	})
	if errors.Is(err, ErrProvider) { // the failed transaction rolled back, so the refusal is kept in its own
		_ = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			return RecordRefusal(r.Context(), tx, a, id, in.BillingPeriodID, b, strings.TrimPrefix(err.Error(), ErrProvider.Error()+"\n"), h.Clock())
		})
	}
	if !fail(w, err) {
		httpx.JSON(w, http.StatusCreated, map[string]any{"id": inv.ID, "number": inv.Number})
	}
}

func (h *handler) forFolio(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var month *uuid.UUID
	if s := r.URL.Query().Get("billingPeriodId"); s != "" {
		m, err := uuid.Parse(s)
		if err != nil {
			bad(w, "That month is not known.")
			return
		}
		month = &m
	}
	var inv *Invoice
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		list, e := find(r.Context(), tx, a.PropertyID, true, `i.folio_id = $2 and i.billing_period_id is not distinct from $3 and i.status = 'issued'`, id, month)
		if len(list) > 0 {
			inv = &list[0]
		}
		return e
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, map[string]any{"invoice": inv})
	}
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var inv Invoice
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		inv, e = one(r.Context(), tx, a.PropertyID, `i.id = $2`, id)
		return e
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, inv)
	}
}

// list searches by number, buyer, guest, stay code or the provider's number.
func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	q, status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q"))), r.URL.Query().Get("status")
	if status != "" && status != "issued" && status != "voided" && status != "fixed" && status != "refused" {
		bad(w, "The status is issued, voided, fixed or refused.")
		return
	}
	var out []Invoice
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		out, e = find(r.Context(), tx, a.PropertyID, false, `(i.status <> 'refused' or not exists (select 1 from invoice j where j.folio_id = i.folio_id and j.billing_period_id is not distinct from i.billing_period_id and (j.status = 'issued' and j.issued_at >= i.issued_at or j.status = 'refused' and (j.issued_at, j.id) > (i.issued_at, i.id)))) and ($2 = '' or i.status = $2) and ($3 = '' or i.number::text = $3
			or position($3 in lower(i.buyer_name || ' ' || g.name || ' ' || r.code || ' ' || i.external_number)) > 0)`, status, q)
		return e
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

func (h *handler) void(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct{ Reason string }
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if in.Reason == "" || utf8.RuneCountInString(in.Reason) > 300 {
		bad(w, "Give the reason for voiding, in 300 characters or fewer.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		p, e := h.resolve(r.Context(), tx, a.PropertyID)
		if e != nil {
			return e
		}
		return Void(r.Context(), tx, p, a, id, in.Reason, h.Clock())
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

type settings struct {
	LegalName  string `json:"legalName"`
	TaxCode    string `json:"taxCode"`
	Address    string `json:"address"`
	VATPercent int    `json:"vatPercent"`
}

func (h *handler) getSettings(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var s struct {
		settings
		Provider     string `json:"provider"`
		ProviderName string `json:"providerName"`
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if e := tx.QueryRow(r.Context(), `select seller_legal_name, seller_tax_code, seller_address, vat_percent from property where id = $1`, a.PropertyID).
			Scan(&s.LegalName, &s.TaxCode, &s.Address, &s.VATPercent); e != nil {
			return e
		}
		s.Provider = "manual"
		if e := tx.QueryRow(r.Context(), `select provider from invoice_provider where property_id = $1`, a.PropertyID).Scan(&s.Provider); e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		return nil
	})
	if !fail(w, err) {
		if k, ok := kindOf(s.Provider); ok {
			s.ProviderName = k.Name
		}
		httpx.JSON(w, http.StatusOK, s)
	}
}

func (h *handler) putSettings(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in settings
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.LegalName, in.TaxCode, in.Address = strings.TrimSpace(in.LegalName), strings.TrimSpace(in.TaxCode), strings.TrimSpace(in.Address)
	if in.LegalName == "" || in.TaxCode == "" || in.Address == "" || utf8.RuneCountInString(in.LegalName) > 200 || len(in.TaxCode) > 40 || utf8.RuneCountInString(in.Address) > 300 || in.VATPercent < 0 || in.VATPercent > 100 {
		bad(w, "Give the legal name, tax code and address, and a VAT rate from 0 to 100.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, e := tx.Exec(r.Context(), `update property set seller_legal_name = $2, seller_tax_code = $3, seller_address = $4, vat_percent = $5 where id = $1`,
			a.PropertyID, in.LegalName, in.TaxCode, in.Address, in.VATPercent); e != nil {
			return e
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "invoice_settings.changed", TargetType: "property", TargetID: a.PropertyID, After: in})
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}
