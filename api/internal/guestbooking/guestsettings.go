package guestbooking

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

var errForgetOff = errors.New("guestbooking: forgetting guests is turned off")

// forgetEnabled says whether the hotel group lets the desk forget a guest. A group that never chose has it on.
func forgetEnabled(ctx context.Context, tx pgx.Tx, org uuid.UUID) (bool, error) {
	on := true
	err := tx.QueryRow(ctx, `select forget_enabled from guest_settings where organization_id = $1`, org).Scan(&on)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	return on, err
}

func (h *handler) getGuestSettings(w http.ResponseWriter, r *http.Request) {
	org := access.ActorFrom(r.Context()).OrgID
	var on bool
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) (e error) {
		on, e = forgetEnabled(r.Context(), tx, org)
		return
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"forgetEnabled": on})
}

func (h *handler) putGuestSettings(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ForgetEnabled bool `json:"forgetEnabled"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	org := access.ActorFrom(r.Context()).OrgID
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into guest_settings (organization_id, forget_enabled) values ($1, $2)
			on conflict (organization_id) do update set forget_enabled = excluded.forget_enabled`, org, in.ForgetEnabled); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "guest.settings", TargetType: "organization", TargetID: org, After: map[string]any{"forgetEnabled": in.ForgetEnabled}})
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
