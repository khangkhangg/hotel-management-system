package meals

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
)

// chargeSQL is each order's share of each bill line of reservation $1, and what was already taken off it.
// Orders that share a line split it by portions, and the shares add up to the line.
const chargeSQL = `select s.order_id, s.line_id, (s.amount * s.upto / s.total - s.amount * (s.upto - s.portions) / s.total)::bigint as share, b.back, b.stay_back
	from (select o.id as order_id, o.portions, l.id as line_id, l.quantity * l.unit_price as amount,
			sum(o.portions) over (partition by l.id order by o.id) as upto, sum(o.portions) over (partition by l.id) as total
		from meal_order o join folio_line l on l.id = any(o.folio_line_ids) where o.reservation_id = $1) s
	cross join lateral (select coalesce(-sum(r.unit_price), 0)::bigint as back, coalesce(-sum(r.unit_price) filter (where r.by_stay), 0)::bigint as stay_back
		from folio_line r where r.reverses = s.line_id and r.meal_order_id = s.order_id) b`

type charge struct {
	Order, Line           uuid.UUID
	Share, Back, StayBack int64
}

func chargesOf(ctx context.Context, tx pgx.Tx, reservation uuid.UUID) ([]charge, error) {
	rows, err := tx.Query(ctx, chargeSQL, reservation)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[charge])
}

// OnStayChanged brings a stay's meals and their charges in line after it is cancelled, marked no-show,
// brought back, or given new dates. Orders outside new dates are left for the desk, in Needs you.
func OnStayChanged(ctx context.Context, tx pgx.Tx, reservation uuid.UUID, now time.Time) error {
	return stayChanged(ctx, tx, reservation, now, false)
}

// OnCheckOut also drops what was ordered for after the guest left.
func OnCheckOut(ctx context.Context, tx pgx.Tx, reservation uuid.UUID, now time.Time) error {
	return stayChanged(ctx, tx, reservation, now, true)
}

func stayChanged(ctx context.Context, tx pgx.Tx, reservation uuid.UUID, now time.Time, leaving bool) error {
	var property uuid.UUID
	var status, zoneName string
	var cancelledAt *time.Time
	if err := tx.QueryRow(ctx, `select r.property_id, r.status, r.cancelled_at, p.time_zone from reservation r join property p on p.id = r.property_id where r.id = $1`,
		reservation).Scan(&property, &status, &cancelledAt, &zoneName); err != nil {
		return err
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	rules, err := Settings(ctx, tx, property)
	if err != nil {
		return err
	}
	charges, err := chargesOf(ctx, tx, reservation)
	if err != nil {
		return err
	}
	by := audit.WhoFrom(ctx).UserID
	gone := status == "cancelled" || status == "no_show"
	today, err := time.Parse(time.DateOnly, now.In(zone).Format(time.DateOnly))
	if err != nil {
		return err
	}

	type order struct {
		ID           uuid.UUID
		Date         time.Time
		Slot, Status string
		Dropped      bool
		Cutoff       *int
		Approval     string // of the request a large order waits on, empty for other orders
	}
	rows, err := tx.Query(ctx, `select o.id, o.date, o.slot, o.status, o.dropped_by_stay, e.cutoff_hours,
		coalesce((select status from approval_request q where q.id = o.approval_id),
		case when o.ask is not null and o.folio_line_ids = '{}' then 'pending' else '' end) from meal_order o join extra e on e.id = o.extra_id
		where o.reservation_id = $1 order by o.id for update of o`, reservation)
	if err != nil {
		return err
	}
	orders, err := pgx.CollectRows(rows, pgx.RowToStructByPos[order])
	if err != nil {
		return err
	}
	for _, o := range orders {
		var slot Slot
		if i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == o.Slot }); i >= 0 {
			slot = rules.Slots[i]
		}
		started := !now.Before(closes(o.Date, slot, new(int), zone)) // 0 hours before is the start of the meal
		drop := (o.Status == "ordered" || o.Status == "waiting") && (gone || leaving && (o.Date.After(today) || o.Date.Equal(today) && !started))
		restore := !gone && !leaving && o.Dropped && o.Status == "cancelled" &&
			(o.Approval == "" || o.Approval == "approved" || o.Approval == "pending")
		if !drop && !restore {
			continue
		}
		next := "ordered"
		if o.Approval == "pending" {
			next = "waiting" // it still needs its approval
		}
		if drop {
			next = "cancelled"
		}
		if _, err := tx.Exec(ctx, `update meal_order set status = $2, dropped_by_stay = $3 where id = $1`, o.ID, next, drop); err != nil {
			return err
		}
		late := status == "no_show" || !now.Before(closes(o.Date, slot, o.Cutoff, zone))
		for _, c := range charges {
			if c.Order != o.ID {
				continue
			}
			amount := -c.StayBack
			if drop {
				amount = c.Share - c.Back
				if late {
					amount -= c.Share * int64(rules.LateChargePercent) / 100
				}
				amount = max(amount, 0)
			}
			if amount != 0 {
				if err := folio.Reverse(ctx, tx, c.Line, &o.ID, amount, true, by, now); err != nil {
					return err
				}
			}
		}
	}

	// A room offer's added price follows the room: its cancellation rule, and the nights that are left.
	type offered struct {
		Line         uuid.UUID
		Amount, Back int64
		Sold, Nights int
	}
	rows, err = tx.Query(ctx, `select l.id, l.quantity * l.unit_price, coalesce((select -sum(r.unit_price) from folio_line r where r.reverses = l.id and r.by_stay), 0)::bigint,
			l.offer_nights, upper(rr.stay) - lower(rr.stay)
		from folio_line l join reservation_room rr on rr.id = l.offer_room where rr.reservation_id = $1 order by l.id`, reservation)
	if err != nil {
		return err
	}
	lines, err := pgx.CollectRows(rows, pgx.RowToStructByPos[offered])
	if err != nil || len(lines) == 0 {
		return err
	}
	var fee int64
	if gone {
		if fee, err = folio.CancelFee(ctx, tx, reservation, status, cancelledAt, now); err != nil {
			return err
		}
	}
	for _, l := range lines {
		var off int64
		switch {
		case gone:
			off = l.Amount
			if fee > 0 {
				off -= l.Amount * int64(rules.LateChargePercent) / 100
			}
		case l.Sold > l.Nights:
			off = l.Amount * int64(l.Sold-l.Nights) / int64(l.Sold)
		}
		if off != l.Back {
			if err := folio.Reverse(ctx, tx, l.Line, nil, off-l.Back, true, by, now); err != nil {
				return err
			}
		}
	}
	return nil
}

