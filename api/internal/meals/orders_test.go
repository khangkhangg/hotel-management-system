package meals_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/invoices"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
)

// orderHotel is booked for Nov 23 to 26. The clock stands at Nov 23, 12:00 hotel time.
type orderHotel struct {
	w                       *testkit.World
	owner, desk             *testkit.Person
	stay, brekky, eggs, pho string
}

func newOrderHotel(t *testing.T, more ...httpx.Mount) *orderHotel {
	t.Helper()
	w := testkit.New(t, append(more, meals.Mount, rooms.Mount, booking.Mount, folio.MountWith(nil), invoices.MountWith(invoices.Manual{}))...)
	h := &orderHotel{w: w, owner: w.Member(w.OrgA, nil, "owner"), desk: w.Member(w.OrgA, &w.A1, "front_desk")}
	kind := decode[made](t, h.owner.Do("POST", "/api/room-types", &w.A1, `{"name":"Deluxe","baseGuests":2,"maxGuests":3}`).Want(t, 201)).ID
	h.owner.Do("POST", "/api/rooms", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"number":"305","floor":3}`, kind)).Want(t, 201)
	plan := decode[made](t, h.owner.Do("POST", "/api/rate-plans", &w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Flexible"}`, kind)).Want(t, 201)).ID
	h.owner.Do("PUT", "/api/rates", &w.A1, fmt.Sprintf(`{"ratePlanId":%q,"from":"2026-11-23","to":"2027-01-01","price":8000}`, plan)).Want(t, 200)
	h.stay = decode[made](t, h.desk.Do("POST", "/api/reservations", &w.A1, fmt.Sprintf(
		`{"guest":{"name":"Grace Wu"},"rooms":[{"roomTypeId":%q,"ratePlanId":%q,"from":"2026-11-23","to":"2026-11-26","adults":2,"children":0}]}`, kind, plan)).Want(t, 201)).ID
	h.eggs, h.pho = dishAt(t, h.owner, w.A1, "Eggs and bread", 94), dishAt(t, h.owner, w.A1, "Pho bo", 210)
	h.brekky = h.add(t, fmt.Sprintf(`{"name":"Hotel breakfast","category":"breakfast","priceModel":"order","price":800,"active":true,"mealSlot":"breakfast","parts":[`+
		`{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"isDefault":true,"priceShare":100},{"dishId":%q,"quantity":1,"day":"chosen","choice":1,"priceShare":100}]}`, h.eggs, h.pho))
	return h
}

func (h *orderHotel) add(t *testing.T, body string) string {
	t.Helper()
	return decode[made](t, h.owner.Do("POST", "/api/meals/packages", &h.w.A1, body).Want(t, 201)).ID
}

func (h *orderHotel) url() string { return "/api/reservations/" + h.stay + "/meals" }

// body orders 1 Eggs and bread and 1 Pho bo on each date.
func (h *orderHotel) body(more string, dates ...string) string {
	return fmt.Sprintf(`{"packageId":%q,"slot":"breakfast","dates":["%s"],"portions":2,"dishes":[{"dishId":%q,"portions":1},{"dishId":%q,"portions":1}]%s}`,
		h.brekky, strings.Join(dates, `","`), h.eggs, h.pho, more)
}

