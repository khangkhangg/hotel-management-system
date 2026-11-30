package guestbooking

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

var (
	errNoCare = errors.New("guestbooking: the guest has no care needs")
	errNoRoom = errors.New("guestbooking: the guest has no room")
)

// careTask copies the guest's care needs into a cleaning task for the room of the stay that is here or next. The desk chooses to do
// this, so housekeeping reads only what the desk passed on; the guest's profile stays closed to them.
func (h *handler) careTask(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	gid, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFoundHere(w)
		return
	}
	var number, date string
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var care string
		if err := tx.QueryRow(r.Context(), `select care_needs from guest where id = $1`, gid).Scan(&care); err != nil {
			return errNoGuest
		}
		if care == "" {
			return errNoCare
		}
		today, _, err := booking.HotelToday(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		var room uuid.UUID
		err = tx.QueryRow(r.Context(), `select rm.id, rm.number, to_char(greatest(lower(x.stay), $3::date), 'YYYY-MM-DD')
			from reservation r join reservation_room x on x.reservation_id = r.id and x.active join room rm on rm.id = x.room_id
			where r.guest_id = $1 and r.property_id = $2 and r.status in ('pending', 'confirmed', 'checked_in') and upper(x.stay) > $3::date
			order by lower(x.stay) limit 1`, gid, a.PropertyID, today).Scan(&room, &number, &date)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNoRoom
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into housekeeping_task (id, organization_id, property_id, room_id, date, kind, note, created_at)
			values ($1, $2, $3, $4, $5::date, 'other', $6, $7)
			on conflict (room_id, date, kind) where status <> 'done' do update set note = excluded.note`,
			ids.New(), a.OrgID, a.PropertyID, room, date, care, h.Clock()); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "guest.care_task", TargetType: "guest", TargetID: gid, TargetLabel: "Room " + number})
	})
	switch {
	case err == nil:
		httpx.JSON(w, http.StatusCreated, map[string]string{"roomNumber": number, "date": date})
	case errors.Is(err, errNoCare):
		httpx.Error(w, http.StatusBadRequest, "no_care_needs", "Write the care needs and save them first.")
	case errors.Is(err, errNoRoom):
		httpx.Error(w, http.StatusConflict, "no_room_yet", "This guest has no room yet. Give the stay a room, then try again.")
	default:
		finishGuestWrite(w, err)
	}
}
