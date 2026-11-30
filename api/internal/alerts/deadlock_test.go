package alerts_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/alerts"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
)

// besideSweep takes the front desk's first locks, lets the alert sweep run until it ends or waits on a lock, then takes the rest.
func besideSweep(h *hotel, first, rest func(tx pgx.Tx) error) {
	h.w.T.Helper()
	swept := make(chan error, 1)
	err := db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		if err := first(tx); err != nil {
			return err
		}
		go func() { swept <- alerts.Run(ctx, h.w.Pool, h.w.Now) }()
		for deadline := time.Now().Add(10 * time.Second); len(swept) == 0 && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			var waiting bool
			if err := h.w.Pool.QueryRow(ctx, `select exists (select 1 from pg_stat_activity where datname = current_database() and wait_event_type = 'Lock')`).Scan(&waiting); err != nil {
				return err
			}
			if waiting {
				break
			}
		}
		return rest(tx)
	})
	if err != nil {
		h.w.T.Errorf("front desk: %v", err)
	}
	if err := <-swept; err != nil {
		h.w.T.Errorf("alert sweep: %v", err)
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
