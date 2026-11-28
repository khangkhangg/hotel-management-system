package staff_test

import (
	"fmt"
	"strings"
	"testing"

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
	owner.Do("PUT", path, nil, `{"hourlyPay":4500000}`).Want(t, 204)
	owner.Do("GET", path, nil, "").Want(t, 200, `"hourlyPay":4500000`)
	if b := string(mgr.Do("GET", "/api/staff", &w.A1, "").Want(t, 200).Body); strings.Contains(strings.ToLower(b), "pay") {
		t.Fatal(b)
	}
	owner.Do("PUT", path, nil, `{"hourlyPay":-1}`).Want(t, 400)
}
