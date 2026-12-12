package guestbooking

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

var (
	errGroupReleased = errors.New("guestbooking: the group is released")
	errAlreadyLinked = errors.New("guestbooking: the stay is already in a group")
	errReleasePast   = errors.New("guestbooking: the release date is in the past")
)

// mountGroups adds group bookings: a party with a block of rooms, and the stays linked to it by booking code.
func (h *handler) mountGroups(mux *http.ServeMux) {
	wrap := func(p access.Permission, f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, p)(f))
	}
	mux.HandleFunc("/api/group-bookings", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  wrap(access.ReservationsView, h.listGroups),
		http.MethodPost: wrap(access.ReservationsEdit, h.createGroup),
	}))
	mux.HandleFunc("/api/group-bookings/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: wrap(access.ReservationsView, h.getGroup), http.MethodPut: wrap(access.ReservationsEdit, h.editGroup), http.MethodDelete: wrap(access.ReservationsEdit, h.deleteGroup)}))
	mux.HandleFunc("/api/group-bookings/{id}/link", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: wrap(access.ReservationsEdit, h.linkGroupStay)}))
	mux.HandleFunc("/api/group-bookings/{id}/link/{code}", httpx.Methods(map[string]http.HandlerFunc{http.MethodDelete: wrap(access.ReservationsEdit, h.unlinkGroupStay)}))
	mux.HandleFunc("/api/group-bookings/{id}/rooming-list", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: wrap(access.ReservationsEdit, h.uploadRoomingList)}))
	mux.HandleFunc("/api/group-bookings/{id}/release", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: wrap(access.ReservationsEdit, h.releaseGroup)}))
}

func (h *handler) createGroup(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Name         string `json:"name"`
		ContactName  string `json:"contactName"`
		ContactEmail string `json:"contactEmail"`
		Arrival      string `json:"arrival"`
		Departure    string `json:"departure"`
		Rooms        int    `json:"rooms"`
		ReleaseOn    string `json:"releaseOn"`
		RoomTypeID   string `json:"roomTypeId"` // optional: with it the rooms are held off sale
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	from, e1 := time.Parse(day, in.Arrival)
	to, e2 := time.Parse(day, in.Departure)
	rel, e3 := time.Parse(day, in.ReleaseOn)
	if name == "" || len(name) > 200 || len(in.ContactName) > 200 || len(in.ContactEmail) > 200 || e1 != nil || e2 != nil || !to.After(from) ||
		in.Rooms < 1 || in.Rooms > 500 || (in.ReleaseOn != "" && e3 != nil) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give the group a name, dates in order, and 1 to 500 rooms.")
		return
	}
	id := ids.New()
	typ, e4 := uuid.Parse(in.RoomTypeID)
	if in.RoomTypeID != "" && e4 != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a room type from the list.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if today, _, err := booking.HotelToday(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock()); err != nil {
			return err
		} else if in.ReleaseOn != "" && e3 == nil && rel.Before(today) {
			return errReleasePast
		}
		if _, err := tx.Exec(r.Context(), `insert into group_booking (id, organization_id, property_id, name, contact_name, contact_email, arrival, departure, rooms, release_on, created_by, created_at, room_type_id)
			values ($1, $2, $3, $4, $5, $6, $7::date, $8::date, $9, nullif($10, '')::date, $11, $12, $13)`,
			id, a.OrgID, a.PropertyID, name, strings.TrimSpace(in.ContactName), strings.TrimSpace(in.ContactEmail), in.Arrival, in.Departure, in.Rooms, in.ReleaseOn, a.UserID, h.Clock(), nilUUID(typ)); err != nil {
			return err
		}
		if in.RoomTypeID == "" {
			return nil
		}
		return holdRooms(r.Context(), tx, a.OrgID, a.PropertyID, id, typ, in.Arrival, in.Departure, in.Rooms)
	})
	switch {
	case errors.Is(err, errReleasePast):
		httpx.Error(w, http.StatusBadRequest, "bad_request", "The release date cannot be before today.")
		return
	case errors.Is(err, errHoldShort):
		httpx.Error(w, http.StatusConflict, "sold_out", "There are not enough rooms of that type on every night of the group.")
		return
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

type groupRow struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Arrival    string    `json:"arrival"`
	Departure  string    `json:"departure"`
	Rooms      int       `json:"rooms"`
	Status     string    `json:"status"`
	ReleaseOn  string    `json:"releaseOn"`
	RoomTypeID string    `json:"roomTypeId,omitempty"` // the type held off sale, when there is one
	Linked     int       `json:"linked"`
	RoomsTaken int       `json:"roomsTaken"`
	Held       int       `json:"held"` // rooms still off sale for the group
}

