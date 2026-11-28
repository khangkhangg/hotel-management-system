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

// pay reads or sets one person's hourly pay. Owner only, so a manager never receives a pay figure.
func (h *handler) pay(w http.ResponseWriter, r *http.Request) {
	ctx, a := r.Context(), access.ActorFrom(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if a.Role != access.Owner || err != nil {
		forbidden(w)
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
			if _, err := tx.Exec(ctx, `insert into staff_pay (user_id, organization_id, hourly_pay) values ($1, $2, $3)
				on conflict (user_id, organization_id) do update set hourly_pay = excluded.hourly_pay`, id, a.OrgID, in.HourlyPay); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Entry{Action: "staff.pay.set", TargetType: "user", TargetID: id})
		}
		err := tx.QueryRow(ctx, `select hourly_pay from staff_pay where user_id = $1`, id).Scan(&in.HourlyPay)
		if err == pgx.ErrNoRows {
			return nil
		}
		return err
	})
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
