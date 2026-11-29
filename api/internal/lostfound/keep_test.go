package lostfound_test

import "testing"

func TestKeepUntilDefaultsTo30DaysAndValuablesTo90(t *testing.T) {
	h := newHotel(t)
	h.keeper.Do("POST", "/api/lost-items", &h.prop, `{"description":"Umbrella","foundOn":"2026-11-22"}`).Want(t, 201, `"keepUntil":"2026-12-22"`)
	h.keeper.Do("POST", "/api/lost-items", &h.prop, `{"description":"Gold ring","location":"Safe 1","foundOn":"2026-11-22","valuable":true}`).Want(t, 201, `"keepUntil":"2027-02-20"`)
	h.desk.Do("GET", "/api/lost-items", &h.prop, "").Want(t, 200, `"valuable":true`)
}

func TestHandingToPoliceNeedsTheRecordNumber(t *testing.T) {
	h := newHotel(t)
	id := idOf(t, h.keeper.Do("POST", "/api/lost-items", &h.prop, `{"description":"Jacket","foundOn":"2026-10-19"}`).Want(t, 201))
	h.keeper.Do("PUT", "/api/lost-items/"+id, &h.prop, `{"description":"Jacket","foundOn":"2026-10-19","status":"handed"}`).Want(t, 400)
	h.keeper.Do("PUT", "/api/lost-items/"+id, &h.prop, `{"description":"Jacket","foundOn":"2026-10-19","status":"handed","policeRecord":"BB-4411"}`).Want(t, 200, `"status":"handed"`)
	h.desk.Do("GET", "/api/lost-items", &h.prop, "").Want(t, 200, "BB-4411")
}

func TestGivingBackAValuableNeedsTheIDCheck(t *testing.T) {
	h := newHotel(t)
	id := idOf(t, h.keeper.Do("POST", "/api/lost-items", &h.prop, `{"description":"Ring","location":"Safe 1","foundOn":"2026-11-15","valuable":true}`).Want(t, 201))
	body := `{"description":"Ring","foundOn":"2026-11-15","valuable":true,"status":"returned","ownerName":"Pia Novak"`
	h.mgr.Do("PUT", "/api/lost-items/"+id, &h.prop, body+`}`).Want(t, 400)
	h.mgr.Do("PUT", "/api/lost-items/"+id, &h.prop, body+`,"idChecked":true}`).Want(t, 200, `"status":"returned"`)
}
