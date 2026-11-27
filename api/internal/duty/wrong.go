package duty

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
)

// wrong lets a person say that their last auto-closed shift ended at the wrong time.
// It leaves an entry in the activity trail for a manager to see and fix.
func (h *handler) wrong(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	if h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		var id uuid.UUID
		err := tx.QueryRow(r.Context(), `select id from duty_shift where user_id = $1 and end_kind = 'auto_closed'
			and ended_at > $2::timestamptz - interval '36 hours' order by ended_at desc limit 1`, a.UserID, now).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return refuse(http.StatusConflict, "nothing_to_dispute", "No shift was closed for you automatically.")
		}
		if err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "duty.shift.disputed", TargetType: "duty_shift", TargetID: id})
	}) {
		w.WriteHeader(http.StatusNoContent)
	}
}
