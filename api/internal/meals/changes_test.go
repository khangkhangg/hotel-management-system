package meals_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/testkit"
)

// order puts Eggs and bread and Pho bo, 8.00 each, on the stay for each date.
func (h *orderHotel) order(t *testing.T, dates ...string) []uuid.UUID {
	t.Helper()
	return decode[struct{ Ids []uuid.UUID }](t, h.desk.Do("POST", h.url(), &h.w.A1, h.body("", dates...)).Want(t, 201)).Ids
}

func (h *orderHotel) act(t *testing.T, action, body string) {
	t.Helper()
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/"+action, &h.w.A1, body).Want(t, 204)
}

// wantBill checks the folio's extra lines, which the sales recorded for them must equal.
func (h *orderHotel) wantBill(t *testing.T, want int64) {
	t.Helper()
	if lines, sales, _, _ := h.sums(t); lines != want || sales != want {
		t.Errorf("bill %d, sales %d; want %d", lines, sales, want)
	}
}

// pastCutoff moves to Nov 24, 01:00 hotel time: breakfast on the 24th has closed, on the 25th it has not.
func (h *orderHotel) pastCutoff() { h.w.Advance(13 * time.Hour) }

func (h *orderHotel) statuses(t *testing.T) (out string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select coalesce(string_agg(to_char(date, 'DD') || ' ' || status, ', ' order by date, status), '') from meal_order`).Scan(&out)
	}))
	return
}

func TestCancelledStayDropsUnservedOrdersAndCharges(t *testing.T) {
	h := newOrderHotel(t)
	h.order(t, "2026-11-24", "2026-11-25")
	h.act(t, "cancel", `{}`)
	h.wantBill(t, 0)
	if _, _, cost, _ := h.sums(t); cost != 0 {
		t.Errorf("cost of reversed sales %d, want 0", cost)
	}
	if got, want := h.statuses(t), "24 cancelled, 24 cancelled, 25 cancelled, 25 cancelled"; got != want {
		t.Errorf("orders %q, want %q", got, want)
	}
	h.desk.Do("GET", h.url(), &h.w.A1, "").Want(t, 200, `"amount":0`)
}

func TestCancelledStayTakesTheOfferChargeOff(t *testing.T) {
	h := newMealHotel(t)
	offer := h.offer(t, "Breakfast stay", "1500", "person_night", h.breakfast, "every")
	h.stay = h.book(t, h.flexible, "2026-11-23", "2026-11-26", 2, 0, `,"offerId":"`+offer+`"`)
	h.wantBill(t, 9000)
	h.act(t, "cancel", `{}`)
	h.wantBill(t, 0)
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/undo", &h.w.A1, "").Want(t, 204)
	h.wantBill(t, 9000)
}

func TestShorteningAStayTakesItsUnusedOfferNightsOff(t *testing.T) {
	h := newMealHotel(t)
	offer := h.offer(t, "Breakfast stay", "1500", "person_night", h.breakfast, "every")
	h.stay = h.book(t, h.flexible, "2026-11-23", "2026-11-26", 2, 0, `,"offerId":"`+offer+`"`)
	to := func(day string) {
		h.desk.Do("POST", "/api/reservations/"+h.stay+"/reschedule", &h.w.A1, `{"from":"2026-11-23","to":"`+day+`"}`).Want(t, 200)
	}
	to("2026-11-25")
	h.wantBill(t, 6000)
	to("2026-11-26")
	h.wantBill(t, 9000)
}

func TestLateCancelKeepsTheSetCharge(t *testing.T) {
	h := newOrderHotel(t)
	h.owner.Do("PUT", "/api/meals/settings", &h.w.A1, `{"lateChargePercent":50}`).Want(t, 204)
	h.order(t, "2026-11-24", "2026-11-25")
	h.pastCutoff()
	h.act(t, "cancel", `{}`)
	h.wantBill(t, 800) // half of the 24th's 16.00, nothing of the 25th
}

func TestAnUndoneCancelPutsMealsAndChargesBack(t *testing.T) {
	h := newOrderHotel(t)
	h.order(t, "2026-11-24")
	h.act(t, "cancel", `{}`)
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/undo", &h.w.A1, "").Want(t, 204)
	h.wantBill(t, 1600)
	if got, want := h.statuses(t), "24 ordered, 24 ordered"; got != want {
		t.Errorf("orders %q, want %q", got, want)
	}
}

func TestMovedDatesPutOrdersInNeedsYou(t *testing.T) {
	h := newMealHotel(t)
	h.stay = h.book(t, h.flexible, "2026-11-23", "2026-11-26", 2, 0, "")
	h.order(t, "2026-11-25")
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/reschedule", &h.w.A1, `{"from":"2026-11-23","to":"2026-11-24"}`).Want(t, 200)
	h.wantBill(t, 1600) // the desk decides, so nothing is cancelled
	h.desk.Do("GET", "/api/meals/orders?from=2026-11-25", &h.w.A1, "").Want(t, 200, `"kind":"outside"`)
	h.wantCounts(t, "2026-11-25", "2026-11-25", "")
}

func TestCancelAfterTheCutoffNeedsStaff(t *testing.T) {
	h := newOrderHotel(t)
	early, late := h.order(t, "2026-11-25"), h.order(t, "2026-11-24")
	h.pastCutoff()
	cancel := func(id uuid.UUID, body string) testkit.Reply {
		return h.desk.Do("POST", "/api/meals/orders/"+id.String()+"/cancel", &h.w.A1, body)
	}
	cancel(early[0], `{}`).Want(t, 204) // before the cutoff: its share comes off
	h.wantBill(t, 2400)
	cancel(late[0], `{}`).Want(t, 400, `"late"`)
	cancel(late[0], `{"reason":"Guest asked at the desk"}`).Want(t, 204)
	h.wantBill(t, 2400) // the late charge of 100% stays
	cancel(late[0], `{"reason":"again"}`).Want(t, 409)
}

func TestReversalsStayUnderTheRefundLimit(t *testing.T) {
	h := newOrderHotel(t)
	h.owner.Do("PUT", "/api/refund-limits", &h.w.A1, `{"front_desk":1000}`).Want(t, 204)
	ids := h.order(t, "2026-11-24")
	path := func(i int) string { return "/api/meals/orders/" + ids[i].String() + "/cancel" }
	h.desk.Do("POST", path(0), &h.w.A1, `{}`).Want(t, 204)
	h.desk.Do("POST", path(1), &h.w.A1, `{}`).Want(t, 403, "over_limit") // 8.00 + 8.00 is above 10.00
	h.wantBill(t, 800)
	h.owner.Do("POST", path(1), &h.w.A1, `{}`).Want(t, 204)
	h.wantBill(t, 0)
}

func TestAManagerKeepsOrReversesANoShowCharge(t *testing.T) {
	h := newOrderHotel(t)
	ids := h.order(t, "2026-11-24")
	h.act(t, "no-show", `{}`)
	h.wantBill(t, 1600)
	manager := h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	review := func(reverse bool, reason string) testkit.Reply {
		return manager.Do("POST", h.url()+"/charge", &h.w.A1, fmt.Sprintf(`{"orderIds":[%q,%q],"reverse":%t,"reason":%q}`, ids[0], ids[1], reverse, reason))
	}
	review(false, "").Want(t, 204)
	h.wantBill(t, 1600)
	review(true, "").Want(t, 400)
	review(true, "Flight cancelled").Want(t, 204)
	h.wantBill(t, 0)
	review(true, "Flight cancelled").Want(t, 409)
}

func TestAChargeOnALiveOrderCannotBeReversedAlone(t *testing.T) {
	h := newOrderHotel(t)
	ids := h.order(t, "2026-11-24")
	h.desk.Do("POST", h.url()+"/charge", &h.w.A1, fmt.Sprintf(`{"orderIds":[%q],"reverse":true,"reason":"x"}`, ids[0])).Want(t, 409)
	h.wantBill(t, 1600)
}

func TestAnEarlyCheckOutDropsLaterMeals(t *testing.T) {
	h := newOrderHotel(t)
	h.order(t, "2026-11-24", "2026-11-25")
	room := h.one(t, `select id::text from room`)
	h.act(t, "assign", `{"roomId":"`+room+`","force":true,"reason":"test"}`)
	h.act(t, "check-in", `{}`)
	h.w.Advance(21 * time.Hour) // Nov 24, 09:00: breakfast is being served
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/check-out", &h.w.A1, `{}`).Want(t, 204)
	if got, want := h.statuses(t), "24 ordered, 24 ordered, 25 cancelled, 25 cancelled"; got != want {
		t.Errorf("orders %q, want %q", got, want)
	}
	h.wantBill(t, 1600)
}

func TestARoomMoveKeepsOrdersAndFlagsARoomOnlyPackage(t *testing.T) {
	h := newOrderHotel(t)
	deluxe := h.one(t, `select id::text from room_type`)
	suite := decode[made](t, h.owner.Do("POST", "/api/room-types", &h.w.A1, `{"name":"Suite","baseGuests":2,"maxGuests":3}`).Want(t, 201)).ID
	h.owner.Do("POST", "/api/rooms", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"901","floor":9}`, suite)).Want(t, 201)
	plan := decode[made](t, h.owner.Do("POST", "/api/rate-plans", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Suite rate"}`, suite)).Want(t, 201)).ID
	h.owner.Do("PUT", "/api/rates", &h.w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":20000}`, plan)).Want(t, 200)
	h.brekky = h.add(t, fmt.Sprintf(`{"name":"Deluxe breakfast","category":"breakfast","priceModel":"order","price":800,"active":true,"mealSlot":"breakfast","roomTypeIds":[%q],"parts":[`+
		`{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100},{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"priceShare":100}]}`, deluxe, h.eggs, h.pho))
	h.order(t, "2026-11-24")
	list := func() string {
		return h.desk.Do("GET", "/api/meals/orders?from=2026-11-24", &h.w.A1, "").Want(t, 200, "Pho bo").Body
	}
	before := list()
	h.act(t, "move", fmt.Sprintf(`{"roomTypeId":%q,"ratePlanId":%q}`, suite, plan))
	h.desk.Do("GET", "/api/meals/orders?from=2026-11-24", &h.w.A1, "").Want(t, 200, `"kind":"room"`, "Pho bo")
	if strings.Contains(before, `"kind":"room"`) {
		t.Errorf("flagged before the move: %s", before)
	}
	h.wantBill(t, 1600)
}

func TestAnIssuedBillIsCorrectedOnALaterLine(t *testing.T) {
	h := newOrderHotel(t)
	h.owner.Do("PUT", "/api/invoice-settings", &h.w.A1, `{"legalName":"Sunrise Hotel Co","taxCode":"0312345678","address":"1 Le Loi","vatPercent":10}`).Want(t, 204)
	ids := h.order(t, "2026-11-24")
	f := decode[struct {
		FolioID string
		Balance int64
	}](t, h.desk.Do("GET", "/api/reservations/"+h.stay+"/folio", &h.w.A1, "").Want(t, 200))
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.w.A1, fmt.Sprintf(`{"method":"cash","amount":%d}`, f.Balance)).Want(t, 201)
	inv := decode[made](t, h.owner.Do("POST", "/api/folios/"+f.FolioID+"/invoice", &h.w.A1, `{"buyerName":"Grace Wu","externalNumber":"1"}`).Want(t, 201))
	h.desk.Do("POST", "/api/meals/orders/"+ids[0].String()+"/cancel", &h.w.A1, `{}`).Want(t, 204)
	h.owner.Do("GET", "/api/invoices/"+inv.ID, &h.w.A1, "").Want(t, 200, `"total":25600`)
	h.desk.Do("GET", "/api/reservations/"+h.stay+"/folio", &h.w.A1, "").Want(t, 200, `"balance":-800`, "Meal charge reversed: Hotel breakfast, Nov 24")
}

func TestAReversalLowersExtraRevenue(t *testing.T) {
	h := newOrderHotel(t)
	ids := h.order(t, "2026-11-24")
	h.desk.Do("POST", "/api/meals/orders/"+ids[0].String()+"/cancel", &h.w.A1, `{}`).Want(t, 204)
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		got, err := extras.RevenueBySource(testkit.Ctx, tx, h.w.A1, h.w.Now.AddDate(0, 0, -1), h.w.Now.AddDate(0, 0, 1))
		if err == nil && (len(got) != 1 || got[0].Revenue != 800) {
			t.Errorf("revenue %+v, want 800", got)
		}
		return err
	}))
}

func TestAPerStayOrderSharesItsChargeOverItsDates(t *testing.T) {
	h := newOrderHotel(t)
	h.brekky = h.add(t, fmt.Sprintf(`{"name":"Stay breakfast","category":"breakfast","priceModel":"stay","price":800,"active":true,"mealSlot":"breakfast","parts":[`+
		`{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100},{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"priceShare":100}]}`, h.eggs, h.pho))
	ids := h.order(t, "2026-11-24", "2026-11-25")
	h.wantBill(t, 1600)
	h.desk.Do("POST", "/api/meals/orders/"+ids[0].String()+"/cancel", &h.w.A1, `{}`).Want(t, 204)
	h.wantBill(t, 1200)
}
