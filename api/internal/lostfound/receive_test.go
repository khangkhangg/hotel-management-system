package lostfound_test

import "testing"

func TestAValuableNeedsASafeLocationAndNamesWhoReceivedIt(t *testing.T) {
	h := newHotel(t)
	h.keeper.Do("POST", "/api/lost-items", &h.prop, `{"description":"Ring","foundOn":"2026-11-22","valuable":true}`).Want(t, 400, "bad_request")
	h.keeper.Do("POST", "/api/lost-items", &h.prop, `{"description":"Ring","location":"Safe 1","foundOn":"2026-11-22","valuable":true}`).Want(t, 201, `"receivedBy":"`+h.keeper.Name+`"`)
	h.desk.Do("GET", "/api/lost-items", &h.prop, "").Want(t, 200, `"receivedBy":"`+h.keeper.Name+`"`)
	// a plain item can be logged with no place
	h.keeper.Do("POST", "/api/lost-items", &h.prop, `{"description":"Umbrella","foundOn":"2026-11-22"}`).Want(t, 201)
}
