package extras

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
)

// Service is what makes an extra something the guest asks for: the desk answers, and the price reaches the bill on accept.
// Hours are "HH:MM" in the hotel's time zone, and "" or 0 means no limit.
type Service struct {
	Description string `json:"description"`
	ByRequest   bool   `json:"byRequest"`
	NeedsSlot   bool   `json:"needsSlot"`
	LeadHours   int    `json:"leadHours"`
	OpenFrom    string `json:"openFrom"`
	OpenTo      string `json:"openTo"`
	MaxPerDay   int    `json:"maxPerDay"`
}

func hhmm(s string) bool {
	_, err := time.Parse("15:04", s)
	return s == "" || err == nil
}

// ok checks a new extra. The rules of a service apply only to a service by request, which also may charge per guest or per request only.
func (s Service) ok(unit string) bool {
	if !patchOK(&s.Description, &s.LeadHours, &s.OpenFrom, &s.OpenTo, &s.MaxPerDay) || s.MaxPerDay < 0 {
		return false
	}
	if s.ByRequest {
		return unit == "each" || unit == "per_person"
	}
	return s.Description == "" && !s.NeedsSlot && s.LeadHours == 0 && s.OpenFrom == "" && s.OpenTo == "" && s.MaxPerDay == 0
}

// patchOK checks the service fields of an edit, each only when it was sent. The database checks that closing comes after opening.
func patchOK(desc *string, lead *int, from, to *string, perDay *int) bool {
	return (desc == nil || utf8.RuneCountInString(*desc) <= 500) && (lead == nil || (*lead >= 0 && *lead <= 720)) &&
		(from == nil || hhmm(*from)) && (to == nil || hhmm(*to)) && (perDay == nil || (*perDay >= 0 && *perDay <= 10000))
}

const maxServicePhoto = 1 << 20

// mountServices adds the photo of a service. Guests read it by the hotel's address.
// shortcut: the photo is kept as sent (1 MB, png, jpeg or webp), replace it with a resize when photos are large.
func (h *handler) mountServices(mux *http.ServeMux, wrap func(http.HandlerFunc, ...access.Permission) http.HandlerFunc, manage access.Permission) {
	mux.HandleFunc("/api/extra-photo/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: wrap(h.putPhoto, manage), http.MethodDelete: wrap(h.deletePhoto, manage)}))
	mux.HandleFunc("/api/public/{slug}/extras/{id}/photo", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.publicPhoto}))
}

func (h *handler) putPhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, maxServicePhoto+1))
	mime := http.DetectContentType(data)
	if err != nil || len(data) > maxServicePhoto || (mime != "image/png" && mime != "image/jpeg" && mime != "image/webp") {
		httpx.Error(w, http.StatusBadRequest, "bad_photo", "Use a PNG, JPEG or WebP picture of up to 1 MB.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update extra set photo = $3, photo_type = $4 where id = $1 and property_id = $2`, id, a.PropertyID, data, mime)
		if err == nil && tag.RowsAffected() == 0 {
			err = pgx.ErrNoRows
		}
		return err
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		notFound(w)
	case err != nil:
		internal(w)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *handler) deletePhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	if err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `update extra set photo = null, photo_type = null where id = $1 and property_id = $2`, id, a.PropertyID)
		return err
	}); err != nil {
		internal(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) publicPhoto(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var org, prop uuid.UUID
	var mime string
	var data []byte
	err = h.Pool.QueryRow(r.Context(), `select organization_id, property_id from property_by_slug($1)`, r.PathValue("slug")).Scan(&org, &prop)
	if err == nil {
		err = db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `select photo_type, photo from extra where id = $1 and property_id = $2 and active and photo is not null`, id, prop).Scan(&mime, &data)
		})
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		notFound(w)
	case err != nil:
		internal(w)
	default:
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(data)
	}
}

// PostService puts an accepted service on the stay's bill. A free service posts nothing. A per-guest price is charged for the people who asked, not for the whole stay.
// A closed or missing stay is folio.ErrBad, and a service that is gone is pgx.ErrNoRows.
func PostService(ctx context.Context, tx pgx.Tx, org, prop, reservation, extra uuid.UUID, people int, by uuid.UUID, now time.Time) error {
	s, err := loadStay(ctx, tx, prop, reservation)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return folio.ErrBad
		}
		return err
	}
	p, err := Resolve(ctx, tx, prop, extra, s.source)
	if err != nil || p.Price == 0 {
		return err
	}
	qty := 1
	if p.Unit == "per_person" {
		qty = people
	}
	cost := p.Cost * int64(qty)
	_, err = post(ctx, tx, org, prop, reservation, by, now, sale{extra: extra, source: s.source, bp: p.CommissionBP, name: p.Name, quantity: qty, unit: p.Price, amount: p.Price * int64(qty), cost: &cost})
	return err
}