func (h *handler) listGroups(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []groupRow{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select g.id, g.name, to_char(g.arrival, 'YYYY-MM-DD'), to_char(g.departure, 'YYYY-MM-DD'), g.rooms, g.status, coalesce(to_char(g.release_on, 'YYYY-MM-DD'), ''),
			(select count(*) from group_booking_stay s where s.group_id = g.id),
			(select count(*) from group_booking_stay s join reservation_room x on x.reservation_id = s.reservation_id where s.group_id = g.id and x.active)
			, coalesce((select max(h.rooms) from group_hold_night h where h.group_id = g.id), 0)
			from group_booking g where g.property_id = $1 order by g.arrival desc, g.name limit 200`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var g groupRow
			if err := rows.Scan(&g.ID, &g.Name, &g.Arrival, &g.Departure, &g.Rooms, &g.Status, &g.ReleaseOn, &g.Linked, &g.RoomsTaken, &g.Held); err != nil {
				return err
			}
			out = append(out, g)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) getGroup(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	type stay struct {
		Code     string `json:"code"`
		Guest    string `json:"guest"`
		Status   string `json:"status"`
		Total    int64  `json:"total"`
		Currency string `json:"currency"`
	}
	var g groupRow
	var contactName, contactEmail, currency string
	stays := []stay{}
	var revenue, extras int64
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `select g.id, g.name, to_char(g.arrival, 'YYYY-MM-DD'), to_char(g.departure, 'YYYY-MM-DD'), g.rooms, g.status, coalesce(to_char(g.release_on, 'YYYY-MM-DD'), ''), g.contact_name, g.contact_email, p.currency, coalesce(g.room_type_id::text, ''),
			coalesce((select max(h.rooms) from group_hold_night h where h.group_id = g.id), 0),
			(select count(*) from group_booking_stay s join reservation_room x on x.reservation_id = s.reservation_id where s.group_id = g.id and x.active)
			from group_booking g join property p on p.id = g.property_id where g.id = $1 and g.property_id = $2`, id, a.PropertyID).
			Scan(&g.ID, &g.Name, &g.Arrival, &g.Departure, &g.Rooms, &g.Status, &g.ReleaseOn, &contactName, &contactEmail, &currency, &g.RoomTypeID, &g.Held, &g.RoomsTaken); err != nil {
			return errNoGuest
		}
		rows, err := tx.Query(r.Context(), `select r.code, gu.name, r.status, r.total, r.currency,
			coalesce((select sum(l.quantity * l.unit_price) from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = r.id and l.kind = 'extra'), 0) from group_booking_stay s join reservation r on r.id = s.reservation_id join guest gu on gu.id = r.guest_id where s.group_id = $1 order by r.code`, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s stay
			var x int64
			if err := rows.Scan(&s.Code, &s.Guest, &s.Status, &s.Total, &s.Currency, &x); err != nil {
				return err
			}
			if s.Status != "cancelled" {
				revenue += s.Total
				extras += x
			}
			s.Total += x // the row shows what the stay costs the group, extras included
			stays = append(stays, s)
		}
		g.Linked = len(stays)
		return rows.Err()
	})
	if err != nil {
		finishGuestWrite(w, err)
		return
	}
	out := map[string]any{"group": g, "stays": stays, "revenue": map[string]any{"rooms": revenue, "extras": extras, "total": revenue + extras, "currency": currency}}
	// The contact is a guest's contact detail, so it stays with the roles that see those.
	if access.Can(a.Role, access.GuestContactView) {
		out["contact"] = map[string]string{"name": contactName, "email": contactEmail}
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) linkGroupStay(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	var in struct {
		Code string `json:"code"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if err != nil {
		notFoundHere(w)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(r.Context(), `select status from group_booking where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&status); err != nil {
			return errNoGuest
		}
		if status == "released" {
			return errGroupReleased
		}
		var res uuid.UUID
		if err := tx.QueryRow(r.Context(), `select id from reservation where upper(code) = upper(btrim($1)) and property_id = $2`, in.Code, a.PropertyID).Scan(&res); err != nil {
			return errNoBooking
		}
		if out, err := outsideGroup(r.Context(), tx, id, res); err != nil {
			return err
		} else if out {
			return errOutsideGroup
		}
		tag, err := tx.Exec(r.Context(), `insert into group_booking_stay (group_id, organization_id, reservation_id, linked_at) values ($1, $2, $3, $4) on conflict (reservation_id) do nothing`, id, a.OrgID, res, h.Clock())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errAlreadyLinked
		}
		return takeHold(r.Context(), tx, id, res)
	})
	groupWrite(w, err)
}

func (h *handler) releaseGroup(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update group_booking set status = 'released', released_at = $3 where id = $1 and property_id = $2 and status = 'open'`, id, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var one int
			if tx.QueryRow(r.Context(), `select 1 from group_booking where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&one) != nil {
				return errNoGuest
			}
			return errGroupReleased
		}
		return giveBackHold(r.Context(), tx, id)
	})
	groupWrite(w, err)
}

// unlinkGroupStay takes a booking out of a group, for a code linked by mistake. The rooms the booking had taken from the hold go back to it.
func (h *handler) unlinkGroupStay(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `delete from group_booking_stay s using reservation r, group_booking g
			where s.group_id = $1 and g.id = s.group_id and g.property_id = $2 and r.id = s.reservation_id and upper(r.code) = upper(btrim($3))`, id, a.PropertyID, r.PathValue("code"))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errNoGuest
		}
		// An open group holds its rooms minus the stays that cover each night, so the held count is worked out again from what is still linked.
		_, err = tx.Exec(r.Context(), `with want as (
				select h.group_id, h.room_type_id, h.date, h.rooms as old,
					greatest(0, g.rooms - (select count(*) from group_booking_stay s join reservation_room x on x.reservation_id = s.reservation_id and x.active
						where s.group_id = g.id and x.room_type_id = h.room_type_id and h.date <@ x.stay)) as now
				from group_hold_night h join group_booking g on g.id = h.group_id where h.group_id = $1 and g.status = 'open'),
			moved as (update group_hold_night h set rooms = w.now from want w
				where h.group_id = w.group_id and h.room_type_id = w.room_type_id and h.date = w.date and w.now <> w.old
				returning h.room_type_id, h.date, w.now - w.old as delta)
			update inventory i set blocked = i.blocked + m.delta from moved m where i.room_type_id = m.room_type_id and i.date = m.date`, id)
		return err
	})
	if err != nil {
		groupWrite(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var errNoBooking = errors.New("no booking has this code")
var errNoGroup = errors.New("guestbooking: no such group")
var errGroupHasStays = errors.New("guestbooking: the group still has stays")

// editGroup renames a group and changes who to contact. Dates and rooms stay as they are.
func (h *handler) editGroup(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	var in struct {
		Name         string `json:"name"`
		ContactName  string `json:"contactName"`
		ContactEmail string `json:"contactEmail"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 200 || len(in.ContactName) > 200 || len(in.ContactEmail) > 200 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give the group a name of up to 200 characters.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update group_booking set name = $3, contact_name = $4, contact_email = $5 where id = $1 and property_id = $2`, id, a.PropertyID, name, strings.TrimSpace(in.ContactName), strings.TrimSpace(in.ContactEmail))
		if err == nil && tag.RowsAffected() == 0 {
			return errNoGroup
		}
		return err
	})
	groupWrite(w, err)
}

// deleteGroup removes a group that has no stays linked. Rooms it still held go back on sale.
func (h *handler) deleteGroup(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var open string
		if err := tx.QueryRow(r.Context(), `select status from group_booking where id = $1 and property_id = $2 for update`, id, a.PropertyID).Scan(&open); err != nil {
			return errNoGroup
		}
		var linked int
		if err := tx.QueryRow(r.Context(), `select count(*) from group_booking_stay where group_id = $1`, id).Scan(&linked); err != nil {
			return err
		}
		if linked > 0 {
			return errGroupHasStays
		}
		if open == "open" {
			if err := giveBackHold(r.Context(), tx, id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(r.Context(), `delete from group_hold_night where group_id = $1`, id); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `delete from group_booking where id = $1`, id)
		return err
	})
	groupWrite(w, err)
}

var errOutsideGroup = errors.New("booking is outside the group dates")

// outsideGroup says whether a night of the booking falls outside the group's arrival and departure.
func outsideGroup(ctx context.Context, tx pgx.Tx, group, res uuid.UUID) (out bool, err error) {
	err = tx.QueryRow(ctx, `select exists (select 1 from reservation_room x, group_booking g where x.reservation_id = $1 and x.active and g.id = $2 and not (x.stay <@ daterange(g.arrival, g.departure)))`, res, group).Scan(&out)
	return
}

func groupWrite(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNoBooking):
		httpx.Error(w, http.StatusNotFound, "not_found", "No booking has this code.")
	case errors.Is(err, errNoGroup):
		httpx.Error(w, http.StatusNotFound, "not_found", "No such group.")
	case errors.Is(err, errGroupHasStays):
		httpx.Error(w, http.StatusConflict, "group_has_stays", "Take the stays out of the group first.")
	case errors.Is(err, errOutsideGroup):
		httpx.Error(w, http.StatusConflict, "outside_group", "This stay is not inside the group's dates. Change the group dates or the stay first.")
	case errors.Is(err, errAlreadyLinked):
		httpx.Error(w, http.StatusConflict, "already_linked", "This booking is already in a group.")
	case errors.Is(err, errGroupReleased):
		httpx.Error(w, http.StatusConflict, "group_released", "This group is released. Its rooms went back.")
	default:
		finishGuestWrite(w, err)
	}
}

// maxRoomingLines caps one upload. The file is a plain list of booking codes, one per line, with an optional first line "code".
const maxRoomingLines = 500

type roomingError struct {
	Line   int    `json:"line"`
	Code   string `json:"code"`
	Reason string `json:"reason"`
}

// uploadRoomingList links every booking code in the file to the group. A bad line does not stop the rest, and each one is named in the answer.
func (h *handler) uploadRoomingList(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r", ""), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if err != nil || len(lines) == 0 || len(lines) > maxRoomingLines {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Upload a list of 1 to 500 booking codes, one per line.")
		return
	}
	linked, bad := 0, []roomingError{}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(r.Context(), `select status from group_booking where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&status); err != nil {
			return errNoGuest
		}
		if status == "released" {
			return errGroupReleased
		}
		for i, code := range lines {
			code = strings.TrimSpace(code)
			if code == "" || (i == 0 && strings.EqualFold(code, "code")) {
				continue
			}
			var res uuid.UUID
			if err := tx.QueryRow(r.Context(), `select id from reservation where upper(code) = upper($1) and property_id = $2`, code, a.PropertyID).Scan(&res); err != nil {
				bad = append(bad, roomingError{i + 1, code, "not_found"})
				continue
			}
			if out, err := outsideGroup(r.Context(), tx, id, res); err != nil {
				return err
			} else if out {
				bad = append(bad, roomingError{i + 1, code, "outside_group"})
				continue
			}
			tag, err := tx.Exec(r.Context(), `insert into group_booking_stay (group_id, organization_id, reservation_id, linked_at) values ($1, $2, $3, $4) on conflict (reservation_id) do nothing`, id, a.OrgID, res, h.Clock())
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				bad = append(bad, roomingError{i + 1, code, "already_linked"})
				continue
			}
			if err := takeHold(r.Context(), tx, id, res); err != nil {
				return err
			}
			linked++
		}
		return nil
	})
	if err != nil {
		groupWrite(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"linked": linked, "errors": bad})
}
