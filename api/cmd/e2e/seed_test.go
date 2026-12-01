package main

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/db/testdb"
)

func TestTheSeedMatchesTheDemoFacts(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := testdb.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	org, property := seed(ctx, pool)

	var currency string
	roles := map[string]string{}
	err = db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select currency from property where id = $1`, property).Scan(&currency); err != nil {
			return err
		}
		for _, email := range []string{"mai@hotel.com", "daniel@hotel.com", "kitchen@hotel.com"} {
			var role string
			if err := tx.QueryRow(ctx, `select m.role from membership m join app_user u on u.id = m.user_id where u.email = $1`, email).Scan(&role); err != nil {
				return err
			}
			roles[email] = role
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if currency != "VND" || roles["mai@hotel.com"] != "manager" || roles["daniel@hotel.com"] != "front_desk" || roles["kitchen@hotel.com"] != "kitchen" {
		t.Fatalf("currency %s, roles %v", currency, roles)
	}
}
