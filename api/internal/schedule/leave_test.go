package schedule_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"hotelpms/api/internal/duty"
	"hotelpms/api/internal/schedule"
	"hotelpms/api/internal/testkit"
)

// Duty and the schedule show one leave record: a leave asked in one is in the other.
func TestLeaveIsOneRecord(t *testing.T) {
	w := testkit.New(t, schedule.Mount, duty.Mount)
	tuan := w.Member(w.OrgA, &w.A1, "housekeeping")
	mgr := w.Member(w.OrgA, &w.A1, "manager")

	// Asked through duty (phone), seen and decided in the schedule.
	tuan.Do("POST", "/api/duty/leave", &w.A1, `{"day":"2026-12-03","halfDay":true,"reason":"Family"}`).Want(t, http.StatusCreated)
	var list struct {
		Leave []struct {
			ID    uuid.UUID `json:"id"`
			State string    `json:"state"`
		} `json:"leave"`
	}
	decode(t, mgr.Do("GET", "/api/schedule/leave", &w.A1, "").Want(t, http.StatusOK, `"firstDay":"2026-12-03"`, `"note":"Family"`).Body, &list)
	mgr.Do("POST", "/api/schedule/leave/"+list.Leave[0].ID.String()+"/approve", &w.A1, `{}`).Want(t, http.StatusOK)
	tuan.Do("GET", "/api/duty/leave", &w.A1, "").Want(t, http.StatusOK, `"state":"approved"`, `"halfDay":true`)

	// Asked through the schedule, seen on the phone.
	tuan.Do("POST", "/api/schedule/leave", &w.A1, fmt.Sprintf(`{"firstDay":%q,"lastDay":%q,"note":"Trip"}`, "2026-12-10", "2026-12-12")).Want(t, http.StatusCreated)
	tuan.Do("GET", "/api/duty/leave", &w.A1, "").Want(t, http.StatusOK, `"reason":"Trip"`, `"state":"pending"`)
}
