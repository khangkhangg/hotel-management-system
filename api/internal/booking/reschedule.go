package booking

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/rooms"
)

// Rescheduled says what the change did to the price, so the desk can tell the guest.
type Rescheduled struct {
	Total         int64 `json:"total"`
	PreviousTotal int64 `json:"previousTotal"`
}

var errChanged = errors.New("booking: changed by someone else")

type seenStay struct {
	From   string `json:"from"`
	To     string `json:"to"`
	RoomID string `json:"roomId"`
}

// Reschedule gives one room of a booking new dates, and optionally another room of the same type.
// The old nights go back to inventory and the new ones are taken in one transaction, so a refused
// change leaves the booking as it was. A guest who has checked in can only stay longer or shorter:
// the arrival day does not move.
func Reschedule(ctx context.Context, tx pgx.Tx, orgID, propertyID, id uuid.UUID, reservationRoom *uuid.UUID, fromDay, toDay string, roomID *uuid.UUID, now time.Time) (Rescheduled, error) {
	status, code, err := lock(ctx, tx, propertyID, id)
	if err != nil {
		return Rescheduled{}, err
	}
	if status != "confirmed" && status != "pending" && status != "checked_in" {
		return Rescheduled{}, ErrBadStatus
	}
	from, e1 := time.Parse(day, fromDay)
	to, e2 := time.Parse(day, toDay)
	nights := int(to.Sub(from).Hours() / 24)
	if e1 != nil || e2 != nil || nights < 1 || nights > MaxNights {
		return Rescheduled{}, ErrBad
	}

	var rrID, typeID, planID uuid.UUID
	var oldRoom *uuid.UUID
	var oldFrom, oldTo time.Time
	var adults, children int
	err = tx.QueryRow(ctx, `select id, room_type_id, rate_plan_id, room_id, lower(stay), upper(stay), adults, children
		from reservation_room where reservation_id = $1 and active and ($2::uuid is null or id = $2) order by lower(stay), id limit 1`,
		id, reservationRoom).Scan(&rrID, &typeID, &planID, &oldRoom, &oldFrom, &oldTo, &adults, &children)
	if err != nil {
		return Rescheduled{}, ErrNotFound
	}
	today, _, err := HotelToday(ctx, tx, orgID, propertyID, now)
	if err != nil {
		return Rescheduled{}, err
	}
	if status == "checked_in" {
		if !from.Equal(oldFrom) {
			return Rescheduled{}, ErrBadStatus
		}
	} else if from.Before(today) {
		return Rescheduled{}, ErrPast
	}
	if tooFar(to, today) {
		return Rescheduled{}, ErrTooFar
	}

	newRoom := oldRoom
	if roomID != nil && (oldRoom == nil || *oldRoom != *roomID) {
		var roomType uuid.UUID
		var roomStatus string
		if err := tx.QueryRow(ctx, `select room_type_id, status from room where id = $1 and property_id = $2`, *roomID, propertyID).Scan(&roomType, &roomStatus); err != nil {
			return Rescheduled{}, ErrNotFound
		}
		if roomType != typeID {
			return Rescheduled{}, ErrWrongType
		}
		if roomStatus == "out_of_order" {
			return Rescheduled{}, ErrRoomNotReady
		}
		newRoom = roomID
	}
	if newRoom != nil {
		var blocked bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from maintenance_ticket t where t.room_id = $1 and t.status <> 'done' and t.blocks_from is not null and t.blocks_from < $3 and t.blocks_to > $2)`, *newRoom, from, to).Scan(&blocked); err != nil {
			return Rescheduled{}, err
		}
		if blocked {
			return Rescheduled{}, ErrRoomNotReady
		}
	}

	long, err := longstay.Booked(ctx, tx, id)
	if err != nil {
		return Rescheduled{}, err
	}
	var priced []rooms.Night
	var total int64
	switch {
	case long == nil:
		priced, total, err = rooms.Price(ctx, tx, planID, from, to, adults, children)
	case nights < long.MinNights || nights > long.MaxNights:
		err = rooms.LengthError{Min: long.MinNights, Max: long.MaxNights}
	default:
		// The booked rent prices every night again, so each period still adds up to it.
		priced, total = rooms.LongStayNights(long.MonthlyRent, from, to, long.PartPeriod)
	}
	if err != nil {
		return Rescheduled{}, err
	}
	if err := checkRules(ctx, tx, planID, from, to); err != nil {
		return Rescheduled{}, err
	}

	// Lock every night either range touches, in date order, then give back the old nights and take the new ones.
	lo, hi := oldFrom, oldTo
	if from.Before(lo) {
		lo = from
	}
	if to.After(hi) {
		hi = to
	}
	if _, err := tx.Exec(ctx, `select 1 from inventory where room_type_id = $1 and date >= $2 and date < $3 order by date for update`, typeID, lo, hi); err != nil {
		return Rescheduled{}, err
	}
	if _, err := tx.Exec(ctx, `update inventory set sold = sold - 1 where room_type_id = $1 and date >= $2 and date < $3`, typeID, oldFrom, oldTo); err != nil {
		return Rescheduled{}, err
	}
	tag, err := tx.Exec(ctx, `update inventory set sold = sold + 1 where room_type_id = $1 and date >= $2 and date < $3 and sold + blocked < total`, typeID, from, to)
	if err != nil {
		return Rescheduled{}, err
	}
	if int(tag.RowsAffected()) != nights {
		return Rescheduled{}, ErrSoldOut
	}

	var before int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(price), 0) from reservation_night where reservation_room_id = $1`, rrID).Scan(&before); err != nil {
		return Rescheduled{}, err
	}
	// A night the guest already holds keeps the price it was sold at; only new nights take today's rate.
	held := map[string]int64{}
	rows, err := tx.Query(ctx, `select date, price from reservation_night where reservation_room_id = $1`, rrID)
	if err != nil {
		return Rescheduled{}, err
	}
	for rows.Next() {
		var d time.Time
		var p int64
		if err := rows.Scan(&d, &p); err != nil {
			rows.Close()
			return Rescheduled{}, err
		}
		held[d.Format(day)] = p
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Rescheduled{}, err
	}
	total = 0
	for i, n := range priced {
		if p, ok := held[n.Date.Format(day)]; ok && long == nil {
			priced[i].Price = p
		}
		total += priced[i].Price
	}
	if _, err := tx.Exec(ctx, `delete from reservation_night where reservation_room_id = $1`, rrID); err != nil {
		return Rescheduled{}, err
	}
	for _, n := range priced {
		if _, err := tx.Exec(ctx, `insert into reservation_night (reservation_room_id, date, organization_id, price) values ($1, $2, $3, $4)`, rrID, n.Date, orgID, n.Price); err != nil {
			return Rescheduled{}, err
		}
	}
	if _, err := tx.Exec(ctx, `update reservation_room set stay = daterange($2, $3, '[)'), room_id = $4 where id = $1`, rrID, from, to, newRoom); err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23P01" {
			return Rescheduled{}, ErrRoomTaken
		}
		return Rescheduled{}, err
	}
	if _, err := tx.Exec(ctx, `update reservation set total = total - $2 + $3 where id = $1`, id, before, total); err != nil {
		return Rescheduled{}, err
	}
	if long != nil {
		// Changing the dates is how the hotel takes a notice back.
		if _, err := tx.Exec(ctx, `update long_stay set ends_on = null where reservation_id = $1`, id); err != nil {
			return Rescheduled{}, err
		}
		if _, _, err := folio.Ensure(ctx, tx, orgID, propertyID, id, now); err != nil {
			return Rescheduled{}, err
		}
	}
	if err := meals.OnStayChanged(ctx, tx, id, now); err != nil {
		return Rescheduled{}, err
	}
	err = record(ctx, tx, orgID, audit.Entry{Action: "reservation.rescheduled", TargetType: "reservation", TargetID: id, TargetLabel: code,
		Before: map[string]any{"from": oldFrom.Format(day), "to": oldTo.Format(day), "total": before},
		After:  map[string]any{"from": fromDay, "to": toDay, "total": total}})
	return Rescheduled{Total: total, PreviousTotal: before}, err
}

