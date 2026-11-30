package longstay_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

type planOut struct {
	RatePlanID  string `json:"ratePlanId"`
	RoomTypeID  string `json:"roomTypeId"`
	Name        string `json:"name"`
	Currency    string `json:"currency"`
	MonthlyRent int64  `json:"monthlyRent"`
	Deposit     int64  `json:"deposit"`
	CleaningFee int64  `json:"cleaningFee"`
	Includes    string `json:"includes"`
	Defaults    map[string]struct {
		Deposit       int64 `json:"deposit"`
		DepositMonths int   `json:"depositMonths"`
	} `json:"defaults"`
	Rules longstay.RuleSet `json:"rules"`
}

func planBody(roomType, name string, rent int64) string {
	return fmt.Sprintf(`{"roomTypeId":%q,"name":%q,"model":"all_in","monthlyRent":%d,"deposit":50000,"depositMonths":0,"cleaningFee":6000,"cleanEveryDays":7,"cleanVisitPrice":0,"dueDays":0,"includes":"Wifi and water"}`, roomType, name, rent)
}

func roomType(t *testing.T, p *testkit.Person, prop uuid.UUID) string {
	t.Helper()
	var out struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(p.Do("POST", "/api/room-types", &prop, `{"name":"Studio","baseGuests":2,"maxGuests":2}`).Want(t, 201).Body), &out))
	return out.ID
}

func TestALongStayPlanIsCreatedReadAndChanged(t *testing.T) {
	w := testkit.New(t, rooms.Mount, longstay.Mount)
	setCountry(t, w, "US")
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	rt := roomType(t, mgr, w.A1)
	revenue := w.Member(w.OrgA, &w.A1, "revenue")

	// A new plan starts from the country pack and shows the hotel rules.
	blank := read[planOut](t, revenue, w.A1, "/api/long-stay-plans/new")
	if blank.RatePlanID != "" || blank.Currency != "USD" || blank.Defaults["all_in"].Deposit != 50000 || blank.Defaults["mini_apartment"].DepositMonths != 1 || blank.Rules.MinNights != 28 {
		t.Fatalf("blank: %+v", blank)
	}

	var made struct{ RatePlanID string }
	testkit.Must(t, json.Unmarshal([]byte(revenue.Do("PUT", "/api/long-stay-plans/new", &w.A1, planBody(rt, "Monthly", 140000)).Want(t, 201).Body), &made))
	path := "/api/long-stay-plans/" + made.RatePlanID
	got := read[planOut](t, revenue, w.A1, path)
	if got.Name != "Monthly" || got.RoomTypeID != rt || got.MonthlyRent != 140000 || got.Deposit != 50000 || got.CleaningFee != 6000 || got.Includes != "Wifi and water" {
		t.Fatalf("read back: %+v", got)
	}
	revenue.Do("PUT", path, &w.A1, planBody(rt, "Monthly studio", 150000)).Want(t, 204)
	if got = read[planOut](t, revenue, w.A1, path); got.Name != "Monthly studio" || got.MonthlyRent != 150000 {
		t.Fatalf("changed: %+v", got)
	}
	// The rate plan list marks it and carries the hotel rules its row shows.
	revenue.Do("GET", "/api/rate-plans", &w.A1, "").Want(t, 200, `"monthlyRent":150000`, `"minNights":28`, `"maxNights":365`, `"freeCancelDays":7`)
	// Nightly plans come first, so a new booking does not open on a long stay.
	mgr.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Zed nightly"}`, rt)).Want(t, 201)
	if list := mgr.Do("GET", "/api/rate-plans", &w.A1, "").Body; strings.Index(list, "Zed nightly") > strings.Index(list, "Monthly studio") {
		t.Fatalf("long stay listed first: %s", list)
	}
	// A second plan of the room type cannot take the same name.
	revenue.Do("PUT", "/api/long-stay-plans/new", &w.A1, planBody(rt, "Monthly studio", 150000)).Want(t, 409, "name_taken")

	// The front desk does not edit plans, and another hotel does not see this one.
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	desk.Do("GET", path, &w.A1, "").Want(t, 403)
	desk.Do("PUT", path, &w.A1, planBody(rt, "x", 140000)).Want(t, 403)
	other := w.Member(w.OrgB, nil, "owner")
	other.Do("GET", path, &w.B1, "").Want(t, 404)
	other.Do("PUT", path, &w.B1, planBody(rt, "x", 140000)).Want(t, 404)
	other.Do("PUT", "/api/long-stay-plans/new", &w.B1, planBody(rt, "x", 140000)).Want(t, 404)
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgB, func(tx pgx.Tx) error {
		var n int
		err := tx.QueryRow(testkit.Ctx, `select count(*) from long_stay_plan`).Scan(&n)
		if n != 0 {
			t.Errorf("org B sees %d plans", n)
		}
		return err
	}))
}

func TestBadLongStayPlansAreRefused(t *testing.T) {
	w := testkit.New(t, rooms.Mount, longstay.Mount)
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	rt := roomType(t, mgr, w.A1)
	good := planBody(rt, "Monthly", 140000)
	for _, change := range []string{
		`"name":" "`, `"model":"free"`, `"monthlyRent":899`, `"monthlyRent":1000000000001`, `"deposit":-1`, `"depositMonths":13`, `"depositMonths":1`,
		`"cleaningFee":-1`, `"cleanEveryDays":91`, `"cleanVisitPrice":-1`, `"dueDays":29`,
	} {
		// A repeated key takes the last value, so each case is the good body with one value replaced.
		body := good[:len(good)-1] + "," + change + "}"
		if r := mgr.Do("PUT", "/api/long-stay-plans/new", &w.A1, body); r.Status != 400 {
			t.Errorf("%s: status %d %s", change, r.Status, r.Body)
		}
	}
	// A nightly rate plan is not turned into a long stay one.
	var rp struct{ ID string }
	testkit.Must(t, json.Unmarshal([]byte(mgr.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, rt)).Want(t, 201).Body), &rp))
	mgr.Do("PUT", "/api/long-stay-plans/"+rp.ID, &w.A1, good).Want(t, 404)
}
