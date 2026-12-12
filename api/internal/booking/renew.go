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
	"hotelpms/api/internal/rooms"
)

// Renewal is what a new rent does to a long stay's bill.
type Renewal struct {
	From          string `json:"from"`
	MonthlyRent   int64  `json:"monthlyRent"`
	Total         int64  `json:"total"`
	PreviousTotal int64  `json:"previousTotal"`
	Balance       int64  `json:"balance"`
	Currency      string `json:"currency"`
}

// Renew prices a long stay's nights from the first night of a month at a new monthly rent. Months already
// sent keep their rent, so the change starts on a month that is still upcoming. A refusal is a NoticeRefusal.
func Renew(ctx context.Context, tx pgx.Tx, orgID, propertyID, id uuid.UUID, fromDay string, rent int64, preview bool, now time.Time) (Renewal, error) {
	var out Renewal
	status, code, err := lock(ctx, tx, propertyID, id)
	if err != nil {
		return out, err
	}
	var partPeriod string
	var rrID uuid.UUID
	var departure time.Time
	if err := tx.QueryRow(ctx, `select l.part_period, rr.id, upper(rr.stay) from long_stay l join reservation_room rr on rr.reservation_id = l.reservation_id and rr.active where l.reservation_id = $1`, id).
		Scan(&partPeriod, &rrID, &departure); err != nil {
		return out, ErrNotFound
	}
	if status == "cancelled" || status == "no_show" || status == "checked_out" {
		return out, NoticeRefusal{"not_active", "This stay has ended, so its rent cannot change."}
	}
	from, err := time.Parse(day, fromDay)
	if err != nil {
		return out, NoticeRefusal{"not_a_period_start", "The new rent starts on the first night of a month of this stay."}
	}
	var periodStatus string
	if err := tx.QueryRow(ctx, `select status from billing_period where reservation_id = $1 and lower(period) = $2`, id, from).Scan(&periodStatus); err != nil {
		return out, NoticeRefusal{"not_a_period_start", "The new rent starts on the first night of a month of this stay."}
	}
	if periodStatus == "open" || periodStatus == "issued" {
		return out, NoticeRefusal{"period_sent", "That month's bill is already sent, so its rent stays."}
	}
	nights, after := rooms.LongStayNights(rent, from, departure, partPeriod)
	var before int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(price), 0) from reservation_night where reservation_room_id = $1 and date >= $2`, rrID, from).Scan(&before); err != nil {
		return out, err
	}
	for _, n := range nights {
		if _, err := tx.Exec(ctx, `update reservation_night set price = $3 where reservation_room_id = $1 and date = $2`, rrID, n.Date, n.Price); err != nil {
			return out, err
		}
	}
	var total int64
	if err := tx.QueryRow(ctx, `update reservation set total = total - $2 + $3 where id = $1 returning total`, id, before, after).Scan(&total); err != nil {
		return out, err
	}
	if _, _, err := folio.Ensure(ctx, tx, orgID, propertyID, id, now); err != nil {
		return out, err
	}
	out = Renewal{From: fromDay, MonthlyRent: rent, Total: total, PreviousTotal: total - after + before}
	if out.Balance, out.Currency, err = folio.Balance(ctx, tx, orgID, propertyID, id, now); err != nil || preview {
		return out, err
	}
	return out, record(ctx, tx, orgID, audit.Entry{Action: "long_stay.renew", TargetType: "reservation", TargetID: id, TargetLabel: code,
		After: map[string]any{"from": fromDay, "monthlyRent": rent}})
}

// renew changes the rent of the months of a long stay that are not sent yet. With preview it only says what that would cost.
func (h *handler) renew(w http.ResponseWriter, r *http.Request) {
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
		From        string `json:"from"`
		MonthlyRent int64  `json:"monthlyRent"`
		Preview     bool   `json:"preview"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.MonthlyRent < 1 || in.MonthlyRent > 1_000_000_000_000 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give the monthly rent as an amount above zero.")
		return
	}
	var out Renewal
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var err error
		out, err = Renew(r.Context(), tx, a.OrgID, a.PropertyID, id, in.From, in.MonthlyRent, in.Preview, h.Clock())
		if err == nil && in.Preview {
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
