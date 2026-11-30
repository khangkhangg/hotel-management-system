package guestbooking

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
)

var errHoldShort = errors.New("guestbooking: not enough rooms to hold")

func nilUUID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

// holdRooms takes the group's rooms off sale on every night of the group, the way a maintenance block does, and writes down what it took.
// It fails when any night has fewer free rooms than the group asks for; the caller rolls everything back.
func holdRooms(ctx context.Context, tx pgx.Tx, org, prop, group, typ uuid.UUID, arrival, departure string, rooms int) error {
	var nights int
	if err := tx.QueryRow(ctx, `select ($2::date - $1::date) where exists (select 1 from room_type where id = $3 and property_id = $4)`, arrival, departure, typ, prop).Scan(&nights); err != nil {
		return errHoldShort
	}
	tag, err := tx.Exec(ctx, `update inventory set blocked = blocked + $4 where room_type_id = $1 and date >= $2::date and date < $3::date and sold + blocked + $4 <= total`, typ, arrival, departure, rooms)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != nights {
		return errHoldShort
	}
	_, err = tx.Exec(ctx, `insert into group_hold_night (group_id, organization_id, room_type_id, date, rooms)
		select $1, $2, $3, d::date, $6 from generate_series($4::date, $5::date - 1, '1 day') d`, group, org, typ, arrival, departure, rooms)
	return err
}

// takeHold gives a linked stay one of the held rooms on each night it covers, so the room is counted once, as sold.
func takeHold(ctx context.Context, tx pgx.Tx, group, res uuid.UUID) error {
	_, err := tx.Exec(ctx, `with moved as (
			update group_hold_night h set rooms = h.rooms - 1
			from reservation_room x
			where h.group_id = $1 and x.reservation_id = $2 and x.active and x.room_type_id = h.room_type_id and h.date <@ x.stay and h.rooms > 0
			returning h.room_type_id, h.date)
		update inventory i set blocked = i.blocked - 1 from moved m where i.room_type_id = m.room_type_id and i.date = m.date`, group, res)
	return err
}

// giveBackHold puts what the stays did not use back on sale and forgets the hold.
func giveBackHold(ctx context.Context, tx pgx.Tx, group uuid.UUID) error {
	_, err := tx.Exec(ctx, `with gone as (delete from group_hold_night where group_id = $1 returning room_type_id, date, rooms)
		update inventory i set blocked = i.blocked - g.rooms from gone g where i.room_type_id = g.room_type_id and i.date = g.date`, group)
	return err
}

// ReleaseGroupHolds releases every open group whose release date has come (its arrival day when it has none) and gives the rooms back.
// A date is a day of the hotel. It returns how many groups it released.
func ReleaseGroupHolds(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int, error) {
	rows, err := pool.Query(ctx, `select organization_id, property_id from all_properties()`)
	if err != nil {
		return 0, err
	}
	type scope struct{ org, prop uuid.UUID }
	var all []scope
	for rows.Next() {
		var s scope
		if err := rows.Scan(&s.org, &s.prop); err != nil {
			rows.Close()
			return 0, err
		}
		all = append(all, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	var failed []error
	for _, s := range all {
		err := db.WithOrg(ctx, pool, s.org, func(tx pgx.Tx) error {
			today, _, err := booking.HotelToday(ctx, tx, s.org, s.prop, now)
			if err != nil {
				return err
			}
			rs, err := tx.Query(ctx, `select g.id from group_booking g where g.property_id = $1 and g.status = 'open' and coalesce(g.release_on, g.arrival) <= $2::date
				and exists (select 1 from group_hold_night h where h.group_id = g.id) for update`, s.prop, today)
			if err != nil {
				return err
			}
			var due []uuid.UUID
			for rs.Next() {
				var id uuid.UUID
				if err := rs.Scan(&id); err != nil {
					rs.Close()
					return err
				}
				due = append(due, id)
			}
			rs.Close()
			if err := rs.Err(); err != nil {
				return err
			}
			for _, id := range due {
				if _, err := tx.Exec(ctx, `update group_booking set status = 'released', released_at = $2 where id = $1`, id, now); err != nil {
					return err
				}
				if err := giveBackHold(ctx, tx, id); err != nil {
					return err
				}
				n++
			}
			return nil
		})
		if err != nil {
			failed = append(failed, err) // one property's trouble must not keep the others' rooms held
		}
	}
	return n, errors.Join(failed...)
}
