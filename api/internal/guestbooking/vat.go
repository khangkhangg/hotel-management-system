package guestbooking

import (
	"context"
	"net/http"
	netmail "net/mail"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// vatPeriod is a run of nights, both ends included, with its own VAT rate.
type vatPeriod struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Percent int    `json:"percent"`
}

func loadVatPeriods(ctx context.Context, tx pgx.Tx, prop any) ([]vatPeriod, error) {
	rows, err := tx.Query(ctx, `select to_char(from_date, 'YYYY-MM-DD'), to_char(to_date, 'YYYY-MM-DD'), percent from vat_period where property_id = $1 order by from_date`, prop)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []vatPeriod{}
	for rows.Next() {
		var p vatPeriod
		if err := rows.Scan(&p.From, &p.To, &p.Percent); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// putVat replaces the hotel's VAT periods. Dates are YYYY-MM-DD, so comparing them as text compares them as days.
func (h *handler) putVat(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Periods []vatPeriod `json:"periods"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	slices.SortFunc(in.Periods, func(x, y vatPeriod) int { return strings.Compare(x.From, y.From) })
	for i, p := range in.Periods {
		if len(p.From) != 10 || len(p.To) != 10 || p.From > p.To || p.Percent < 0 || p.Percent > 100 || len(in.Periods) > 20 || (i > 0 && in.Periods[i-1].To >= p.From) {
			httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the dates and rates and try again.")
			return
		}
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		if _, err := tx.Exec(ctx, `delete from vat_period where property_id = $1`, a.PropertyID); err != nil {
			return err
		}
		for _, p := range in.Periods {
			if _, err := tx.Exec(ctx, `insert into vat_period (id, organization_id, property_id, from_date, to_date, percent) values ($1, $2, $3, $4, $5, $6)`, ids.New(), a.OrgID, a.PropertyID, p.From, p.To, p.Percent); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "vat_periods.updated", TargetType: "property", TargetID: a.PropertyID})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// putContact sets the phone and email the guest pages show in the footer. Empty means not shown.
func (h *handler) putContact(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct{ Phone, Email, CheckIn string }
	if !readJSON(w, r, &in) {
		return
	}
	in.Phone, in.Email = strings.TrimSpace(in.Phone), strings.TrimSpace(in.Email)
	if m, err := netmail.ParseAddress(in.Email); (in.Email != "" && (err != nil || m.Address != in.Email)) || len(in.Email) > 200 || len(in.Phone) > 50 || !checkInOK.MatchString(in.CheckIn) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the phone and email and try again.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `update property set contact_phone = $2, contact_email = $3, check_in_time = $4 where id = $1`, a.PropertyID, in.Phone, in.Email, in.CheckIn); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "public_contact.updated", TargetType: "property", TargetID: a.PropertyID})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
