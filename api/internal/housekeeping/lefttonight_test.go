package housekeeping_test

import (
	"encoding/json"
	"fmt"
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
