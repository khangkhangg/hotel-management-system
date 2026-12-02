package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

type roomCard struct {
	RoomID string `json:"roomId"`
	Number string `json:"number"`
	Code   string `json:"code"`
	URL    string `json:"url"`
}

type roomCards struct {
	Hotel string     `json:"hotel"`
	Rooms []roomCard `json:"rooms"`
}

func (h *hotel) cards(t *testing.T) roomCards {
	t.Helper()
	var c roomCards
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/room-qr", h.prop, "").Want(t, 200).Body), &c))
	return c
}

// stayIn books a stay that covers today and puts it in the first room.
func (h *hotel) stayIn(t *testing.T) (code string, room roomCard) {
	t.Helper()
	code = h.book(t, "hotel", "2026-11-23", "2026-11-25").Code
	room = h.cards(t).Rooms[0]
	res := h.row(t, `select id::text from reservation where code = $1`, code)
	h.mgr.Do("POST", "/api/reservations/"+res+"/assign", h.prop, fmt.Sprintf(`{"roomId":%q}`, room.RoomID)).Want(t, 204)
	return code, room
}

func TestEachRoomHasOneStableShortCodeForItsQR(t *testing.T) {
	h := newHotel(t, 2)
	h.w.Anon("GET", "/api/room-qr", "").Want(t, 401)
	a, b := h.cards(t), h.cards(t)
	if len(a.Rooms) != 2 || a.Rooms[0].Code == a.Rooms[1].Code || len(a.Rooms[0].Code) != 10 || a.Rooms[0].Code != b.Rooms[0].Code {
		t.Fatalf("codes: %+v %+v", a, b)
	}
	if a.Hotel == "" || !strings.HasSuffix(a.Rooms[0].URL, "/stay/"+a.Rooms[0].Code) {
		t.Fatalf("card: %+v", a)
	}
	h.w.Anon("GET", "/api/stay/"+a.Rooms[0].Code, "").Want(t, 200, `"room":"101"`, a.Hotel)
	h.w.Anon("GET", "/api/stay/nothere123", "").Want(t, 404)
}

func TestAGuestProvesTheStayWithCodeAndLastName(t *testing.T) {
	h := newHotel(t, 2)
	code, room := h.stayIn(t)
	h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", fmt.Sprintf(`{"code":%q,"name":"Pham"}`, code)).Want(t, 200, `"token"`)
	h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", fmt.Sprintf(`{"code":%q,"name":" pham "}`, code)).Want(t, 200)
	for _, body := range []string{
		fmt.Sprintf(`{"code":%q,"name":"Nguyen"}`, code),
		fmt.Sprintf(`{"code":%q,"name":""}`, code),
		`{"code":"ZZZZZZ","name":"Pham"}`,
	} {
		h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", body).Want(t, 404)
	}
	// The other room is not this guest's room.
	other := h.cards(t).Rooms[1]
	h.w.Anon("POST", "/api/stay/"+other.Code+"/enter", fmt.Sprintf(`{"code":%q,"name":"Pham"}`, code)).Want(t, 404)
}

func TestTheStayTokenOpensTheManageEndpointsAndTheManageTokenOpensTheStay(t *testing.T) {
	h := newHotel(t, 1)
	code, room := h.stayIn(t)
	var got struct{ Token, Slug string }
	testkit.Must(t, json.Unmarshal([]byte(h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", fmt.Sprintf(`{"code":%q,"name":"Pham"}`, code)).Body), &got))
	if got.Slug != "a1" {
		t.Fatalf("slug %q", got.Slug)
	}
	h.w.Anon("GET", "/api/manage/"+got.Token, "").Want(t, 200, code)
	h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", fmt.Sprintf(`{"token":%q}`, got.Token)).Want(t, 200, `"token"`)
	h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", `{"token":"x.y"}`).Want(t, 404)
}

func TestAStayThatDoesNotCoverTodayCannotEnter(t *testing.T) {
	h := newHotel(t, 1)
	code := h.book(t, "hotel", "2026-12-10", "2026-12-12").Code
	room := h.cards(t).Rooms[0]
	res := h.row(t, `select id::text from reservation where code = $1`, code)
	h.mgr.Do("POST", "/api/reservations/"+res+"/assign", h.prop, fmt.Sprintf(`{"roomId":%q}`, room.RoomID)).Want(t, 204)
	h.w.Anon("POST", "/api/stay/"+room.Code+"/enter", fmt.Sprintf(`{"code":%q,"name":"Pham"}`, code)).Want(t, 404)
}
