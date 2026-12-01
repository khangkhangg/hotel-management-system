package folio_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/testkit"
)

// checkOut returns the desk's check-out request, to run beside another transaction.
func (h *hotel) checkOut(res, body string) func() error {
	return func() error {
		if r := h.mgr.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, body); r.Status != 200 && r.Status != 204 {
			return errors.New(r.Body)
		}
		return nil
	}
}

// besidePayment runs the check-out while a payment on the same stay has its row in but not yet its audit entry.
func (h *hotel) besidePayment(res, body string) {
	t := h.w.T
	t.Helper()
	var bill uuid.UUID
	must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) (err error) {
		bill, _, err = folio.Ensure(testkit.Ctx, tx, h.w.OrgA, h.prop, uuid.MustParse(res), h.w.Now)
		return err
	}))
	who := audit.WithWho(testkit.Ctx, audit.Who{UserID: h.desk.ID, OrgID: h.w.OrgA, PropertyID: h.prop, Role: "front_desk"})
	h.w.Beside(h.checkOut(res, body), func(tx pgx.Tx) error {
		// The lock the payment row's foreign key takes on its bill.
		_, err := tx.Exec(testkit.Ctx, `select 1 from folio where id = $1 for key share`, bill)
		return err
	}, func(tx pgx.Tx) error {
		_, err := folio.AddPayment(who, tx, h.w.OrgA, h.prop, bill, h.desk.ID, "cash", 100, "", h.w.Now)
		return err
	})
}

func TestAnEarlyLongStayCheckOutBesideAPayment(t *testing.T) {
	h, res := movedIn(t)
	h.besidePayment(res, `{"confirm":true,"reason":"Flat flooded"}`)
}

// A booking takes its nights and then writes to the audit log, so a check-out must not do the reverse.
func TestAnEarlyLongStayCheckOutBesideABookingOfAFreedNight(t *testing.T) {
	h, res := movedIn(t)
	who := audit.WithWho(testkit.Ctx, audit.Who{UserID: h.desk.ID, OrgID: h.w.OrgA, PropertyID: h.prop, Role: "front_desk"})
	h.w.Beside(h.checkOut(res, `{"confirm":true,"reason":"Flat flooded"}`), func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `select 1 from inventory where room_type_id = $1 and date = '2026-12-10' for update`, h.rt)
		return err
	}, func(tx pgx.Tx) error {
		return audit.Record(who, tx, audit.Entry{Action: "reservation.created", TargetType: "reservation", TargetID: uuid.MustParse(res)})
	})
}
