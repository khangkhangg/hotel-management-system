package folio_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/housekeeping"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/staff"
	"hotelpms/api/internal/testkit"
)

type statements struct {
	Rows []struct {
		ID, ReservationID, Guest, Room, Status, Reference, DueOn string
		Seq, DaysLate                                            int
		Total, Owed                                              int64
		MetersMissing                                            bool
		Lines                                                    []struct {
			Description string
			Amount      int64
		}
	}
	Billed struct {
		Amount int64
		Count  int
	}
	Late     int64
	Deposits *int64
}

type flatStay struct {
	*hotel
	keeper       *testkit.Person
	res          string
	power, water string
}

// newItemized books 60 nights from the hotel's today, 23 Nov, in room 101 on an itemized plan, and reads the move-in meters.
func newItemized(t *testing.T) *flatStay {
	w := testkit.New(t, rooms.Mount, booking.Mount, folio.Mount, longstay.Mount, housekeeping.Mount, staff.Mount)
	h := &hotel{w: w, prop: w.A1}
	h.owner = w.Member(w.OrgA, nil, "owner")
	h.mgr = w.Member(w.OrgA, &w.A1, "manager")
	h.desk = w.Member(w.OrgA, &w.A1, "front_desk")
	f := &flatStay{hotel: h, keeper: w.Member(w.OrgA, &w.A1, "housekeeping")}
	h.rt = idOf(t, h.mgr.Do("POST", "/api/room-types", &h.prop, `{"name":"Studio","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	room := idOf(t, h.mgr.Do("POST", "/api/rooms", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"number":"101","floor":1}`, h.rt)).Want(t, 201))
	var plan struct{ RatePlanID string }
	body := h.mgr.Do("PUT", "/api/long-stay-plans/new", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Itemized","model":"mini_apartment","monthlyRent":140000,"deposit":50000,"depositMonths":0,"cleaningFee":0,"cleanEveryDays":0,"cleanVisitPrice":0,"dueDays":0,"includes":""}`, h.rt)).Want(t, 201).Body
	must(t, json.Unmarshal([]byte(body), &plan))
	h.rp = plan.RatePlanID
	f.res = h.stay("2026-11-23", "2027-01-22")
	h.desk.Do("POST", "/api/reservations/"+f.res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
	h.desk.Do("POST", "/api/reservations/"+f.res+"/meters/ask", &h.prop, "").Want(t, 204)
	var reads struct {
		Rooms []struct{ Meters []struct{ ID string } }
	}
	must(t, json.Unmarshal([]byte(f.keeper.Do("GET", "/api/meter-reads", &h.prop, "").Want(t, 200).Body), &reads))
	f.power, f.water = reads.Rooms[0].Meters[0].ID, reads.Rooms[0].Meters[1].ID
	f.read(f.power, "3996")
	f.read(f.water, "109.4")
	for _, tariff := range []string{`"electricity","from":"2026-10-01","priceMilli":15000`, `"water","from":"2026-10-01","priceMilli":120000`} {
		h.owner.Do("PUT", "/api/tariffs", &h.prop, `{"kind":`+tariff+`}`).Want(t, 204)
	}
	return f
}

func (f *flatStay) read(meter, value string) {
	f.w.T.Helper()
	f.keeper.Do("POST", "/api/meters/"+meter+"/readings", &f.prop, `{"value":"`+value+`"}`).Want(f.w.T, 204)
}

// on moves the hotel to a day and runs the sweeper twice, as a restart would.
func (f *flatStay) on(day string) {
	f.w.T.Helper()
	to, err := time.Parse(time.DateOnly, day)
	must(f.w.T, err)
	f.w.Advance(to.Add(12 * time.Hour).Sub(f.w.Now))
	for range 2 {
		must(f.w.T, longstay.Sweep(testkit.Ctx, f.w.Pool, f.w.Now))
	}
}

func (f *flatStay) bills(p *testkit.Person) (v statements) {
	f.w.T.Helper()
	must(f.w.T, json.Unmarshal([]byte(p.Do("GET", "/api/statements", &f.prop, "").Want(f.w.T, 200).Body), &v))
	return v
}

// bill is "status total missing: line, line" for the month with that number, or "" when it is not built.
func (f *flatStay) bill(seq int) (id, text string) {
	for _, b := range f.bills(f.desk).Rows {
		if b.Seq == seq && b.ReservationID == f.res {
			var lines []string
			for _, l := range b.Lines {
				lines = append(lines, fmt.Sprintf("%d %s", l.Amount, l.Description))
			}
			return b.ID, fmt.Sprintf("%s %d %v: %s", b.Status, b.Total, b.MetersMissing, strings.Join(lines, "; "))
		}
	}
	return "", ""
}

func (f *flatStay) issue(p *testkit.Person, id, body string) testkit.Reply {
	return p.Do("POST", "/api/billing-periods/"+id+"/statement", &f.prop, body)
}

func (f *flatStay) query(dst any, q string) {
	f.w.T.Helper()
	must(f.w.T, db.WithOrg(testkit.Ctx, f.w.Pool, f.w.OrgA, func(tx pgx.Tx) error { return tx.QueryRow(testkit.Ctx, q).Scan(dst) }))
}

func (f *flatStay) count(q string) (n int) {
	f.w.T.Helper()
	f.query(&n, q)
	return n
}

const (
	rent1 = "140000 Studio, 2026-11-23 to 2026-12-22"
	rent2 = "140000 Studio, 2026-12-23 to 2027-01-21"
	power = "3210 Electricity, 214 kWh, read 2026-12-20"
	water = "1080 Water, 9 m3, read 2026-12-20"
)

func wantText(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestTheSweeperDraftsEachBillOnce(t *testing.T) {
	f := newItemized(t)
	f.on("2026-11-23")
	first := f.bills(f.desk).Rows
	f.on("2026-11-23")
	again := f.bills(f.desk).Rows
	if len(first) != 1 || len(again) != 1 || first[0].Reference != again[0].Reference || !regexp.MustCompile(`^LS-[A-Z2-7]{6}$`).MatchString(first[0].Reference) {
		t.Fatalf("%+v %+v", first, again)
	}
	_, got := f.bill(1)
	wantText(t, got, "draft 140000 false: "+rent1)
	// Month 2 is due 23 Dec and the pack builds bills 7 days before.
	f.on("2026-12-15")
	if _, got := f.bill(2); got != "" {
		t.Fatalf("built early: %s", got)
	}
	f.on("2026-12-16")
	_, got = f.bill(2)
	wantText(t, got, "draft 140000 true: "+rent2)
}

func TestMetersOfAMonthAreOnTheNextBill(t *testing.T) {
	f := newItemized(t)
	f.on("2026-12-19")
	const open = `select count(*) from housekeeping_task where kind = 'meter_read' and status <> 'done'`
	if n := f.count(open); n != 0 {
		t.Fatalf("asked early: %d", n)
	}
	f.on("2026-12-20") // 2 days before 22 Dec, the last night of month 1
	if n := f.count(open); n != 1 {
		t.Fatalf("reading tasks: %d", n)
	}
	id, _ := f.bill(2)
	f.issue(f.desk, id, `{}`).Want(t, 409, "reading_missing")
	f.read(f.power, "4210")
	f.read(f.water, "118.4")
	// The draft takes a reading at once, without waiting for the sweeper.
	if _, got := f.bill(2); !strings.HasSuffix(got, power+"; "+water) {
		t.Fatalf("draft after the reading: %s", got)
	}
	f.on("2026-12-20")
	if n := f.count(`select count(*) from housekeeping_task where kind = 'meter_read'`); n != 2 { // move in, month end
		t.Fatalf("reading tasks after the reading: %d", n)
	}
	_, got := f.bill(2)
	wantText(t, got, "draft 144290 false: "+rent2+"; "+power+"; "+water)

	f.issue(f.keeper, id, `{}`).Want(t, 403)
	f.issue(f.desk, id, `{}`).Want(t, 204)
	f.issue(f.desk, id, `{}`).Want(t, 204)
	_, got = f.bill(2)
	wantText(t, got, "open 144290 false: "+rent2+"; "+power+"; "+water)

	// What the guest was told does not move under them.
	f.keeper.Do("POST", "/api/meters/"+f.power+"/readings", &f.prop, `{"value":"4300"}`).Want(t, 409, "billed")
	tariff := func(from string) testkit.Reply {
		return f.owner.Do("PUT", "/api/tariffs", &f.prop, `{"kind":"electricity","from":"`+from+`","priceMilli":20000}`)
	}
	tariff("2026-12-01").Want(t, 409, "billed")
	tariff("2026-12-20").Want(t, 409, "billed")
	tariff("2026-09-01").Want(t, 204) // older than the price the bill used
	tariff("2026-12-21").Want(t, 204)

	// The last month has no next bill, so its use goes on the folio when it is read.
	f.on("2027-01-19")
	f.read(f.power, "4310")
	f.read(f.water, "128.4")
	f.on("2027-01-19")
	const final = `select count(*) from folio_line where meter_reading_id is not null and billing_period_id is null`
	if n := f.count(final); n != 2 {
		t.Fatalf("final lines: %d", n)
	}
}

func TestABillWithoutAReadingNeedsAManagerAndTakesItLater(t *testing.T) {
	f := newItemized(t)
	f.on("2026-12-20")
	f.read(f.power, "4210")
	id, _ := f.bill(2)
	f.issue(f.desk, id, `{"withoutReading":true}`).Want(t, 403)
	f.issue(f.mgr, id, `{"withoutReading":true}`).Want(t, 204)
	_, got := f.bill(2)
	wantText(t, got, "open 143210 true: "+rent2+"; "+power)
	f.read(f.water, "118.4")
	f.on("2026-12-20")
	_, got = f.bill(2)
	wantText(t, got, "open 143210 true: "+rent2+"; "+power) // the sweeper leaves an issued bill alone
	f.issue(f.desk, id, `{}`).Want(t, 204)
	_, got = f.bill(2)
	wantText(t, got, "open 144290 false: "+rent2+"; "+power+"; "+water)
}

func TestAShortenedStayDropsTheMeterLinesOfTheDroppedBill(t *testing.T) {
	f := newItemized(t)
	f.desk.Do("POST", "/api/reservations/"+f.res+"/check-in", &f.prop, `{}`).Want(t, 204)
	f.on("2026-12-20")
	f.read(f.power, "4210")
	f.on("2026-12-20")
	f.reschedule(f.res, "2026-11-23", "2026-12-23")
	if n := f.count(`select count(*) from folio_line where meter_reading_id is not null and billing_period_id is not null`); n != 0 {
		t.Fatalf("lines left on a void bill: %d", n)
	}
}

func TestStatementsShowWhatIsOwedAndLate(t *testing.T) {
	f := newItemized(t)
	f.desk.Do("GET", "/api/properties", &f.prop, "").Want(t, 200, `"longStay":true`)
	f.desk.Do("POST", "/api/reservations/"+f.res+"/deposit", &f.prop, `{"method":"cash","amount":50000}`).Want(t, 201)
	f.on("2026-11-23")
	id, _ := f.bill(1)
	f.issue(f.desk, id, `{}`).Want(t, 204)
	var folioID string
	f.query(&folioID, `select id::text from folio where reservation_id = '`+f.res+`'`)
	f.desk.Do("POST", "/api/folios/"+folioID+"/payments", &f.prop, `{"method":"cash","amount":40000}`).Want(t, 201)
	v := f.bills(f.desk)
	if v.Rows[0].Status != "open" || v.Rows[0].Owed != 100000 || v.Rows[0].Guest != "Ana Reyes" || v.Rows[0].Room != "101" ||
		v.Billed.Amount != 140000 || v.Billed.Count != 1 || v.Late != 0 || v.Deposits != nil {
		t.Fatalf("%+v", v)
	}
	f.on("2026-11-30")
	v = f.bills(f.mgr)
	if v.Rows[0].Status != "late" || v.Rows[0].DaysLate != 7 || v.Late != 100000 || v.Deposits == nil || *v.Deposits != 50000 {
		t.Fatalf("%+v", v)
	}
	f.desk.Do("POST", "/api/folios/"+folioID+"/payments", &f.prop, `{"method":"cash","amount":100000}`).Want(t, 201)
	if v = f.bills(f.desk); v.Rows[0].Status != "paid" || v.Rows[0].Owed != 0 || v.Late != 0 {
		t.Fatalf("%+v", v)
	}
	f.keeper.Do("GET", "/api/statements", &f.prop, "").Want(t, 403)
	other := f.w.Member(f.w.OrgB, &f.w.B1, "front_desk")
	other.Do("GET", "/api/statements", &f.w.B1, "").Want(t, 200, `"rows":[]`)
	other.Do("POST", "/api/billing-periods/"+id+"/statement", &f.w.B1, `{}`).Want(t, 404)
}

// The statement email gives the amount, the due day, the bank reference and a link that lasts the stay.
func TestTheStatementEmailStatesWhatToPayAndHow(t *testing.T) {
	f := newItemized(t)
	f.on("2026-11-23")
	id, _ := f.bill(1)
	var n string
	f.query(&n, `with g as (update guest set email = 'ana@example.com' returning 1) select count(*)::text from g`)
	f.issue(f.desk, id, `{}`).Want(t, 204)
	sent := f.w.Mail.Sent()
	if len(sent) == 0 {
		t.Fatal("no statement email")
	}
	m := sent[len(sent)-1]
	for _, want := range []string{"Amount to pay: ", "Due: ", "Bank reference: ", "/manage?token="} {
		if !strings.Contains(m.Text, want) {
			t.Fatalf("email lacks %q: %q", want, m.Text)
		}
	}
	if !strings.HasPrefix(m.Subject, "Your bill from ") {
		t.Fatalf("subject %q", m.Subject)
	}
}
