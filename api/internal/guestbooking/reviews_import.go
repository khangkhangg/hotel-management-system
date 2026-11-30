package guestbooking

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

type importRow struct {
	Reference string `json:"reference"` // the Booking.com booking number
	Score     int    `json:"score"`     // Booking.com scores from 1 to 10
	Name      string `json:"name"`
	Comment   string `json:"comment"`
}

type skipped struct {
	Reference string `json:"reference"`
	Reason    string `json:"reason"` // no_booking or already
}

// importReviews stores reviews copied from Booking.com. Each one is matched to its booking by the booking number. They
// are kept hidden, because they belong to Booking.com and the hotel chooses whether its own page shows them.
func (h *handler) importReviews(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in struct {
		Reviews []importRow `json:"reviews"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if len(in.Reviews) == 0 || len(in.Reviews) > 200 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Send between 1 and 200 reviews.")
		return
	}
	for i := range in.Reviews {
		x := &in.Reviews[i]
		x.Reference, x.Name, x.Comment = strings.TrimSpace(x.Reference), strings.TrimSpace(x.Name), strings.TrimSpace(x.Comment)
		if x.Reference == "" || utf8.RuneCountInString(x.Reference) > 100 || x.Score < 1 || x.Score > 10 || utf8.RuneCountInString(x.Name) > 100 || utf8.RuneCountInString(x.Comment) > 2000 {
			httpx.Error(w, http.StatusBadRequest, "bad_request", "Each review needs a booking number, a score from 1 to 10, a name up to 100 characters and a comment up to 2000.")
			return
		}
	}
	out := struct {
		Imported int       `json:"imported"`
		Skipped  []skipped `json:"skipped"`
	}{Skipped: []skipped{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		for _, x := range in.Reviews {
			var res uuid.UUID
			var guest string
			err := tx.QueryRow(r.Context(), `select r.id, g.name from reservation r join guest g on g.id = r.guest_id
				where r.property_id = $1 and r.source_channel = 'booking_com' and r.channel_booking_ref = $2`, a.PropertyID, x.Reference).Scan(&res, &guest)
			if errors.Is(err, pgx.ErrNoRows) {
				out.Skipped = append(out.Skipped, skipped{x.Reference, "no_booking"})
				continue
			}
			if err != nil {
				return err
			}
			if x.Name == "" {
				x.Name = displayName(guest)
			}
			tag, err := tx.Exec(r.Context(), `insert into review (id, organization_id, property_id, reservation_id, rating, comment, name, status, source, created_at)
				values ($1, $2, $3, $4, $5, $6, $7, 'hidden', 'booking_com', $8) on conflict (reservation_id) do nothing`,
				ids.New(), a.OrgID, a.PropertyID, res, (x.Score+1)/2, x.Comment, x.Name, h.Clock())
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				out.Skipped = append(out.Skipped, skipped{x.Reference, "already"})
				continue
			}
			out.Imported++
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "review.import", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"imported": out.Imported, "skipped": len(out.Skipped)}})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
