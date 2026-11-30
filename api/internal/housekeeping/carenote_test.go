package housekeeping_test

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

// A task the desk made from a guest's care needs shows its note to the people who clean.
func TestTaskListCarriesTheCareNote(t *testing.T) {
	h := newHotel(t, 1)
	room := h.roomID("101")
	testkit.Must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into housekeeping_task (id, organization_id, property_id, room_id, date, kind, note, created_at)
			values (gen_random_uuid(), $1, $2, $3, '2026-11-23', 'other', 'Feather-free pillows', now())`, h.w.OrgA, h.prop, room)
		return err
	}))
	h.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &h.prop, "").Want(t, 200, `"careNote":"Feather-free pillows"`, `"kind":"other"`)
}
