package payouts

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type line struct {
	Reference  string  `json:"reference"`
	Kind       string  `json:"kind"`
	ForDate    string  `json:"forDate"`
	ExpectedOn string  `json:"expectedOn"`
	PaidOn     *string `json:"paidOn"`
	Amount     int64   `json:"amount"`
	Fee        int64   `json:"fee"`
}

// importReport saves one provider settlement report. A line with a reference we already have
// replaces it, so importing the same report twice, or again once it shows as paid, never double counts.
func (h *handler) importReport(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in struct {
		Provider string `json:"provider"`
		Currency string `json:"currency"`
		Lines    []line `json:"lines"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	bad := func(msg string) { httpx.Error(w, http.StatusBadRequest, "bad_request", msg) }
	if in.Provider == "" || in.Currency == "" || len(in.Lines) == 0 {
		bad("Give the provider, the currency and at least one line.")
		return
	}
	for i := range in.Lines {
		l := &in.Lines[i]
		if l.Kind == "" {
			l.Kind = "payout"
		}
		_, e1 := time.Parse("2006-01-02", l.ForDate)
		_, e2 := time.Parse("2006-01-02", l.ExpectedOn)
		if l.PaidOn != nil {
			_, e2b := time.Parse("2006-01-02", *l.PaidOn)
			if e2b != nil {
				e2 = e2b
			}
		}
		if l.Reference == "" || e1 != nil || e2 != nil || l.Amount < 0 || l.Fee < 0 || (l.Kind != "payout" && l.Kind != "commission") {
			bad("Each line needs a reference, dates like 2026-11-23, amounts of zero or more and a kind of payout or commission.")
			return
		}
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		for _, l := range in.Lines {
			if _, err := tx.Exec(r.Context(), `insert into payout (id, organization_id, property_id, provider, currency, kind, reference, for_date, expected_on, paid_on, amount, fee)
				values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
				on conflict (property_id, provider, reference) do update set currency = excluded.currency, kind = excluded.kind,
				for_date = excluded.for_date, expected_on = excluded.expected_on, paid_on = excluded.paid_on, amount = excluded.amount, fee = excluded.fee`,
				uuid.New(), a.OrgID, a.PropertyID, in.Provider, in.Currency, l.Kind, l.Reference, l.ForDate, l.ExpectedOn, l.PaidOn, l.Amount, l.Fee); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Bill is one commission bill from a booking channel.
type Bill struct {
	Provider  string  `json:"provider"`
	Currency  string  `json:"currency"`
	Reference string  `json:"reference"`
	Amount    int64   `json:"amount"`
	DueOn     string  `json:"dueOn"`
	PaidOn    *string `json:"paidOn"`
	Late      bool    `json:"late"`
}

// bills lists commission bills due in the range, plus every unpaid one whatever its date.
func (h *handler) bills(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	from, e1 := time.Parse("2006-01-02", r.URL.Query().Get("from"))
	to, e2 := time.Parse("2006-01-02", r.URL.Query().Get("to"))
	if a.PropertyID == uuid.Nil || e1 != nil || e2 != nil || to.Before(from) || to.Sub(from) > 400*24*time.Hour {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give a property and a range of dates of up to 400 days.")
		return
	}
	out := []Bill{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rs, err := tx.Query(r.Context(), `select o.provider, o.currency, o.reference, o.amount, to_char(o.expected_on, 'YYYY-MM-DD'), to_char(o.paid_on, 'YYYY-MM-DD'),
			o.paid_on is null and o.expected_on < ($4::timestamptz at time zone pr.time_zone)::date
			from payout o join property pr on pr.id = o.property_id
			where o.property_id = $1 and o.kind = 'commission' and (o.paid_on is null or o.expected_on between $2 and $3)
			order by o.expected_on, o.provider, o.reference`, a.PropertyID, from, to, h.Clock())
		if err != nil {
			return err
		}
		defer rs.Close()
		for rs.Next() {
			var b Bill
			if err := rs.Scan(&b.Provider, &b.Currency, &b.Reference, &b.Amount, &b.DueOn, &b.PaidOn, &b.Late); err != nil {
				return err
			}
			out = append(out, b)
		}
		return rs.Err()
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
