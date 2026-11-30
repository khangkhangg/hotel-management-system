package staff_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/staff"
	"hotelpms/api/internal/testkit"
)

// Pay rates belong to the owner: a manager gets 403, and no manager response carries pay.
func TestManagerResponseNeverHasPay(t *testing.T) {
	w := testkit.New(t, staff.Mount)
	owner := w.Member(w.OrgA, nil, "owner")
	mgr := w.Member(w.OrgA, &w.A1, "manager")
	tuan := w.Member(w.OrgA, &w.A1, "housekeeping")
	path := fmt.Sprintf("/api/staff/%s/pay", tuan.ID)

	mgr.Do("GET", path, &w.A1, "").Want(t, 403)
	mgr.Do("PUT", path, &w.A1, `{"hourlyPay":4500000}`).Want(t, 403)
	owner.Do("PUT", path, &w.A1, `{"hourlyPay":4500000}`).Want(t, 204)
	owner.Do("GET", path, &w.A1, "").Want(t, 200, `"hourlyPay":4500000`)
	// Profit reads profit_pay_rate, so the pay set here has to land there
	stored := func() (rate int64) {
		testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
			return tx.QueryRow(testkit.Ctx, `select coalesce(sum(rate), 0)::bigint from profit_pay_rate where property_id = $1 and user_id = $2`, w.A1, tuan.ID).Scan(&rate)
		}))
		return rate
	}
	if got := stored(); got != 4500000 {
		t.Fatalf("Profit sees %d", got)
	}
	owner.Do("PUT", path, &w.A1, `{"hourlyPay":0}`).Want(t, 204)
	if got := stored(); got != 0 {
		t.Fatalf("cleared pay still %d", got)
	}
	outsider := w.Member(w.OrgB, &w.B1, "housekeeping")
	owner.Do("PUT", fmt.Sprintf("/api/staff/%s/pay", outsider.ID), &w.A1, `{"hourlyPay":1}`).Want(t, 404)
	if b := string(mgr.Do("GET", "/api/staff", &w.A1, "").Want(t, 200).Body); strings.Contains(strings.ToLower(b), "pay") {
		t.Fatal(b)
	}
	owner.Do("PUT", path, &w.A1, `{"hourlyPay":-1}`).Want(t, 400)
}
