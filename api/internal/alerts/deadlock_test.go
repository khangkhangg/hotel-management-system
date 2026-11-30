package alerts_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/alerts"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
)

// besideSweep runs the alert sweep between the front desk's first locks and the rest.
func besideSweep(h *hotel, first, rest func(tx pgx.Tx) error) {
	h.w.T.Helper()
	h.w.Beside(func() error { return alerts.Run(ctx, h.w.Pool, h.w.Now) }, first, rest)
}

// Channels also get prices that no trigger marks, such as a new mapping, because each sweep marks a connected hotel.
func TestSweepMarksAConnectedHotelForItsChannels(t *testing.T) {
	h := newHotel(t, 1)
	marks := func() (n int) {
		t.Helper()
		must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select count(*) from channel_dirty where property_id = $1`, h.prop).Scan(&n)
		}))
		return n
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, sql, args...)
			return err
		}))
	}
	exec(`delete from channel_dirty`)
	h.run()
	if n := marks(); n != 0 {
		t.Fatalf("%d marks with no connection", n)
	}
	exec(`insert into channel_connection (id, organization_id, property_id, mode, provider, enabled, created_at) values ($1, $2, $3, 'direct', 'fake', true, now())`, uuid.New(), h.w.OrgA, h.prop)
	h.run()
	if n := marks(); n != 1 {
		t.Fatalf("%d marks for a connected hotel, want 1", n)
	}
}

// The sweep must not keep the audit lock from an alert it opened while it waits for a bill.
func TestSweepBesideTakingAPayment(t *testing.T) {
	h := newHotel(t, 1)
	res := uuid.MustParse(h.book("2026-11-23", "2026-11-25"))
	var bill uuid.UUID
	ensure := func(tx pgx.Tx) (err error) {
		bill, _, err = folio.Ensure(ctx, tx, h.w.OrgA, h.prop, res, h.w.Now)
		return err
	}
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, ensure))
	who := audit.WithWho(ctx, audit.Who{UserID: h.desk.ID, OrgID: h.w.OrgA, PropertyID: h.prop, Role: "front_desk"})
	besideSweep(h, ensure, func(tx pgx.Tx) error {
		_, err := folio.AddPayment(who, tx, h.w.OrgA, h.prop, bill, h.desk.ID, "cash", 20000, "", h.w.Now)
		return err
	})
}

// The sweep must not keep inventory nights while it makes the bill of a booking the desk is closing.
func TestSweepBesideACancel(t *testing.T) {
	h := newHotel(t, 1)
	res := uuid.MustParse(h.book("2026-11-23", "2026-11-25"))
	who := audit.WithWho(ctx, audit.Who{UserID: h.desk.ID, OrgID: h.w.OrgA, PropertyID: h.prop, Role: "front_desk"})
	besideSweep(h, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `select 1 from reservation where id = $1 for update`, res)
		return err
	}, func(tx pgx.Tx) error {
		return booking.Cancel(who, tx, h.w.OrgA, h.prop, res, h.w.Now)
	})
}

// A booking locks its nights and then marks the hotel for the channels, so the sweep must not do the reverse.
func TestSweepBesideABooking(t *testing.T) {
	h := newHotel(t, 1)
	// The sweep marks the hotel at the first room type, so the collision is on a night of the second.
	suite := idOf(t, h.mgr.Do("POST", "/api/room-types", &h.prop, `{"name":"Suite","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	h.mgr.Do("POST", "/api/rooms", &h.prop, `{"roomTypeId":"`+suite+`","number":"201","floor":2}`).Want(t, 201)
	take := func(sql string) func(pgx.Tx) error {
		return func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, sql, suite)
			return err
		}
	}
	besideSweep(h,
		take(`select 1 from inventory where room_type_id = $1 and date = '2026-12-20' for update`),
		take(`update inventory set sold = sold where room_type_id = $1 and date = '2026-12-20'`))
}
