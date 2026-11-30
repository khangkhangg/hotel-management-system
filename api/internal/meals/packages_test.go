package meals_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

// dishAt makes a dish of one ingredient that costs this much a portion.
func dishAt(t *testing.T, p *testkit.Person, property uuid.UUID, name string, cost int) string {
	t.Helper()
	i := ingredient(t, p, property, name+" base", "each", 1000, cost)
	body := fmt.Sprintf(`{"name":%q,"lines":[{"ingredientId":%q,"quantity":1000}]}`, name, i)
	return decode[made](t, p.Do("POST", "/api/meals/dishes", &property, body).Want(t, 201)).ID
}

// anniversary is the Anniversary dinner of facts.md: 2 sea bass, a cake and flowers.
func anniversary(bass string) string {
	return `{"name":"Anniversary dinner","category":"anniversary","priceModel":"included","active":true,"mealSlot":"dinner","noticeHours":48,"parts":[` +
		`{"dishId":"` + bass + `","quantity":2,"day":"arrival","priceShare":34},` +
		`{"name":"Small cake","cost":900,"quantity":1,"day":"arrival","priceShare":35},` +
		`{"name":"Flowers","cost":800,"quantity":1,"day":"arrival","priceShare":31,"vatPercent":8}]}`
}

// onePart is a package of one dish with the fields given added or replaced.
func onePart(name, dish, more string) string {
	return fmt.Sprintf(`{"name":%q,"category":"dining","priceModel":"order","price":1800,"active":true,"parts":[{"dishId":%q,"quantity":1,"day":"chosen","priceShare":100}]%s}`, name, dish, more)
}

type packageRow struct {
	ID, Name    string
	Cost, Price *int64
}

func packageNames(t *testing.T, p *testkit.Person, property uuid.UUID, query string) string {
	t.Helper()
	var names []string
	for _, row := range decode[[]packageRow](t, p.Do("GET", "/api/meals/packages"+query, &property, "").Want(t, 200)) {
		names = append(names, row.Name)
	}
	return strings.Join(names, ",")
}

func TestAnniversaryDinnerCosts2592(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	bass := dishAt(t, owner, w.A1, "Grilled sea bass", 446)
	pkg := decode[made](t, owner.Do("POST", "/api/meals/packages", &w.A1, anniversary(bass)).Want(t, 201)).ID

	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		cost, err := meals.PackageCost(testkit.Ctx, tx, w.A1, uuid.MustParse(pkg))
		if cost != 2592 {
			t.Errorf("cost %d, want 2592", cost)
		}
		return err
	}))
	owner.Do("GET", "/api/meals/packages", &w.A1, "").Want(t, 200, `"cost":2592`, `"price":0`, `"vatPercent":8`, `"vatPercent":null`)
}

func TestAPickOneGroupCostsItsDefaultAndASavedPackageIsReplaced(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	eggs, pho := dishAt(t, owner, w.A1, "Eggs", 94), dishAt(t, owner, w.A1, "Pho", 210)
	group := func(price int) string {
		return fmt.Sprintf(`{"name":"Hotel breakfast","category":"breakfast","priceModel":"order","price":%d,"active":true,"mealSlot":"breakfast","parts":[`+
			`{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"priceShare":100},`+
			`{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100}]}`, price, pho, eggs)
	}
	pkg := decode[made](t, owner.Do("POST", "/api/meals/packages", &w.A1, group(800)).Want(t, 201)).ID
	owner.Do("GET", "/api/meals/packages", &w.A1, "").Want(t, 200, `"cost":94`, `"marginPct":88`)

	owner.Do("PUT", "/api/meals/packages/"+pkg, &w.A1, group(900)).Want(t, 204)
	owner.Do("GET", "/api/meals/packages", &w.A1, "").Want(t, 200, `"price":900`)

	// a group needs exactly one default
	owner.Do("PUT", "/api/meals/packages/"+pkg, &w.A1, strings.Replace(group(900), `"isDefault":true,`, "", 1)).Want(t, 400)
}

