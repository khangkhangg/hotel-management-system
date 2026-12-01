package booking

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/meals"
)

// UndoWindow is how long after a cancel or no-show the same person can take it back.
var UndoWindow = 2 * time.Minute

// AutoUndoWindow is how long anyone with edit rights can take back an automatic action; nobody is
// watching at the moment it runs, so it is much longer than a person's.
var AutoUndoWindow = 24 * time.Hour

// The audit actions of the automatic messages. Their entry holds the id of the message sent.
const (
	ActionRoomReady     = "reservation.room_ready_sent"
	ActionReviewRequest = "reservation.review_requested"
)

var ErrNothingToUndo = errors.New("booking: nothing to undo")

// Restore takes back a cancel or no-show: it puts the nights back into inventory and the booking back to its old
// status. It only works for the person who did it, within UndoWindow, while nothing else has happened to the booking.
func Restore(ctx context.Context, tx pgx.Tx, orgID, propertyID, id uuid.UUID, now time.Time) error {
	status, code, err := lock(ctx, tx, propertyID, id)
	if err != nil {
		return err
	}
	var action, before, role string
	var at time.Time
	var actor, message *uuid.UUID
	if err := tx.QueryRow(ctx,
		`select action, coalesce(before->>'status', ''), occurred_at, actor_user_id, actor_role, (after->>'messageId')::uuid from audit_log
		 where target_type = 'reservation' and target_id = $1 order by seq desc limit 1`, id).Scan(&action, &before, &at, &actor, &role, &message); err != nil {
		return ErrNothingToUndo
	}
	who := audit.WhoFrom(ctx)
	auto := actor == nil && role == "system:"+AutomationJob
	if auto && now.Sub(at) <= AutoUndoWindow {
		if message != nil && (action == ActionRoomReady || action == ActionReviewRequest) {
			if _, err := tx.Exec(ctx, `delete from guest_message where id = $1 and reservation_id = $2`, *message, id); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Entry{Action: "reservation.automation_undone", TargetType: "reservation", TargetID: id, TargetLabel: code,
				Before: map[string]string{"action": action}})
		}
	} else if actor == nil || *actor != who.UserID || now.Sub(at) > UndoWindow {
		return ErrNothingToUndo
	}
	if (status != "cancelled" && status != "no_show") || (action != "reservation.cancelled" && action != "reservation.no_show") || (before != "confirmed" && before != "pending") {
		return ErrNothingToUndo
	}
	type night struct {
		typeID   uuid.UUID
		from, to time.Time
	}
	var stays []night
	rows, err := tx.Query(ctx, `select room_type_id, lower(stay), upper(stay) from reservation_room where reservation_id = $1 order by room_type_id, lower(stay)`, id)
	if err != nil {
		return err
	}
	for rows.Next() {
		var n night
		if err := rows.Scan(&n.typeID, &n.from, &n.to); err != nil {
			rows.Close()
			return err
		}
		stays = append(stays, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, s := range stays {
		if _, err := tx.Exec(ctx, `select 1 from inventory where room_type_id = $1 and date >= $2 and date < $3 order by date for update`, s.typeID, s.from, s.to); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `update inventory set sold = sold + 1 where room_type_id = $1 and date >= $2 and date < $3 and sold + blocked < total`, s.typeID, s.from, s.to)
		if err != nil {
			return err
		}
		if int(tag.RowsAffected()) != int(s.to.Sub(s.from).Hours()/24+0.5) {
			return ErrSoldOut // rolled back by the caller
		}
	}
	// The room the guest had may have been given to someone else meanwhile; then the booking returns without a room.
	sp, err := tx.Begin(ctx)
	if err != nil {
		return err
	}
	if _, err := sp.Exec(ctx, `update reservation_room set active = true where reservation_id = $1`, id); err != nil {
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "23P01" {
			_ = sp.Rollback(ctx)
			return err
		}
		_ = sp.Rollback(ctx)
		if _, err := tx.Exec(ctx, `update reservation_room set active = true, room_id = null where reservation_id = $1`, id); err != nil {
			return err
		}
	} else if err := sp.Commit(ctx); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update reservation set status = $2, cancelled_at = null where id = $1`, id, before); err != nil {
		return err
	}
	if err := meals.OnStayChanged(ctx, tx, id, now); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "reservation.restored", TargetType: "reservation", TargetID: id, TargetLabel: code,
		Before: map[string]string{"status": status}, After: map[string]string{"status": before}})
}

func (h *handler) undo(w http.ResponseWriter, r *http.Request) {
	a, ok := property(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return Restore(r.Context(), tx, a.OrgID, a.PropertyID, id, time.Now())
	})
	if errors.Is(err, ErrNothingToUndo) {
		httpx.Error(w, http.StatusConflict, "nothing_to_undo", "That can no longer be undone.")
		return
	}
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func mountUndo(mux *http.ServeMux, d httpx.Deps, h *handler) {
	mux.HandleFunc("/api/reservations/{id}/undo", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPost: httpx.Wrap(access.Require(d, access.ReservationsEdit)(http.HandlerFunc(h.undo))),
	}))
}
