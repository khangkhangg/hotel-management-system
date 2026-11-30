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
		dishID := map[string]uuid.UUID{}
		for _, d := range dishes {
			id := ids.New()
			dishID[d.name] = id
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
		// A part with no dish is a named item with its cost; parts of one choice are "pick 1 of".
		type sold struct {
			dish, item string
			cost       int64
			quantity   int
			choice     int
			first      bool
			share      int
		}
		packages := []struct {
			name, category, model, slot string
			price                       int64
			notice                      *int
			parts                       []sold
		}{
			{"Hotel breakfast", "breakfast", "order", "breakfast", 800, nil, []sold{
				{dish: "Eggs and bread", quantity: 1, choice: 1, first: true, share: 100},
				{dish: "Pho bo", quantity: 1, choice: 1, share: 100}, {dish: "Fruit and yoghurt", quantity: 1, choice: 1, share: 100}}},
			{"Lunch set", "lunch", "order", "lunch", 1200, nil, []sold{{dish: "Chicken rice", quantity: 1, share: 100}}},
			{"Dinner set", "dining", "order", "dinner", 1800, nil, []sold{{dish: "Grilled sea bass", quantity: 1, share: 100}}},
			{"Anniversary dinner", "anniversary", "included", "dinner", 0, new(48), []sold{
				{dish: "Grilled sea bass", quantity: 2, share: 34}, {item: "Small cake", cost: 900, quantity: 1, share: 35}, {item: "Flowers", cost: 800, quantity: 1, share: 31}}},
			{"Birthday cake", "birthday", "order", "", 2000, nil, []sold{{item: "Small cake", cost: 900, quantity: 1, share: 100}}},
		}
		for _, p := range packages {
			id := ids.New()
			if _, err := tx.Exec(ctx, `insert into extra (id, organization_id, property_id, name, kind, unit, price, category, price_model, meal_slot, notice_hours, created_at)
				values ($1, $2, $3, $4, 'service', 'each', $5, $6, $7, $8, $9, now())`, id, org, property, p.name, p.price, p.category, p.model, p.slot, p.notice); err != nil {
				return err
			}
			for at, s := range p.parts {
				var dish *uuid.UUID
				var item *string
				var cost *int64
				if s.dish != "" {
					dish = new(dishID[s.dish])
				} else {
					item, cost = &s.item, &s.cost
				}
				if _, err := tx.Exec(ctx, `insert into package_part (organization_id, extra_id, position, dish_id, item_name, item_cost, quantity, day, choice, is_default, price_share)
					values ($1, $2, $3, $4, $5, $6, $7, 'chosen', $8, $9, $10)`, org, id, at, dish, item, cost, s.quantity, s.choice, s.first, s.share); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