// takeOff reverses what the orders still have on the bill, less keep percent of their share. Reversals
// people make on 1 stay add up under the refund limit of whoever makes the next one.
func takeOff(ctx context.Context, tx pgx.Tx, a access.Actor, reservation uuid.UUID, orders []uuid.UUID, keep int, now time.Time) (int64, error) {
	charges, err := chargesOf(ctx, tx, reservation)
	if err != nil {
		return 0, err
	}
	due := func(c charge) int64 {
		if !slices.Contains(orders, c.Order) {
			return 0
		}
		return max(c.Share-c.Back-c.Share*int64(keep)/100, 0)
	}
	var total, before int64
	for _, c := range charges {
		total += due(c)
	}
	if total == 0 {
		return 0, nil
	}
	if err := tx.QueryRow(ctx, `select coalesce(-sum(l.unit_price), 0)::bigint from folio_line l join meal_order o on o.id = l.meal_order_id
		where o.reservation_id = $1 and not l.by_stay`, reservation).Scan(&before); err != nil {
		return 0, err
	}
	limit, err := folio.RefundLimit(ctx, tx, a.PropertyID, a.Role)
	if err != nil {
		return 0, err
	}
	if before+total > limit {
		return 0, refusal{http.StatusForbidden, "over_limit", "This is over your refund limit. Ask a manager."}
	}
	for _, c := range charges {
		if amount := due(c); amount > 0 {
			if err := folio.Reverse(ctx, tx, c.Line, &c.Order, amount, false, a.UserID, now); err != nil {
				return 0, err
			}
		}
	}
	return total, nil
}

// cancelCharge reverses a cancelled order's charge, keeping the late charge once ordering has closed.
func cancelCharge(ctx context.Context, tx pgx.Tx, a access.Actor, order, reservation uuid.UUID, reason string, now time.Time) error {
	var date time.Time
	var slot, zoneName string
	var cutoff *int
	if err := tx.QueryRow(ctx, `select o.date, o.slot, e.cutoff_hours, p.time_zone from meal_order o join extra e on e.id = o.extra_id join property p on p.id = o.property_id
		where o.id = $1`, order).Scan(&date, &slot, &cutoff, &zoneName); err != nil {
		return err
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	rules, err := Settings(ctx, tx, a.PropertyID)
	if err != nil {
		return err
	}
	keep := 0
	if i := slices.IndexFunc(rules.Slots, func(s Slot) bool { return s.Slot == slot }); i >= 0 && !now.Before(closes(date, rules.Slots[i], cutoff, zone)) {
		if reason == "" || len(reason) > 500 {
			return refusal{http.StatusBadRequest, "late", "Ordering has closed for this meal. Give a reason to cancel it. The late charge stays on the bill."}
		}
		keep = rules.LateChargePercent
	}
	_, err = takeOff(ctx, tx, a, reservation, []uuid.UUID{order}, keep, now)
	return err
}

// reviewCharge keeps or reverses what cancelled orders still have on the bill, such as a no-show charge.
func (h *handler) reviewCharge(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OrderIDs []uuid.UUID `json:"orderIds"`
		Reverse  bool        `json:"reverse"`
		Reason   string      `json:"reason"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		reservation, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			return pgx.ErrNoRows
		}
		if err := tx.QueryRow(ctx, `select id from reservation where id = $1 and property_id = $2 for update`, reservation, a.PropertyID).Scan(&reservation); err != nil {
			return err
		}
		if len(in.Reason) > 500 || in.Reverse && in.Reason == "" {
			return bad("Give a reason to reverse the charge.")
		}
		var cancelled int
		if err := tx.QueryRow(ctx, `select count(*) from meal_order where reservation_id = $1 and id = any($2) and status = 'cancelled'`, reservation, in.OrderIDs).Scan(&cancelled); err != nil {
			return err
		}
		gone := refusal{http.StatusConflict, "changed", "There is no charge to review here. Load the stay again."}
		if cancelled == 0 || cancelled != len(in.OrderIDs) {
			return gone
		}
		entry := audit.Entry{Action: "meal.charge_kept", TargetType: "reservation", TargetID: reservation, Reason: in.Reason, After: map[string]any{"orderIds": in.OrderIDs}}
		if in.Reverse {
			amount, err := takeOff(ctx, tx, a, reservation, in.OrderIDs, 0, h.Clock())
			if err != nil {
				return err
			}
			if amount == 0 {
				return gone
			}
			entry.Action, entry.After = "meal.charge_reversed", map[string]any{"orderIds": in.OrderIDs, "amount": amount}
		}
		return audit.Record(ctx, tx, entry)
	}, func() { w.WriteHeader(http.StatusNoContent) })
}
