package guestbooking_test

import "testing"

func TestForgetCanBeTurnedOffByTheOwner(t *testing.T) {
	h := newHotel(t, 1)
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	gid := guestOf(t, h, m.Code)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")

	desk.Do("GET", "/api/guests/settings", h.prop, "").Want(t, 403)
	h.mgr.Do("GET", "/api/guests/settings", h.prop, "").Want(t, 200, `"forgetEnabled":true`)
	h.mgr.Do("PUT", "/api/guests/settings", h.prop, `{"forgetEnabled":false}`).Want(t, 403)
	h.owner.Do("PUT", "/api/guests/settings", h.prop, `{"forgetEnabled":false}`).Want(t, 204)
	h.mgr.Do("GET", "/api/guests/settings", h.prop, "").Want(t, 200, `"forgetEnabled":false`)

	h.mgr.Do("POST", "/api/guests/"+gid+"/forget", h.prop, "").Want(t, 403, "forget_off")
	if n := h.row(t, `select count(*)::text from guest where id = $1 and name = 'Former guest'`, gid); n != "0" {
		t.Fatalf("a guest was forgotten while forgetting was off")
	}
	h.owner.Do("PUT", "/api/guests/settings", h.prop, `{"forgetEnabled":true}`).Want(t, 204)
	h.mgr.Do("POST", "/api/guests/"+gid+"/forget", h.prop, "").Want(t, 204)
}

func TestForgetSettingBelongsToOneOrganization(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("PUT", "/api/guests/settings", h.prop, `{"forgetEnabled":false}`).Want(t, 204)
	other := h.w.Member(h.w.OrgB, nil, "owner")
	other.Do("GET", "/api/guests/settings", &h.w.B1, "").Want(t, 200, `"forgetEnabled":true`)
}
