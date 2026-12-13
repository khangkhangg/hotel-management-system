package folio_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/forecast"
	"hotelpms/api/internal/group"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/reports"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

// A rent of 1,400.00 per 30 nights.
func newLongHotel(t *testing.T) *hotel {
	w := testkit.New(t, rooms.Mount, booking.Mount, folio.Mount, longstay.Mount, reports.Mount, group.Mount, forecast.Mount)
	h := &hotel{w: w, prop: w.A1}
	h.owner = w.Member(w.OrgA, nil, "owner")
	h.mgr = w.Member(w.OrgA, &w.A1, "manager")
	h.desk = w.Member(w.OrgA, &w.A1, "front_desk")
	h.rt = idOf(t, h.mgr.Do("POST", "/api/room-types", &h.prop, `{"name":"Studio","baseGuests":2,"maxGuests":3}`).Want(t, 201))
	h.mgr.Do("POST", "/api/rooms", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"number":"101","floor":1}`, h.rt)).Want(t, 201)
	var plan struct{ RatePlanID string }
	body := h.mgr.Do("PUT", "/api/long-stay-plans/new", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"name":"Monthly","model":"all_in","monthlyRent":140000,"deposit":0,"depositMonths":1,"cleaningFee":0,"cleanEveryDays":7,"cleanVisitPrice":0,"dueDays":0,"includes":""}`, h.rt)).Want(t, 201).Body
	must(t, json.Unmarshal([]byte(body), &plan))
	h.rp = plan.RatePlanID
	return h
}

func (h *hotel) stay(from, to string) string {
	h.w.T.Helper()
	return idOf(h.w.T, h.desk.Do("POST", "/api/reservations", &h.prop, fmt.Sprintf(
		`{"guest":{"name":"Ana Reyes"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":%q,"to":%q,"adults":1,"children":0}]}`, h.rt, h.rp, from, to)).Want(h.w.T, 201))
}

func (h *hotel) reschedule(res, from, to string) {
	h.w.T.Helper()
	h.desk.Do("POST", "/api/reservations/"+res+"/reschedule", &h.prop, fmt.Sprintf(`{"from":%q,"to":%q}`, from, to)).Want(h.w.T, 200)
}

func (h *hotel) sql(q string, args ...any) {
	h.w.T.Helper()
	must(h.w.T, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, q, args...)
		return err
	}))
}

type longView struct {
	Total int64
	Lines []struct {
		Kind, Description, PeriodID string
		Amount, TaxIncluded         int64
	}
	LongStay *struct {
		AgreementNeeded bool
		AgreementOn     *string
		Periods         []struct {
			ID, From, To, DueOn, Status string
			Seq                         int
			Total                       int64
			Rent                        int64
		}
	}
}

func (h *hotel) long(res string) (v longView) {
	h.w.T.Helper()
	must(h.w.T, json.Unmarshal([]byte(h.desk.Do("GET", "/api/reservations/"+res+"/folio", &h.prop, "").Want(h.w.T, 200).Body), &v))
	return v
}

// lines is each line as "kind amount description".
func (v longView) lines() (out []string) {
	for _, l := range v.Lines {
		out = append(out, fmt.Sprintf("%s %d %s", l.Kind, l.Amount, l.Description))
	}
	return out
}

func (v longView) periods() (out []string) {
	for _, p := range v.LongStay.Periods {
		out = append(out, fmt.Sprintf("%d %s %s due %s %s %d", p.Seq, p.From, p.To, p.DueOn, p.Status, p.Total))
	}
	return out
}

func equal(t *testing.T, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// 75 nights from 1 December are two full periods and one of 15 nights.
const from, to = "2026-12-01", "2027-02-14"

var months = []string{
	"1 2026-12-01 2026-12-30 due 2026-12-01 upcoming 140000",
	"2 2026-12-31 2027-01-29 due 2026-12-31 upcoming 140000",
	"3 2027-01-30 2027-02-13 due 2027-01-30 upcoming 70000",
}

func TestALongStayHasOneRoomLinePerPeriod(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay(from, to)
	// The periods exist from the booking, before anyone opens the folio.
	var built int
	must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from billing_period where reservation_id = $1`, res).Scan(&built)
	}))
	if built != 3 {
		t.Fatalf("periods after booking: %d", built)
	}
	v := h.long(res)
	equal(t, v.lines(), []string{
		"room 140000 Studio, 2026-12-01 to 2026-12-30",
		"room 140000 Studio, 2026-12-31 to 2027-01-29",
		"room 70000 Studio, 2027-01-30 to 2027-02-13",
	})
	equal(t, v.periods(), months)
	again := h.long(res)
	for i, p := range v.LongStay.Periods {
		if v.Lines[i].PeriodID != p.ID || again.LongStay.Periods[i].ID != p.ID {
			t.Fatalf("period ids are not stable: %+v %+v", v, again)
		}
	}
	// Another organization sees no period.
	must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgB, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from billing_period`).Scan(&built)
	}))
	if built != 0 {
		t.Fatalf("org B sees %d periods", built)
	}
	// A nightly stay has none.
	if v := newHotelWithStay(t); v.LongStay != nil {
		t.Fatalf("nightly: %+v", v.LongStay)
	}
}

