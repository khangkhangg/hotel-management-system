package guestbooking_test

import (
	"testing"
	"time"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/testkit"

	"github.com/jackc/pgx/v5"
)

func TestKioskTablesHideOtherOrganizations(t *testing.T) {
	w := testkit.New(t)
	err := db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into kiosk_settings (property_id, organization_id, enabled) values ($1, $2, true)`, w.A1, w.OrgA)
		if err != nil {
			return err
		}
		_, err = tx.Exec(testkit.Ctx, `insert into kiosk_device (id, organization_id, property_id, name, key_hash, last_seen_at, created_at) values ($1, $2, $3, 'Lobby', 'x', $4, $4)`, ids.New(), w.OrgA, w.A1, time.Now())
		return err
	})
	testkit.Must(t, err)
	for _, table := range []string{"kiosk_settings", "kiosk_pairing", "kiosk_device", "kiosk_visit", "stay_signature"} {
		var n int
		testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgB, func(tx pgx.Tx) error {
			return tx.QueryRow(testkit.Ctx, `select count(*) from `+table).Scan(&n)
		}))
		if n != 0 {
			t.Fatalf("org B read %d rows of %s", n, table)
		}
	}
	var n int
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from kiosk_device`).Scan(&n)
	}))
	if n != 1 {
		t.Fatalf("org A lost its own device: %d", n)
	}
}
