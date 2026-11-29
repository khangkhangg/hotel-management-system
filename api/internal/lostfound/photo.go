package lostfound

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

// putPhoto stores the body as the item's photo. The type comes from the bytes, not from the request.
func (h *handler) putPhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxPhoto+1))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "The photo could not be read.")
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
		if err := tx.QueryRow(r.Context(), `select count(*) from lost_item where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&n); err != nil || n == 0 {
			if err == nil {
				err = pgx.ErrNoRows
			}
			return err
		}
		_, err := tx.Exec(r.Context(), `insert into lost_item_photo (item_id, organization_id, content_type, data, created_at) values ($1, $2, $3, $4, $5)
			on conflict (item_id) do update set content_type = excluded.content_type, data = excluded.data, created_at = excluded.created_at`, id, a.OrgID, kind, body, h.Clock())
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

func (h *handler) getPhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	var kind string
	var data []byte
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select p.content_type, p.data from lost_item_photo p join lost_item i on i.id = p.item_id where i.id = $1 and i.property_id = $2`, id, a.PropertyID).Scan(&kind, &data)
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no photo.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		w.Header().Set("Content-Type", kind)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, max-age=300")
		_, _ = w.Write(data)
	}
}
