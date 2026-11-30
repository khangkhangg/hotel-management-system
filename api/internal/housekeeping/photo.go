package housekeeping

import (
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

const maxPhoto = 2 << 20

var photoTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/webp": true}

// putPhoto stores the body as the ticket's photo. The type comes from the bytes, not from the request.
func (h *handler) putPhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxPhoto+1))
	if err != nil {
		bad(w, "The photo could not be read.")
		return
	}
	if len(body) > maxPhoto {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "photo_too_big", "The photo is over 2 MB. Take it again at a lower size.")
		return
	}
	kind := http.DetectContentType(body)
	if !photoTypes[kind] {
		httpx.Error(w, http.StatusBadRequest, "bad_photo", "Use a PNG, JPEG or WebP photo.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(r.Context(), `select count(*) from maintenance_ticket where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&n); err != nil || n == 0 {
			if err == nil {
				err = ErrNotFound
			}
			return err
		}
		_, err := tx.Exec(r.Context(), `insert into ticket_photo (ticket_id, organization_id, content_type, data, created_at) values ($1, $2, $3, $4, $5)
			on conflict (ticket_id) do update set content_type = excluded.content_type, data = excluded.data, created_at = excluded.created_at`, id, a.OrgID, kind, body, h.Clock())
		return err
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *handler) getPhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var kind string
	var data []byte
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select p.content_type, p.data from ticket_photo p join maintenance_ticket t on t.id = p.ticket_id where p.ticket_id = $1 and t.property_id = $2`, id, a.PropertyID).Scan(&kind, &data)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	if fail(w, err) {
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	_, _ = w.Write(data)
}

// putInspectionPhoto keeps one photo with the latest inspection of the room.
func (h *handler) putInspectionPhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxPhoto+1))
	if err != nil {
		bad(w, "The photo could not be read.")
		return
	}
	if len(body) > maxPhoto {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "photo_too_big", "The photo is over 2 MB. Take it again at a lower size.")
		return
	}
	kind := http.DetectContentType(body)
	if !photoTypes[kind] {
		httpx.Error(w, http.StatusBadRequest, "bad_photo", "Use a PNG, JPEG or WebP photo.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var inspection uuid.UUID
		if err := tx.QueryRow(r.Context(), `select id from room_inspection where room_id = $1 and property_id = $2 order by created_at desc limit 1`, id, a.PropertyID).Scan(&inspection); err != nil {
			return ErrNotFound
		}
		_, err := tx.Exec(r.Context(), `insert into inspection_photo (inspection_id, organization_id, content_type, data, created_at) values ($1, $2, $3, $4, $5)
			on conflict (inspection_id) do update set content_type = excluded.content_type, data = excluded.data, created_at = excluded.created_at`, inspection, a.OrgID, kind, body, h.Clock())
		return err
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *handler) getInspectionPhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var kind string
	var data []byte
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select p.content_type, p.data from inspection_photo p join room_inspection i on i.id = p.inspection_id
			where i.room_id = $1 and i.property_id = $2 order by i.created_at desc limit 1`, id, a.PropertyID).Scan(&kind, &data)
	})
	if fail(w, err) {
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	_, _ = w.Write(data)
}
