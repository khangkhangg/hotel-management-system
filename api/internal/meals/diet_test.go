package meals_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

// newDietHotel is the order hotel with eggs and Pho bo ordered for Nov 24, and each dish's allergens recorded.
func newDietHotel(t *testing.T) *orderHotel {
	t.Helper()
	h := newOrderHotel(t, guestbooking.Mount(nil, uuid.Nil))
	h.recipe(t, h.eggs, `"allergens":["eggs","gluten","milk"]`)
	h.recipe(t, h.pho, `"allergensRecorded":true`)
	h.desk.Do("POST", h.url(), &h.w.A1, h.body("", "2026-11-24")).Want(t, 201)
	return h
}

func (h *orderHotel) recipe(t *testing.T, dish, change string) {
	t.Helper()
	h.owner.Do("PATCH", "/api/meals/dishes/"+dish, &h.w.A1, "{"+change+"}").Want(t, 204)
}

func (h *orderHotel) diet(t *testing.T, person int, status, allergens string) {
	t.Helper()
	h.desk.Do("PUT", "/api/reservations/"+h.stay+"/diet", &h.w.A1,
		fmt.Sprintf(`{"people":[{"person":%d,"status":%q,"allergens":[%s]}]}`, person, status, allergens)).Want(t, 204)
}

func (h *orderHotel) conflicts(t *testing.T) (out string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		list, err := meals.Conflicts(testkit.Ctx, tx, uuid.MustParse(h.stay))
		for _, c := range list {
			out += fmt.Sprintf("%d %s %s %v unrecorded=%v;", c.Person, c.Date, c.DishName, c.Allergens, c.Unrecorded)
		}
		return err
	}))
	return out
}

func (h *orderHotel) one(t *testing.T, sql string, args ...any) (out string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, sql, args...).Scan(&out)
	}))
	return out
}

func TestGlutenGuestConflictsWithEggsAndBread(t *testing.T) {
	h := newDietHotel(t)
	h.diet(t, 1, "none", "")
	h.diet(t, 2, "allergens", `"gluten"`)
	if got, want := h.conflicts(t), "2 2026-11-24 Eggs and bread [gluten] unrecorded=false;"; got != want {
		t.Fatalf("conflicts %q, want %q", got, want)
	}
	h.desk.Do("GET", h.url(), &h.w.A1, "").Want(t, 200,
		`"diet":[{"person":1,"status":"none","allergens":[],"confirmedBy":"`+h.desk.Name+`"`,
		`"conflicts":[{"person":2`, `"dishName":"Eggs and bread"`)
	for _, bad := range []string{`{"person":3,"status":"none"}`, `{"person":1,"status":"none","allergens":["milk"]}`,
		`{"person":1,"status":"allergens","allergens":[]}`, `{"person":1,"status":"allergens","allergens":["Ann is allergic"]}`} {
		h.desk.Do("PUT", "/api/reservations/"+h.stay+"/diet", &h.w.A1, `{"people":[`+bad+`]}`).Want(t, 400)
	}
}

func TestAnUnrecordedDishNeedsConfirmation(t *testing.T) {
	h := newDietHotel(t)
	h.recipe(t, h.pho, `"allergensRecorded":false`)
	h.diet(t, 1, "none", "")
	if got := h.conflicts(t); got != "" {
		t.Fatalf("a guest with no allergy has conflicts %q", got)
	}
	h.diet(t, 2, "allergens", `"peanuts"`)
	if got, want := h.conflicts(t), "2 2026-11-24 Pho bo [] unrecorded=true;"; got != want {
		t.Fatalf("conflicts %q, want %q", got, want)
	}
}

func TestARecipeChangeRunsTheCheckAgain(t *testing.T) {
	h := newDietHotel(t)
	h.diet(t, 1, "allergens", `"peanuts"`)
	if got := h.conflicts(t); got != "" {
		t.Fatalf("conflicts before the change %q", got)
	}
	h.recipe(t, h.pho, `"allergens":["peanuts"]`)
	if got, want := h.conflicts(t), "1 2026-11-24 Pho bo [peanuts] unrecorded=false;"; got != want {
		t.Fatalf("conflicts %q, want %q", got, want)
	}
}

func TestForgettingAGuestErasesDietaryNeeds(t *testing.T) {
	h := newDietHotel(t)
	h.diet(t, 2, "allergens", `"gluten"`)
	if got := h.one(t, `select count(*)::text from audit_log where coalesce(after::text, '') like '%gluten%' and action like '%diet%'`); got != "0" {
		t.Fatalf("the audit log keeps allergies, which forgetting cannot erase: %s rows", got)
	}
	guest := h.one(t, `select guest_id::text from reservation where id = $1`, h.stay)
	h.owner.Do("POST", "/api/guests/"+guest+"/forget", &h.w.A1, "").Want(t, 204)
	if got := h.one(t, `select count(*)::text from reservation_diet`); got != "0" {
		t.Fatalf("%s dietary rows left after forgetting the guest", got)
	}
}

func TestHousekeepingCannotReadDietaryNeeds(t *testing.T) {
	h := newDietHotel(t)
	h.diet(t, 2, "allergens", `"gluten"`)
	for _, role := range []string{"housekeeping", "kitchen", "revenue"} {
		p := h.w.Member(h.w.OrgA, &h.w.A1, role)
		p.Do("GET", h.url(), &h.w.A1, "").Want(t, 403)
		p.Do("PUT", "/api/reservations/"+h.stay+"/diet", &h.w.A1, `{"people":[{"person":1,"status":"none"}]}`).Want(t, 403)
	}
}

func TestADeskIsToldOfALateAllergy(t *testing.T) {
	h := newDietHotel(t)
	const told = `select coalesce(string_agg(title || ' ' || body, ';'), '') from notification where user_id = $1 and key like 'diet:%'`
	h.diet(t, 2, "allergens", `"gluten"`) // tomorrow's ordering is still open
	if got := h.one(t, told, h.desk.ID); got != "" {
		t.Fatalf("told about an allergy in time: %q", got)
	}
	h.w.Now = time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC)
	h.desk = h.w.Member(h.w.OrgA, &h.w.A1, "front_desk") // yesterday's session has ended
	h.diet(t, 2, "allergens", `"gluten"`)                // nothing new
	if got := h.one(t, told, h.desk.ID); got != "" {
		t.Fatalf("told about an allergy already known: %q", got)
	}
	h.diet(t, 1, "allergens", `"peanuts"`)
	got := h.one(t, told, h.desk.ID)
	if got == "" || strings.Contains(got, "peanut") || strings.Contains(got, "Grace") {
		t.Fatalf("the desk's alert %q must exist and name neither the guest nor the allergy", got)
	}
}

func TestReservationDietOtherOrganizationSeesNothing(t *testing.T) {
	h := newDietHotel(t)
	h.diet(t, 1, "none", "")
	if a, b := rowsSeen(t, h.w, h.w.OrgA, "reservation_diet"), rowsSeen(t, h.w, h.w.OrgB, "reservation_diet"); a != 1 || b != 0 {
		t.Errorf("reservation_diet: own organization sees %d, the other %d", a, b)
	}
}
