package yieldrules_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
	"hotelpms/api/internal/yieldrules"
)

type past struct {
	from, to string // stay
	hour     int
	source   string
	price    int64
}

// seedHotel gives property A1 a type with 3 rooms and the past sales; it returns the manager and desk.
func seedHotel(t *testing.T, sales []past) (w *testkit.World, mgr, desk *testkit.Person) {
	t.Helper()
	w = testkit.New(t, rooms.Mount, yieldrules.Mount)
	mgr = w.Member(w.OrgA, &w.A1, "manager")
	desk = w.Member(w.OrgA, &w.A1, "front_desk")
	var rt struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(mgr.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201).Body), &rt))
	for i := 0; i < 3; i++ {
		mgr.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"%d","floor":1}`, rt.ID, 101+i)).Want(t, 201)
	}
	rp := uuid.New()
	guest := uuid.New()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		if _, err := tx.Exec(testkit.Ctx, `insert into guest (id, organization_id, name, created_at) values ($1, $2, 'G', now())`, guest, w.OrgA); err != nil {
			return err
		}
		if _, err := tx.Exec(testkit.Ctx, `insert into rate_plan (id, organization_id, property_id, room_type_id, name, created_at) values ($1, $2, $3, $4, 'P', now())`, rp, w.OrgA, w.A1, rt.ID); err != nil {
			return err
		}
		for i, s := range sales {
			res, rr := uuid.New(), uuid.New()
			at := time.Date(2026, 8, 1, s.hour, 0, 0, 0, time.UTC)
			if _, err := tx.Exec(testkit.Ctx, `insert into reservation (id, organization_id, property_id, code, guest_id, source_channel, total, currency, created_at)
				values ($1, $2, $3, $4, $5, $6, $7, 'USD', $8)`, res, w.OrgA, w.A1, fmt.Sprintf("R%d", i), guest, s.source, s.price, at); err != nil {
				return err
			}
			if _, err := tx.Exec(testkit.Ctx, `insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults)
				values ($1, $2, $3, $4, $5, daterange($6::date, $7::date), 2)`, rr, w.OrgA, res, rt.ID, rp, s.from, s.to); err != nil {
				return err
			}
			if _, err := tx.Exec(testkit.Ctx, `insert into reservation_night (reservation_room_id, organization_id, date, price)
				select $1, $2, d::date, $3 from generate_series($4::date, $5::date - 1, '1 day') d`, rr, w.OrgA, s.price, s.from, s.to); err != nil {
				return err
			}
		}
		return nil
	}))
	return w, mgr, desk
}

func TestBacktestReplaysThePastNinetyDaysByRoleAndOrganization(t *testing.T) {
	w, mgr, desk := seedHotel(t, []past{
		{"2026-10-10", "2026-10-11", 1, "direct", 100},
		{"2026-10-10", "2026-10-11", 2, "booking_com", 80},
		{"2026-10-10", "2026-10-11", 3, "website", 120},
	})
	rule := `{"kind":"auto_close","value":3,"active":true}`
	desk.Do("POST", "/api/yield-rules/backtest", &w.A1, rule).Want(t, 403)
	mgr.Do("POST", "/api/yield-rules/backtest", &w.A1, rule).Want(t, 200, `"nights":1`, `"moved":1`, `"soldDirect":1`, `"empty":0`, `"net":40`)
	mgr.Do("POST", "/api/yield-rules/backtest", &w.A1, `{"kind":"auto_close","value":0}`).Want(t, 400)
	// another organization has no history of its own
	other := w.Member(w.OrgB, &w.B1, "manager")
	other.Do("POST", "/api/yield-rules/backtest", &w.B1, rule).Want(t, 200, `"nights":0`, `"net":0`)
}

func TestTheBoardShowsEachRulesResultAndAMinimumStaySuggestion(t *testing.T) {
	w, mgr, desk := seedHotel(t, []past{
		{"2026-10-10", "2026-10-11", 1, "direct", 100},
		{"2026-10-10", "2026-10-11", 2, "booking_com", 80},
		{"2026-10-10", "2026-10-11", 3, "website", 120},
		// three single-night Friday stays
		{"2026-10-02", "2026-10-03", 1, "direct", 500},
		{"2026-10-09", "2026-10-10", 1, "direct", 500},
		{"2026-10-16", "2026-10-17", 1, "direct", 500},
	})
	mgr.Do("POST", "/api/yield-rules", &w.A1, `{"kind":"auto_close","value":3,"active":true}`).Want(t, 201)
	desk.Do("GET", "/api/yield-rules/board", &w.A1, "").Want(t, 403)
	mgr.Do("GET", "/api/yield-rules/board", &w.A1, "").Want(t, 200, `"net":40`, `"kind":"min_stay"`, `"effect":1800`) // 3 Friday stays at 500 and the 3 Saturday stays at 100, 80 and 120
	// once a minimum stay rule is on, it is no longer suggested
	mgr.Do("POST", "/api/yield-rules", &w.A1, `{"kind":"min_stay","value":2,"weekdays":48,"active":true}`).Want(t, 201)
	r := mgr.Do("GET", "/api/yield-rules/board", &w.A1, "").Want(t, 200, `"suggestions":[]`)
	_ = r
	// another organization sees none of it
	w.Member(w.OrgB, &w.B1, "manager").Do("GET", "/api/yield-rules/board", &w.B1, "").Want(t, 200, `"rules":[]`)
}
