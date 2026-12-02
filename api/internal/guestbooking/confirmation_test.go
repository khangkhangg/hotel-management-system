package guestbooking_test

import (
	"strings"
	"testing"
)

const logoPNG = "iVBORw0KGgoAAAANSUhEUgAAAEAAAABACAYAAACqaXHeAAAAJ0lEQVR4nO3BAQ0AAADCoPdPbQ43oAAAAAAAAAAAAAAAAAAAAIDODUBAAAENBzWNAAAAAElFTkSuQmCC"

func TestTheConfirmationMailNamesTheHotelAndCarriesTheLinks(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("PUT", "/api/site/name", h.prop, `{"name":"Riverside Group","displayName":"The Riverside"}`).Want(t, 204)
	h.owner.Do("POST", "/api/site/photos", h.prop, `{"kind":"logo","caption":"","data":"`+logoPNG+`"}`).Want(t, 201)
	n := len(h.w.Mail.Sent())
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	sent := h.w.Mail.Sent()
	if len(sent) != n+1 {
		t.Fatalf("%d mails", len(sent)-n)
	}
	x := sent[n]
	for _, want := range []string{"The Riverside", "2026-12-10", "2026-12-12", "Deluxe", m.Code, "/manage?token=", "/book/a1/terms"} {
		if !strings.Contains(x.Text, want) || !strings.Contains(x.HTML, want) {
			t.Errorf("%q is missing from text or html:\n%s\n%s", want, x.Text, x.HTML)
		}
	}
	if !strings.Contains(x.HTML, `<img`) || !strings.Contains(x.HTML, `alt="The Riverside"`) || !strings.Contains(x.HTML, "max-width:200px") || strings.Contains(x.Text, "<") {
		t.Errorf("logo or text fallback is wrong:\n%s\n%s", x.Text, x.HTML)
	}
}

func TestTheConfirmationMailHasNoLogoTagWhenThereIsNoLogo(t *testing.T) {
	h := newHotel(t, 1)
	n := len(h.w.Mail.Sent())
	h.book(t, "hotel", "2026-12-10", "2026-12-12")
	if x := h.w.Mail.Sent()[n]; strings.Contains(x.HTML, "<img") {
		t.Fatal(x.HTML)
	}
}
