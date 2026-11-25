package housekeeping_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"hotelpms/api/internal/db"

	"github.com/jackc/pgx/v5"
)

func TestDoNotDisturbAndRefusedServiceAreSetPerRoomAndDay(t *testing.T) {
	h := newHotel(t, 2)
	room := h.roomID("101")
	path := "/api/housekeeping/holds/" + room
	h.keeper.Do("PUT", path, &h.prop, `{"date":"2026-11-23","hold":"dnd","reason":"Sign on the door"}`).Want(t, 204)
	h.keeper.Do("PUT", "/api/housekeeping/holds/"+h.roomID("102"), &h.prop, `{"date":"2026-11-23","hold":"refused"}`).Want(t, 204)
	// the front desk and the manager see it, with the reason
	h.desk.Do("GET", "/api/housekeeping/holds?date=2026-11-23", &h.prop, "").Want(t, 200, `"hold":"dnd"`, "Sign on the door", `"hold":"refused"`, `"roomNumber":"101"`)
	h.desk.Do("GET", "/api/housekeeping/holds?date=2026-11-24", &h.prop, "").Want(t, 200, "[]")
	h.keeper.Do("PUT", path, &h.prop, `{"date":"2026-11-23","hold":"asleep"}`).Want(t, 400)
	h.keeper.Do("PUT", path, &h.prop, `{"date":"soon","hold":"dnd"}`).Want(t, 400)
	h.keeper.Do("PUT", "/api/housekeeping/holds/"+"0191a2b3-0000-7000-8000-000000000000", &h.prop, `{"date":"2026-11-23","hold":"dnd"}`).Want(t, 404)
	// changing it replaces it; an empty hold takes it away
	h.keeper.Do("PUT", path, &h.prop, `{"date":"2026-11-23","hold":"refused"}`).Want(t, 204)
	h.keeper.Do("PUT", path, &h.prop, `{"date":"2026-11-23","hold":""}`).Want(t, 204)
	r := h.desk.Do("GET", "/api/housekeeping/holds?date=2026-11-23", &h.prop, "").Want(t, 200)
	var list []struct{ RoomNumber, Hold string }
	if err := json.Unmarshal([]byte(r.Body), &list); err != nil || len(list) != 1 || list[0].RoomNumber != "102" {
		t.Fatalf("want only room 102 on hold, got %s", r.Body)
	}
}

func (h *hotel) roomStatus(room string) (s string) {
	h.w.T.Helper()
	must(h.w.T, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select status from room where id = $1`, room).Scan(&s)
	}))
	return
}

func TestInspectionPassSendsTheRoomToCleanAndAFailSendsItBack(t *testing.T) {
	h := newHotel(t, 2)
	room := h.roomID("101")
	path := "/api/rooms/" + room + "/inspection"
	h.keeper.Do("POST", path, &h.prop, `{"failed":[]}`).Want(t, 400, "bad_request") // not waiting for inspection
	set := func(s string) {
		h.keeper.Do("PATCH", "/api/rooms/"+room+"/status", &h.prop, fmt.Sprintf(`{"status":%q}`, s)).Want(t, 204)
	}
	set("inspect")
	h.keeper.Do("POST", path, &h.prop, `{"failed":["chandelier"]}`).Want(t, 400, "bad_request")
	h.keeper.Do("POST", path, &h.prop, `{"failed":["bathroom"],"note":"Mould on the tiles"}`).Want(t, 204)
	if got := h.roomStatus(room); got != "dirty" {
		t.Fatalf("a failed inspection leaves the room %q, want dirty", got)
	}
	set("inspect")
	h.keeper.Do("POST", path, &h.prop, `{"failed":[]}`).Want(t, 204)
	if got := h.roomStatus(room); got != "clean" {
		t.Fatalf("a passed inspection leaves the room %q, want clean", got)
	}
	var n int
	must(t, db.WithOrg(ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select count(*) from audit_log where action = 'room.inspected'`).Scan(&n)
	}))
	if n != 2 {
		t.Fatalf("want 2 inspections in the history, got %d", n)
	}
}
