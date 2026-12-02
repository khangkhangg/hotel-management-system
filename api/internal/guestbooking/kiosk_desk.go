package guestbooking

import (
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

func (h *handler) mountKioskDesk(mux *http.ServeMux) {
	view := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.ReservationsView)(f))
	}
	edit := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.ReservationsEdit)(f))
	}
	mux.HandleFunc("/api/kiosk/visits", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: view(h.deskVisits)}))
	mux.HandleFunc("/api/kiosk/visits/{id}/close", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.deskCloses)}))
	mux.HandleFunc("/api/reservations/{id}/signature", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: view(h.deskSignature)}))
}

// deskVisits lists the tablet guests who need the desk: those asking for help first, then those who are
// waiting. Once the guest is checked in the visit drops off the list.
func (h *handler) deskVisits(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	type row struct {
		ID            uuid.UUID  `json:"id"`
		ReservationID *uuid.UUID `json:"reservationId"`
		Code          string     `json:"code"`
		Guest         string     `json:"guest"`
		Device        string     `json:"device"`
		State         string     `json:"state"`
		Since         time.Time  `json:"since"`
	}
	out := []row{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select v.id, v.reservation_id, coalesce(res.code, ''), coalesce(g.name, ''), d.name, v.state, v.created_at
			from kiosk_visit v join kiosk_device d on d.id = v.device_id and d.organization_id = v.organization_id
			left join reservation res on res.id = v.reservation_id and res.organization_id = v.organization_id
			left join guest g on g.id = res.guest_id and g.organization_id = res.organization_id
			where v.property_id = $1 and (v.state in ('waiting', 'help') or (v.state = 'filling' and v.expires_at > $2)) and coalesce(res.status, '') <> 'checked_in'
			order by (v.state = 'help') desc, v.created_at`, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[row])
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) deskCloses(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update kiosk_visit set state = 'closed' where id = $1 and property_id = $2 and state <> 'closed'`, id, a.PropertyID)
		if err == nil && tag.RowsAffected() == 0 {
			err = pgx.ErrNoRows
		}
		return err
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// deskSignature gives the drawn signature of a stay of this property, with the rules text, language and time.
func (h *handler) deskSignature(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	var img []byte
	var out struct {
		Signature string    `json:"signature"`
		Rules     string    `json:"rules"`
		Locale    string    `json:"locale"`
		SignedAt  time.Time `json:"signedAt"`
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select signature, rules, locale, signed_at from stay_signature where reservation_id = $1 and property_id = $2`, id, a.PropertyID).Scan(&img, &out.Rules, &out.Locale, &out.SignedAt)
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		out.Signature = "data:image/png;base64," + base64.StdEncoding.EncodeToString(img)
		httpx.JSON(w, http.StatusOK, out)
	}
}
