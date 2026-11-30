package booking

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
)

// errPreview rolls back a notice that was only asked about, so its cost is the real one.
var errPreview = errors.New("booking: preview")

// notice moves a long stay's move out to an earlier day, no sooner than the notice period allows.
// There is no undo: the hotel takes a notice back by changing the dates.
func (h *handler) notice(w http.ResponseWriter, r *http.Request) {
	a, ok := property(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var in struct {
		MoveOut string `json:"moveOut"`
		Preview bool   `json:"preview"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	var out struct {
		MoveOut         string `json:"moveOut"`
		PreviousMoveOut string `json:"previousMoveOut"`
		Earliest        string `json:"earliest"`
		Total           int64  `json:"total"`
		PreviousTotal   int64  `json:"previousTotal"`
		Balance         int64  `json:"balance"`
		Currency        string `json:"currency"`
	}
	var refusal, message string
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx, now := r.Context(), h.Clock()
		status, code, err := lock(ctx, tx, a.PropertyID, id)
		if err != nil {
			return err
		}
		var noticeDays, minNights int
		var arrival, departure time.Time
		if err := tx.QueryRow(ctx, `select l.notice_days, l.min_nights, lower(rr.stay), upper(rr.stay) from long_stay l
			join reservation_room rr on rr.reservation_id = l.reservation_id and rr.active where l.reservation_id = $1`, id).
			Scan(&noticeDays, &minNights, &arrival, &departure); errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if status != "checked_in" {
			refusal, message = "not_in_house", "Notice is for a guest who has moved in. Before that, cancel or change the dates."
			return errPreview
		}
		today, _, err := HotelToday(ctx, tx, a.OrgID, a.PropertyID, now)
		if err != nil {
			return err
		}
		earliest := today.AddDate(0, 0, noticeDays+1)
		if least := arrival.AddDate(0, 0, minNights); earliest.Before(least) {
			earliest = least
		}
		if !earliest.Before(departure) {
			refusal, message = "notice_too_late", "It is too late to move out sooner. The stay ends on "+departure.Format(day)+"."
			return errPreview
		}
		moveOut := earliest
		if in.MoveOut != "" {
			if moveOut, err = time.Parse(day, in.MoveOut); err != nil || !moveOut.Before(departure) {
				return ErrBad
			}
		}
		if moveOut.Before(earliest) {
			refusal, message = "too_early", "The first move out day the notice period allows is "+earliest.Format(day)+"."
			return errPreview
		}
		changed, err := Reschedule(ctx, tx, a.OrgID, a.PropertyID, id, nil, arrival.Format(day), moveOut.Format(day), nil, now)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update long_stay set ends_on = $2 where reservation_id = $1`, id, moveOut); err != nil {
			return err
		}
		out.MoveOut, out.PreviousMoveOut, out.Earliest = moveOut.Format(day), departure.Format(day), earliest.Format(day)
		out.Total, out.PreviousTotal = changed.Total, changed.PreviousTotal
		if out.Balance, out.Currency, err = folio.Balance(ctx, tx, a.OrgID, a.PropertyID, id, now); err != nil {
			return err
		}
		if in.Preview {
			return errPreview
		}
		return record(ctx, tx, a.OrgID, audit.Entry{Action: "long_stay.notice", TargetType: "reservation", TargetID: id, TargetLabel: code,
			After: map[string]string{"moveOut": out.MoveOut}})
	})
	switch {
	case refusal != "":
		httpx.Error(w, http.StatusConflict, refusal, message)
	case errors.Is(err, errPreview) || !fail(w, err):
		httpx.JSON(w, http.StatusOK, out)
	}
}
