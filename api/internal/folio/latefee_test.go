package folio_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/testkit"
)

// on moves the hotel to a day, signs everyone in again and runs the sweeper twice, as a restart would.
func (h *hotel) on(day string) {
	h.w.T.Helper()
	to, err := time.Parse(time.DateOnly, day)
	must(h.w.T, err)
	h.w.Advance(to.Add(3 * time.Hour).Sub(h.w.Now))
	h.owner = h.w.Member(h.w.OrgA, nil, "owner")
	h.mgr = h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	h.desk = h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	for range 2 {
		must(h.w.T, longstay.Sweep(testkit.Ctx, h.w.Pool, h.w.Now))
	}
}

func (h *hotel) secondRoom() {
	h.w.T.Helper()
	h.mgr.Do("POST", "/api/rooms", &h.prop, fmt.Sprintf(`{"roomTypeId":%q,"number":"102","floor":1}`, h.rt)).Want(h.w.T, 201)
}

func (h *hotel) rules(body string) {
	h.w.T.Helper()
	h.owner.Do("PUT", "/api/long-stay/rules", &h.prop, body).Want(h.w.T, 204)
}

// send sends the bill of the month with that number and returns its id.
func (h *hotel) send(res string, month int) string {
	h.w.T.Helper()
	id := h.long(res).LongStay.Periods[month].ID
	h.desk.Do("POST", "/api/billing-periods/"+id+"/statement", &h.prop, `{}`).Want(h.w.T, 204)
	return id
}

func (h *hotel) sorted(res string) []string {
	out := h.long(res).lines()
	slices.Sort(out)
	return out
}

func (h *hotel) count(q, res string) (n int) {
	h.w.T.Helper()
	must(h.w.T, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error { return tx.QueryRow(testkit.Ctx, q, res).Scan(&n) }))
	return n
}

const lateFees = `select count(*) from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = $1 and l.description = 'Late fee'`

func TestALateFeeIsOneLineOnTheBillAfterTheGraceDays(t *testing.T) {
	h := newLongHotel(t)
	h.rules(`{"lateFeeFlat":2500,"lateFeePercent":10,"graceDays":5}`)
	res := h.stay("2026-11-23", "2027-01-22")
	h.send(res, 0) // due 23 Nov
	pay(t, h, h.deposit(res).FolioID, 40000)

	h.on("2026-11-27")
	if n := h.count(lateFees, res); n != 0 {
		t.Fatalf("a fee inside the grace days: %d", n)
	}
	h.on("2026-11-28")
	h.on("2026-11-29")
	if n := h.count(lateFees, res); n != 1 {
		t.Fatalf("fees: %d", n)
	}
	// 2500 flat plus 10 percent of the 100000 unpaid, as part of the month's bill.
	if m := h.long(res).LongStay.Periods[0]; m.Total != 152500 {
		t.Fatalf("month 1: %+v", m)
	}
	h.desk.Do("GET", "/api/statements", &h.prop, "").Want(t, 200, `"lateFee":12500`, `"owed":112500`)
}

func TestNoLateFeeForAPaidBillOrOneJustSent(t *testing.T) {
	h := newLongHotel(t)
	h.rules(`{"lateFeeFlat":2500,"graceDays":5}`)
	paid := h.stay("2026-11-23", "2026-12-23")
	h.send(paid, 0)
	pay(t, h, h.deposit(paid).FolioID, 140000)
	h.secondRoom()
	late := h.stay("2026-11-23", "2026-12-23")

	h.on("2026-11-30")
	h.send(late, 0) // sent after it was due, so the grace days count from today
	h.on("2026-12-04")
	if a, b := h.count(lateFees, paid), h.count(lateFees, late); a != 0 || b != 0 {
		t.Fatalf("fees: %d paid, %d just sent", a, b)
	}
	h.on("2026-12-05")
	if n := h.count(lateFees, late); n != 1 {
		t.Fatalf("fees: %d", n)
	}
}

func (h *hotel) lateStay() (res, month string) {
	h.w.T.Helper()
	h.rules(`{"lateFeeFlat":2500,"graceDays":5}`)
	res = h.stay("2026-11-23", "2026-12-23")
	month = h.send(res, 0)
	h.on("2026-11-28")
	return res, month
}

