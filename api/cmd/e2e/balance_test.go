package main

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/testkit"
)

// Eli Tran has 3 nights at $120. Several screens ask for the balance at once the first time anyone looks,
// and each one must still read $360, not a sum of the nights charged once per asker.
func TestTheFirstBalanceIsRightWhenSeveralAskAtOnce(t *testing.T) {
	w, owner := emptyHotel(t)
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	ctx := context.Background()
	testkit.Must(t, populateDemo(ctx, w.Pool, w.OrgA, w.A1, owner.ID, desk.ID, time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC), w.Now))
	var res uuid.UUID
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select r.id from reservation r join guest g on g.id = r.guest_id where g.name = 'Eli Tran'`).Scan(&res)
	}))
	var wg sync.WaitGroup
	got := make([]int64, 6)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) (err error) {
				got[i], _, err = folio.Balance(ctx, tx, w.OrgA, w.A1, res, w.Now)
				return err
			})
		}()
	}
	wg.Wait()
	for _, b := range got {
		if b != 36000 {
			t.Fatalf("balances %v, want 36000 each", got)
		}
	}
}
