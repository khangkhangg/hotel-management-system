package meals_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

// longStayHotel has a guest who moved in on 20 Oct and stays 90 nights to 18 Jan.
// The hotel clock is Nov 23, 12:00, so the stay is already in house.
func longStayHotel(t *testing.T) *mealHotel {
	t.Helper()
	h := newMealHotel(t)
	h.owner.Do("PUT", "/api/rates", &h.w.A1, `{"ratePlanId":"`+h.flexible+`","from":"2026-10-01","to":"2027-02-01","price":8000}`).Want(t, 200)
	plan := decode[struct{ RatePlanID string }](t, h.owner.Do("PUT", "/api/long-stay-plans/new", &h.w.A1,
		`{"roomTypeId":"`+h.kind+`","name":"Monthly","model":"all_in","monthlyRent":2400000,"deposit":50000,"depositMonths":0,"cleaningFee":6000,"cleanEveryDays":7,"cleanVisitPrice":0,"dueDays":0,"includes":"Wifi and water"}`).Want(t, 201)).RatePlanID
	h.stay = h.book(t, plan, "2026-11-23", "2027-01-18", 2, 0, "")
	h.sql(t, `update reservation_room set stay = daterange('2026-10-20', '2027-01-18') where reservation_id = '`+h.stay+`'`) // booking refuses past dates
	room := h.one(t, `select id::text from room where number = '400'`)
	h.desk.Do("POST", "/api/reservations/"+h.stay+"/assign", &h.w.A1, `{"roomId":"`+room+`","force":true,"reason":"test"}`).Want(t, 204)
	h.act(t, "check-in", `{}`)
	if got := h.one(t, `select count(*)::text from long_stay`); got != "1" {
		t.Fatalf("long_stay rows %s, want the stay recorded as a long stay", got)
	}
	return h
}

func TestFrontDeskAddsBreakfastToAStayThatIsAlreadyIn90Nights(t *testing.T) {
	h := longStayHotel(t)
	for _, day := range []string{"2026-11-24", "2027-01-17"} { // tomorrow, and the last night
		h.desk.Do("POST", h.url(), &h.w.A1, h.body("", day)).Want(t, 201)
	}
	h.desk.Do("GET", h.url(), &h.w.A1, "").Want(t, 200, `"from":"2026-10-20"`, `"to":"2027-01-18"`)
}

func TestFrontDeskAddsBreakfastForEveryNightOfAMonthOnAHundredDayStay(t *testing.T) {
	h := longStayHotel(t)
	var days []string
	for d := 24; d <= 30; d++ {
		days = append(days, fmt.Sprintf("2026-11-%02d", d))
	}
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", days...)).Want(t, 201)
}

func (h *orderHotel) sql(t *testing.T, q string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error { _, err := tx.Exec(testkit.Ctx, q); return err }))
}

func TestEveryMealsBlockCallWorksOnAStayThatIsAlreadyIn(t *testing.T) {
	h := longStayHotel(t)
	room := h.one(t, `select id::text from room where number = '400'`)
	h.desk.Do("GET", "/api/meals/packages?room="+room, &h.w.A1, "").Want(t, 200, "Breakfast")
	h.desk.Do("GET", "/api/meals/packages?roomType="+h.kind, &h.w.A1, "").Want(t, 200, "Breakfast")
	h.desk.Do("GET", "/api/meals/dishes", &h.w.A1, "").Want(t, 200)
	h.desk.Do("PUT", "/api/reservations/"+h.stay+"/diet", &h.w.A1, `{"people":[{"person":1,"status":"allergens","allergens":["fish"]}]}`).Want(t, 204)
	h.desk.Do("GET", h.url(), &h.w.A1, "").Want(t, 200)
	for _, day := range []string{"2026-11-23", "2026-11-24", "2027-01-17", "2027-01-18"} { // today, tomorrow, last night, departure day
		code := h.desk.Do("POST", h.url(), &h.w.A1, h.body("", day)).Status
		if code >= 500 {
			t.Errorf("meal on %s answered %d", day, code)
		}
	}
}

func TestFrontDeskAddsADinnerAfterTheFirstMonthBillWasSent(t *testing.T) {
	h := longStayHotel(t)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201)
	h.sql(t, `update billing_period set status = 'issued' where seq = 1`)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-25")).Want(t, 201)
	h.sql(t, `update billing_period set status = 'open' where seq = 1`)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-26")).Want(t, 201)
	h.desk.Do("GET", "/api/reservations/"+h.stay+"/folio", &h.w.A1, "").Want(t, 200)
}

// A cook, a manager or a bad link can hand the meal screens any date. The answer is a refusal or an empty list, and it is quick.
func TestMealScreensTakeOddDatesWithoutCrashingOrCrawling(t *testing.T) {
	h := newMealHotel(t)
	cook := h.w.Member(h.w.OrgA, &h.w.A1, "kitchen")
	owner := h.w.Member(h.w.OrgA, nil, "owner")
	dates := []string{"", "date=garbage", "date=2026-02-30", "date=0001-01-01", "date=9999-12-31", "from=2026-12-05&to=2026-12-01", "from=0001-01-01&to=9999-12-31",
		"from=2026-12-01", "to=2026-12-01", "month=2026-13", "month=garbage", "month=", "from=2026-12-01&to=2026-12-01&slot=supper", "date=2026-12-01&slot=%00"}
	for _, path := range []string{"/api/meals/kitchen", "/api/meals/history", "/api/meals/reports", "/api/meals/reports.csv", "/api/meals/food-report", "/api/meals/buy", "/api/meals/orders", "/api/meals/budget", "/api/meals/approvals"} {
		for _, q := range dates {
			for _, p := range []*testkit.Person{cook, owner} {
				start := time.Now()
				got := p.Do("GET", path+"?"+q, &h.w.A1, "").Status
				if got >= 500 {
					t.Errorf("GET %s?%s answered %d", path, q, got)
				}
				if took := time.Since(start); took > 5*time.Second {
					t.Errorf("GET %s?%s took %s", path, q, took)
				}
			}
		}
	}
}

// The limit is 500 letters. A Vietnamese reason takes 2 or 3 bytes a letter, so counting bytes refused 200 letters with a message about dates.
func TestFrontDeskGivesAVietnameseLateReasonOf456Letters(t *testing.T) {
	h := newOrderHotel(t)
	lunch := h.add(t, onePart("Lunch set", h.eggs, ""))
	reason := strings.Repeat("Khách đến muộn vì chuyến bay bị hoãn. ", 12) // 456 letters, 600 bytes
	body := fmt.Sprintf(`{"packageId":%q,"slot":"lunch","dates":["2026-11-23"],"portions":1,"lateReason":%q}`, lunch, reason)
	h.desk.Do("POST", h.url(), &h.w.A1, body).Want(t, 201)
}
