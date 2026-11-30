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
	"hotelpms/api/internal/ids"
)

func (h *handler) mountGuestProfile(mux *http.ServeMux) {
	own := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.GuestsManage)(f))
	}
	mux.HandleFunc("/api/guests/settings", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: own(h.getGuestSettings),
		http.MethodPut: httpx.Wrap(access.Require(h.Deps, access.PaymentsConfigure)(http.HandlerFunc(h.putGuestSettings))), // owner only, like the other hotel choices
	}))
	mux.HandleFunc("/api/guests/{id}/forget", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: own(h.forgetGuest)}))
	mux.HandleFunc("/api/guests/{id}/merge", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: own(h.mergeGuests)}))
	mux.HandleFunc("/api/guests/{id}/merge/undo", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: own(h.undoMerge)}))
	edit := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.ReservationsEdit)(f))
	}
	mux.HandleFunc("/api/guests/{id}/care-task", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.careTask)}))
	mux.HandleFunc("/api/guests/{id}/notes", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.addGuestNote)}))
}

// forgetGuest removes what identifies the guest. Stays, money and the legal registration stay, because the law asks the hotel to keep them.
func (h *handler) forgetGuest(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, access.ActorFrom(r.Context()).OrgID, func(tx pgx.Tx) error {
		if on, err := forgetEnabled(r.Context(), tx, access.ActorFrom(r.Context()).OrgID); err != nil || !on {
			if err != nil {
				return err
			}
			return errForgetOff
		}
		tag, err := tx.Exec(r.Context(), `update guest set name = 'Former guest', email = null, phone = '', notes = '' where id = $1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errNoGuest
		}
		// The notes and a merge snapshot hold the very details that are forgotten.
		if _, err := tx.Exec(r.Context(), `delete from guest_note where guest_id = $1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `delete from guest_merge where kept_id = $1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `delete from reservation_diet where reservation_id in (select id from reservation where guest_id = $1)`, id); err != nil {
			return err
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
		var name, notes, keptNotes string
		var dropped []byte
		if err := tx.QueryRow(r.Context(), `select name, notes, to_jsonb(guest) from guest where id = $1`, in.From).Scan(&name, &notes, &dropped); err != nil {
			return errNoGuest
		}
		if err := tx.QueryRow(r.Context(), `select notes from guest where id = $1`, keep).Scan(&keptNotes); err != nil {
			return errNoGuest
		}
		var stays, noteIDs []uuid.UUID
		if err := tx.QueryRow(r.Context(), `with m as (update reservation set guest_id = $1 where guest_id = $2 returning id) select coalesce(array_agg(id), '{}') from m`, keep, in.From).Scan(&stays); err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `with m as (update guest_note set guest_id = $1 where guest_id = $2 returning id) select coalesce(array_agg(id), '{}') from m`, keep, in.From).Scan(&noteIDs); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into guest_merge (id, organization_id, kept_id, dropped, reservation_ids, note_ids, kept_notes, merged_by, merged_at) values ($1, $2, $3, $4, $5, $6, $7, $8, now())`,
			ids.New(), access.ActorFrom(r.Context()).OrgID, keep, dropped, stays, noteIDs, keptNotes, access.ActorFrom(r.Context()).UserID); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `delete from guest where id = $1`, in.From); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update guest set notes = btrim(notes || case when $2::text = '' then '' else E'
' || $2::text end) where id = $1`, keep, strings.TrimSpace(notes)); err != nil {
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
	case errors.Is(err, errForgetOff):
		httpx.Error(w, http.StatusForbidden, "forget_off", "Forgetting guests is turned off for this hotel group. The owner can turn it on.")
	case errors.Is(err, errNoGuest):
		notFoundHere(w)
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
	}
}

// undoMerge puts the guest dropped by the latest merge into {id} back, with the stays and notes that moved. It is open for 24 hours.
func (h *handler) undoMerge(w http.ResponseWriter, r *http.Request) {
	keep, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, access.ActorFrom(r.Context()).OrgID, func(tx pgx.Tx) error {
		var id uuid.UUID
		var dropped []byte
		var stays, noteIDs []uuid.UUID
		var keptNotes string
		var old bool
		if err := tx.QueryRow(r.Context(), `select id, dropped, reservation_ids, note_ids, kept_notes, merged_at < now() - interval '24 hours' from guest_merge where kept_id = $1 and undone_at is null order by merged_at desc limit 1 for update`, keep).Scan(&id, &dropped, &stays, &noteIDs, &keptNotes, &old); err != nil {
			return errNoGuest
		}
		if old {
			return errUndoClosed
		}
		if _, err := tx.Exec(r.Context(), `insert into guest select * from jsonb_populate_record(null::guest, $1::jsonb)`, dropped); err != nil {
			return err
		}
		var back uuid.UUID
		if err := tx.QueryRow(r.Context(), `select (to_jsonb($1::jsonb)->>'id')::uuid`, dropped).Scan(&back); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update reservation set guest_id = $1 where id = any($2) and guest_id = $3`, back, stays, keep); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update guest_note set guest_id = $1 where id = any($2) and guest_id = $3`, back, noteIDs, keep); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update guest set notes = $2 where id = $1`, keep, keptNotes); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update guest_merge set undone_at = now() where id = $1`, id); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "guest.merge_undone", TargetType: "guest", TargetID: keep, TargetLabel: "Merge undone"})
	})
	if errors.Is(err, errUndoClosed) {
		httpx.Error(w, http.StatusGone, "undo_closed", "A merge can be undone for 24 hours. This one is older.")
		return
	}
	finishGuestWrite(w, err)
}

var errUndoClosed = errors.New("guestbooking: the undo window is closed")

// addGuestNote adds a note to the guest. The author and the time come from the session, never from the request.
func (h *handler) addGuestNote(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	var in struct {
		Body string `json:"body"`
	}
	if err != nil || !httpx.Decode(w, r, &in) {
		notFoundHere(w)
		return
	}
	body := strings.TrimSpace(in.Body)
	if body == "" || len(body) > 2000 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Write the note, up to 2000 characters.")
		return
	}
	a := access.ActorFrom(r.Context())
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `insert into guest_note (id, organization_id, guest_id, author_id, body, created_at) select $1, $2, g.id, $3, $4, $5 from guest g where g.id = $6`, ids.New(), a.OrgID, a.UserID, body, h.Clock(), id)
		if err == nil && tag.RowsAffected() == 0 {
			return errNoGuest
		}
		return err
	})
	if err == nil {
		w.WriteHeader(http.StatusCreated)
		return
	}
	finishGuestWrite(w, err)
}
