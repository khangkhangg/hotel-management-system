package booking_test

import (
	"fmt"
	"strings"
	"testing"
)

func TestFreeRoomsListsOnlyReadyRoomsNoOtherStayHolds(t *testing.T) {
	h := newHotel(t, 3)
	for number, status := range map[string]string{"101": "clean", "102": "clean", "103": "dirty"} {
		h.setRoomStatus(number, status)
	}
	holder := newID(t, h.book(h.desk, "2026-12-10", "2026-12-12", "").Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+holder.ID+"/assign", &h.property, fmt.Sprintf(`{"roomId":%q}`, h.roomID("101"))).Want(t, 204)
	b := newID(t, h.book(h.desk, "2026-12-11", "2026-12-13", "").Want(t, 201))
	got := h.desk.Do("GET", "/api/reservations/"+b.ID+"/free-rooms", &h.property, "").Want(t, 200)
	if !strings.Contains(got.Body, `"number":"102"`) {
		t.Fatalf("the free clean room is missing: %s", got.Body)
	}
	if strings.Contains(got.Body, `"number":"101"`) || strings.Contains(got.Body, `"number":"103"`) {
		t.Fatalf("a held room or a dirty room was offered: %s", got.Body)
	}
}

func TestFreeRoomsOffersCleanRoomsBeforeRoomsToInspect(t *testing.T) {
	h := newHotel(t, 2)
	h.setRoomStatus("101", "inspect")
	h.setRoomStatus("102", "clean")
	b := newID(t, h.book(h.desk, "2026-12-11", "2026-12-13", "").Want(t, 201))
	got := h.desk.Do("GET", "/api/reservations/"+b.ID+"/free-rooms", &h.property, "").Want(t, 200)
	if strings.Index(got.Body, `"number":"102"`) > strings.Index(got.Body, `"number":"101"`) {
		t.Fatalf("a room to inspect came before a clean room: %s", got.Body)
	}
}
