package meals_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

type made struct {
	ID string `json:"id"`
}

func ingredient(t *testing.T, p *testkit.Person, property uuid.UUID, name, unit string, pack, cost int) string {
	t.Helper()
	body := fmt.Sprintf(`{"name":%q,"kind":"food","unit":%q,"packSize":%d,"unitCost":%d,"grade":"A","qualityNote":"Fresh"}`, name, unit, pack, cost)
	return decode[made](t, p.Do("POST", "/api/meals/ingredients", &property, body).Want(t, 201)).ID
}

// phoBo is the dish of facts.md: 4 ingredients, 2.10 a portion.
func phoBo(t *testing.T, p *testkit.Person, property uuid.UUID) string {
	t.Helper()
	var lines []string
	for _, i := range []struct {
		name        string
		cost, grams int
	}{{"Beef brisket", 1100, 100}, {"Rice noodles", 200, 150}, {"Beef bones", 400, 100}, {"Herbs", 600, 50}} {
		lines = append(lines, fmt.Sprintf(`{"ingredientId":%q,"quantity":%d}`, ingredient(t, p, property, i.name, "kg", 1000, i.cost), i.grams))
	}
	body := `{"name":"Pho bo","allergensRecorded":true,"allergens":[],"lines":[` + strings.Join(lines, ",") + `]}`
	return decode[made](t, p.Do("POST", "/api/meals/dishes", &property, body).Want(t, 201)).ID
}

func TestDishCostOfPhoBoIs210(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	cook := w.Member(w.OrgA, &w.A1, "kitchen")
	dish := uuid.MustParse(phoBo(t, cook, w.A1))
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		cost, err := meals.DishCost(testkit.Ctx, tx, w.A1, dish)
		if cost != 210 {
			t.Errorf("cost %d, want 210", cost)
		}
		return err
	}))
	cook.Do("GET", "/api/meals/dishes", &w.A1, "").Want(t, 200, `"cost":210`, `"unitCost":1100`, `"costShown":true`, `"peanuts"`)
}

func TestFrontDeskDishResponseHasNoCost(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	phoBo(t, w.Member(w.OrgA, nil, "owner"), w.A1)
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	for _, path := range []string{"/api/meals/dishes", "/api/meals/ingredients"} {
		body := desk.Do("GET", path, &w.A1, "").Want(t, 200, "Beef brisket").Body
		for _, secret := range []string{`"cost":`, "unitCost", ":1100", ":210"} {
			if strings.Contains(body, secret) {
				t.Errorf("%s shows the desk %s: %s", path, secret, body)
			}
		}
	}
}

func TestKitchenSeesNoCostWhenSwitchedOff(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	dish := phoBo(t, owner, w.A1)
	owner.Do("PUT", "/api/meals/settings", &w.A1, `{"kitchenSeesCost":false}`).Want(t, 204)
	cook := w.Member(w.OrgA, &w.A1, "kitchen")
	for _, path := range []string{"/api/meals/dishes", "/api/meals/ingredients"} {
		body := cook.Do("GET", path, &w.A1, "").Want(t, 200).Body
		if strings.Contains(body, `"cost":`) || strings.Contains(body, "unitCost") {
			t.Errorf("%s shows cost: %s", path, body)
		}
	}
	// The manager enters prices then: a cook adds an ingredient without one and cannot change one.
	lime := decode[made](t, cook.Do("POST", "/api/meals/ingredients", &w.A1, `{"name":"Lime","unit":"each","packSize":1000}`).Want(t, 201)).ID
	cook.Do("PATCH", "/api/meals/ingredients/"+lime, &w.A1, `{"unitCost":5}`).Want(t, 403)
	cook.Do("PATCH", "/api/meals/ingredients/"+lime, &w.A1, `{"qualityNote":"Green"}`).Want(t, 204)
	cook.Do("PATCH", "/api/meals/dishes/"+dish, &w.A1, `{"lines":[{"ingredientId":"`+lime+`","quantity":1000}]}`).Want(t, 204)
	// A dish with an unpriced ingredient has no cost, not a cost that is too low.
	if body := owner.Do("GET", "/api/meals/dishes", &w.A1, "").Want(t, 200).Body; strings.Contains(body, `"cost":`) {
		t.Errorf("a cost without all prices: %s", body)
	}
}

