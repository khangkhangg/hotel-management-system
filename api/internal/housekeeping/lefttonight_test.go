package housekeeping_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Issues-stop-tonight: the desk is told how many rooms of the type are left to sell tonight.
func TestStopSellingTonightSaysHowManyOfTheTypeAreLeft(t *testing.T) {
	h := newHotel(t, 3)
	r := h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Safe will not lock"}`, h.roomID("101")))
	r.Want(t, 201)
	ticket := idOf(t, r)
	res := h.desk.Do("POST", "/api/maintenance-tickets/"+ticket+"/stop-tonight", &h.prop, "")
	res.Want(t, 200)
	var got struct {
		RoomType string `json:"roomType"`
		Before   int    `json:"before"`
		After    int    `json:"after"`
	}
	must(t, json.Unmarshal([]byte(res.Body), &got))
	if got.RoomType != "Deluxe" || got.Before != 3 || got.After != 2 {
		t.Fatalf("left tonight = %+v, want Deluxe 3 to 2", got)
	}
}

// Issues-housekeeping: a housekeeper sees only the problems they reported, the manager sees all.
func TestAHousekeeperSeesOnlyTheProblemsTheyReported(t *testing.T) {
	h := newHotel(t, 3)
	other := h.w.Member(h.w.OrgA, &h.w.A1, "housekeeping")
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Mine"}`, h.roomID("101"))).Want(t, 201)
	other.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Theirs"}`, h.roomID("102"))).Want(t, 201)
	if n := strings.Count(h.keeper.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200).Body, `"description":`); n != 1 {
		t.Fatalf("housekeeper sees %d problems, want 1", n)
	}
	if n := strings.Count(h.mgr.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200).Body, `"description":`); n != 2 {
		t.Fatalf("manager sees %d problems, want 2", n)
	}
}