// sums are the folio's extra lines, the sales recorded for them and their cost.
func (h *orderHotel) sums(t *testing.T) (lines, sales, cost, rows int64) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select (select coalesce(sum(quantity * unit_price), 0) from folio_line where kind = 'extra'),
			(select coalesce(sum(amount), 0) from extra_sale), (select coalesce(sum(cost), 0) from extra_sale), (select count(*) from meal_order)`).Scan(&lines, &sales, &cost, &rows)
	}))
	return
}

func TestOneOrderPerServiceDate(t *testing.T) {
	h := newOrderHotel(t)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24", "2026-11-25")).Want(t, 201)
	// 2 dates of 2 dishes, each date billed 2 x 8.00, at the cost of the chosen dishes
	if lines, sales, cost, rows := h.sums(t); lines != 3200 || sales != 3200 || cost != 608 || rows != 4 {
		t.Errorf("lines %d, sales %d, cost %d, orders %d; want 3200, 3200, 608, 4", lines, sales, cost, rows)
	}
	h.desk.Do("GET", h.url(), &h.w.A1, "").Want(t, 200, `"from":"2026-11-23"`, `"to":"2026-11-26"`, `"date":"2026-11-24"`, `"date":"2026-11-25"`,
		`"amount":1600`, `"packageName":"Hotel breakfast"`, `"name":"Pho bo","portions":1`, `"enteredBy":"`+h.desk.Name+`"`)
}

func TestADateOutsideTheStayIsRefused(t *testing.T) {
	h := newOrderHotel(t)
	for _, dates := range [][]string{{"2026-11-27"}, {"2026-11-22"}, {"2026-11-24", "2026-11-24"}, {}} {
		h.desk.Do("POST", h.url(), &h.w.A1, h.body("", dates...)).Want(t, 400)
	}
	if lines, _, _, rows := h.sums(t); lines != 0 || rows != 0 {
		t.Errorf("a refused order left %d billed and %d orders", lines, rows)
	}
}

func TestAnOrderMustMatchThePackage(t *testing.T) {
	h := newOrderHotel(t)
	good := h.body("", "2026-11-24")
	for _, bad := range [][2]string{
		{`"slot":"breakfast"`, `"slot":"dinner"`}, {`"portions":2`, `"portions":3`}, {h.pho, h.brekky}, {`"portions":2,"dishes"`, `"portions":0,"dishes"`},
	} {
		h.desk.Do("POST", h.url(), &h.w.A1, strings.Replace(good, bad[0], bad[1], 1)).Want(t, 400)
	}
	dinner := h.add(t, anniversary(dishAt(t, h.owner, h.w.A1, "Grilled sea bass", 446))) // only sold inside an offer
	h.desk.Do("POST", h.url(), &h.w.A1, fmt.Sprintf(`{"packageId":%q,"slot":"dinner","dates":["2026-11-24"],"portions":1}`, dinner)).Want(t, 400, "room offer")
	h.desk.Do("POST", "/api/reservations/"+h.brekky+"/meals", &h.w.A1, good).Want(t, 404)
}

func TestALateOrderNeedsAReason(t *testing.T) {
	h := newOrderHotel(t)
	lunch := h.add(t, onePart("Lunch set", h.eggs, ""))
	body := fmt.Sprintf(`{"packageId":%q,"slot":"lunch","dates":["2026-11-23"],"portions":1%%s}`, lunch) // closed at 08:30
	h.desk.Do("POST", h.url(), &h.w.A1, fmt.Sprintf(body, "")).Want(t, 400, `"late"`)
	h.desk.Do("POST", h.url(), &h.w.A1, fmt.Sprintf(body, `,"lateReason":" "`)).Want(t, 400, `"late"`)
	h.desk.Do("POST", h.url(), &h.w.A1, fmt.Sprintf(body, `,"lateReason":"Arrived early"`)).Want(t, 201)
	h.desk.Do("GET", h.url(), &h.w.A1, "").Want(t, 200, `"lateReason":"Arrived early"`)
	// breakfast closes at the midnight before, so tomorrow's is still open
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-23")).Want(t, 400, `"late"`)
}

func TestTheSameKeyTwiceMakesOneOrder(t *testing.T) {
	h := newOrderHotel(t)
	body := h.body(`,"key":"tap-1"`, "2026-11-24")
	first := h.desk.Do("POST", h.url(), &h.w.A1, body).Want(t, 201).Body
	h.desk.Do("POST", h.url(), &h.w.A1, body).Want(t, 201, first)
	if lines, sales, _, rows := h.sums(t); lines != 1600 || sales != 1600 || rows != 2 {
		t.Errorf("lines %d, sales %d, orders %d; want 1600, 1600, 2", lines, sales, rows)
	}
}

func TestInvoiceSplitsTwoVatRates(t *testing.T) {
	h := newOrderHotel(t)
	h.owner.Do("PUT", "/api/invoice-settings", &h.w.A1, `{"legalName":"Sunrise Hotel Co","taxCode":"0312345678","address":"1 Le Loi","vatPercent":10}`).Want(t, 204)
	// food at the hotel's 10%, flowers at 8%
	set := h.add(t, fmt.Sprintf(`{"name":"Dinner set","category":"dining","priceModel":"order","price":2000,"active":true,"parts":[`+
		`{"dishId":%q,"quantity":1,"day":"chosen","priceShare":75},{"name":"Flowers","cost":500,"quantity":1,"day":"chosen","priceShare":25,"vatPercent":8}]}`, h.eggs))
	h.desk.Do("POST", h.url(), &h.w.A1, fmt.Sprintf(`{"packageId":%q,"slot":"dinner","dates":["2026-11-24"],"portions":2}`, set)).Want(t, 201)
	if lines, sales, cost, _ := h.sums(t); lines != 4000 || sales != 4000 || cost != 1188 {
		t.Errorf("lines %d, sales %d, cost %d; want 4000, 4000, 1188", lines, sales, cost)
	}
	f := decode[struct {
		FolioID string
		Balance int64
	}](t, h.desk.Do("GET", "/api/reservations/"+h.stay+"/folio", &h.w.A1, "").Want(t, 200))
	h.desk.Do("POST", "/api/folios/"+f.FolioID+"/payments", &h.w.A1, fmt.Sprintf(`{"method":"cash","amount":%d}`, f.Balance)).Want(t, 201)
	inv := decode[made](t, h.owner.Do("POST", "/api/folios/"+f.FolioID+"/invoice", &h.w.A1, `{"buyerName":"Grace Wu","externalNumber":"1"}`).Want(t, 201))
	h.owner.Do("GET", "/api/invoices/"+inv.ID, &h.w.A1, "").Want(t, 200,
		`"amount":3000,"net":2727,"vat":273,"vatPercent":10`, `"amount":1000,"net":926,"vat":74,"vatPercent":8`, `"total":28000`)
}

func TestFrontDeskOrderResponseHasNoCostOrMargin(t *testing.T) {
	h := newOrderHotel(t)
	body := h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201).Body
	body += h.desk.Do("GET", h.url(), &h.w.A1, "").Want(t, 200, "Hotel breakfast").Body
	for _, secret := range []string{`"cost`, `"margin`, ":304", ":210"} {
		if strings.Contains(body, secret) {
			t.Errorf("the desk sees %s: %s", secret, body)
		}
	}
	cook := h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
	cook.Do("GET", h.url(), &h.w.A1, "").Want(t, 403)
	cook.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 403)
}

func TestMealOrderOtherOrganizationSeesNothing(t *testing.T) {
	h := newOrderHotel(t)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201)
	if a, b := rowsSeen(t, h.w, h.w.OrgA, "meal_order"), rowsSeen(t, h.w, h.w.OrgB, "meal_order"); a != 2 || b != 0 {
		t.Errorf("meal_order: own organization sees %d, the other %d", a, b)
	}
}

func TestTheDeskIsToldBeforeAddingWhetherOrderingHasClosed(t *testing.T) {
	h := newOrderHotel(t)
	lunch := h.add(t, onePart("Lunch set", h.eggs, ""))
	q := func(pkg, slot, date string) string {
		return h.url() + "/late?packageId=" + pkg + "&slot=" + slot + "&date=" + date
	}
	h.desk.Do("GET", q(lunch, "lunch", "2026-11-23"), &h.w.A1, "").Want(t, 200, `"late":true`)
	h.desk.Do("GET", q(h.brekky, "breakfast", "2026-11-24"), &h.w.A1, "").Want(t, 200, `"late":false`)
}
