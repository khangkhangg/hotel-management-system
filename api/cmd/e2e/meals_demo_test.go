package main

import (
	"context"
	"maps"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/demoseed"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

func TestDemoDishesCostWhatTheFactsSay(t *testing.T) {
	w := testkit.New(t)
	ctx := context.Background()
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, created_at)
			values ('00000000-0000-0000-0000-0000000000d1', $1, $2, 'Deluxe', 2, 3, now())`, w.OrgA, w.A1); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, created_at)
			values ('00000000-0000-0000-0000-0000000000d2', $1, $2, '00000000-0000-0000-0000-0000000000d1', 'Flexible', now())`, w.OrgA, w.A1)
		return err
	}))
	for range 2 { // running it twice changes nothing
		testkit.Must(t, seedMeals(ctx, w.Pool, w.OrgA, w.A1))
	}
	var offers string
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select string_agg(o.name || ' ' || o.added_price, ', ' order by o.name) from room_offer o
			where exists (select 1 from room_offer_item where offer_id = o.id) and exists (select 1 from room_offer_plan where offer_id = o.id)`).Scan(&offers)
	}))
	if want := "Anniversary night 6500, Bed and breakfast 800, Stay with lunch 1200"; offers != want {
		t.Errorf("offers %q, want %q", offers, want)
	}
	got := map[string]int64{}
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, name from dish`)
		if err != nil {
			return err
		}
		dishes, err := pgx.CollectRows(rows, pgx.RowToStructByPos[demoseed.NamedID])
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
		all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[demoseed.NamedID])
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

// A hotel that counts whole dong gets prices in whole dong, not the cents of a two-decimal currency.
func TestDemoMealsPricesAreWholeDongInAVndHotel(t *testing.T) {
	w := testkit.New(t)
	ctx := context.Background()
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update property set currency = 'VND' where id = $1`, w.A1); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, created_at)
			values ('00000000-0000-0000-0000-0000000000d1', $1, $2, 'Deluxe', 2, 3, now())`, w.OrgA, w.A1); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, created_at)
			values ('00000000-0000-0000-0000-0000000000d2', $1, $2, '00000000-0000-0000-0000-0000000000d1', 'Flexible', now())`, w.OrgA, w.A1)
		return err
	}))
	testkit.Must(t, seedMeals(ctx, w.Pool, w.OrgA, w.A1))
	var offers string
	var budget int64
	testkit.Must(t, db.WithOrg(ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select amount from food_budget where property_id = $1`, w.A1).Scan(&budget); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `select string_agg(o.name || ' ' || o.added_price, ', ' order by o.name) from room_offer o
			where exists (select 1 from room_offer_item where offer_id = o.id)`).Scan(&offers)
	}))
	if want := "Anniversary night 1625000, Bed and breakfast 200000, Stay with lunch 300000"; offers != want {
		t.Errorf("offers %q, want %q", offers, want)
	}
	if budget != 25000000 {
		t.Errorf("food budget %d, want 25000000", budget)
	}
}
