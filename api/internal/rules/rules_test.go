package rules_test

import (
	"strings"
	"testing"

	"hotelpms/api/internal/rules"
	"hotelpms/api/internal/testkit"
)

// Only a country whose rules were checked can be chosen; the others are listed but refused.
func TestRulesCountryNeedsVerifiedPack(t *testing.T) {
	w := testkit.New(t, rules.Mount)
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	owner := w.Member(w.OrgA, nil, "owner")

	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"IN","vatPercent":18}`).Want(t, 422)
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"XX","vatPercent":18}`).Want(t, 400)
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":101}`).Want(t, 400)
	mgr.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":10}`).Want(t, 403)
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":8}`).Want(t, 204)
	got := owner.Do("GET", "/api/rules", &w.A1, "").Want(t, 200, `"country":"VN"`, `"vatPercent":8`).Body
	if !strings.Contains(got, `{"country":"IN","verified":false}`) || !strings.Contains(got, `{"country":"VN","verified":true}`) {
		t.Fatalf("pack list: %s", got)
	}
}

func TestHotelRulesOfAnotherOrganizationAreInvisible(t *testing.T) {
	w := testkit.New(t, rules.Mount)
	a := w.Member(w.OrgA, nil, "owner")
	b := w.Member(w.OrgB, nil, "owner")
	a.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":8}`).Want(t, 204)
	if got := b.Do("GET", "/api/rules", &w.B1, "").Want(t, 200).Body; strings.Contains(got, `"VN","vatPercent"`) || !strings.Contains(got, `"country":""`) {
		t.Fatalf("org B sees org A rules: %s", got)
	}
}