func newHotelWithStay(t *testing.T) longView {
	h := newHotel(t)
	return h.long(h.reservation())
}

func TestAVATPeriodEdgeSplitsALineAndTheSumStays(t *testing.T) {
	h := newLongHotel(t)
	h.sql(`insert into vat_period (id, organization_id, property_id, from_date, to_date, percent) values (gen_random_uuid(), $1, $2, '2026-12-21', '2027-01-04', 10)`, h.w.OrgA, h.prop)
	v := h.long(h.stay(from, to))
	// 140000 over 30 nights is 4667 a night and 4657 on the last one.
	equal(t, v.lines(), []string{
		"room 93340 Studio, 2026-12-01 to 2026-12-20",
		"room 46660 Studio, 2026-12-21 to 2026-12-30",
		"room 23335 Studio, 2026-12-31 to 2027-01-04",
		"room 116665 Studio, 2027-01-05 to 2027-01-29",
		"room 70000 Studio, 2027-01-30 to 2027-02-13",
	})
	equal(t, v.periods(), months)
	if v.Total != 350000 {
		t.Fatal(v.Total)
	}
}

func (h *hotel) texas() {
	h.sql(`insert into hotel_rules (property_id, organization_id, country, vat_percent) values ($1, $2, 'US', 0)`, h.prop, h.w.OrgA)
	h.sql(`update property set region = 'Texas' where id = $1`, h.prop)
	h.owner.Do("POST", "/api/tax-rules", &h.prop, `{"name":"Hotel occupancy tax","percent":10}`).Want(h.w.T, 201)
	h.mgr.Do("PUT", "/api/long-stay/tax-rules/us-texas", &h.prop, `{"country":"US","region":"Texas","taxName":"Hotel occupancy tax","threshold":30,"unit":"nights","effect":"exempt","agreement":true,"refund":false,"active":true}`).Want(h.w.T, 204)
}

func TestATaxStopsAfterTheNightsOfItsRule(t *testing.T) {
	h := newLongHotel(t)
	h.texas()
	res := h.stay(from, to)
	v := h.long(res)
	equal(t, v.lines(), []string{
		"room 140000 Studio, 2026-12-01 to 2026-12-30",
		"room 140000 Studio, 2026-12-31 to 2027-01-29",
		"room 70000 Studio, 2027-01-30 to 2027-02-13",
		"tax 14000 Hotel occupancy tax 10%",
	})
	if v.Total != 364000 || !v.LongStay.AgreementNeeded || v.LongStay.AgreementOn != nil {
		t.Fatalf("%+v", v)
	}
	// A written agreement waives the tax from the day it is filed.
	url := "/api/reservations/" + res + "/written-agreement"
	h.desk.Do("PUT", url, &h.prop, `{"on":"2026-12-11"}`).Want(t, 204)
	v = h.long(res)
	// 10 nights stay taxable: 46670, so 4667 of tax.
	equal(t, v.lines(), []string{
		"room 46670 Studio, 2026-12-01 to 2026-12-10",
		"room 93330 Studio, 2026-12-11 to 2026-12-30",
		"room 140000 Studio, 2026-12-31 to 2027-01-29",
		"room 70000 Studio, 2027-01-30 to 2027-02-13",
		"tax 4667 Hotel occupancy tax 10%",
	})
	if on := v.LongStay.AgreementOn; on == nil || *on != "2026-12-11" {
		t.Fatalf("agreement: %v", on)
	}
	h.desk.Do("PUT", url, &h.prop, `{"on":null}`).Want(t, 204)
	if v = h.long(res); v.Total != 364000 {
		t.Fatal(v.Total)
	}
	// A stay no longer than the threshold pays the tax on every night.
	if v = h.long(h.stay("2027-03-01", "2027-03-31")); v.Total != 154000 {
		t.Fatalf("30 nights: %+v", v)
	}

	h.desk.Do("PUT", url, &h.prop, `{"on":"soon"}`).Want(t, 400)
	for _, role := range []string{"housekeeping", "revenue"} {
		h.w.Member(h.w.OrgA, &h.w.A1, role).Do("PUT", url, &h.prop, `{"on":null}`).Want(t, 403)
	}
	h.w.Member(h.w.OrgB, &h.w.B1, "front_desk").Do("PUT", url, &h.w.B1, `{"on":null}`).Want(t, 404)
	nightly := newHotel(t)
	nightly.desk.Do("PUT", "/api/reservations/"+nightly.reservation()+"/written-agreement", &nightly.prop, `{"on":null}`).Want(t, 404)
}

