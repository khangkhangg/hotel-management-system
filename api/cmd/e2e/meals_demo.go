package main

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
)

type namedID struct {
	ID   uuid.UUID
	Name string
}

// seedMeals adds the ingredients and dishes of docs/research/room-packages/facts.md. Running it twice changes nothing.
func seedMeals(ctx context.Context, pool *pgxpool.Pool, org, property uuid.UUID) error {
	ingredients := []struct {
		name, unit  string
		cost, pack  int64
		grade, note string
	}{
		{"Beef brisket", "kg", 1100, 1000, "A", "Cut the same day, little fat"}, {"Rice noodles", "kg", 200, 1000, "A", "Fresh, not dried"},
		{"Beef bones", "kg", 400, 1000, "B", "Marrow bones"}, {"Herbs", "kg", 600, 500, "A", "No yellow leaves"},
		{"Eggs", "each", 15, 30000, "A", "Dated within 7 days"}, {"Bread roll", "each", 40, 10000, "B", "Baked this morning"},
		{"Butter", "kg", 1200, 250, "A", "Unsalted"}, {"Yoghurt", "kg", 400, 1000, "A", "Plain"},
		{"Seasonal fruit", "kg", 350, 1000, "B", "Ripe, not bruised"}, {"Peanut granola", "kg", 800, 500, "B", "Contains peanuts"},
		{"Sea bass fillet", "kg", 1800, 500, "A", "Skin on, on ice"}, {"Vegetables", "kg", 250, 1000, "B", "Seasonal"},
		{"Chicken thigh", "kg", 500, 1000, "A", "Boneless"}, {"Jasmine rice", "kg", 160, 5000, "A", ""},
	}
	type part struct {
		ingredient string
		quantity   int64
	}
	dishes := []struct {
		name      string
		allergens []string
		lines     []part
	}{
		{"Pho bo", []string{}, []part{{"Beef brisket", 100}, {"Rice noodles", 150}, {"Beef bones", 100}, {"Herbs", 50}}},
		{"Eggs and bread", []string{"eggs", "gluten", "milk"}, []part{{"Eggs", 2000}, {"Bread roll", 1000}, {"Butter", 20}}},
		{"Fruit and yoghurt", []string{"milk", "peanuts"}, []part{{"Yoghurt", 150}, {"Seasonal fruit", 200}, {"Peanut granola", 40}}},
		{"Grilled sea bass", []string{"fish", "milk"}, []part{{"Sea bass fillet", 200}, {"Vegetables", 200}, {"Butter", 30}}},
		{"Chicken rice", []string{}, []part{{"Chicken thigh", 200}, {"Jasmine rice", 100}, {"Vegetables", 100}}},
	}
	return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		var done bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from ingredient where property_id = $1)`, property).Scan(&done); err != nil || done {
			return err
		}
		byName := map[string]uuid.UUID{}
		for _, i := range ingredients {
			byName[i.name] = ids.New()
			if _, err := tx.Exec(ctx, `insert into ingredient (id, organization_id, property_id, name, kind, unit, pack_size, unit_cost, grade, quality_note)
				values ($1, $2, $3, $4, 'food', $5, $6, $7, $8, $9)`, byName[i.name], org, property, i.name, i.unit, i.pack, i.cost, i.grade, i.note); err != nil {
				return err
			}
		}
		for _, d := range dishes {
			id := ids.New()
			if _, err := tx.Exec(ctx, `insert into dish (id, organization_id, property_id, name, allergens, allergens_recorded) values ($1, $2, $3, $4, $5, true)`,
				id, org, property, d.name, d.allergens); err != nil {
				return err
			}
			for at, l := range d.lines {
				if _, err := tx.Exec(ctx, `insert into recipe_line (organization_id, dish_id, ingredient_id, quantity, position) values ($1, $2, $3, $4, $5)`,
					org, id, byName[l.ingredient], l.quantity, at); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
