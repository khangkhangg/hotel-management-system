package housekeeping_test

import (
	"fmt"
	"testing"
)

// A room that is out of sale tonight is not cleaned for a guest, so it is not on anyone's cleaning list.
func TestARoomOutOfSaleTonightHasNoCleaningTask(t *testing.T) {
	h := newHotel(t, 2)
	res := h.stay("101")
	h.desk.Do("POST", "/api/reservations/"+res+"/check-out", &h.prop, "").Want(t, 204)
	if got := h.tasks(h.keeper); len(got) != 1 {
		t.Fatalf("want the task for 101, got %+v", got)
	}
	ticket := idOf(t, h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Ceiling leak"}`, h.roomID("101"))).Want(t, 201))
	h.desk.Do("POST", "/api/maintenance-tickets/"+ticket+"/stop-tonight", &h.prop, "").Want(t, 200)
	if got := h.tasks(h.keeper); len(got) != 0 {
		t.Fatalf("want no tasks for a blocked room, got %+v", got)
	}
}
