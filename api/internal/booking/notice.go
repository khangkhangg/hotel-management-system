package booking

import (
	"context"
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

// Notice is what giving notice does to a long stay.
type Notice struct {
	MoveOut         string `json:"moveOut"`
	PreviousMoveOut string `json:"previousMoveOut"`
	Earliest        string `json:"earliest"`
	Total           int64  `json:"total"`
	PreviousTotal   int64  `json:"previousTotal"`
	Balance         int64  `json:"balance"`
	Currency        string `json:"currency"`
}

// NoticeRefusal says why this stay cannot take that notice.
type NoticeRefusal struct{ Code, Message string }

func (e NoticeRefusal) Error() string { return e.Message }

// GiveNotice moves a long stay's move out to an earlier day, no sooner than the notice period allows. An empty
// moveOutDay takes the earliest day. With preview the caller must roll the transaction back.
func GiveNotice(ctx context.Context, tx pgx.Tx, orgID, propertyID, id uuid.UUID, moveOutDay string, preview bool, now time.Time) (Notice, error) {
	var out Notice
	status, code, err := lock(ctx, tx, propertyID, id)
	if err != nil {
		return out, err
	}
	var noticeDays, minNights int
	var arrival, departure time.Time
	if err := tx.QueryRow(ctx, `select l.notice_days, l.min_nights, lower(rr.stay), upper(rr.stay) from long_stay l
		join reservation_room rr on rr.reservation_id = l.reservation_id and rr.active where l.reservation_id = $1`, id).
		Scan(&noticeDays, &minNights, &arrival, &departure); errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	} else if err != nil {
		return out, err
	}
	if status != "checked_in" {
		return out, NoticeRefusal{"not_in_house", "Notice is for a guest who has moved in. Before that, cancel or change the dates."}
	}
	today, _, err := HotelToday(ctx, tx, orgID, propertyID, now)
	if err != nil {
		return out, err
	}
	earliest := today.AddDate(0, 0, noticeDays+1)
	if least := arrival.AddDate(0, 0, minNights); earliest.Before(least) {
		earliest = least
	}
	if !earliest.Before(departure) {
		return out, NoticeRefusal{"notice_too_late", "It is too late to move out sooner. The stay ends on " + departure.Format(day) + "."}
	}
	moveOut := earliest
	if moveOutDay != "" {
		if moveOut, err = time.Parse(day, moveOutDay); err != nil || !moveOut.Before(departure) {
			return out, ErrBad
		}
	}
	if moveOut.Before(earliest) {
		return out, NoticeRefusal{"too_early", "The first move out day the notice period allows is " + earliest.Format(day) + "."}
	}
	changed, err := Reschedule(ctx, tx, orgID, propertyID, id, nil, arrival.Format(day), moveOut.Format(day), nil, now)
	if err != nil {
		return out, err
	}
	if _, err := tx.Exec(ctx, `update long_stay set ends_on = $2 where reservation_id = $1`, id, moveOut); err != nil {
		return out, err
	}
	out.MoveOut, out.PreviousMoveOut, out.Earliest = moveOut.Format(day), departure.Format(day), earliest.Format(day)
	out.Total, out.PreviousTotal = changed.Total, changed.PreviousTotal
	if out.Balance, out.Currency, err = folio.Balance(ctx, tx, orgID, propertyID, id, now); err != nil || preview {
		return out, err
	}
	return out, record(ctx, tx, orgID, audit.Entry{Action: "long_stay.notice", TargetType: "reservation", TargetID: id, TargetLabel: code,
		After: map[string]string{"moveOut": out.MoveOut}})
}

// notice takes a notice at the desk. There is no undo: the hotel takes it back by changing the dates.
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
	var out Notice
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var err error
		if out, err = GiveNotice(r.Context(), tx, a.OrgID, a.PropertyID, id, in.MoveOut, in.Preview, h.Clock()); err == nil && in.Preview {
			return errPreview
		}
		return err
	})
	var refused NoticeRefusal
	switch {
	case errors.As(err, &refused):
		httpx.Error(w, http.StatusConflict, refused.Code, refused.Message)
	case errors.Is(err, errPreview) || !fail(w, err):
		httpx.JSON(w, http.StatusOK, out)
	}
}