func (h *hotel) waiting() []string {
	h.w.T.Helper()
	var v struct{ Rows []struct{ ID string } }
	must(h.w.T, json.Unmarshal([]byte(h.owner.Do("GET", "/api/late-fee-waivers", &h.prop, "").Want(h.w.T, 200).Body), &v))
	var out []string
	for _, r := range v.Rows {
		out = append(out, r.ID)
	}
	return out
}

func TestAManagerAsksAndTheOwnerWaivesALateFee(t *testing.T) {
	h := newLongHotel(t)
	res, month := h.lateStay()
	url := "/api/billing-periods/" + month + "/late-fee/waiver"

	h.mgr.Do("POST", url, &h.prop, `{"reason":" "}`).Want(t, 400)
	h.mgr.Do("POST", url, &h.prop, `{"reason":"Bank was closed"}`).Want(t, 201, `"status":"pending"`)
	h.desk.Do("POST", url, &h.prop, `{"reason":"Again"}`).Want(t, 409, "already_asked")
	h.desk.Do("GET", "/api/statements", &h.prop, "").Want(t, 200, `"waiver":"pending"`, `"canWaive":false`)
	h.owner.Do("GET", "/api/late-fee-waivers", &h.prop, "").Want(t, 200, `"amount":2500`, `"reason":"Bank was closed"`, `"canDecide":true`)

	id := h.waiting()[0]
	h.mgr.Do("POST", "/api/late-fee-waivers/"+id+"/approve", &h.prop, `{}`).Want(t, 403)
	other := h.w.Member(h.w.OrgB, nil, "owner")
	other.Do("POST", "/api/late-fee-waivers/"+id+"/approve", &h.w.B1, `{}`).Want(t, 404)
	other.Do("POST", url, &h.w.B1, `{"reason":"x"}`).Want(t, 404)
	h.owner.Do("POST", "/api/late-fee-waivers/"+id+"/approve", &h.prop, `{}`).Want(t, 204)
	h.owner.Do("POST", "/api/late-fee-waivers/"+id+"/reject", &h.prop, `{}`).Want(t, 409, "already_decided")

	// The fee line stays and a second line takes it off, so the sweeper never posts it again.
	h.on("2026-11-29")
	if v := h.long(res); v.Total != 140000 || v.LongStay.Periods[0].Total != 140000 || h.count(lateFees, res) != 1 {
		t.Fatalf("after the waiver: %+v", v)
	}
	h.mgr.Do("POST", url, &h.prop, `{"reason":"Again"}`).Want(t, 409, "no_late_fee")
}

func TestTheOneWhoAskedSeesTheRequestOnTheStayAndCanWithdrawIt(t *testing.T) {
	h := newLongHotel(t)
	res, month := h.lateStay()
	url := "/api/billing-periods/" + month + "/late-fee/waiver"
	stay := "/api/reservations/" + res + "/folio"
	h.desk.Do("GET", stay, &h.prop, "").Want(t, 200, `"lateFee":2500`, `"canWaive":false`)
	h.desk.Do("POST", url, &h.prop, `{"reason":"Bank was closed"}`).Want(t, 201, `"status":"pending"`)
	id := h.waiting()[0]
	h.desk.Do("GET", stay, &h.prop, "").Want(t, 200, `"waiverId":"`+id+`"`, `"waiverMine":true`)
	h.mgr.Do("GET", stay, &h.prop, "").Want(t, 200, `"waiverMine":false`)
	h.owner.Do("GET", stay, &h.prop, "").Want(t, 200, `"canWaive":true`)

	withdraw := "/api/late-fee-waivers/" + id + "/withdraw"
	h.mgr.Do("POST", withdraw, &h.prop, `{}`).Want(t, 409, "not_yours")
	h.w.Member(h.w.OrgB, nil, "owner").Do("POST", withdraw, &h.w.B1, `{}`).Want(t, 404)
	h.desk.Do("POST", withdraw, &h.prop, `{}`).Want(t, 204)
	h.desk.Do("POST", withdraw, &h.prop, `{}`).Want(t, 409, "already_decided")
	h.owner.Do("POST", "/api/late-fee-waivers/"+id+"/approve", &h.prop, `{}`).Want(t, 409, "already_decided")
	if n := len(h.waiting()); n != 0 {
		t.Fatalf("waiting after the withdrawal: %d", n)
	}
	h.desk.Do("GET", "/api/statements", &h.prop, "").Want(t, 200, `"waiver":""`)
	h.desk.Do("POST", url, &h.prop, `{"reason":"Asked again"}`).Want(t, 201, `"status":"pending"`)
}

