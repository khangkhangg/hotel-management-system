package meals_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/testkit"
)

const foodReportURL = "/api/meals/food-report?month="

// at moves the clock to noon hotel time, past the older sessions, and returns a new owner.
func (h *mealHotel) at(t *testing.T, month time.Month, day int) *testkit.Person {
	t.Helper()
	zone, err := time.LoadLocation(h.one(t, `select time_zone from property where id = $1`, h.w.A1))
	testkit.Must(t, err)
	h.w.Now = time.Date(2026, month, day, 12, 0, 0, 0, zone)
	h.desk = h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	return h.w.Member(h.w.OrgA, nil, "owner")
}

// november writes the sales, included meals, closes and purchases of facts.md straight to the database.
func november(t *testing.T) *mealHotel {
	t.Helper()
	h := newMealHotel(t)
	lunch := h.add(t, onePart("Lunch set", h.pho, ""))
	dinner := h.add(t, onePart("Dinner set", h.eggs, ""))
	bnb := h.offer(t, "Bed and breakfast", "800", "person_night", h.brekky, "every")
	night := h.offer(t, "Anniversary night", "6500", "stay", lunch, "arrival")
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		stay := uuid.MustParse(h.stay)
		var room uuid.UUID
		if err := tx.QueryRow(testkit.Ctx, `select id from reservation_room where reservation_id = $1`, stay).Scan(&room); err != nil {
			return err
		}
		bill, _, err := folio.Ensure(testkit.Ctx, tx, h.w.OrgA, h.w.A1, stay, h.w.Now)
		if err != nil {
			return err
		}
		meal := func(source string, item int, offer, extra, dish any, quantity int) error {
			_, err := tx.Exec(testkit.Ctx, `insert into reservation_meal (organization_id, property_id, reservation_id, reservation_room_id, source, item, offer_id, extra_id,
				position, dish_id, item_name, quantity, choice, is_default, slot, day, per_person, ordered)
				values ($1, $2, $3, $4, $5, $6, $7, $8, 0, $9, case when $9::uuid is null then 'Cake' end, $10, 0, false, 'breakfast', 'arrival', false, false)`,
				h.w.OrgA, h.w.A1, stay, room, source, item, offer, extra, dish, quantity)
			return err
		}
		sale := func(extra string, offered bool, quantity int, amount, cost int64) error {
			line, err := folio.AddLine(testkit.Ctx, tx, h.w.OrgA, h.w.A1, bill, uuid.Nil, "extra", "Meals", 1, amount, h.w.Now)
			if err != nil {
				return err
			}
			if offered {
				if _, err := tx.Exec(testkit.Ctx, `update folio_line set offer_room = $2 where id = $1`, line, room); err != nil {
					return err
				}
			}
			_, err = tx.Exec(testkit.Ctx, `insert into extra_sale (folio_line_id, organization_id, property_id, reservation_id, extra_id, source, quantity, amount, cost, commission, sold_at)
				values ($1, $2, $3, $4, $5, 'direct', $6, $7, $8, 0, $9)`, line, h.w.OrgA, h.w.A1, stay, extra, quantity, amount, cost, h.w.Now)
			return err
		}
		for _, err := range []error{
			meal("offer", 0, bnb, h.brekky, nil, 1), meal("offer", 1, night, lunch, nil, 1),
			meal("plan", 0, nil, h.breakfast, h.pho, 70), meal("plan", 1, nil, h.breakfast, h.eggs, 55), meal("plan", 2, nil, h.breakfast, h.fruit, 25),
			sale(h.brekky, true, 120, 96000, 19600), sale(h.brekky, false, 60, 48000, 9800), sale(lunch, false, 40, 48000, 5640),
			sale(dinner, false, 25, 45000, 11150), sale(lunch, true, 4, 26000, 10368),
		} {
			if err != nil {
				return err
			}
		}
		if _, err := tx.Exec(testkit.Ctx, `insert into meal_close (organization_id, property_id, date, slot, kind, walk_ins, closed_by, closed_at)
			select $1, $2, date '2026-11-01' + n / 3, (array['breakfast', 'lunch', 'dinner'])[n % 3 + 1], case when n < 58 then 'counted' else 'as_booked' end, 0, $3, now()
			from generate_series(0, 71) n`, h.w.OrgA, h.w.A1, h.owner.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(testkit.Ctx, `insert into purchase (id, organization_id, property_id, paid_on, buyer, total, idempotency_key, recorded_by, created_at)
			select gen_random_uuid(), $1, $2, date '2026-11-01' + n, 'Hoa', case when n = 0 then 23000 else 10000 end, 'k' || n, $3, now()
			from generate_series(0, 7) n`, h.w.OrgA, h.w.A1, h.owner.ID); err != nil {
			return err
		}
		_, err = tx.Exec(testkit.Ctx, `insert into food_budget (property_id, organization_id, period, amount, answer_hours) values ($1, $2, 'month', 100000, 24)`, h.w.A1, h.w.OrgA)
		return err
	}))
	return h
}

