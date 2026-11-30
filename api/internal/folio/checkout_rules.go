package folio

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

var clockRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

type checkOutRules struct {
	Cutoff   string `json:"cutoff"`
	Fee      int64  `json:"fee"`
	Currency string `json:"currency"`
}

func (h *handler) getCheckOutRules(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var v checkOutRules
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select to_char(checkout_cutoff, 'HH24:MI'), late_checkout_fee, currency from property where id = $1`,
			a.PropertyID).Scan(&v.Cutoff, &v.Fee, &v.Currency)
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, v)
	}
}

func (h *handler) putCheckOutRules(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in checkOutRules
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !clockRe.MatchString(in.Cutoff) || in.Fee < 0 {
		bad(w, "Give the cut-off as a time like 12:00, and a fee of zero or more.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `update property set checkout_cutoff = $2::time, late_checkout_fee = $3 where id = $1`,
			a.PropertyID, in.Cutoff, in.Fee); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "checkout_rules.changed", TargetType: "property", TargetID: a.PropertyID,
			After: map[string]any{"cutoff": in.Cutoff, "fee": in.Fee}})
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// waiveLateFee drops the late check-out fee for one booking. The reason is kept with the booking and in the audit log.
func (h *handler) waiveLateFee(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len(reason) > 500 {
		bad(w, "Write why the fee is waived.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update reservation set late_fee_waived_reason = $3, late_fee_waived_by = $4
			where id = $1 and property_id = $2 and status in ('confirmed', 'checked_in')`, id, a.PropertyID, reason, a.UserID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "late_fee.waived", TargetType: "reservation", TargetID: id,
			After: map[string]any{"reason": reason}})
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}
