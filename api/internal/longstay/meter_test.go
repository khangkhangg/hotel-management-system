package longstay_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/housekeeping"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

type flat struct {
	w                        *testkit.World
	owner, mgr, desk, keeper *testkit.Person
	rt, room, res            string
}

func idFrom(t *testing.T, r testkit.Reply) string {
	t.Helper()
	var b struct{ ID, RatePlanID string }
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &b))
	return b.ID + b.RatePlanID
}

// newFlat books a 45 night stay of the given fee model from the hotel's today, 23 Nov.
func newFlat(t *testing.T, model string, assign bool) *flat {
	w := testkit.New(t, rooms.Mount, booking.Mount, longstay.Mount, housekeeping.Mount)
	f := &flat{w: w, owner: w.Member(w.OrgA, nil, "owner"), mgr: w.Member(w.OrgA, &w.A1, "manager"),
		desk: w.Member(w.OrgA, &w.A1, "front_desk"), keeper: w.Member(w.OrgA, &w.A1, "housekeeping")}
	f.rt = roomType(t, f.mgr, w.A1)
	f.room = idFrom(t, f.mgr.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"210","floor":2}`, f.rt)).Want(t, 201))
	plan := idFrom(t, f.mgr.Do("PUT", "/api/long-stay-plans/new", &w.A1, strings.Replace(planBody(f.rt, "Monthly", 140000), "all_in", model, 1)).Want(t, 201))
	f.res = idFrom(t, f.desk.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(
		`{"guest":{"name":"Hugo Tran"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-07","adults":1,"children":0}]}`, f.rt, plan)).Want(t, 201))
	if assign {
		f.desk.Do("POST", "/api/reservations/"+f.res+"/assign", &w.A1, fmt.Sprintf(`{"roomId":%q}`, f.room)).Want(t, 204)
	}
	return f
}

func (f *flat) ask(t *testing.T) {
	t.Helper()
	f.desk.Do("POST", "/api/reservations/"+f.res+"/meters/ask", &f.w.A1, "").Want(t, 204)
}

type reads struct {
	CanRecord bool
	Rooms     []struct {
		RoomNumber string
		Meters     []struct {
			ID, Kind, Unit, Last, LastOn string
			Today                        bool
		}
	}
}

// meters returns the electricity and water meter ids of the room on the reading list.
func (f *flat) meters(t *testing.T) (string, string) {
	t.Helper()
	got := read[reads](t, f.keeper, f.w.A1, "/api/meter-reads")
	if len(got.Rooms) != 1 || len(got.Rooms[0].Meters) != 2 {
		t.Fatalf("%+v", got)
	}
	return got.Rooms[0].Meters[0].ID, got.Rooms[0].Meters[1].ID
}

func (f *flat) record(p *testkit.Person, meter, body string) testkit.Reply {
	return p.Do("POST", "/api/meters/"+meter+"/readings", &f.w.A1, body)
}

func (f *flat) tariff(t *testing.T, kind, from string, milli int) {
	t.Helper()
	f.owner.Do("PUT", "/api/tariffs", &f.w.A1, fmt.Sprintf(`{"kind":%q,"from":%q,"priceMilli":%d}`, kind, from, milli)).Want(t, 204)
}

func (f *flat) charges(t *testing.T, from, to string) (out []longstay.MeterLine) {
	t.Helper()
	day := func(s string) time.Time { d, err := time.Parse("2006-01-02", s); testkit.Must(t, err); return d }
	testkit.Must(t, db.WithOrg(testkit.Ctx, f.w.Pool, f.w.OrgA, func(tx pgx.Tx) (err error) {
		out, err = longstay.MeterCharges(testkit.Ctx, tx, uuid.MustParse(f.res), day(from), day(to))
		return err
	}))
	return out
}

func TestAMeterChargeIsRoundedToTheSmallestUnit(t *testing.T) {
	for _, c := range []struct {
		units       float64
		milli, want int64
	}{{214, 15000, 3210}, {9, 120000, 1080}, {0.35, 15000, 5}, {0.5, 1000, 1}, {188, 3500000, 658000}} {
		if got := longstay.MeterCharge(c.units, c.milli); got != c.want {
			t.Errorf("%v units at %d: %d, want %d", c.units, c.milli, got, c.want)
		}
	}
}

func TestMeterPricesAreKeptByStartDate(t *testing.T) {
	f := newFlat(t, "mini_apartment", false)
	f.tariff(t, "electricity", "2026-10-01", 15000)
	f.tariff(t, "electricity", "2026-12-01", 18000)
	f.mgr.Do("GET", "/api/tariffs", &f.w.A1, "").Want(t, 200, `"currency":"USD"`, `"today":"2026-11-23"`,
		`{"kind":"electricity","from":"2026-12-01","priceMilli":18000},{"kind":"electricity","from":"2026-10-01","priceMilli":15000}`)
	f.owner.Do("PUT", "/api/tariffs", &f.w.A1, `{"kind":"electricity","from":"2026-12-01","priceMilli":1}`).Want(t, 409, "price_exists")
	for _, bad := range []string{`{"kind":"gas","from":"2026-12-02","priceMilli":1}`, `{"kind":"water","from":"soon","priceMilli":1}`, `{"kind":"water","from":"2026-12-02","priceMilli":0}`} {
		f.owner.Do("PUT", "/api/tariffs", &f.w.A1, bad).Want(t, 400)
	}
	f.desk.Do("GET", "/api/tariffs", &f.w.A1, "").Want(t, 403)
	f.keeper.Do("GET", "/api/tariffs", &f.w.A1, "").Want(t, 403)
}

func TestAskedReadingsReachHousekeepingWithoutMoney(t *testing.T) {
	f := newFlat(t, "mini_apartment", true)
	f.desk.Do("GET", "/api/reservations/"+f.res+"/meters", &f.w.A1, "").Want(t, 200, `"asked":false`, `"kind":"electricity"`, `"kind":"water"`)
	f.ask(t)
	f.ask(t)
	f.desk.Do("GET", "/api/reservations/"+f.res+"/meters", &f.w.A1, "").Want(t, 200, `"asked":true`)
	f.tariff(t, "electricity", "2026-10-01", 15000)
	body := strings.ToLower(f.keeper.Do("GET", "/api/meter-reads", &f.w.A1, "").Want(t, 200, `"roomNumber":"210"`, `"canRecord":true`).Body)
	for _, word := range []string{"price", "amount", "rent", "total", "currency", "hugo"} {
		if strings.Contains(body, word) {
			t.Errorf("housekeeping reading list contains %q: %s", word, body)
		}
	}
	// The task has no cleaning of its own, so the cleaning list and its buttons leave it alone.
	f.keeper.Do("GET", "/api/housekeeping/tasks?date=2026-11-23", &f.w.A1, "").Want(t, 200, "[]")
	var taskID string
	testkit.Must(t, db.WithOrg(testkit.Ctx, f.w.Pool, f.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select id from housekeeping_task where kind = 'meter_read'`).Scan(&taskID)
	}))
	f.keeper.Do("PATCH", "/api/housekeeping/tasks/"+taskID, &f.w.A1, `{"status":"done"}`).Want(t, 404)

	power, water := f.meters(t)
	f.record(f.desk, power, `{"value":"1042"}`).Want(t, 403)
	if got := read[reads](t, f.desk, f.w.A1, "/api/meter-reads"); got.CanRecord {
		t.Fatal("front desk may not record")
	}
	for _, bad := range []string{`{"value":""}`, `{"value":"-1"}`, `{"value":"1,5"}`, `{"value":"1.234"}`} {
		f.record(f.keeper, power, bad).Want(t, 400)
	}
	f.record(f.keeper, power, `{"value":"1042.0"}`).Want(t, 204)
	f.keeper.Do("GET", "/api/meter-reads", &f.w.A1, "").Want(t, 200, `"roomNumber":"210"`, `"today":true`)
	f.record(f.keeper, water, `{"value":"63.5"}`).Want(t, 204)
	f.keeper.Do("GET", "/api/meter-reads", &f.w.A1, "").Want(t, 200, `"rooms":[]`)
	f.desk.Do("GET", "/api/reservations/"+f.res+"/meters", &f.w.A1, "").Want(t, 200, `"value":"63.50"`, `"readOn":"2026-11-23"`, `"asked":false`)
}

func TestALowerReadingNeedsAReplacedMeter(t *testing.T) {
	f := newFlat(t, "mini_apartment", true)
	f.ask(t)
	power, _ := f.meters(t)
	f.record(f.keeper, power, `{"value":"100"}`).Want(t, 204)
	// A typo can be typed again the same day.
	f.record(f.keeper, power, `{"value":"99"}`).Want(t, 204)
	f.record(f.keeper, power, `{"value":"100"}`).Want(t, 204)
	f.w.Advance(10 * 24 * time.Hour)
	f.record(f.keeper, power, `{"value":"5"}`).Want(t, 409, "lower_reading", "Lower than 100.00")
	f.record(f.keeper, power, `{"value":"5","replaced":true,"oldFinal":"130"}`).Want(t, 403)
	f.record(f.mgr, power, `{"value":"5","replaced":true,"oldFinal":"90"}`).Want(t, 400)
	f.record(f.mgr, power, `{"value":"5","replaced":true,"oldFinal":"130"}`).Want(t, 204)
	f.w.Advance(19 * 24 * time.Hour)
	f.record(f.keeper, power, `{"value":"25"}`).Want(t, 204)
	f.tariff(t, "electricity", "2026-10-01", 15000)
	// 30 units on the old meter and 20 on the new one.
	if got := f.charges(t, "2026-11-23", "2026-12-22")[0]; got.Units != 50 || got.Amount != 750 {
		t.Fatalf("%+v", got)
	}
	f.owner.Do("PUT", "/api/long-stay/rules", &f.w.A1, `{"readingRoles":["manager"]}`).Want(t, 204)
	f.record(f.keeper, power, `{"value":"26"}`).Want(t, 403)
	f.record(f.mgr, power, `{"value":"26"}`).Want(t, 204)
}

func TestChargesUseThePriceOnTheReadingDayAndFlagAMissingReading(t *testing.T) {
	f := newFlat(t, "mini_apartment", true)
	f.ask(t)
	power, water := f.meters(t)
	f.record(f.keeper, power, `{"value":"3996"}`).Want(t, 204)
	f.record(f.keeper, water, `{"value":"109.4"}`).Want(t, 204)
	f.tariff(t, "electricity", "2026-10-01", 15000)
	f.tariff(t, "electricity", "2026-12-01", 18000)
	f.tariff(t, "electricity", "2026-12-23", 99000)
	f.w.Advance(29 * 24 * time.Hour) // 22 Dec, the last night of month 1
	f.record(f.keeper, power, `{"value":"4210"}`).Want(t, 204)

	got := f.charges(t, "2026-11-23", "2026-12-22")
	if len(got) != 2 || got[0].Kind != "electricity" || got[0].Unit != "kWh" || got[0].Units != 214 || got[0].PriceMilli != 18000 || got[0].Amount != 3852 || got[0].Missing != "" || got[0].ReadOn != "2026-12-22" {
		t.Fatalf("electricity: %+v", got)
	}
	if got[1].Kind != "water" || got[1].Missing != "reading" || got[1].Amount != 0 || got[1].ReadingID != uuid.Nil {
		t.Fatalf("water: %+v", got[1])
	}
	f.w.Advance(3 * 24 * time.Hour) // read late
	f.record(f.keeper, water, `{"value":"118.4"}`).Want(t, 204)
	late := f.charges(t, "2026-11-23", "2026-12-22")
	if late[0].ReadingID != got[0].ReadingID || late[1].Missing != "price" || late[1].Units != 9 {
		t.Fatalf("%+v", late)
	}
	f.tariff(t, "water", "2026-10-01", 120000)
	if late = f.charges(t, "2026-11-23", "2026-12-22"); late[1].Missing != "" || late[1].Amount != 1080 || late[1].ReadingID == uuid.Nil {
		t.Fatalf("%+v", late[1])
	}
	// Month 2 starts from the reading that ended month 1, and its own end is not read yet.
	if next := f.charges(t, "2026-12-22", "2027-01-06"); next[0].Missing != "reading" || next[1].Missing != "reading" {
		t.Fatalf("%+v", next)
	}
}

func TestOnlyItemizedStaysWithARoomHaveMeters(t *testing.T) {
	allIn := newFlat(t, "all_in", true)
	allIn.desk.Do("POST", "/api/reservations/"+allIn.res+"/meters/ask", &allIn.w.A1, "").Want(t, 409, "no_meters")
	allIn.desk.Do("GET", "/api/reservations/"+allIn.res+"/meters", &allIn.w.A1, "").Want(t, 200, `"meters":[]`)
	if got := allIn.charges(t, "2026-11-23", "2026-12-22"); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
	roomless := newFlat(t, "mini_apartment", false)
	roomless.desk.Do("POST", "/api/reservations/"+roomless.res+"/meters/ask", &roomless.w.A1, "").Want(t, 409, "no_meters")
	roomless.keeper.Do("POST", "/api/reservations/"+roomless.res+"/meters/ask", &roomless.w.A1, "").Want(t, 403)
}

func TestMetersAndPricesStayInTheirOrganization(t *testing.T) {
	f := newFlat(t, "mini_apartment", true)
	f.ask(t)
	power, _ := f.meters(t)
	f.record(f.keeper, power, `{"value":"1"}`).Want(t, 204)
	f.tariff(t, "water", "2026-10-01", 1)
	other := f.w.Member(f.w.OrgB, nil, "owner")
	other.Do("POST", "/api/meters/"+power+"/readings", &f.w.B1, `{"value":"2"}`).Want(t, 404)
	other.Do("GET", "/api/meter-reads", &f.w.B1, "").Want(t, 200, `"rooms":[]`)
	other.Do("GET", "/api/tariffs", &f.w.B1, "").Want(t, 200, `"tariffs":[]`)
	testkit.Must(t, db.WithOrg(testkit.Ctx, f.w.Pool, f.w.OrgB, func(tx pgx.Tx) error {
		var n int
		err := tx.QueryRow(testkit.Ctx, `select (select count(*) from meter) + (select count(*) from meter_reading) + (select count(*) from tariff)`).Scan(&n)
		if n != 0 {
			t.Errorf("org B sees %d rows", n)
		}
		return err
	}))
}
