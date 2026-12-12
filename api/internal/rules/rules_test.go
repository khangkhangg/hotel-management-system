package rules_test

import (
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/db"
	"strings"
	"testing"

	"hotelpms/api/internal/rules"
	"hotelpms/api/internal/testkit"
)

// Any country can be chosen. Only a checked one is marked verified.
func TestAnyCountryCanBeChosen(t *testing.T) {
	w := testkit.New(t, rules.Mount)
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	owner := w.Member(w.OrgA, nil, "owner")

	for _, c := range []string{"IN", "US", "GB", "ES", "AE"} {
		owner.Do("PUT", "/api/rules", &w.A1, `{"country":"`+c+`","vatPercent":18}`).Want(t, 204)
	}
	for _, c := range []string{"", "XX", "ZZ", "EU", "UK", "us", "USA"} {
		owner.Do("PUT", "/api/rules", &w.A1, `{"country":"`+c+`","vatPercent":18}`).Want(t, 400)
	}
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":101}`).Want(t, 400)
	mgr.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":10}`).Want(t, 403)
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":8}`).Want(t, 204)
	got := owner.Do("GET", "/api/rules", &w.A1, "").Want(t, 200, `"country":"VN"`, `"vatPercent":8`).Body
	for _, want := range []string{`{"country":"US","verified":false}`, `{"country":"AE","verified":false}`, `{"country":"VN","verified":true}`} {
		if !strings.Contains(got, want) {
			t.Fatalf("country list lacks %s: %s", want, got)
		}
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

// A manager can read the rules and ask the owner for a change; only the owner answers.
func TestManagerAsksAndOwnerAnswers(t *testing.T) {
	w := testkit.New(t, rules.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	other := w.Member(w.OrgB, nil, "owner")
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":8}`).Want(t, 204)

	mgr.Do("GET", "/api/rules", &w.A1, "").Want(t, 200, `"vatPercent":8`)
	desk.Do("GET", "/api/rules", &w.A1, "").Want(t, 403)
	desk.Do("POST", "/api/rules/requests", &w.A1, `{"note":"VAT is 10"}`).Want(t, 403)
	mgr.Do("POST", "/api/rules/requests", &w.A1, `{"note":"  "}`).Want(t, 400)
	mgr.Do("POST", "/api/rules/requests", &w.A1, `{"note":"`+strings.Repeat("x", 501)+`"}`).Want(t, 400)
	made := mgr.Do("POST", "/api/rules/requests", &w.A1, `{"note":"Please set VAT to 10"}`).Want(t, 201)
	var id struct{ ID string }
	if err := json.Unmarshal([]byte(made.Body), &id); err != nil || id.ID == "" {
		t.Fatalf("no id: %s", made.Body)
	}

	owner.Do("GET", "/api/rules/requests", &w.A1, "").Want(t, 200, "Please set VAT to 10", `"status":"open"`)
	other.Do("GET", "/api/rules/requests", &w.B1, "").Want(t, 200, "[]") // another organization sees none
	other.Do("PUT", "/api/rules/requests/"+id.ID, &w.B1, `{"status":"done"}`).Want(t, 404)
	mgr.Do("PUT", "/api/rules/requests/"+id.ID, &w.A1, `{"status":"done"}`).Want(t, 403)
	owner.Do("PUT", "/api/rules/requests/"+id.ID, &w.A1, `{"status":"open"}`).Want(t, 400)
	owner.Do("PUT", "/api/rules/requests/"+id.ID, &w.A1, `{"status":"declined"}`).Want(t, 204)
	owner.Do("PUT", "/api/rules/requests/"+id.ID, &w.A1, `{"status":"done"}`).Want(t, 409) // already answered
	mgr.Do("GET", "/api/rules/requests", &w.A1, "").Want(t, 200, `"status":"declined"`)
}

// Guests are charged the property's rate, so Hotel rules must read and write that one.
func TestRulesVATIsTheRateGuestsAreCharged(t *testing.T) {
	w := testkit.New(t, rules.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	owner.Do("GET", "/api/rules", &w.A1, "").Want(t, 200, `"vatPercent":8`)
	owner.Do("PUT", "/api/rules", &w.A1, `{"country":"VN","vatPercent":10}`).Want(t, 204)
	var charged int
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select vat_percent from property where id = $1`, w.A1).Scan(&charged)
	}))
	if charged != 10 {
		t.Fatalf("guests are charged %d%%, the rules say 10%%", charged)
	}
}
