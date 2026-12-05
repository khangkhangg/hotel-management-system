package booking_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
)

func TestReservationSearchFindsAGuestByPhone(t *testing.T) {
	h := newHotel(t, 1)
	b := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	got := h.desk.Do("GET", "/api/reservations?q=90%2000", &h.property, "").Want(t, 200)
	if !strings.Contains(got.Body, b.Code) {
		t.Fatalf("a phone number found nothing: %s", got.Body)
	}
	none := h.desk.Do("GET", "/api/reservations?q=555%20555", &h.property, "").Want(t, 200)
	if strings.Contains(none.Body, b.Code) {
		t.Fatalf("a wrong phone number found the booking: %s", none.Body)
	}
}

func TestTheBookingListStartsWithStaysThatAreHereOrComingAndLeavesOldOnesLast(t *testing.T) {
	h := newHotel(t, 3)
	coming := newID(t, h.book(h.desk, "2026-12-20", "2026-12-22", "").Want(t, 201))
	old := newID(t, h.book(h.desk, "2026-12-25", "2026-12-27", "").Want(t, 201))
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update reservation_room set stay = daterange('2026-01-10', '2026-01-12') where reservation_id = $1`, old.ID)
		return err
	}))
	var got []struct{ Code string }
	must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations", &h.property, "").Want(t, 200).Body), &got))
	if len(got) != 2 || got[0].Code != coming.Code {
		t.Fatalf("the coming stay should come first, got %+v", got)
	}
}
