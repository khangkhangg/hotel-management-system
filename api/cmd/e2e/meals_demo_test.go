package main

import (
	"context"
	"maps"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

func TestDemoDishesCostWhatTheFactsSay(t *testing.T) {
	w := testkit.New(t)
	ctx := context.Background()
	for range 2 { // running it twice changes nothing
		testkit.Must(t, seedMeals(ctx, w.Pool, w.OrgA, w.A1))
	}
	got := map[string]int64{}
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, name from dish`)
		if err != nil {
			return err
		}
		dishes, err := pgx.CollectRows(rows, pgx.RowToStructByPos[namedID])
		if err != nil {
			return err
		}
		for _, d := range dishes {
			if got[d.Name], err = meals.DishCost(ctx, tx, w.A1, d.ID); err != nil {
				return err
			}
		}
		return nil
	}))
	want := map[string]int64{"Pho bo": 210, "Eggs and bread": 94, "Fruit and yoghurt": 162, "Grilled sea bass": 446, "Chicken rice": 141}
	if len(got) != len(want) {
		t.Errorf("dishes: %v", got)
	}
	for name, cost := range want {
		if got[name] != cost {
			t.Errorf("%s costs %d, want %d", name, got[name], cost)
		}
	}

	packages := map[string]int64{}
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, name from extra where category <> ''`)
		if err != nil {
			return err
		}
		all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[namedID])
		if err != nil {
			return err
		}
		for _, p := range all {
			if packages[p.Name], err = meals.PackageCost(ctx, tx, w.A1, p.ID); err != nil {
				return err
			}
		}
		return nil
	}))
	want = map[string]int64{"Hotel breakfast": 94, "Lunch set": 141, "Dinner set": 446, "Anniversary dinner": 2592, "Birthday cake": 900}
	if !maps.Equal(packages, want) {
		t.Errorf("packages cost %v, want %v", packages, want)
	}
}