func TestTheOwnerWaivesAtOnceAndCanKeepAFeeAskedAbout(t *testing.T) {
	h := newLongHotel(t)
	res, month := h.lateStay()
	url := "/api/billing-periods/" + month + "/late-fee/waiver"

	h.desk.Do("POST", url, &h.prop, `{"reason":"Please"}`).Want(t, 201, `"status":"pending"`)
	h.owner.Do("POST", "/api/late-fee-waivers/"+h.waiting()[0]+"/reject", &h.prop, `{}`).Want(t, 204)
	if v := h.long(res); v.Total != 142500 || len(h.waiting()) != 0 {
		t.Fatalf("after keeping the fee: %d", v.Total)
	}
	h.owner.Do("POST", url, &h.prop, `{"reason":"Our mistake"}`).Want(t, 201, `"status":"approved"`)
	if v := h.long(res); v.Total != 140000 {
		t.Fatalf("after the owner waived: %d", v.Total)
	}
}

func TestUnpaidBillsGetOneReminderBeforeAndOneAfter(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-12-01", "2026-12-31")
	month := h.send(res, 0)
	const messages = `select count(*) from guest_message where reservation_id = $1`

	for day, want := range []int{0, 1, 1, 1, 2, 2} { // 28 Nov to 3 Dec, due 1 Dec
		h.on(time.Date(2026, 11, 28+day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly))
		if n := h.count(messages, res); n != want {
			t.Fatalf("day %d: %d messages, want %d (%s)", day, n, want, month)
		}
	}
	h.secondRoom()
	paid := h.stay("2026-12-10", "2027-01-09")
	h.send(paid, 0)
	pay(t, h, h.deposit(paid).FolioID, 140000)
	h.on("2026-12-09")
	h.on("2026-12-11")
	if n := h.count(messages, paid); n != 0 {
		t.Fatalf("a paid bill was reminded: %d", n)
	}
}

func (h *hotel) cancel(res string) {
	h.w.T.Helper()
	h.desk.Do("POST", "/api/reservations/"+res+"/cancel", &h.prop, `{}`).Want(h.w.T, 204)
}

func TestACancelKeepsSentBillsAndCorrectsThemOnALaterLine(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-12-01", "2027-01-30")
	h.desk.Do("POST", "/api/reservations/"+res+"/recurring-charges", &h.prop, `{"description":"Parking","quantity":1,"price":3000}`).Want(t, 201)
	h.send(res, 0)

	h.cancel(res) // 8 days before arrival, so it is free
	equal(t, h.sorted(res), []string{
		"adjustment -140000 Correction, 2026-12-01 to 2026-12-30",
		"extra -3000 Correction, monthly extras",
		"extra 3000 Parking",
		"room 140000 Studio, 2026-12-01 to 2026-12-30",
	})
	if v := h.long(res); v.Total != 0 || len(v.LongStay.Periods) != 1 || v.LongStay.Periods[0].Status != "open" {
		t.Fatalf("after the cancel: %d %v", v.Total, v.periods())
	}
	h.desk.Do("GET", "/api/statements", &h.prop, "").Want(t, 200, `"rows":[]`)
}

