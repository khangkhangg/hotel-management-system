package extras_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

const spa = `{"name":"Spa massage","kind":"service","unit":"per_person","price":0,"description":"One hour, in your room or at the spa.","byRequest":true,"needsSlot":true,"leadHours":3,"openFrom":"09:00","openTo":"20:00","maxPerDay":4}`

type serviceRow struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	ByRequest   bool   `json:"byRequest"`
	NeedsSlot   bool   `json:"needsSlot"`
	LeadHours   int    `json:"leadHours"`
	OpenFrom    string `json:"openFrom"`
	OpenTo      string `json:"openTo"`
	MaxPerDay   int    `json:"maxPerDay"`
	Price       int64  `json:"price"`
	HasPhoto    bool   `json:"hasPhoto"`
}

func TestAServiceCanBeFreeAndCarriesItsRules(t *testing.T) {
	h := newHotel(t)
	h.desk.Do("POST", "/api/extras", &h.prop, spa).Want(t, 403)
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, spa).Want(t, 201))
	var rows []serviceRow
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/extras", &h.prop, "").Want(t, 200).Body), &rows))
	if len(rows) != 1 || rows[0].ID != x || !rows[0].ByRequest || !rows[0].NeedsSlot || rows[0].LeadHours != 3 || rows[0].OpenFrom != "09:00" || rows[0].OpenTo != "20:00" || rows[0].MaxPerDay != 4 || rows[0].Price != 0 || rows[0].Description == "" {
		t.Fatalf("service: %+v", rows)
	}
	h.owner.Do("PATCH", "/api/extras/"+x, &h.prop, `{"name":"Thai massage","description":"","openTo":"","maxPerDay":0,"price":500000}`).Want(t, 200)
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/extras", &h.prop, "").Want(t, 200).Body), &rows))
	if rows[0].Description != "" || rows[0].OpenTo != "" || rows[0].MaxPerDay != 0 || rows[0].Price != 500000 || rows[0].OpenFrom != "09:00" {
		t.Fatalf("after patch: %+v", rows)
	}
	h.owner.Do("GET", "/api/extras", &h.prop, "").Want(t, 200, "Thai massage")
}

func TestOnlyAServiceByRequestMayBeFreeOrHaveRules(t *testing.T) {
	h := newHotel(t)
	for _, bad := range []string{
		`{"name":"Free","kind":"service","unit":"each","price":0}`,
		`{"name":"Late","kind":"service","unit":"per_night","price":0,"byRequest":true}`,
		`{"name":"Hours","kind":"service","unit":"each","price":0,"byRequest":true,"openFrom":"20:00","openTo":"09:00"}`,
		`{"name":"Hours","kind":"service","unit":"each","price":0,"byRequest":true,"openFrom":"25:00"}`,
		`{"name":"Cap","kind":"service","unit":"each","price":0,"byRequest":true,"maxPerDay":-1}`,
		`{"name":"Lead","kind":"service","unit":"each","price":0,"byRequest":true,"leadHours":-2}`,
		`{"name":"Long","kind":"service","unit":"each","price":0,"byRequest":true,"description":"` + strings.Repeat("x", 501) + `"}`,
	} {
		h.owner.Do("POST", "/api/extras", &h.prop, bad).Want(t, 400)
	}
}

func TestAFreeServiceNeverLandsOnTheBillByTheOldRoute(t *testing.T) {
	h := newHotel(t)
	res := h.book(t)
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, spa).Want(t, 201))
	h.desk.Do("POST", "/api/reservations/"+res+"/extras", &h.prop, fmt.Sprintf(`{"extraId":%q,"quantity":1}`, x)).Want(t, 400)
}

func TestAServicePhotoIsKeptAndServedToGuests(t *testing.T) {
	h := newHotel(t)
	x := id(t, h.owner.Do("POST", "/api/extras", &h.prop, spa).Want(t, 201))
	png := "\x89PNG\r\n\x1a\n" + strings.Repeat("0", 64)
	h.desk.Do("PUT", "/api/extra-photo/"+x, &h.prop, png).Want(t, 403)
	h.owner.Do("PUT", "/api/extra-photo/"+x, &h.prop, "not an image").Want(t, 400)
	h.owner.Do("PUT", "/api/extra-photo/"+x, &h.prop, strings.Repeat("0", 1<<20+1)).Want(t, 400)
	h.owner.Do("PUT", "/api/extra-photo/"+x, &h.prop, png).Want(t, 204)
	var rows []serviceRow
	testkit.Must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/extras", &h.prop, "").Want(t, 200).Body), &rows))
	if !rows[0].HasPhoto {
		t.Fatalf("no photo flag: %+v", rows)
	}
	got := h.w.Anon("GET", "/api/public/a1/extras/"+x+"/photo", "")
	if got.Status != 200 || got.Body != png {
		t.Fatalf("public photo: %d %q", got.Status, got.Body)
	}
	h.owner.Do("DELETE", "/api/extra-photo/"+x, &h.prop, "").Want(t, 204)
	h.w.Anon("GET", "/api/public/a1/extras/"+x+"/photo", "").Want(t, 404)
}
