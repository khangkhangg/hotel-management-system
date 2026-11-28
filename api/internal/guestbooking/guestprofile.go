package guestbooking

import (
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

func (h *handler) mountGuestProfile(mux *http.ServeMux) {
	own := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.GuestsManage)(f))
	}
	mux.HandleFunc("/api/guests/{id}/forget", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: own(h.forgetGuest)}))
	mux.HandleFunc("/api/guests/{id}/merge", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: own(h.mergeGuests)}))
}

// forgetGuest removes what identifies the guest. Stays, money and the legal registration stay, because the law asks the hotel to keep them.
func (h *handler) forgetGuest(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, access.ActorFrom(r.Context()).OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update guest set name = 'Former guest', email = null, phone = '', notes = '' where id = $1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errNoGuest
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "guest.forgotten", TargetType: "guest", TargetID: id, TargetLabel: "Former guest"})
	})
	finishGuestWrite(w, err)
}

// mergeGuests moves every stay of the guest in "from" onto the kept guest, then drops the duplicate.
func (h *handler) mergeGuests(w http.ResponseWriter, r *http.Request) {
	keep, err := uuid.Parse(r.PathValue("id"))
	var in struct {
		From uuid.UUID `json:"from"`
	}
	if err != nil || !httpx.Decode(w, r, &in) {
		if err != nil {
			notFoundHere(w)
		}
		return
	}
	if in.From == keep || in.From == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a different guest to merge.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, access.ActorFrom(r.Context()).OrgID, func(tx pgx.Tx) error {
		var name, notes string
		if err := tx.QueryRow(r.Context(), `select name, notes from guest where id = $1`, in.From).Scan(&name, &notes); err != nil {
			return errNoGuest
		}
		if _, err := tx.Exec(r.Context(), `update reservation set guest_id = $1 where guest_id = $2`, keep, in.From); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `delete from guest where id = $1`, in.From); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update guest set notes = btrim(notes || case when $2::text = '' then '' else E'\n' || $2::text end) where id = $1`, keep, strings.TrimSpace(notes)); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "guest.merged", TargetType: "guest", TargetID: keep, TargetLabel: name})
	})
	finishGuestWrite(w, err)
}

var errNoGuest = errors.New("guestbooking: no such guest")

func finishGuestWrite(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, errNoGuest):
		notFoundHere(w)
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
	}
}
