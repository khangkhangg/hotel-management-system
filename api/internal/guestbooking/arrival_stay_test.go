package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"hotelpms/api/internal/testkit"
)

func TestTheStayPageShowsTheRoomCardOnlyAfterTheIdentityCheckOnTheArrivalDay(t *testing.T) {
	h := arrivalHotel(t, "arrival_day_after_id")
	code, room := h.stayIn(t)
	var got struct{ Token string }
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", fmt.Sprintf(`{"code":%q,"name":"Pham"}`, code)).Want(t, 200).Body), &got))
	if h.stayView(t, got.Token).Arrival != nil {
		t.Fatal("the stay page showed the door code before the identity was checked")
	}
	h.verify(t, code)
	v := h.stayView(t, got.Token).Arrival
	if v == nil || len(v.Rooms) != 1 || v.Rooms[0].Number != "101" || v.Rooms[0].DoorCode != "4821" {
		t.Fatalf("the stay page lacks the room card: %+v", v)
	}
	h.exec(t, `update reservation set status = 'cancelled' where code = $1`, code)
	if h.stayView(t, got.Token).Arrival != nil {
		t.Fatal("the stay page kept the door code after a cancellation")
	}
}