func TestNoneOfTheseDiffersFromNotRecorded(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	cook := w.Member(w.OrgA, &w.A1, "kitchen")
	cook.Do("POST", "/api/meals/dishes", &w.A1, `{"name":"Plain rice","allergensRecorded":true,"allergens":[]}`).Want(t, 201)
	cook.Do("POST", "/api/meals/dishes", &w.A1, `{"name":"Soup"}`).Want(t, 201)
	cook.Do("POST", "/api/meals/dishes", &w.A1, `{"name":"Toast","allergens":["gluten"]}`).Want(t, 201)
	got := decode[struct {
		Dishes []struct {
			Name              string
			AllergensRecorded bool
			Allergens         []string
		}
	}](t, cook.Do("GET", "/api/meals/dishes", &w.A1, "").Want(t, 200))
	want := map[string]bool{"Plain rice": true, "Soup": false, "Toast": true}
	for _, d := range got.Dishes {
		if d.AllergensRecorded != want[d.Name] {
			t.Errorf("%s recorded %v", d.Name, d.AllergensRecorded)
		}
	}
	if len(got.Dishes) != 3 {
		t.Fatalf("%d dishes", len(got.Dishes))
	}
}

func TestAnotherHotelsIngredientIsRefused(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	theirs := ingredient(t, w.Member(w.OrgB, nil, "owner"), w.B1, "Lime", "each", 1000, 5)
	next := ingredient(t, owner, w.A2, "Lime", "each", 1000, 5)
	for _, id := range []string{theirs, next} {
		owner.Do("POST", "/api/meals/dishes", &w.A1, `{"name":"Limeade","lines":[{"ingredientId":"`+id+`","quantity":1000}]}`).Want(t, 400)
		owner.Do("PATCH", "/api/meals/ingredients/"+id, &w.A1, `{"unitCost":9}`).Want(t, 404)
	}
	owner.Do("GET", "/api/meals/dishes", &w.A1, "").Want(t, 200, `"dishes":[]`)
}

func TestDishesRefuseRepeatsAndBadAmounts(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	cook := w.Member(w.OrgA, &w.A1, "kitchen")
	lime := ingredient(t, cook, w.A1, "Lime", "each", 1000, 5)
	cook.Do("POST", "/api/meals/ingredients", &w.A1, `{"name":"lime","unit":"each","packSize":1000,"unitCost":5}`).Want(t, 409)
	cook.Do("POST", "/api/meals/ingredients", &w.A1, `{"name":"Salt","unit":"cup","packSize":1000,"unitCost":5}`).Want(t, 400)
	cook.Do("POST", "/api/meals/ingredients", &w.A1, `{"name":"Salt","unit":"kg","packSize":1000}`).Want(t, 400)
	cook.Do("POST", "/api/meals/dishes", &w.A1, `{"name":"A","lines":[{"ingredientId":"`+lime+`","quantity":0}]}`).Want(t, 400)
	cook.Do("POST", "/api/meals/dishes", &w.A1, `{"name":" "}`).Want(t, 400)
	cook.Do("POST", "/api/meals/dishes", &w.A1, `{"name":"A"}`).Want(t, 201)
	cook.Do("POST", "/api/meals/dishes", &w.A1, `{"name":"A"}`).Want(t, 409)
}

func TestADishKeepsItsPhoto(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	cook := w.Member(w.OrgA, &w.A1, "kitchen")
	dish := phoBo(t, cook, w.A1)
	cook.Do("POST", "/api/meals/dishes/"+dish+"/photo", &w.A1, "not a picture").Want(t, 400)
	cook.Do("POST", "/api/meals/dishes/"+dish+"/photo", &w.A1, "\x89PNG\r\n\x1a\npixels").Want(t, 204)
	cook.Do("GET", "/api/meals/dishes/"+dish+"/photo", &w.A1, "").Want(t, 200, "pixels")
	cook.Do("GET", "/api/meals/dishes", &w.A1, "").Want(t, 200, `"hasPhoto":true`)
}

func catalogOtherOrganizationSeesNothing(t *testing.T, table string, rows int) {
	t.Helper()
	w := testkit.New(t, meals.Mount)
	phoBo(t, w.Member(w.OrgA, nil, "owner"), w.A1)
	if a, b := rowsSeen(t, w, w.OrgA, table), rowsSeen(t, w, w.OrgB, table); a != rows || b != 0 {
		t.Errorf("%s: own organization sees %d, the other %d", table, a, b)
	}
}

func TestIngredientOtherOrganizationSeesNothing(t *testing.T) {
	catalogOtherOrganizationSeesNothing(t, "ingredient", 4)
}

func TestDishOtherOrganizationSeesNothing(t *testing.T) {
	catalogOtherOrganizationSeesNothing(t, "dish", 1)
}

func TestRecipeLineOtherOrganizationSeesNothing(t *testing.T) {
	catalogOtherOrganizationSeesNothing(t, "recipe_line", 4)
}
