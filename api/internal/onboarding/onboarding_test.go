package onboarding_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/onboarding"
	"hotelpms/api/internal/testkit"
)

func TestTheOwnerSavesWhereTheWizardStoppedAndComesBackToIt(t *testing.T) {
	w := testkit.New(t, onboarding.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	// An older hotel never used the wizard: it is not started, so nothing sends its owner there.
	owner.Do("GET", "/api/onboarding", &w.A1, "").Want(t, 200, `"started":false`, `"step":"basics"`, `"done":false`)

	owner.Do("PUT", "/api/onboarding", &w.A1, `{"step":"prices","skipped":["rooms"]}`).Want(t, 204)
	owner.Do("GET", "/api/onboarding", &w.A1, "").Want(t, 200, `"started":true`, `"step":"prices"`, `"skipped":["rooms"]`, `"done":false`)

	// A save that leaves a field out keeps it.
	owner.Do("PUT", "/api/onboarding", &w.A1, `{"done":true}`).Want(t, 204)
	owner.Do("GET", "/api/onboarding", &w.A1, "").Want(t, 200, `"step":"prices"`, `"skipped":["rooms"]`, `"done":true`)
}

func TestAStepOrSkipThatIsNotInTheWizardIsRefused(t *testing.T) {
	w := testkit.New(t, onboarding.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	owner.Do("PUT", "/api/onboarding", &w.A1, `{"step":"launch-rockets"}`).Want(t, 400)
	owner.Do("PUT", "/api/onboarding", &w.A1, `{"skipped":["rooms","nope"]}`).Want(t, 400)
}

func TestOnlyTheOwnerReadsOrChangesIt(t *testing.T) {
	w := testkit.New(t, onboarding.Mount)
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	mgr.Do("GET", "/api/onboarding", &w.A1, "").Want(t, 403)
	mgr.Do("PUT", "/api/onboarding", &w.A1, `{"step":"rooms"}`).Want(t, 403)
}

func TestAnotherHotelDoesNotSeeTheProgress(t *testing.T) {
	w := testkit.New(t, onboarding.Mount)
	w.Member(w.OrgA, nil, "owner").Do("PUT", "/api/onboarding", &w.A1, `{"step":"payments"}`).Want(t, 204)
	w.Member(w.OrgB, nil, "owner").Do("GET", "/api/onboarding", &w.B1, "").Want(t, 200, `"started":false`)
}

func TestStartMakesTheRowANewHotelOpensTheWizardFrom(t *testing.T) {
	w := testkit.New(t, onboarding.Mount)
	err := db.WithOrg(context.Background(), w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return onboarding.Start(context.Background(), tx, w.OrgA, w.A2, w.Now)
	})
	if err != nil {
		t.Fatal(err)
	}
	w.Member(w.OrgA, nil, "owner").Do("GET", "/api/onboarding", &w.A2, "").Want(t, 200, `"started":true`, `"done":false`)
}
