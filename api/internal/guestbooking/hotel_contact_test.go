package guestbooking_test

import (
	"strings"
	"testing"
)

func TestTheOwnerSetsTheAddressMapWhatsAppAndCheckOutTheGuestPageShows(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("GET", "/api/public-contact", h.prop, "").Want(t, 200, `"checkOut":""`)
	h.mgr.Do("PUT", "/api/public-contact", h.prop, `{"checkOut":"11:00"}`).Want(t, 403)
	// Each bad value is refused and nothing is saved.
	for _, bad := range []string{
		`{"checkOut":"25:00"}`,
		`{"whatsapp":"call me"}`,
		`{"mapLink":"javascript:alert(1)"}`,
		`{"mapLink":"not a point"}`,
		`{"address":"` + strings.Repeat("a", 301) + `"}`,
	} {
		h.owner.Do("PUT", "/api/public-contact", h.prop, bad).Want(t, 400)
	}
	ok := `{"address":"12 Le Loi, District 1","mapLink":"https://maps.example/inn","phone":"+84 28 1234 5678","email":"hello@inn.example","whatsapp":"+84 90 123 4567","checkIn":"14:00","checkOut":"11:00"}`
	h.owner.Do("PUT", "/api/public-contact", h.prop, ok).Want(t, 204)
	h.owner.Do("GET", "/api/public-contact", h.prop, "").Want(t, 200, `"address":"12 Le Loi, District 1"`, `"mapLink":"https://maps.example/inn"`, `"whatsapp":"+84 90 123 4567"`, `"checkOut":"11:00"`)
	// The public info shows them to guests.
	h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, `"checkOut":"11:00"`, `"whatsapp":"+84 90 123 4567"`, `"mapLink":"https://maps.example/inn"`)
	// A map point is accepted as latitude and longitude.
	h.owner.Do("PUT", "/api/public-contact", h.prop, `{"mapLink":"10.7769, 106.7009"}`).Want(t, 204)
	h.owner.Do("GET", "/api/public-contact", h.prop, "").Want(t, 200, `"mapLink":"10.7769, 106.7009"`)
}

func TestAPartialContactSaveKeepsTheOtherFields(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("PUT", "/api/public-contact", h.prop, `{"phone":"+84 28","email":"","checkIn":"14:00","checkOut":"11:00","whatsapp":"+84 90 1"}`).Want(t, 204)
	// The booking-site footer sends only the phone and the email.
	h.owner.Do("PUT", "/api/public-contact", h.prop, `{"phone":"+84 29","email":""}`).Want(t, 204)
	h.owner.Do("GET", "/api/public-contact", h.prop, "").Want(t, 200, `"phone":"+84 29"`, `"checkIn":"14:00"`, `"checkOut":"11:00"`, `"whatsapp":"+84 90 1"`)
}

func TestTheOwnerSetsDistancesAndDeskHoursAndGuestsSeeThem(t *testing.T) {
	h := newHotel(t, 1)
	for _, bad := range []string{
		`{"distances":[{"label":"","amount":5,"unit":"km"}]}`,
		`{"distances":[{"label":"Airport","amount":-1,"unit":"km"}]}`,
		`{"distances":[{"label":"Airport","amount":5,"unit":"mi"}]}`,
		`{"deskHours":"` + strings.Repeat("a", 61) + `"}`,
	} {
		h.owner.Do("PUT", "/api/public-contact", h.prop, bad).Want(t, 400)
	}
	h.owner.Do("PUT", "/api/public-contact", h.prop, `{"distances":[{"label":"Airport","amount":12.5,"unit":"km"},{"label":"Beach","amount":5,"unit":"min"}],"deskHours":"Open 24 hours"}`).Want(t, 204)
	h.owner.Do("GET", "/api/public-contact", h.prop, "").Want(t, 200, `"label":"Airport"`, `"amount":12.5`, `"unit":"min"`, `"deskHours":"Open 24 hours"`)
	h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, `"label":"Beach"`, `"deskHours":"Open 24 hours"`)
	// A save that leaves them out keeps them; an empty list clears them.
	h.owner.Do("PUT", "/api/public-contact", h.prop, `{"phone":"+84 1"}`).Want(t, 204)
	h.owner.Do("GET", "/api/public-contact", h.prop, "").Want(t, 200, `"label":"Airport"`)
	h.owner.Do("PUT", "/api/public-contact", h.prop, `{"distances":[]}`).Want(t, 204)
	h.owner.Do("GET", "/api/public-contact", h.prop, "").Want(t, 200, `"distances":[]`)
}
