package meals_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

// occasionHotel adds to the meal hotel an anniversary offer: sea bass at 19:00 on arrival, set up by the desk.
type occasionHotel struct {
	*mealHotel
	bass, dinner, night string
}

func newOccasionHotel(t *testing.T) *occasionHotel {
	t.Helper()
	h := &occasionHotel{mealHotel: newMealHotel(t)}
	h.bass = dishAt(t, h.owner, h.w.A1, "Grilled sea bass", 446)
	h.dinner = h.add(t, strings.Replace(anniversary(h.bass), "{", fmt.Sprintf(`{"staffOwner":%q,"setupNote":"Set up before 18:00. Flowers.",`, h.desk.ID), 1))
	h.night = decode[made](t, h.owner.Do("POST", "/api/meals/offers", &h.w.A1, fmt.Sprintf(
		`{"name":"Anniversary night","ratePlanIds":[%q],"addedPrice":6500,"priceModel":"stay","minNights":1,"onSale":true,"items":[{"packageId":%q,"day":"arrival","time":"19:00"}]}`,
		h.flexible, h.dinner)).Want(t, 201)).ID
	return h
}

func (h *occasionHotel) sell(from, to, reason string) testkit.Reply {
	return h.desk.Do("POST", "/api/reservations", &h.w.A1,
		h.room(h.flexible, from, to, 2, 0, fmt.Sprintf(`,"offerId":%q,"lateReason":%q`, h.night, reason)))
}

// today books the anniversary for tonight, gives it room 305 and returns the stay.
func (h *occasionHotel) today(t *testing.T) string {
	t.Helper()
	stay := decode[made](t, h.sell("2026-11-23", "2026-11-24", "Asked at the desk").Want(t, 201)).ID
	room := h.one(t, `select id::text from room where number = $1`, "305")
	h.desk.Do("POST", "/api/reservations/"+stay+"/assign", &h.w.A1, fmt.Sprintf(`{"roomId":%q}`, room)).Want(t, 204)
	return stay
}

func (h *occasionHotel) sweep(t *testing.T, now time.Time) {
	t.Helper()
	testkit.Must(t, meals.Sweep(testkit.Ctx, h.w.Pool, now))
}

func (h *occasionHotel) reminders(t *testing.T) string {
	t.Helper()
	return h.one(t, `select coalesce(string_agg(user_id::text || ' ' || count || ' ' || title || ' | ' || body || ' ' || (resolved_at is not null), ';'), '')
		from notification where key like $1`, "occasion:%")
}

func TestAReminderIsSentOnceAfterARestart(t *testing.T) {
	h := newOccasionHotel(t)
	h.sell("2026-12-05", "2026-12-06", "").Want(t, 201)
	h.sweep(t, h.w.Now)
	if got := h.reminders(t); got != "" {
		t.Fatalf("reminded before the day: %q", got)
	}
	day := h.w.Now.AddDate(0, 0, 12)
	h.sweep(t, day)
	h.sweep(t, day.Add(time.Hour)) // nothing is held in memory, so this is the run after a restart
	want := h.desk.ID.String() + " 1 Set up: Anniversary dinner at 19:00 | Set up before 18:00. Flowers. false"
	if got := h.reminders(t); got != want {
		t.Errorf("reminders %q, want %q", got, want)
	}
}

func TestAnOrderInsideNoticeNeedsAReason(t *testing.T) {
	h := newOccasionHotel(t)
	cake := h.add(t, `{"name":"Birthday cake","category":"birthday","priceModel":"order","price":2000,"active":true,"mealSlot":"dinner","noticeHours":48,"parts":[{"name":"Small cake","cost":900,"quantity":1,"day":"chosen","priceShare":100}]}`)
	order := func(date, reason string) testkit.Reply {
		return h.desk.Do("POST", h.url(), &h.w.A1, fmt.Sprintf(`{"packageId":%q,"slot":"dinner","dates":[%q],"portions":1,"lateReason":%q}`, cake, date, reason))
	}
	// Nov 25 18:00 is 54 hours away and Nov 24 18:00 is 30 hours away
	order("2026-11-24", "").Want(t, 400, `"late"`, "48 hours")
	order("2026-11-24", "Guest asked today").Want(t, 201)
	order("2026-11-25", "").Want(t, 201)

	h.sell("2026-11-24", "2026-11-25", "").Want(t, 400, `"late"`, "48 hours")
	stay := decode[made](t, h.sell("2026-11-24", "2026-11-25", "Booked on the phone").Want(t, 201)).ID
	if got := h.one(t, `select late_reason from meal_order where reservation_id = $1`, stay); got != "Booked on the phone" {
		t.Errorf("late reason %q", got)
	}
}

