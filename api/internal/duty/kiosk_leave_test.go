package duty_test

import (
	"testing"

	"hotelpms/api/internal/testkit"
)

// Typing an app address on the desk tablet opened the signed-in person's app, so the server now holds the session in the kiosk until a PIN.
func TestKioskModeHoldsTheSessionUntilAPINLeavesIt(t *testing.T) {
	w := world(t)
	mgr, desk, other := member(w, "manager"), member(w, "front_desk"), member(w, "housekeeping")
	for id, pin := range map[string]string{mgr.ID.String(): "1111", desk.ID.String(): "2222", other.ID.String(): "3333"} {
		mgr.Do("PUT", "/api/duty/staff/"+id+"/pin", &w.A1, `{"pin":"`+pin+`"}`).Want(t, 204)
	}
	enter := func() {
		desk.Do("POST", "/api/duty/kiosk/enter", &w.A1, "{}").Want(t, 204)
		desk.Do("GET", "/api/duty/week", &w.A1, "").Want(t, 403, "kiosk_locked")
		desk.Do("GET", "/api/duty/kiosk", &w.A1, "").Want(t, 200)
	}
	leave := func(id, pin string) testkit.Reply {
		return desk.Do("POST", "/api/duty/kiosk/leave", &w.A1, `{"userId":"`+id+`","pin":"`+pin+`"}`)
	}
	enter()
	leave(other.ID.String(), "3333").Want(t, 403, "bad_pin") // another person who is no manager
	leave(desk.ID.String(), "0000").Want(t, 403, "bad_pin")
	desk.Do("GET", "/api/duty/week", &w.A1, "").Want(t, 403, "kiosk_locked")
	leave(desk.ID.String(), "2222").Want(t, 204)
	desk.Do("GET", "/api/duty/week", &w.A1, "").Want(t, 200)
	enter()
	leave(mgr.ID.String(), "1111").Want(t, 204)
	enter()
	for range 5 {
		leave(mgr.ID.String(), "0000")
	}
	leave(mgr.ID.String(), "1111").Want(t, 429, "pin_locked")
}
