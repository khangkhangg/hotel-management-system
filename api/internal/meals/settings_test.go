package meals_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/testkit"
)

type settingsReply struct {
	Saved  bool        `json:"saved"`
	Pack   string      `json:"pack"`
	Values meals.Rules `json:"values"`
}

func decode[T any](t *testing.T, r testkit.Reply) (out T) {
	t.Helper()
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	return out
}

func slot(r meals.Rules, name string) meals.Slot {
	for _, s := range r.Slots {
		if s.Slot == name {
			return s
		}
	}
	return meals.Slot{}
}

func TestUnknownCountryGetsGenericMealTimes(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	got := decode[settingsReply](t, owner.Do("GET", "/api/meals/settings", &w.A1, "").Want(t, 200))
	if got.Saved || got.Pack != "Generic" {
		t.Fatalf("saved %v, pack %q", got.Saved, got.Pack)
	}
	for name, want := range map[string]string{"breakfast": "06:30-10:00 midnight", "lunch": "11:30-14:00 3", "dinner": "18:00-21:30 3"} {
		s := slot(got.Values, name)
		cut := "midnight"
		if s.CutoffHours != nil {
			cut = fmt.Sprint(*s.CutoffHours)
		}
		if have := s.From + "-" + s.To + " " + cut; have != want {
			t.Errorf("%s is %q, want %q", name, have, want)
		}
	}
	v := got.Values
	if v.LateChargePercent != 100 || len(v.MarketDays) != 0 || !v.ChildrenBreakfast || v.DeskAcceptsRequests || !v.KitchenSeesCost || len(v.Allergens) != 9 {
		t.Errorf("defaults: %+v", v)
	}
}

func TestAChangedMealTimeSurvivesThePackDefault(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	owner.Do("PUT", "/api/meals/settings", &w.A1, `{"slots":[{"slot":"lunch","from":"12:00","to":"14:30","cutoffHours":null}],"marketDays":[1,4]}`).Want(t, 204)
	got := decode[settingsReply](t, owner.Do("GET", "/api/meals/settings", &w.A1, "").Want(t, 200))
	if s := slot(got.Values, "lunch"); !got.Saved || s.From != "12:00" || s.To != "14:30" || s.CutoffHours != nil {
		t.Fatalf("saved %v, lunch %+v", got.Saved, s)
	}
	if s := slot(got.Values, "breakfast"); s.From != "06:30" {
		t.Errorf("breakfast left the pack: %+v", s)
	}
	if len(got.Values.MarketDays) != 2 {
		t.Errorf("market days: %v", got.Values.MarketDays)
	}
	// Only the change is stored, so the other meals still follow the pack.
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		var n int
		err := tx.QueryRow(testkit.Ctx, `select count(*) from meal_slot`).Scan(&n)
		if n != 1 {
			t.Errorf("%d meal times stored, want 1", n)
		}
		return err
	}))
}

func TestOnlyOwnerOrManagerSavesMealSettings(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	for role, want := range map[string]int{"manager": 204, "front_desk": 403, "kitchen": 403, "housekeeping": 403, "revenue": 403} {
		p := w.Member(w.OrgA, &w.A1, role)
		if got := p.Do("PUT", "/api/meals/settings", &w.A1, `{"lateChargePercent":50}`).Status; got != want {
			t.Errorf("%s got %d, want %d", role, got, want)
		}
	}
}

func TestMealSettingsRefuseWhatCannotBeRead(t *testing.T) {
	w := testkit.New(t, meals.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	for _, body := range []string{
		`{"slots":[{"slot":"brunch","from":"09:00","to":"11:00"}]}`,
		`{"slots":[{"slot":"lunch","from":"25:00","to":"14:00"}]}`,
		`{"lateChargePercent":101}`, `{"marketDays":[7]}`, `{"nothing":1}`,
	} {
		owner.Do("PUT", "/api/meals/settings", &w.A1, body).Want(t, 400)
	}
}

func rowsSeen(t *testing.T, w *testkit.World, org uuid.UUID, table string) (n int) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from `+table).Scan(&n)
	}))
	return n
}

func otherOrganizationSeesNothing(t *testing.T, table string) {
	t.Helper()
	w := testkit.New(t, meals.Mount)
	w.Member(w.OrgA, nil, "owner").Do("PUT", "/api/meals/settings", &w.A1, `{"slots":[{"slot":"lunch","from":"12:00","to":"14:30"}]}`).Want(t, 204)
	if a, b := rowsSeen(t, w, w.OrgA, table), rowsSeen(t, w, w.OrgB, table); a != 1 || b != 0 {
		t.Errorf("%s: own organization sees %d, the other %d", table, a, b)
	}
}

func TestMealSlotOtherOrganizationSeesNothing(t *testing.T) {
	otherOrganizationSeesNothing(t, "meal_slot")
}

func TestMealSettingsOtherOrganizationSeesNothing(t *testing.T) {
	otherOrganizationSeesNothing(t, "meal_settings")
}
