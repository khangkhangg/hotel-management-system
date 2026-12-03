package channels

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type icalRoom struct {
	RoomID uuid.UUID `json:"roomId"`
	Number string    `json:"number"`
	Token  string    `json:"token"`
}

type icalLink struct {
	RoomTypeID uuid.UUID  `json:"roomTypeId"`
	Name       string     `json:"name"`
	Token      string     `json:"token"`
	Rooms      []icalRoom `json:"rooms"`
}

// icalList gives every room type of the hotel, and every room in it, with its calendar link, if it has one.
func (h *handler) icalList(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []icalLink{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select t.id, t.name, coalesce(f.token, '') from room_type t left join ical_feed f on f.room_type_id = t.id and f.room_id is null where t.property_id = $1 order by t.name`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		at := map[uuid.UUID]int{}
		for rows.Next() {
			l := icalLink{Rooms: []icalRoom{}}
			if err := rows.Scan(&l.RoomTypeID, &l.Name, &l.Token); err != nil {
				return err
			}
			at[l.RoomTypeID] = len(out)
			out = append(out, l)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		rooms, err := tx.Query(r.Context(), `select m.room_type_id, m.id, m.number, coalesce(f.token, '') from room m left join ical_feed f on f.room_id = m.id where m.property_id = $1 order by m.number`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rooms.Close()
		for rooms.Next() {
			var t uuid.UUID
			var x icalRoom
			if err := rooms.Scan(&t, &x.RoomID, &x.Number, &x.Token); err != nil {
				return err
			}
			if i, ok := at[t]; ok {
				out[i].Rooms = append(out[i].Rooms, x)
			}
		}
		return rooms.Err()
	})
	if err != nil {
		internal(w)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// icalMake gives a room type, or one room, a new secret link. The old link stops working.
func (h *handler) icalMake(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		RoomTypeID uuid.UUID `json:"roomTypeId"`
		RoomID     uuid.UUID `json:"roomId"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		internal(w)
		return
	}
	token := hex.EncodeToString(raw)
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var tag pgconn.CommandTag
		var err error
		target, id := "room_type", in.RoomTypeID
		if in.RoomID != uuid.Nil {
			target, id = "room", in.RoomID
			tag, err = tx.Exec(r.Context(), `insert into ical_feed (room_type_id, room_id, organization_id, property_id, token, created_at)
				select m.room_type_id, m.id, m.organization_id, m.property_id, $3, $4 from room m where m.id = $1 and m.property_id = $2
				on conflict (room_id) where room_id is not null do update set token = excluded.token, created_at = excluded.created_at`, in.RoomID, a.PropertyID, token, h.Clock())
		} else {
			tag, err = tx.Exec(r.Context(), `insert into ical_feed (room_type_id, organization_id, property_id, token, created_at)
				select t.id, t.organization_id, t.property_id, $3, $4 from room_type t where t.id = $1 and t.property_id = $2
				on conflict (room_type_id) where room_id is null do update set token = excluded.token, created_at = excluded.created_at`, in.RoomTypeID, a.PropertyID, token, h.Clock())
		}
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "channel.ical_link", TargetType: target, TargetID: id})
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "Choose one of this hotel's room types or rooms.")
	case err != nil:
		internal(w)
	default:
		httpx.JSON(w, http.StatusOK, map[string]string{"token": token})
	}
}

// icalFeed is the public calendar. A booking site reads it without signing in, so the secret in the address is the only key.
// A room type link lists the nights with no room left as busy days. A room link lists the nights that room is taken.
// It says nothing about guests or prices.
func (h *handler) icalFeed(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSuffix(r.PathValue("token"), ".ics")
	var org, prop, rt uuid.UUID
	var room *uuid.UUID
	err := h.Pool.QueryRow(r.Context(), `select organization_id, property_id, room_type_id, room_id from ical_feed_lookup($1)`, token).Scan(&org, &prop, &rt, &room)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	if err != nil {
		internal(w)
		return
	}
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Hotel PMS//Availability//EN\r\nCALSCALE:GREGORIAN\r\n")
	stamp := h.Clock().UTC().Format("20060102T150405Z")
	id := rt
	if room != nil {
		id = *room
	}
	err = db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		today, _, err := booking.HotelToday(r.Context(), tx, org, prop, h.Clock())
		if err != nil {
			return err
		}
		var rows pgx.Rows
		if room != nil {
			rows, err = tx.Query(r.Context(), `select to_char(min(d), 'YYYYMMDD'), to_char(max(d) + 1, 'YYYYMMDD') from (
				select d, d - (row_number() over (order by d))::int g from (
					select distinct n::date d from reservation_room x, generate_series(lower(x.stay), upper(x.stay) - 1, interval '1 day') n
					where x.room_id = $1 and x.active and upper(x.stay) > $2::date and lower(x.stay) < $2::date + $3::int) y) x group by g order by 1`, *room, today, Horizon)
		} else {
			rows, err = tx.Query(r.Context(), `select to_char(min(d), 'YYYYMMDD'), to_char(max(d) + 1, 'YYYYMMDD') from (
				select i.date d, i.date - (row_number() over (order by i.date))::int g from inventory i
				where i.room_type_id = $1 and i.date >= $2::date and i.date < $2::date + $3::int
				and i.total - (i.sold + i.blocked - (select count(*) from ical_import_block b where b.room_type_id = i.room_type_id and b.date = i.date and b.applied)) <= 0) x group by g order by 1`, rt, today, Horizon)
		}
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var from, to string
			if err := rows.Scan(&from, &to); err != nil {
				return err
			}
			b.WriteString("BEGIN:VEVENT\r\nUID:" + from + "-" + id.String() + "@hotelpms\r\nDTSTAMP:" + stamp + "\r\nDTSTART;VALUE=DATE:" + from + "\r\nDTEND;VALUE=DATE:" + to + "\r\nSUMMARY:Not available\r\nEND:VEVENT\r\n")
		}
		return rows.Err()
	})
	if err != nil {
		internal(w)
		return
	}
	b.WriteString("END:VCALENDAR\r\n")
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(b.String()))
}
