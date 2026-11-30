package booking

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
)

type stayState struct {
	Status       string `json:"status"`
	RoomAssigned bool   `json:"roomAssigned"`
	Paid         int64  `json:"paid"`
	Owes         int64  `json:"owes"`
	Step         string `json:"step"` // assign, take_payment, check_in or done
	Note         string `json:"note"`
}

// stayStateOf says how far the chain has got. It is read from the data every time, so a half done chain
// shows the step that is left and nothing is stored or retried.
func stayStateOf(ctx context.Context, tx pgx.Tx, a access.Actor, id uuid.UUID, now time.Time) (s stayState, err error) {
	var unassigned int
	if err = tx.QueryRow(ctx, `select r.status, (select count(*) from reservation_room where reservation_id = r.id and active and room_id is null)
		from reservation r where r.id = $1 and r.property_id = $2`, id, a.PropertyID).Scan(&s.Status, &unassigned); err != nil {
		return s, err
	}
	s.RoomAssigned = unassigned == 0
	if err = tx.QueryRow(ctx, `select coalesce(sum(p.amount), 0) from payment p join folio f on f.id = p.folio_id where f.reservation_id = $1 and p.purpose = 'stay'`, id).Scan(&s.Paid); err != nil {
		return s, err
	}
	if s.Owes, _, err = folio.Balance(ctx, tx, a.OrgID, a.PropertyID, id, now); err != nil {
		return s, err
	}
	switch {
	case s.Status != "confirmed" && s.Status != "pending":
		s.Step = "done"
	case !s.RoomAssigned:
		s.Step = "assign"
	case s.Owes > 0:
		s.Step, s.Note = "take_payment", "room_assigned_money_not_taken"
	default:
		s.Step = "check_in"
	}
	return s, nil
}

func (h *handler) stayState(w http.ResponseWriter, r *http.Request) {
	a, ok := property(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var s stayState
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		s, e = stayStateOf(r.Context(), tx, a, id, h.Clock())
		return e
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, s)
	}
}

// chain assigns the room, takes the money and checks in. Each step has its own transaction, so a step that fails
// leaves the steps before it done and answers with the error. Nothing is tried again; the stay state names the step left.
func (h *handler) chain(w http.ResponseWriter, r *http.Request) {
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
		RoomID          string  `json:"roomId"`
		ReservationRoom *string `json:"reservationRoom"`
		Method          string  `json:"method"`
		Amount          int64   `json:"amount"`
		Note            string  `json:"note"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		s, err := stayStateOf(r.Context(), tx, a, id, h.Clock())
		if err != nil || s.RoomAssigned {
			return err
		}
		roomID, err := uuid.Parse(in.RoomID)
		if err != nil {
			return ErrNoRoom
		}
		var rr *uuid.UUID
		if in.ReservationRoom != nil {
			v, err := uuid.Parse(*in.ReservationRoom)
			if err != nil {
				return ErrBad
			}
			rr = &v
		}
		return Assign(r.Context(), tx, a.PropertyID, id, roomID, rr, false, "")
	})
	if fail(w, err) {
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		s, err := stayStateOf(r.Context(), tx, a, id, h.Clock())
		if err != nil || s.Owes <= 0 || in.Method == "later" { // later: check in and settle at check-out
			return err
		}
		amount := in.Amount
		if amount == 0 {
			amount = s.Owes
		}
		folioID, _, err := folio.Ensure(r.Context(), tx, a.OrgID, a.PropertyID, id, h.Clock())
		if err != nil {
			return err
		}
		_, err = folio.AddPayment(r.Context(), tx, a.OrgID, a.PropertyID, folioID, a.UserID, in.Method, amount, in.Note, h.Clock())
		return err
	})
	switch {
	case errors.Is(err, folio.ErrDayClosed):
		httpx.Error(w, http.StatusConflict, "payment_failed", "The day is closed. A manager can reopen it.")
		return
	case errors.Is(err, folio.ErrBad):
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the payment method and the amount.")
		return
	case fail(w, err):
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return CheckIn(r.Context(), tx, a.OrgID, a.PropertyID, id, h.Clock())
	})
	if !fail(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}
