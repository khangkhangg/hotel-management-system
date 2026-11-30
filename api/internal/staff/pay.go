package staff

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// pay reads or sets one person's hourly pay at this property, the rate Profit reads. Owner only, so a manager never receives a pay figure.
func (h *handler) pay(w http.ResponseWriter, r *http.Request) {
	ctx, a := r.Context(), access.ActorFrom(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if a.Role != access.Owner || err != nil {
		forbidden(w)
		return
	}
	if a.PropertyID == uuid.Nil {
		badRequest(w, "Choose a property first.")
		return
	}
	var in struct {
		HourlyPay int64 `json:"hourlyPay"`
	}
	set := r.Method == http.MethodPut
	if set {
		if !httpx.Decode(w, r, &in) {
			return
		}
		if in.HourlyPay < 0 {
			badRequest(w, "Pay cannot be below zero.")
			return
		}
	}
	err = db.WithOrg(ctx, h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if set {
			var member bool
			if err := tx.QueryRow(ctx, `select exists (select 1 from membership where user_id = $1 and organization_id = $2)`, id, a.OrgID).Scan(&member); err != nil {
				return err
			}
			if !member {
				return pgx.ErrNoRows
			}
			// zero means no pay is set, which the table stores as no row
			if _, err := tx.Exec(ctx, `delete from profit_pay_rate where property_id = $1 and user_id = $2`, a.PropertyID, id); err != nil {
				return err
			}
			if in.HourlyPay > 0 {
				if _, err := tx.Exec(ctx, `insert into profit_pay_rate (property_id, user_id, organization_id, rate) values ($1, $2, $3, $4)`, a.PropertyID, id, a.OrgID, in.HourlyPay); err != nil {
					return err
				}
			}
			return audit.Record(ctx, tx, audit.Entry{Action: "staff.pay.set", TargetType: "user", TargetID: id})
		}
		err := tx.QueryRow(ctx, `select rate from profit_pay_rate where property_id = $1 and user_id = $2`, a.PropertyID, id).Scan(&in.HourlyPay)
		if err == pgx.ErrNoRows {
			return nil
		}
		return err
	})
	if set && err == pgx.ErrNoRows {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	if set {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}
