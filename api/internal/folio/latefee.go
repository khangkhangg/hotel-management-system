package folio

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
)

var (
	errNoLateFee    = errors.New("folio: no late fee to waive")
	errAlreadyAsked = errors.New("folio: a waiver already waits")
	errMayNotWaive  = errors.New("folio: this role may not waive a late fee")
)

// mayWaive follows the long stay rule on who may waive a late fee.
func mayWaive(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, role access.Role) (bool, error) {
	rules, err := longstay.Rules(ctx, tx, propertyID)
	return slices.Contains(rules.WaiveRoles, role), err
}

// takeOff adds the line that takes a waived fee off its bill. The fee line itself stays.
func takeOff(ctx context.Context, tx pgx.Tx, orgID, periodID, by uuid.UUID, amount int64, now time.Time) error {
	_, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, billing_period_id, kind, description, unit_price, posted_by, created_at)
		select $1, $2, folio_id, id, 'adjustment', 'Late fee waived', $4, $5, $6 from billing_period where id = $3`, ids.New(), orgID, periodID, -amount, by, now)
	return err
}

// lockBill locks the folio of a sent, unpaid bill of this property and returns its late fee.
func lockBill(ctx context.Context, tx pgx.Tx, propertyID, periodID uuid.UUID) (reservationID uuid.UUID, fee int64, err error) {
	var status string
	err = tx.QueryRow(ctx, `select p.reservation_id, p.status, coalesce((select unit_price from folio_line where id = p.late_fee_line_id), 0)
		from billing_period p join reservation r on r.id = p.reservation_id join folio f on f.id = p.folio_id
		where p.id = $1 and r.property_id = $2 for update of f`, periodID, propertyID).Scan(&reservationID, &status, &fee)
	if err == nil && (status != "open" || fee == 0) {
		err = errNoLateFee
	}
	return reservationID, fee, err
}

// askWaiver takes the late fee off at once for a role that may waive, and otherwise asks one.
func (h *handler) askWaiver(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	periodID, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct{ Reason string }
	if !httpx.Decode(w, r, &in) {
		return
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len(reason) > 500 {
		bad(w, "Write why the late fee should be waived.")
		return
	}
	status := "pending"
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx, now := r.Context(), h.Clock()
		reservationID, fee, err := lockBill(ctx, tx, a.PropertyID, periodID)
		if err != nil {
			return err
		}
		var before string
		if err := tx.QueryRow(ctx, `select coalesce((select status from late_fee_waiver where billing_period_id = $1 and status in ('pending', 'approved')), '')`, periodID).Scan(&before); err != nil {
			return err
		}
		if before == "approved" {
			return errNoLateFee
		} else if before == "pending" {
			return errAlreadyAsked
		}
		may, err := mayWaive(ctx, tx, a.PropertyID, a.Role)
		if err != nil {
			return err
		}
		var decider *uuid.UUID
		var decided *time.Time
		if may {
			status, decider, decided = "approved", &a.UserID, &now
			if err := takeOff(ctx, tx, a.OrgID, periodID, a.UserID, fee, now); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `insert into late_fee_waiver (id, organization_id, billing_period_id, amount, reason, status, requested_by, decided_by, created_at, decided_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, ids.New(), a.OrgID, periodID, fee, reason, status, a.UserID, decider, now, decided); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "late_fee_waiver." + status, TargetType: "reservation", TargetID: reservationID, Reason: reason,
			After: map[string]any{"billingPeriodId": periodID, "amount": fee}})
	})
	if !failWaiver(w, err) {
		httpx.JSON(w, http.StatusCreated, map[string]string{"status": status})
	}
}