func TestALateCancelOfALongStayCostsWhatTheRulesSay(t *testing.T) {
	for rule, fee := range map[string]int64{"first_month": 140000, "whole_stay": 280000, "nothing": 0} {
		t.Run(rule, func(t *testing.T) {
			h := newLongHotel(t)
			h.rules(`{"lateCancelCost":"` + rule + `"}`)
			res := h.stay("2026-11-27", "2027-01-26") // inside the 7 free days
			h.desk.Do("GET", "/api/reservations/"+res+"/cancel-preview", &h.prop, "").Want(t, 200, fmt.Sprintf(`"fee":%d`, fee))
			h.cancel(res)
			if v := h.long(res); v.Total != fee {
				t.Fatalf("fee %d, want %d: %v", v.Total, fee, v.lines())
			}
		})
	}
}

func TestStatementsShowWhatACancelledStayStillOwes(t *testing.T) {
	for name, sent := range map[string]bool{"sent": true, "unsent": false} {
		t.Run(name, func(t *testing.T) {
			h := newLongHotel(t)
			res := h.stay("2026-11-27", "2027-01-26") // inside the 7 free days
			if sent {
				h.send(res, 0)
			}
			h.cancel(res)
			var v struct {
				Rows []struct {
					FolioID, Guest, Status string
					Owed                   int64
					Cancelled              bool
				}
			}
			list := func() {
				must(t, json.Unmarshal([]byte(h.desk.Do("GET", "/api/statements", &h.prop, "").Want(t, 200).Body), &v))
			}
			list()
			if len(v.Rows) != 1 || !v.Rows[0].Cancelled || v.Rows[0].Owed != 140000 || v.Rows[0].Status != "open" || v.Rows[0].Guest != "Ana Reyes" {
				t.Fatalf("rows: %+v", v.Rows)
			}
			pay(t, h, v.Rows[0].FolioID, 140000)
			list()
			for _, r := range v.Rows {
				if r.Cancelled || r.Owed != 0 {
					t.Fatalf("after paying: %+v", v.Rows)
				}
			}
		})
	}
}

func TestCreditLeftByAShorterBillGoesBackThroughTheDeposit(t *testing.T) {
	h := newLongHotel(t)
	res := h.stay("2026-12-01", "2026-12-31")
	h.send(res, 0)
	h.takeDeposit(res, "cash", 100000)
	url := "/api/reservations/" + res + "/deposit"
	h.desk.Do("POST", url+"/apply", &h.prop, money(100000, "December rent")).Want(t, 201)
	h.desk.Do("POST", url+"/refund", &h.prop, money(1, "Too soon")).Want(t, 409, "deposit_too_large")

	h.cancel(res)
	if v := h.deposit(res); v.Balance != -100000 || v.LongStay.Deposit.Held != 0 || v.LongStay.Deposit.Back != 100000 {
		t.Fatalf("after the cancel: %d %+v", v.Balance, v.LongStay.Deposit)
	}
	h.desk.Do("POST", url+"/refund", &h.prop, money(100001, "Cancelled")).Want(t, 409, "deposit_too_large")
	// Above the desk limit it waits, like any other refund.
	h.desk.Do("POST", url+"/refund", &h.prop, money(100000, "Cancelled")).Want(t, 201, `"status":"pending"`)
	if v := h.deposit(res); v.Balance != 0 || v.LongStay.Deposit.Held != 100000 || v.LongStay.Deposit.Waiting != 100000 || v.LongStay.Deposit.Back != 0 || v.LongStay.Deposit.Applied != 0 {
		t.Fatalf("while it waits: %d %+v", v.Balance, v.LongStay.Deposit)
	}
	var waiting struct{ PendingRefunds []struct{ ID string } }
	must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/payments?from="+today(h)+"&to=2026-11-24", &h.prop, "").Want(t, 200).Body), &waiting))
	h.mgr.Do("POST", "/api/refunds/"+waiting.PendingRefunds[0].ID+"/approve", &h.prop, `{}`).Want(t, 204)
	if d := h.day(); d.Total != 0 || d.DepositsReturned != 100000 || d.ExpectedCash != 0 || h.held(res) != 0 {
		t.Fatalf("end of day: %+v", d)
	}
	h.mgr.Do("GET", "/api/payments?from="+today(h)+"&to=2026-11-24", &h.prop, "").Want(t, 200, `"totals":{}`)
}