func TestHousekeepingOccasionHasNoMoneyOrContact(t *testing.T) {
	h := newOccasionHotel(t)
	h.today(t)
	maid := h.w.Member(h.w.OrgA, &h.w.A1, "housekeeping")
	got := strings.TrimSpace(maid.Do("GET", "/api/meals/setups", &h.w.A1, "").Want(t, 200).Body)
	if want := `[{"room":"305","time":"19:00","note":"Set up before 18:00. Flowers."}]`; got != want {
		t.Errorf("housekeeping got %s, want %s", got, want)
	}
	maid.Do("GET", "/api/meals/today", &h.w.A1, "").Want(t, 403)
}

func TestMealsTodayShowsTheOccasionUntilItIsDone(t *testing.T) {
	h := newOccasionHotel(t)
	stay := h.today(t)
	h.sweep(t, h.w.Now)
	h.desk.Do("GET", "/api/meals/today", &h.w.A1, "").Want(t, 200, `"portions":[{"slot":"dinner","portions":2}]`,
		`"name":"Anniversary dinner"`, `"time":"19:00"`, `"room":"305"`, `"guest":"Grace Wu"`, `"owner":"`+h.desk.Name+`"`, `"done":false`)

	done := fmt.Sprintf(`{"reservationId":%q,"packageId":%q,"date":"2026-11-23"}`, stay, h.dinner)
	h.desk.Do("POST", "/api/meals/occasions/done", &h.w.A1, done).Want(t, 204)
	h.desk.Do("POST", "/api/meals/occasions/done", &h.w.A1, done).Want(t, 204) // a repeat tap
	h.desk.Do("POST", "/api/meals/occasions/done", &h.w.A1, strings.Replace(done, "11-23", "11-30", 1)).Want(t, 404)
	h.desk.Do("GET", "/api/meals/today", &h.w.A1, "").Want(t, 200, `"done":true`)
	h.desk.Do("GET", "/api/meals/setups", &h.w.A1, "").Want(t, 200, `[]`)
	if got := h.reminders(t); !strings.HasSuffix(got, "true") {
		t.Errorf("the reminder stayed open: %q", got)
	}
}

func TestACancelledStayHasNoOccasion(t *testing.T) {
	h := newOccasionHotel(t)
	stay := h.today(t)
	h.desk.Do("POST", "/api/reservations/"+stay+"/cancel", &h.w.A1, "").Want(t, 204)
	h.sweep(t, h.w.Now)
	h.desk.Do("GET", "/api/meals/today", &h.w.A1, "").Want(t, 200, `"occasions":[]`)
	h.desk.Do("GET", "/api/meals/setups", &h.w.A1, "").Want(t, 200, `[]`)
	if got := h.reminders(t); got != "" {
		t.Errorf("reminded for a cancelled stay: %q", got)
	}
}

func TestOnlyDeskStaffOwnAnOccasion(t *testing.T) {
	h := newOccasionHotel(t)
	h.owner.Do("GET", "/api/meals/packages", &h.w.A1, "").Want(t, 200, fmt.Sprintf(`"staffOwner":%q`, h.desk.ID), `"setupNote":"Set up before 18:00. Flowers."`)
	for _, role := range []string{"housekeeping", "kitchen"} {
		who := h.w.Member(h.w.OrgA, &h.w.A1, role)
		h.owner.Do("POST", "/api/meals/packages", &h.w.A1, strings.Replace(anniversary(h.bass), "{", fmt.Sprintf(`{"staffOwner":%q,`, who.ID), 1)).Want(t, 400, "front desk")
	}
}

func TestMealOccasionOtherOrganizationSeesNothing(t *testing.T) {
	h := newOccasionHotel(t)
	h.sell("2026-12-05", "2026-12-06", "").Want(t, 201)
	if a, b := rowsSeen(t, h.w, h.w.OrgA, "meal_occasion"), rowsSeen(t, h.w, h.w.OrgB, "meal_occasion"); a != 1 || b != 0 {
		t.Errorf("meal_occasion: own organization sees %d, the other %d", a, b)
	}
}