func TestNovemberReportMatchesFacts(t *testing.T) {
	h := november(t)
	owner := h.at(t, time.November, 30)
	body := owner.Do("GET", foodReportURL+"2026-11", &h.w.A1, "").Want(t, 200).Body
	wantAll(t, body, `"from":"2026-11-01","to":"2026-11-29"`, `"meals":87,"closed":72,"counted":58,"asBooked":14`,
		`{"name":"Bed and breakfast","offer":true,"sold":120,"sales":96000,"cost":19600,"margin":76400,"marginPct":80}`,
		`{"name":"Hotel breakfast","offer":false,"sold":60,"sales":48000,"cost":9800,"margin":38200,"marginPct":80}`,
		`{"name":"Lunch set","offer":false,"sold":40,"sales":48000,"cost":5640,"margin":42360,"marginPct":88}`,
		`{"name":"Dinner set","offer":false,"sold":25,"sales":45000,"cost":11150,"margin":33850,"marginPct":75}`,
		`{"name":"Anniversary night","offer":true,"sold":4,"sales":26000,"cost":10368,"margin":15632,"marginPct":60}`,
		`"sales":263000,"soldCost":56558,"margin":206442,"marginPct":78`, `"included":{"portions":150,"cost":23920}`,
		`"cost":80478,"spend":93000,"purchases":8,"budget":100000`)
}

func TestNoEarlierMonthSaysFirstMonth(t *testing.T) {
	h := november(t)
	owner := h.at(t, time.December, 2)
	wantAll(t, owner.Do("GET", foodReportURL+"2026-11", &h.w.A1, "").Want(t, 200).Body, `"previous":null`)
	wantAll(t, owner.Do("GET", foodReportURL+"2026-12", &h.w.A1, "").Want(t, 200).Body,
		`"previous":{"sales":263000,"margin":206442,"spend":93000}`)
	owner.Do("GET", foodReportURL+"November", &h.w.A1, "").Want(t, 400)
}

func TestAClosedMealCostsWhatWasServed(t *testing.T) {
	h := newMealHotel(t)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201)
	owner := h.at(t, time.November, 25)
	sold := func(cost string) {
		t.Helper()
		wantAll(t, owner.Do("GET", foodReportURL+"2026-11", &h.w.A1, "").Want(t, 200).Body,
			`{"name":"Hotel breakfast","offer":false,"sold":2,"sales":1600,`+cost)
	}
	sold(`"cost":304,`) // not closed, so the booked portions count
	owner.Do("POST", "/api/meals/close", &h.w.A1, fmt.Sprintf(`{"date":"2026-11-24","slot":"breakfast","kind":"counted","walkIns":0,"dishes":[{"dishId":%q,"served":0},{"dishId":%q,"served":1}]}`,
		h.pho, h.eggs)).Want(t, 204)
	sold(`"cost":94,`)
	h.unprice(t)
	sold(`"cost":null,"margin":null,"marginPct":null}`)
	wantAll(t, owner.Do("GET", foodReportURL+"2026-11", &h.w.A1, "").Want(t, 200).Body, `"soldCost":null,"margin":null`, `"cost":null,"spend":0`)
}

func TestAnOfferSoldAtTheDeskIsReportedUnderItsName(t *testing.T) {
	h := newMealHotel(t)
	dinner := h.add(t, anniversary(dishAt(t, h.owner, h.w.A1, "Grilled sea bass", 446)))
	night := h.offer(t, "Anniversary night", "6500", "stay", dinner, "arrival")
	h.book(t, h.flexible, "2026-11-27", "2026-11-28", 2, 0, fmt.Sprintf(`,"offerId":%q`, night))
	owner := h.at(t, time.November, 29)
	wantAll(t, owner.Do("GET", foodReportURL+"2026-11", &h.w.A1, "").Want(t, 200).Body,
		`{"name":"Anniversary night","offer":true,"sold":1,"sales":6500,"cost":2592,`, `"included":{"portions":0,"cost":0}`)
}

func TestAnUnpricedIncludedMealMakesTheCostUnknown(t *testing.T) {
	h := newMealHotel(t)
	h.book(t, h.included, "2026-11-23", "2026-11-24", 2, 0, "")
	h.unprice(t)
	owner := h.at(t, time.November, 25)
	wantAll(t, owner.Do("GET", foodReportURL+"2026-11", &h.w.A1, "").Want(t, 200).Body,
		`"included":{"portions":2,"cost":null}`, `"soldCost":0`, `"cost":null,"spend":0`)
}