func TestRescheduleRebuildsOnlyUnissuedPeriods(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay(from, to)
	first := h.long(res).LongStay.Periods
	// The desk issued months 1 and 2.
	h.sql(`update billing_period set status = 'open' where reservation_id = $1 and seq < 3`, res)
	kept := []string{
		"1 2026-12-01 2026-12-30 due 2026-12-01 open 140000",
		"2 2026-12-31 2027-01-29 due 2026-12-31 open 140000",
	}

	h.reschedule(res, from, "2027-01-15") // 45 nights, inside month 2
	v := h.long(res)
	equal(t, v.periods(), kept)
	equal(t, v.lines(), []string{
		"room 140000 Studio, 2026-12-01 to 2026-12-30",
		"room 140000 Studio, 2026-12-31 to 2027-01-29",
		"adjustment -70000 Correction, 2026-12-31 to 2027-01-29",
	})
	if v.Total != 210000 {
		t.Fatal(v.Total)
	}

	h.reschedule(res, from, to)
	v = h.long(res)
	equal(t, v.periods(), append(kept, months[2]))
	if v.Total != 350000 || len(v.Lines) != 3 || v.LongStay.Periods[2].ID != first[2].ID {
		t.Fatalf("%+v", v)
	}

	// A tax added later never rewrites an issued month.
	h.owner.Do("POST", "/api/tax-rules", &h.prop, `{"name":"City","percent":10}`).Want(t, 201)
	v = h.long(res)
	equal(t, v.lines(), []string{
		"room 140000 Studio, 2026-12-01 to 2026-12-30",
		"room 140000 Studio, 2026-12-31 to 2027-01-29",
		"room 70000 Studio, 2027-01-30 to 2027-02-13",
		"tax 7000 City 10%",
		"tax 14000 Tax correction, 2026-12-01 to 2026-12-30",
		"tax 14000 Tax correction, 2026-12-31 to 2027-01-29",
	})
}

func TestCancellingVoidsThePeriods(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay(from, to)
	h.desk.Do("POST", "/api/reservations/"+res+"/cancel", &h.prop, `{}`).Want(t, 204)
	if v := h.long(res); len(v.LongStay.Periods) != 0 || v.Total != 0 {
		t.Fatalf("%+v", v)
	}
}

func TestAnEarlyCheckOutShortensTheMonths(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-11-23", "2027-01-22")
	var room struct{ ID []struct{ ID string } }
	must(t, json.Unmarshal([]byte(`{"ID":`+h.desk.Do("GET", "/api/rooms", &h.prop, "").Want(t, 200).Body+`}`), &room))
	h.desk.Do("POST", "/api/reservations/"+res+"/assign", &h.prop, fmt.Sprintf(`{"roomId":%q}`, room.ID[0].ID)).Want(t, 204)
	h.desk.Do("POST", "/api/reservations/"+res+"/check-in", &h.prop, `{}`).Want(t, 204)
	h.long(res)
	h.w.Advance(5 * 24 * time.Hour)
	h.mgr = h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	h.mgr.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, `{"confirm":true,"reason":"Agreed with the guest"}`).Want(t, 204)
	equal(t, h.long(res).lines(), []string{"room 23335 Studio, 2026-11-23 to 2026-11-27"})
}

// A month not sent yet read "Paid" with nothing paid for it, because what it owed was never worked out.
func TestAMonthNotSentYetOwesUntilMoneyCoversIt(t *testing.T) {
	f := newLongHotel(t)
	res := f.stay("2026-12-01", "2027-03-01")
	var v struct {
		FolioID  string
		LongStay struct {
			Periods []struct{ Total, Owed int64 }
		}
	}
	read := func() {
		must(t, json.Unmarshal([]byte(f.desk.Do("GET", "/api/reservations/"+res+"/folio", &f.prop, "").Want(t, 200).Body), &v))
	}
	read()
	months := v.LongStay.Periods
	first, second := months[0].Total, months[1].Total
	if months[1].Owed != first+second {
		t.Fatalf("unpaid second month owes %d, want %d", months[1].Owed, first+second)
	}
	f.desk.Do("POST", "/api/folios/"+v.FolioID+"/payments", &f.prop, fmt.Sprintf(`{"method":"cash","amount":%d}`, first+1)).Want(t, 201)
	read()
	if got := v.LongStay.Periods; got[0].Owed > 0 || got[1].Owed != second-1 {
		t.Fatalf("after paying the first month, owed %d and %d, want at most 0 and %d", got[0].Owed, got[1].Owed, second-1)
	}
}
