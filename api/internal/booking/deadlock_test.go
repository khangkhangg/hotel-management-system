package booking_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// suite adds a second room type, whose nights a two-room booking locks after the first type's.
func (h *hotel) suite() (roomType, ratePlan string) {
	t := h.w.T
	roomType = newID(t, h.mgr.Do("POST", "/api/room-types", &h.property, `{"name":"Suite","baseGuests":2,"maxGuests":4}`).Want(t, 201)).ID
	h.mgr.Do("POST", "/api/rooms", &h.property, fmt.Sprintf(`{"roomTypeId":%q,"number":"900","floor":9}`, roomType)).Want(t, 201)
	ratePlan = newID(t, h.mgr.Do("POST", "/api/rate-plans", &h.property, fmt.Sprintf(`{"roomTypeId":%q,"name":"Suite flexible"}`, roomType)).Want(t, 201)).ID
	h.mgr.Do("PUT", "/api/rates", &h.property, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":20000}`, ratePlan)).Want(t, 200)
	return roomType, ratePlan
}

// besideNight holds one night of a room type while other runs, then changes it as a booking does.
func (h *hotel) besideNight(roomType string, other func() error) {
	h.w.T.Helper()
	take := func(sql string) func(pgx.Tx) error {
		return func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, sql, roomType)
			return err
		}
	}
	h.w.Beside(other,
		take(`select 1 from inventory where room_type_id = $1 and date = '2026-12-20' for update`),
		take(`update inventory set sold = sold where room_type_id = $1 and date = '2026-12-20'`))
}

func status201(status int, body string) error {
	if status != 201 {
		return errors.New(body)
	}
	return nil
}

func TestATwoRoomBookingBesideABookingOfItsSecondType(t *testing.T) {
	h := newHotel(t, 1)
	suite, plan := h.suite()
	line := `{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-12-20","to":"2026-12-21","adults":2,"children":0}`
	h.besideNight(suite, func() error {
		r := h.desk.Do("POST", "/api/reservations", &h.property, fmt.Sprintf(`{"guest":{"name":"Mai Pham"},"rooms":[`+line+`,`+line+`]}`,
			h.roomType, h.ratePlan, suite, plan))
		return status201(r.Status, r.Body)
	})
}

func TestAddingARoomBesideABooking(t *testing.T) {
	h := newHotel(t, 1)
	// A day later the new room also adds an inventory night, which marks the hotel before the other nights are locked.
	h.w.Advance(24 * time.Hour)
	h.mgr = h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	h.besideNight(h.roomType, func() error {
		r := h.mgr.Do("POST", "/api/rooms", &h.property, fmt.Sprintf(`{"roomTypeId":%q,"number":"500","floor":5}`, h.roomType))
		return status201(r.Status, r.Body)
	})
}
