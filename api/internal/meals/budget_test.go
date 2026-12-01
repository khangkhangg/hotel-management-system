package meals_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

type budgetHotel struct {
	w     *testkit.World
	owner *testkit.Person
}

func newBudgetHotel(t *testing.T) budgetHotel {
	t.Helper()
	w := testkit.New(t, meals.Mount)
	return budgetHotel{w, w.Member(w.OrgA, nil, "owner")}
}

func (h budgetHotel) save(t *testing.T, body string) {
	t.Helper()
	h.owner.Do("PUT", "/api/meals/budget", &h.w.A1, body).Want(t, 204)
}

func (h budgetHotel) paid(t *testing.T, date string, total int64) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into purchase (id, organization_id, property_id, paid_on, buyer, total, idempotency_key, created_at)
			values ($1, $2, $3, $4, 'Hoa', $5, $6, now())`, uuid.New(), h.w.OrgA, h.w.A1, date, total, uuid.NewString())
		return err
	}))
}

func check(t *testing.T, w *testkit.World, s meals.Spend) (need meals.Need) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) (err error) {
		need, err = meals.Check(testkit.Ctx, tx, w.A1, s)
		return err
	}))
	return need
}

func day(text string) time.Time {
	d, err := time.Parse(time.DateOnly, text)
	if err != nil {
		panic(err)
	}
	return d
}

func purchaseOf(date string, amount int64) meals.Spend {
	return meals.Spend{Kind: meals.PurchaseSpend, Date: day(date), Amount: amount}
}

// want compares the parts of a Need that decide who is asked and why.
func want(t *testing.T, got meals.Need, rule, approver, period string, total, limit int64) {
	t.Helper()
	have := fmt.Sprintf("%s %s %s %d %d", got.Rule, got.Approver, got.Period, got.Total, got.Limit)
	if w := fmt.Sprintf("%s %s %s %d %d", rule, approver, period, total, limit); have != w {
		t.Errorf("need %q, want %q", have, w)
	}
}

func none(t *testing.T, got meals.Need) {
	t.Helper()
	if got.Rule != "" {
		t.Errorf("need %+v, want none", got)
	}
}

func TestNoBudgetMeansNoBudgetCheck(t *testing.T) {
	h := newBudgetHotel(t)
	h.paid(t, "2026-11-02", 5_000_000)
	// money limits are off until the hotel sets them
	none(t, check(t, h.w, purchaseOf("2026-11-30", 9_000_000)))
}

func TestPurchasesCountInTheMonthTheyArePaid(t *testing.T) {
	h := newBudgetHotel(t)
	h.save(t, `{"period":"month","amount":100000}`)
	h.paid(t, "2026-11-01", 50000)
	h.paid(t, "2026-11-29", 43000)
	h.paid(t, "2026-10-31", 99000)
	// facts.md: 114.00 against 70.00 left
	want(t, check(t, h.w, purchaseOf("2026-11-30", 11400)), "over_budget", "owner", "month", 104400, 100000)
	none(t, check(t, h.w, purchaseOf("2026-11-30", 7000)))
	none(t, check(t, h.w, purchaseOf("2026-12-01", 11400)))
}

func TestSplitPurchasesStillPassTheWeekLimit(t *testing.T) {
	h := newBudgetHotel(t)
	h.save(t, `{"period":"month","amount":null,"rules":[{"kind":"within_budget","approver":"manager","weekLimit":25000}]}`)
	// Nov 30 is a Monday, so Nov 29 is the week before and Dec 6 the same week in another month
	h.paid(t, "2026-11-29", 20000)
	h.paid(t, "2026-11-30", 15000)
	none(t, check(t, h.w, purchaseOf("2026-12-06", 10000)))
	want(t, check(t, h.w, purchaseOf("2026-12-06", 10001)), "within_budget", "manager", "week", 25001, 25000)
}

func TestSplitPurchasesStillPassTheMonthLimitAndAWeekBudget(t *testing.T) {
	h := newBudgetHotel(t)
	h.save(t, `{"period":"week","amount":30000,"rules":[{"kind":"within_budget","approver":"manager","monthLimit":40000}]}`)
	h.paid(t, "2026-11-02", 25000)
	h.paid(t, "2026-11-30", 15000)
	want(t, check(t, h.w, purchaseOf("2026-11-30", 1)), "within_budget", "manager", "month", 40001, 40000)
	// over the budget is asked first
	want(t, check(t, h.w, purchaseOf("2026-11-30", 15001)), "over_budget", "owner", "week", 30001, 30000)
}

func TestSplitOrdersStillPassTheLargeOrderLimit(t *testing.T) {
	h := newOrderHotel(t)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24", "2026-11-25")).Want(t, 201)
	more := func(date string, portions int, amount int64) meals.Need {
		return check(t, h.w, meals.Spend{Kind: meals.LargeOrderSpend, Reservation: uuid.MustParse(h.stay),
			Meals: []meals.Meal{{Date: day(date), Portions: portions, Amount: amount}}})
	}
	// the default is 20 portions a week, and 4 are ordered
	none(t, more("2026-11-26", 16, 12800))
	got := more("2026-11-26", 17, 13600)
	want(t, got, "large_order", "manager", "week", 21, 20)
	if !got.Portions {
		t.Error("the limit passed is a portion limit")
	}
	// 40 a month, counted over both weeks
	h.owner.Do("PUT", "/api/meals/budget", &h.w.A1, `{"period":"month","rules":[{"kind":"large_order","approver":"manager","monthPortions":10}]}`).Want(t, 204)
	want(t, more("2026-11-30", 7, 5600), "large_order", "manager", "month", 11, 10)
	// 32.00 billed so far
	h.owner.Do("PUT", "/api/meals/budget", &h.w.A1, `{"period":"month","rules":[{"kind":"large_order","approver":"owner","weekLimit":4000}]}`).Want(t, 204)
	want(t, more("2026-11-26", 2, 1600), "large_order", "owner", "week", 4800, 4000)
	// another stay's orders do not count
	none(t, check(t, h.w, meals.Spend{Kind: meals.LargeOrderSpend, Reservation: uuid.New(),
		Meals: []meals.Meal{{Date: day("2026-11-26"), Portions: 2, Amount: 1600}}}))
}

func TestDishCostMarginAndDiscountRules(t *testing.T) {
	h := newBudgetHotel(t)
	cost := func(before, after int64) meals.Need {
		return check(t, h.w, meals.Spend{Kind: meals.DishCostSpend, Before: before, After: after})
	}
	// facts.md: Pho bo from 2.10 to 2.40 is 14%
	want(t, cost(210, 240), "dish_cost", "owner", "", 240, 210)
	want(t, cost(210, 180), "dish_cost", "owner", "", 180, 210)
	none(t, cost(210, 231))
	none(t, cost(0, 231))
	margin := func(price, made int64) meals.Need {
		return check(t, h.w, meals.Spend{Kind: meals.MarginSpend, Price: price, Cost: made})
	}
	want(t, margin(200, 141), "margin", "owner", "", 141, 200)
	none(t, margin(200, 120))
	discount := meals.Spend{Kind: meals.DiscountSpend, Amount: 500, WeekSoFar: 1600, MonthSoFar: 1600}
	none(t, check(t, h.w, discount))
	h.save(t, `{"period":"month","rules":[{"kind":"discount","approver":"manager","weekLimit":2000,"monthLimit":6000}]}`)
	want(t, check(t, h.w, discount), "discount", "manager", "week", 2100, 2000)
}

func TestTheNeedNamesTheStandInAndAnswerTime(t *testing.T) {
	h := newBudgetHotel(t)
	manager := h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	desk := h.w.Member(h.w.OrgA, &h.w.A1, "front_desk")
	h.save(t, fmt.Sprintf(`{"period":"month","amount":0,"answerHours":12,"ownerStandIn":%q,"managerStandIn":%q}`, manager.ID, h.owner.ID))
	got := check(t, h.w, purchaseOf("2026-11-30", 1))
	if got.StandIn == nil || *got.StandIn != manager.ID || got.AnswerHours != 12 {
		t.Errorf("need %+v", got)
	}
	h.owner.Do("PUT", "/api/meals/budget", &h.w.A1, fmt.Sprintf(`{"period":"month","ownerStandIn":%q}`, desk.ID)).Want(t, 400, "stand-in")
}

func TestBudgetDefaultsAndWhatWasSpent(t *testing.T) {
	h := newBudgetHotel(t)
	h.paid(t, "2026-11-02", 93000)
	h.owner.Do("GET", "/api/meals/budget", &h.w.A1, "").Want(t, 200,
		`"period":"month"`, `"amount":null`, `"answerHours":24`, `"spent":{"from":"2026-11-01","to":"2026-11-30","total":93000,"purchases":1}`,
		`{"kind":"within_budget","approver":"manager","weekLimit":null,"monthLimit":null,"weekPortions":null,"monthPortions":null,"percent":null}`,
		`{"kind":"large_order","approver":"manager","weekLimit":null,"monthLimit":null,"weekPortions":20,"monthPortions":40,"percent":null}`,
		`{"kind":"dish_cost","approver":"owner","weekLimit":null,"monthLimit":null,"weekPortions":null,"monthPortions":null,"percent":10}`,
		`{"kind":"margin","approver":"owner","weekLimit":null,"monthLimit":null,"weekPortions":null,"monthPortions":null,"percent":40}`,
		`"name":`+fmt.Sprintf("%q", h.owner.Name))
}

func TestARefusedBudgetValueSavesNothing(t *testing.T) {
	h := newBudgetHotel(t)
	for _, body := range []string{`{"period":"year"}`, `{"period":"month","amount":-1}`, `{"period":"month","answerHours":0}`,
		`{"period":"month","amount":5,"rules":[{"kind":"other","approver":"owner"}]}`,
		`{"period":"month","amount":5,"rules":[{"kind":"discount","approver":"front_desk"}]}`,
		`{"period":"month","amount":5,"rules":[{"kind":"discount","approver":"owner","weekLimit":-1}]}`,
		`{"period":"month","amount":5,"rules":[{"kind":"margin","approver":"owner","percent":101}]}`,
		`{"period":"month","amount":5,"rules":[{"kind":"margin","approver":"owner"}]}`} {
		h.owner.Do("PUT", "/api/meals/budget", &h.w.A1, body).Want(t, 400)
	}
	h.owner.Do("GET", "/api/meals/budget", &h.w.A1, "").Want(t, 200, `"amount":null`)
}

func TestManagerReadsButCannotEditTheBudget(t *testing.T) {
	h := newBudgetHotel(t)
	manager := h.w.Member(h.w.OrgA, &h.w.A1, "manager")
	manager.Do("GET", "/api/meals/budget", &h.w.A1, "").Want(t, 200)
	manager.Do("PUT", "/api/meals/budget", &h.w.A1, `{"period":"month","rules":[{"kind":"over_budget","approver":"manager"}]}`).Want(t, 403)
}

func TestKitchenGets403OnBudget(t *testing.T) {
	h := newBudgetHotel(t)
	for _, role := range []string{"kitchen", "front_desk", "housekeeping", "revenue"} {
		p := h.w.Member(h.w.OrgA, &h.w.A1, role)
		p.Do("GET", "/api/meals/budget", &h.w.A1, "").Want(t, 403)
		p.Do("PUT", "/api/meals/budget", &h.w.A1, `{"period":"month"}`).Want(t, 403)
	}
}

func budgetTableOtherOrganizationSeesNothing(t *testing.T, table string) {
	t.Helper()
	h := newBudgetHotel(t)
	h.save(t, `{"period":"month","amount":1,"rules":[{"kind":"discount","approver":"owner"}]}`)
	if a, b := rowsSeen(t, h.w, h.w.OrgA, table), rowsSeen(t, h.w, h.w.OrgB, table); a != 1 || b != 0 {
		t.Errorf("%s: own organization sees %d, the other %d", table, a, b)
	}
}

func TestFoodBudgetOtherOrganizationSeesNothing(t *testing.T) {
	budgetTableOtherOrganizationSeesNothing(t, "food_budget")
}

func TestApprovalRuleOtherOrganizationSeesNothing(t *testing.T) {
	budgetTableOtherOrganizationSeesNothing(t, "approval_rule")
}

func TestALargeOrderLapsesAtNoonOnTheLastMarketDayBeforeTheMeal(t *testing.T) {
	zone := time.FixedZone("hotel", 7*3600)
	// Dec 5 is a Saturday; market days Monday and Thursday
	for days, wanted := range map[string]string{"[1 4]": "2026-12-03 12:00", "[6]": "2026-11-28 12:00", "[]": "2026-12-04 12:00"} {
		market := map[string][]int{"[1 4]": {1, 4}, "[6]": {6}, "[]": nil}[days]
		if got := meals.LapsesAt(market, day("2026-12-05"), zone).Format("2006-01-02 15:04"); got != wanted {
			t.Errorf("market days %s: %s, want %s", days, got, wanted)
		}
	}
}
