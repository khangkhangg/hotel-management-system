package guestbooking

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// DropPhotos deletes the ID photos whose keeping time is over. The typed fields stay, because the law asks for them.
func DropPhotos(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	rows, err := pool.Query(ctx, `select organization_id, property_id from all_properties()`)
	if err != nil {
		return err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ Org, Prop uuid.UUID }])
	if err != nil {
		return err
	}
	var failed []error
	for _, s := range all {
		// The count starts at the check-out, or at the departure date when nobody checked the stay out.
		failed = append(failed, db.WithOrg(ctx, pool, s.Org, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `update stay_registration s set document_photo = null, document_photo_type = ''
				from reservation r join property p on p.id = r.property_id
				where s.reservation_id = r.id and s.property_id = $1 and s.document_photo is not null and r.status <> 'checked_in'
					and (r.status = 'cancelled' or coalesce((r.checked_out_at at time zone p.time_zone)::date,
						(select max(upper(q.stay)) from reservation_room q where q.reservation_id = r.id and q.active), s.departure_date)
						+ p.id_photo_days <= ($2::timestamptz at time zone p.time_zone)::date)`, s.Prop, now)
			return err
		}))
	}
	return errors.Join(failed...)
}

func photoDays(ctx context.Context, tx pgx.Tx, prop any) (days int, err error) {
	err = tx.QueryRow(ctx, `select id_photo_days from property where id = $1`, prop).Scan(&days)
	return days, err
}

func (h *handler) getPhotoDays(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var days int
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		days, e = photoDays(r.Context(), tx, a.PropertyID)
		return
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"photoDays": days})
}

func (h *handler) putPhotoDays(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		PhotoDays *int `json:"photoDays"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.PhotoDays == nil || *in.PhotoDays < 0 || *in.PhotoDays > 365 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose 0 to 365 days.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `update property set id_photo_days = $2 where id = $1`, a.PropertyID, *in.PhotoDays); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "registration.settings", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"photoDays": *in.PhotoDays}})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