func (h *handler) reschedule(w http.ResponseWriter, r *http.Request) {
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
		From            string     `json:"from"`
		To              string     `json:"to"`
		RoomID          *uuid.UUID `json:"roomId"`
		ReservationRoom *uuid.UUID `json:"reservationRoomId"`
		// the room's stay as the person saw it before changing it
		Expected *seenStay `json:"expected"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	var out Rescheduled
	var who string
	var at time.Time
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var e error
		if in.Expected != nil {
			// lock first, so a second save cannot pass the check while the first is still writing
			if _, _, e = lock(r.Context(), tx, a.PropertyID, id); e != nil {
				return e
			}
			var now seenStay
			if e = tx.QueryRow(r.Context(), `select to_char(lower(stay), 'YYYY-MM-DD'), to_char(upper(stay), 'YYYY-MM-DD'), coalesce(room_id::text, '')
				from reservation_room where reservation_id = $1 and active and ($2::uuid is null or id = $2) order by lower(stay), id limit 1`,
				id, in.ReservationRoom).Scan(&now.From, &now.To, &now.RoomID); e != nil {
				return e
			}
			if now != *in.Expected {
				who, at = audit.LastChange(r.Context(), tx, a.OrgID, "reservation", id, "reservation.")
				return errChanged
			}
		}
		out, e = Reschedule(r.Context(), tx, a.OrgID, a.PropertyID, id, in.ReservationRoom, in.From, in.To, in.RoomID, h.Clock())
		return e
	})
	if errors.Is(err, errChanged) {
		httpx.Conflict(w, "changed", "Someone saved this before you did.", map[string]any{"changedBy": who, "at": at})
		return
	}
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}
