package booking_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
)

func (h *hotel) sql(q string, args ...any) {
	h.w.T.Helper()
	must(h.w.T, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, q, args...)
		return err
	}))
}

// calendarRow is the calendar's JSON for one booking, today.
func (h *hotel) calendarRow(id string) string {
	h.w.T.Helper()
	day := func(n int) string { return h.w.Now.AddDate(0, 0, n).Format(time.DateOnly) }
	body := h.desk.Do("GET", fmt.Sprintf("/api/calendar?from=%s&to=%s", day(-1), day(1)), &h.property, "").Want(h.w.T, 200).Body
	_, row, ok := strings.Cut(body, fmt.Sprintf(`"reservationId":%q`, id))
	if !ok {
		h.w.T.Fatalf("booking not on the calendar: %s", body)
	}
	row, _, _ = strings.Cut(row, "}")
	return row
}

func (h *hotel) wantRow(id string, want ...string) {
	h.w.T.Helper()
	row := h.calendarRow(id) + ","
	for _, w := range want {
		if !strings.Contains(row, w) {
			h.w.T.Errorf("%s: want %s in %s", h.w.Now.Format(time.DateOnly), w, row)
		}
	}
}

// A long stay owes now only what its sent bills have made due, never the whole stay, until the day it leaves.
func TestALongStayOwesOnlyWhatIsDueByToday(t *testing.T) {
	h := newHotel(t, 2)
	h.longStay(140000)
	id := newID(t, h.book(h.desk, "2026-11-23", "2027-01-22", "").Want(t, 201)).ID
	h.sql(`update reservation set status = 'checked_in' where id = $1`, id)

	h.wantRow(id, `"balance":0,`, `"fullBalance":286000,`) // no bill sent yet
	h.sql(`update billing_period set status = 'open', due_on = '2026-11-24' where reservation_id = $1 and seq = 1`, id)
	h.wantRow(id, `"balance":0,`) // sent, due tomorrow
	h.desk.Do("GET", "/api/reservations/"+id+"/folio", &h.property, "").Want(t, 200, `"dueNow":0`)
	h.w.Advance(24 * time.Hour)
	h.wantRow(id, `"balance":146000,`, `"fullBalance":286000,`)
	h.desk.Do("GET", "/api/reservations/"+id+"/folio", &h.property, "").Want(t, 200, `"dueNow":146000`)
	h.w.Advance(59 * 24 * time.Hour) // the departure day, when everything is due
	h.wantRow(id, `"balance":286000,`)
}

// A guest who left the day they arrived is not one of the next day's departures.
func TestTheCalendarMarksAGuestWhoLeftBeforeToday(t *testing.T) {
	h := newHotel(t, 2)
	id := newID(t, h.book(h.desk, "2026-11-23", "2026-11-24", "").Want(t, 201)).ID
	h.sql(`update reservation set status = 'checked_out', checked_out_at = $2 where id = $1`, id, h.w.Now)
	if row := h.calendarRow(id); strings.Contains(row, "leftEarlier") {
		t.Errorf("left today, not earlier: %s", row)
	}
	h.w.Advance(24 * time.Hour)
	h.wantRow(id, `"leftEarlier":true`)
}

// A guest who checks out today is one of today's departures, whatever end date was booked.
func TestTheCalendarMarksAGuestWhoLeftToday(t *testing.T) {
	h := newHotel(t, 2)
	id := newID(t, h.book(h.desk, "2026-11-23", "2026-11-26", "").Want(t, 201)).ID
	h.sql(`update reservation set status = 'checked_out', checked_out_at = $2 where id = $1`, id, h.w.Now)
	h.wantRow(id, `"leftToday":true`)
	h.w.Advance(24 * time.Hour)
	if row := h.calendarRow(id); strings.Contains(row, "leftToday") {
		t.Errorf("left yesterday: %s", row)
	}
}
