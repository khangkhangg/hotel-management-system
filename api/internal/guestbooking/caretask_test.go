package guestbooking_test

import (
	"testing"
)

func TestCareNeedsBecomeAHousekeepingTaskForTheGuestsRoom(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	keeper := h.w.Member(h.w.OrgA, h.prop, "housekeeping")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	gid := guestOf(t, h, m.Code)
	id := stayID(t, h, m.Code)

	// Nothing to pass on yet, and no room yet.
	desk.Do("POST", "/api/guests/"+gid+"/care-task", h.prop, "").Want(t, 400, "no_care_needs")
	desk.Do("PATCH", "/api/guests/"+gid, h.prop, `{"careNeeds":"Feather-free pillows"}`).Want(t, 204)
	desk.Do("POST", "/api/guests/"+gid+"/care-task", h.prop, "").Want(t, 409, "no_room_yet")

	room := h.row(t, `select id::text from room where number = '101'`)
	desk.Do("POST", "/api/reservations/"+id+"/assign", h.prop, `{"roomId":"`+room+`"}`).Want(t, 204)
	keeper.Do("POST", "/api/guests/"+gid+"/care-task", h.prop, "").Want(t, 403)
	desk.Do("POST", "/api/guests/"+gid+"/care-task", h.prop, "").Want(t, 201, `"roomNumber":"101"`, `"date":"2026-12-10"`)
	if got := h.row(t, `select note from housekeeping_task where room_id = $1::uuid and kind = 'other'`, room); got != "Feather-free pillows" {
		t.Fatalf("the task note is %q", got)
	}

	// Asking again after the needs changed updates the one open task; it never makes a second.
	desk.Do("PATCH", "/api/guests/"+gid, h.prop, `{"careNeeds":"Extra towels"}`).Want(t, 204)
	desk.Do("POST", "/api/guests/"+gid+"/care-task", h.prop, "").Want(t, 201)
	if got := h.row(t, `select count(*)::text || ' ' || max(note) from housekeeping_task where room_id = $1::uuid and kind = 'other'`, room); got != "1 Extra towels" {
		t.Fatalf("tasks and note: %q", got)
	}
	if h.row(t, `select count(*)::text from audit_log where action = 'guest.care_task'`) == "0" {
		t.Fatal("making the task was not logged")
	}
}