func TestScopeFiltersByRoomTypeAndRoom(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	studio, deluxe, room201, room301 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		for id, name := range map[uuid.UUID]string{studio: "Studio", deluxe: "Deluxe"} {
			if _, err := tx.Exec(testkit.Ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, created_at) values ($1, $2, $3, $4, 2, 2, $5)`, id, w.OrgA, w.A1, name, w.Now); err != nil {
				return err
			}
		}
		for id, room := range map[uuid.UUID]struct {
			kind   uuid.UUID
			number string
		}{room201: {studio, "201"}, room301: {deluxe, "301"}} {
			if _, err := tx.Exec(testkit.Ctx, `insert into room (id, organization_id, property_id, room_type_id, number, created_at) values ($1, $2, $3, $4, $5, $6)`, id, w.OrgA, w.A1, room.kind, room.number, w.Now); err != nil {
				return err
			}
		}
		return nil
	}))
	dish := dishAt(t, owner, w.A1, "Sea bass", 446)
	for name, scope := range map[string]string{
		"A everywhere": "",
		"B deluxe":     `,"roomTypeIds":["` + deluxe.String() + `"]`,
		"C room 201":   `,"roomIds":["` + room201.String() + `"]`,
	} {
		owner.Do("POST", "/api/meals/packages", &w.A1, onePart(name, dish, scope)).Want(t, 201)
	}

	for query, want := range map[string]string{
		"":                             "A everywhere,B deluxe,C room 201",
		"?room=" + room201.String():    "A everywhere,C room 201",
		"?room=" + room301.String():    "A everywhere,B deluxe",
		"?roomType=" + deluxe.String(): "A everywhere,B deluxe",
		"?roomType=" + studio.String(): "A everywhere",
	} {
		if got := packageNames(t, owner, w.A1, query); got != want {
			t.Errorf("%q lists %q, want %q", query, got, want)
		}
	}

	// another property's room cannot be chosen
	other := w.Member(w.OrgA, nil, "owner")
	theirs := dishAt(t, other, w.A2, "Rice", 100)
	other.Do("POST", "/api/meals/packages", &w.A2, onePart("D", theirs, `,"roomIds":["`+room201.String()+`"]`)).Want(t, 400)
	other.Do("POST", "/api/meals/packages", &w.A2, onePart("D", theirs, `,"roomTypeIds":["`+deluxe.String()+`"]`)).Want(t, 400)
	other.Do("POST", "/api/meals/packages", &w.A2, onePart("D", dish, "")).Want(t, 400)
}

func TestPackagesWithDishesStayOffTheOldBookingList(t *testing.T) {
	w := testkit.New(t, meals.Mount, extras.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	owner.Do("POST", "/api/extras", &w.A1, `{"name":"Airport pickup","kind":"service","unit":"each","price":2000}`).Want(t, 201)
	owner.Do("POST", "/api/meals/packages", &w.A1, onePart("Dinner set", dishAt(t, owner, w.A1, "Sea bass", 446), "")).Want(t, 201)
	for _, path := range []string{"/api/extras", "/api/extras?all=1"} {
		if body := owner.Do("GET", path, &w.A1, "").Want(t, 200, "Airport pickup").Body; strings.Contains(body, "Dinner set") {
			t.Errorf("%s lists a package with dishes: %s", path, body)
		}
	}
}

func TestFrontDeskCannotEditAPackage(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	bass := dishAt(t, owner, w.A1, "Grilled sea bass", 446)
	pkg := decode[made](t, owner.Do("POST", "/api/meals/packages", &w.A1, anniversary(bass)).Want(t, 201)).ID

	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	desk.Do("POST", "/api/meals/packages", &w.A1, anniversary(bass)).Want(t, 403)
	desk.Do("PUT", "/api/meals/packages/"+pkg, &w.A1, anniversary(bass)).Want(t, 403)
	desk.Do("POST", "/api/meals/packages/"+pkg+"/photo", &w.A1, "x").Want(t, 403)
	body := desk.Do("GET", "/api/meals/packages", &w.A1, "").Want(t, 200, "Small cake").Body
	for _, secret := range []string{`"cost"`, "marginPct", "900", "2592"} {
		if strings.Contains(body, secret) {
			t.Errorf("the desk sees %s: %s", secret, body)
		}
	}
	// the kitchen never receives selling prices
	w.Member(w.OrgA, &w.A1, "kitchen").Do("GET", "/api/meals/packages", &w.A1, "").Want(t, 403)
}

func TestPartPriceSharesMustAddUp(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	bass := dishAt(t, owner, w.A1, "Grilled sea bass", 446)
	short := strings.Replace(anniversary(bass), `"priceShare":31`, `"priceShare":30`, 1)
	owner.Do("POST", "/api/meals/packages", &w.A1, short).Want(t, 400, "add up to 100")
	owner.Do("GET", "/api/meals/packages", &w.A1, "").Want(t, 200, "[]")
}

func TestAPackagePriceIsAboveZeroUnlessIncluded(t *testing.T) {
	w := testkit.New(t, meals.Mount, extras.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	dish := dishAt(t, owner, w.A1, "Rice", 100)
	good := onePart("Lunch", dish, "")
	for _, bad := range [][2]string{
		{`"price":1800`, `"price":0`}, {`"category":"dining"`, `"category":""`}, {`"priceModel":"order"`, `"priceModel":"weekly"`},
		{`"name":"Lunch"`, `"name":" "`}, {`"quantity":1`, `"quantity":0`}, {`"day":"chosen"`, `"day":"never"`},
		{`"priceShare":100`, `"priceShare":100,"vatPercent":101`}, {`"dishId":"` + dish + `",`, ""},
	} {
		owner.Do("POST", "/api/meals/packages", &w.A1, strings.Replace(good, bad[0], bad[1], 1)).Want(t, 400)
	}
	owner.Do("POST", "/api/meals/packages", &w.A1, `{"name":"Empty","category":"other","priceModel":"order","price":5,"parts":[]}`).Want(t, 400)
	owner.Do("POST", "/api/meals/packages", &w.A1, good).Want(t, 201)
	owner.Do("POST", "/api/meals/packages", &w.A1, good).Want(t, 409)

	// a plain extra is not turned into a package
	plain := decode[made](t, owner.Do("POST", "/api/extras", &w.A1, `{"name":"Towel","kind":"product","unit":"each","price":200}`).Want(t, 201)).ID
	owner.Do("PUT", "/api/meals/packages/"+plain, &w.A1, onePart("Towel", dish, "")).Want(t, 404)
}

func TestAPackageKeepsItsPhoto(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	pkg := decode[made](t, owner.Do("POST", "/api/meals/packages", &w.A1, onePart("Dinner", dishAt(t, owner, w.A1, "Rice", 100), "")).Want(t, 201)).ID
	owner.Do("POST", "/api/meals/packages/"+pkg+"/photo", &w.A1, "\x89PNG\r\n\x1a\npixels").Want(t, 204)
	owner.Do("GET", "/api/meals/packages/"+pkg+"/photo", &w.A1, "").Want(t, 200, "pixels")
	owner.Do("GET", "/api/meals/packages", &w.A1, "").Want(t, 200, `"hasPhoto":true`)
}

func TestIncludedMealsLinkARatePlanToAPackage(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		kind := uuid.New()
		if _, err := tx.Exec(testkit.Ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, created_at) values ($1, $2, $3, 'Studio', 2, 2, $4)`, kind, w.OrgA, w.A1, w.Now); err != nil {
			return err
		}
		for name, plan := range map[string]string{"Flexible": "none", "Breakfast included": "Breakfast"} {
			if _, err := tx.Exec(testkit.Ctx, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, meal_plan, created_at) values ($1, $2, $3, $4, $5, $6, $7)`, uuid.New(), w.OrgA, w.A1, kind, name, plan, w.Now); err != nil {
				return err
			}
		}
		return nil
	}))
	eggs, rice := dishAt(t, owner, w.A1, "Eggs", 94), dishAt(t, owner, w.A1, "Rice", 100)
	pkg := decode[made](t, owner.Do("POST", "/api/meals/packages", &w.A1, onePart("Hotel breakfast", eggs, "")).Want(t, 201)).ID
	link := func(plan, dish string) string {
		return fmt.Sprintf(`{"links":[{"mealPlan":%q,"packageId":%q,"dishId":%q}]}`, plan, pkg, dish)
	}
	owner.Do("GET", "/api/meals/plan-packages", &w.A1, "").Want(t, 200, `"plans":["Breakfast"]`, `"links":[]`)
	owner.Do("PUT", "/api/meals/plan-packages", &w.A1, link("Breakfast", rice)).Want(t, 400) // not a dish of the package
	owner.Do("PUT", "/api/meals/plan-packages", &w.A1, link("Half board", eggs)).Want(t, 400)
	owner.Do("PUT", "/api/meals/plan-packages", &w.A1, link("Breakfast", eggs)).Want(t, 204)
	owner.Do("GET", "/api/meals/plan-packages", &w.A1, "").Want(t, 200, pkg, eggs)
	w.Member(w.OrgA, &w.A1, "front_desk").Do("PUT", "/api/meals/plan-packages", &w.A1, `{"links":[]}`).Want(t, 403)

	if a, b := rowsSeen(t, w, w.OrgA, "meal_plan_package"), rowsSeen(t, w, w.OrgB, "meal_plan_package"); a != 1 || b != 0 {
		t.Errorf("meal_plan_package: own organization sees %d, the other %d", a, b)
	}
	owner.Do("PUT", "/api/meals/plan-packages", &w.A1, `{"links":[]}`).Want(t, 204)
	owner.Do("GET", "/api/meals/plan-packages", &w.A1, "").Want(t, 200, `"links":[]`)
}

func packageTableOtherOrganizationSeesNothing(t *testing.T, table string) {
	t.Helper()
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	kind := uuid.New()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into room_type (id, organization_id, property_id, name, base_guests, max_guests, created_at) values ($1, $2, $3, 'Studio', 2, 2, $4)`, kind, w.OrgA, w.A1, w.Now)
		return err
	}))
	owner.Do("POST", "/api/meals/packages", &w.A1, onePart("Dinner", dishAt(t, owner, w.A1, "Rice", 100), `,"roomTypeIds":["`+kind.String()+`"]`)).Want(t, 201)
	if a, b := rowsSeen(t, w, w.OrgA, table), rowsSeen(t, w, w.OrgB, table); a != 1 || b != 0 {
		t.Errorf("%s: own organization sees %d, the other %d", table, a, b)
	}
}

func TestPackagePartOtherOrganizationSeesNothing(t *testing.T) {
	packageTableOtherOrganizationSeesNothing(t, "package_part")
}

func TestExtraScopeOtherOrganizationSeesNothing(t *testing.T) {
	packageTableOtherOrganizationSeesNothing(t, "extra_scope")
}
