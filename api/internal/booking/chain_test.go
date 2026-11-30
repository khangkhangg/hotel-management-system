package booking_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

func closeDay(t *testing.T, h *hotel, day string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into day_close (property_id, organization_id, day, expected_cash, counted_cash, note, closed_by, closed_at)
			values ($1, $2, $3, 0, 0, '', $4, now())`, h.property, h.w.OrgA, day, h.desk.ID)
		return err
	}))
}

// The chain assigns the room, takes the money and checks in. When the money step fails the room stays assigned,
// the stay says so and names the next step, and nothing is tried again behind the person's back.
func TestChainStopsAtFailedPayment(t *testing.T) {
	h := newHotel(t, 2)
	b := newID(t, h.book(h.desk, "2026-11-23", "2026-11-25", "").Want(t, 201))
	chain := fmt.Sprintf(`{"roomId":%q,"method":"cash"}`, h.roomID("101"))
	path := "/api/reservations/" + b.ID

	closeDay(t, h, "2026-11-23")
	h.desk.Do("POST", path+"/take-payment-and-check-in", &h.property, chain).Want(t, 409, "payment_failed")
	h.desk.Do("GET", path+"/stay-state", &h.property, "").Want(t, 200,
		`"status":"confirmed"`, `"roomAssigned":true`, `"paid":0`, `"owes":20000`, `"step":"take_payment"`, `"note":"room_assigned_money_not_taken"`)
	if s := status(t, h, b.ID); s != "confirmed" {
		t.Fatalf("status %s after a failed payment", s)
	}
	h.desk.Do("GET", path+"/stay-state", &h.property, "").Want(t, 200, `"step":"take_payment"`) // reading changes nothing

	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `delete from day_close where property_id = $1`, h.property)
		return err
	}))
	h.desk.Do("POST", path+"/take-payment-and-check-in", &h.property, chain).Want(t, 204)
	h.desk.Do("GET", path+"/stay-state", &h.property, "").Want(t, 200, `"status":"checked_in"`, `"owes":0`, `"step":"done"`)
}

func TestChainNeedsARoomAndThePermission(t *testing.T) {
	h := newHotel(t, 1)
	b := newID(t, h.book(h.desk, "2026-11-23", "2026-11-24", "").Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/take-payment-and-check-in", &h.property, `{"method":"cash"}`).Want(t, 409, "no_room")
	h.desk.Do("GET", "/api/reservations/"+b.ID+"/stay-state", &h.property, "").Want(t, 200, `"step":"assign"`, `"roomAssigned":false`)
	h.w.Anon("POST", "/api/reservations/"+b.ID+"/take-payment-and-check-in", "{}").Want(t, 401)
}

func TestChainPayLaterChecksInAndLeavesTheBalance(t *testing.T) {
	h := newHotel(t, 1)
	b := newID(t, h.book(h.desk, "2026-11-23", "2026-11-24", "").Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+b.ID+"/take-payment-and-check-in", &h.property, fmt.Sprintf(`{"roomId":%q,"method":"later"}`, h.roomID("101"))).Want(t, 204)
	h.desk.Do("GET", "/api/reservations/"+b.ID+"/stay-state", &h.property, "").Want(t, 200, `"status":"checked_in"`, `"owes":10000`)
}
