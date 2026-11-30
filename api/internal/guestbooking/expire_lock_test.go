package guestbooking_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/testkit"
)

func expire(h *hotel, released *int) func() error {
	return func() (err error) {
		*released, err = guestbooking.ExpireHolds(testkit.Ctx, h.w.Pool, h.w.Now)
		return err
	}
}

// Releasing one hold must not keep the audit lock while the next one waits for nights another booking has locked.
func TestHoldExpiryBesideABooking(t *testing.T) {
	h := newHotel(t, 1)
	h.book(t, "card", "2026-12-10", "2026-12-12")
	h.w.Advance(time.Minute)
	h.book(t, "card", "2026-12-15", "2026-12-17")
	h.w.Advance(31 * time.Minute)
	who := audit.WithWho(testkit.Ctx, audit.Who{UserID: h.owner.ID, OrgID: h.w.OrgA, PropertyID: *h.prop, Role: "owner"})
	released := 0
	h.w.Beside(expire(h, &released), func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `select 1 from inventory where date = '2026-12-15' for update`)
		return err
	}, func(tx pgx.Tx) error {
		return audit.Record(who, tx, audit.Entry{Action: "reservation.created", TargetType: "reservation"})
	})
	if released != 2 {
		t.Fatalf("released %d, want 2", released)
	}
}

// A hold paid after the sweep listed it stays booked.
func TestHoldExpiryKeepsABookingConfirmedMeanwhile(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "card", "2026-12-10", "2026-12-12")
	h.w.Advance(31 * time.Minute)
	released := 0
	h.w.Beside(expire(h, &released), func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `select 1 from reservation where code = $1 for update`, m.Code)
		return err
	}, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update reservation set status = 'confirmed' where code = $1`, m.Code)
		return err
	})
	if got := h.row(t, `select status from reservation where code = $1`, m.Code); released != 0 || got != "confirmed" {
		t.Fatalf("released %d, status %s", released, got)
	}
}