func (h *handler) decideWaiver(approve bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, ok := scope(w, r)
		if !ok {
			return
		}
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			ctx, now := r.Context(), h.Clock()
			var periodID, reservationID uuid.UUID
			var status string
			var amount int64
			if err := tx.QueryRow(ctx, `select w.billing_period_id, p.reservation_id, w.status, w.amount from late_fee_waiver w
				join billing_period p on p.id = w.billing_period_id join reservation r on r.id = p.reservation_id
				where w.id = $1 and r.property_id = $2 for update of w`, id, a.PropertyID).Scan(&periodID, &reservationID, &status, &amount); err != nil {
				return err
			}
			if may, err := mayWaive(ctx, tx, a.PropertyID, a.Role); err != nil || !may {
				return errors.Join(err, errMayNotWaive)
			}
			if status != "pending" {
				return ErrAlreadyDecided
			}
			next := "rejected"
			if approve {
				next = "approved"
				if _, _, err := lockBill(ctx, tx, a.PropertyID, periodID); err != nil {
					return err
				}
				if err := takeOff(ctx, tx, a.OrgID, periodID, a.UserID, amount, now); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `update late_fee_waiver set status = $2, decided_by = $3, decided_at = $4 where id = $1`, id, next, a.UserID, now); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Entry{Action: "late_fee_waiver." + next, TargetType: "reservation", TargetID: reservationID,
				After: map[string]any{"billingPeriodId": periodID, "amount": amount}})
		})
		if !failWaiver(w, err) {
			w.WriteHeader(http.StatusNoContent)
		}
	}
}

func failWaiver(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, ErrNotYours):
		httpx.Error(w, http.StatusConflict, "not_yours", "Only the person who asked can withdraw this request.")
	case errors.Is(err, errNoLateFee):
		httpx.Error(w, http.StatusConflict, "no_late_fee", "This bill has no late fee to waive.")
	case errors.Is(err, errAlreadyAsked):
		httpx.Error(w, http.StatusConflict, "already_asked", "A waiver for this bill already waits for a decision.")
	case errors.Is(err, errMayNotWaive):
		httpx.Error(w, http.StatusForbidden, "forbidden", "You do not have permission to do that.")
	case errors.Is(err, ErrAlreadyDecided):
		httpx.Error(w, http.StatusConflict, "already_decided", "That request was already decided.")
	default:
		return fail(w, err)
	}
	return true
}

// withdrawWaiver closes a request its asker no longer wants decided.
func (h *handler) withdrawWaiver(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		var reservationID uuid.UUID
		var requester *uuid.UUID
		var status string
		var amount int64
		if err := tx.QueryRow(ctx, `select p.reservation_id, w.requested_by, w.status, w.amount from late_fee_waiver w
			join billing_period p on p.id = w.billing_period_id join reservation r on r.id = p.reservation_id
			where w.id = $1 and r.property_id = $2 for update of w`, id, a.PropertyID).Scan(&reservationID, &requester, &status, &amount); err != nil {
			return err
		}
		if status != "pending" {
			return ErrAlreadyDecided
		}
		if requester == nil || *requester != a.UserID {
			return ErrNotYours
		}
		if _, err := tx.Exec(ctx, `update late_fee_waiver set status = 'withdrawn', decided_at = $2 where id = $1`, id, h.Clock()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "late_fee_waiver.withdrawn", TargetType: "reservation", TargetID: reservationID, After: map[string]any{"amount": amount}})
	})
	if !failWaiver(w, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// listWaivers shows the late fee waivers that wait for a decision.
func (h *handler) listWaivers(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	type row struct {
		ID            uuid.UUID `json:"id"`
		ReservationID uuid.UUID `json:"reservationId"`
		Guest         string    `json:"guest"`
		Room          string    `json:"room"`
		Amount        int64     `json:"amount"`
		Reason        string    `json:"reason"`
		AskedBy       string    `json:"askedBy"`
		Currency      string    `json:"currency"`
	}
	out := struct {
		Rows      []row `json:"rows"`
		CanDecide bool  `json:"canDecide"`
	}{Rows: []row{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (err error) {
		if out.CanDecide, err = mayWaive(r.Context(), tx, a.PropertyID, a.Role); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select w.id, r.id, g.name,
			coalesce((select rm.number from reservation_room rr join room rm on rm.id = rr.room_id where rr.reservation_id = r.id order by rr.active desc limit 1), ''),
			w.amount, w.reason, coalesce(u.name, ''), pr.currency
			from late_fee_waiver w join billing_period p on p.id = w.billing_period_id join reservation r on r.id = p.reservation_id
			join guest g on g.id = r.guest_id join property pr on pr.id = r.property_id left join app_user u on u.id = w.requested_by
			where r.property_id = $1 and w.status = 'pending' order by w.created_at`, a.PropertyID)
		if err != nil {
			return err
		}
		out.Rows, err = pgx.CollectRows(rows, pgx.RowToStructByPos[row])
		return err
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}
