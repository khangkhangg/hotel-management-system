package guestbooking_test

import (
	"strings"
	"testing"
	"time"
)

// lastMail books a stay for a guest who speaks locale and returns the confirmation mail text and subject.
func (h *hotel) confirmationIn(t *testing.T, locale string) (subject, text, html string) {
	t.Helper()
	// a guest keeps the language of their first booking, so each language books as another guest
	body := strings.NewReplacer(`"locale":"en"`, `"locale":"`+locale+`"`, `mai@hotel.com`, `mai-`+locale+`@hotel.com`).Replace(h.booking("hotel", "2026-12-10", "2026-12-12"))
	n := len(h.w.Mail.Sent())
	h.w.Anon("POST", "/api/public/a1/bookings", body).Want(t, 201)
	sent := h.w.Mail.Sent()
	if len(sent) != n+1 {
		t.Fatalf("%d mails, want 1", len(sent)-n)
	}
	m := sent[n]
	return m.Subject, m.Text, m.HTML
}

func TestTheConfirmationMailIsInTheGuestLanguageAndWritesTheTotalAsMoney(t *testing.T) {
	h := newHotel(t, 3)
	_, text, _ := h.confirmationIn(t, "en")
	if !strings.Contains(text, "Total: $200.00") || strings.Contains(text, "minor units") {
		t.Fatalf("the total is not written as money:\n%s", text)
	}
	subject, text, html := h.confirmationIn(t, "vi")
	for _, want := range []string{"Tổng cộng: $200.00", "Mã đặt phòng", "Nhận phòng", "Chính sách của khách sạn"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing from the Vietnamese mail:\n%s", want, text)
		}
	}
	for _, english := range []string{"Total", "Booking code", "Check-in", "Hotel policies", "Your booking", "minor units"} {
		if strings.Contains(text, english) || strings.Contains(subject, english) || strings.Contains(html, english) {
			t.Errorf("English %q is left in the Vietnamese mail:\n%s\n%s\n%s", english, subject, text, html)
		}
	}
	if !strings.Contains(html, `lang="vi"`) {
		t.Errorf("the HTML does not name its language")
	}
	_, text, html = h.confirmationIn(t, "ar")
	if !strings.Contains(html, `dir="rtl"`) {
		t.Errorf("an Arabic mail must read right to left:\n%s", html)
	}
}

func TestAHotelsOwnEnglishWordsBeatTheBuiltInTranslation(t *testing.T) {
	h := newHotel(t, 1)
	h.exec(t, `with t as (insert into message_template (id, organization_id, property_id, name, rule_kind, updated_at)
			select gen_random_uuid(), organization_id, id, 'Booking confirmation', 'booking_confirmation', now() from property where slug = 'a1' returning id, organization_id)
		insert into message_text (template_id, organization_id, language, subject, body, updated_at, checked_at)
			select id, organization_id, 'en', 'Your booking {booking code}', 'Custom hello {guest name}', now(), now() from t`)
	_, text, _ := h.confirmationIn(t, "vi")
	if !strings.Contains(text, "Custom hello") {
		t.Fatalf("the hotel's own words were replaced:\n%s", text)
	}
}

func TestTheArrivalMailIsInTheGuestLanguage(t *testing.T) {
	h := arrivalHotel(t, "arrival_day_after_id")
	m := h.today(t)
	h.exec(t, `update reservation set locale = 'vi' where code = $1`, m.Code)
	h.verify(t, m.Code)
	id := stayID(t, h, m.Code)
	n := len(h.w.Mail.Sent())
	h.w.Member(h.w.OrgA, h.prop, "front_desk").Do("POST", "/api/reservations/"+id+"/arrival/send", h.prop, "").Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != n+1 {
		t.Fatalf("%d mails, want 1", len(sent)-n)
	}
	mail := sent[n]
	if !strings.Contains(mail.Text, "Chào mừng") || strings.Contains(mail.Text, "Welcome") || strings.Contains(mail.Subject, "Your arrival") {
		t.Fatalf("the arrival mail is not Vietnamese:\n%s\n%s", mail.Subject, mail.Text)
	}
}

// A guest of any of the 11 site languages gets a whole mail: no empty subject, no gap where a word should be, no message key.
func TestTheConfirmationMailIsWholeInEveryGuestLanguage(t *testing.T) {
	h := newHotel(t, 12)
	for _, lang := range []string{"en", "vi", "zh-Hans", "hi", "es", "fr", "ar", "bn", "pt", "ru", "ur", "xx"} {
		h.w.Advance(time.Hour) // the booking limit is per hour and address
		subject, text, html := h.confirmationIn(t, lang)
		for name, s := range map[string]string{"subject": subject, "text": text, "html": html} {
			if strings.TrimSpace(s) == "" || strings.ContainsAny(s, "{}") && name != "html" || strings.Contains(s, "mail.") || strings.Contains(s, "undefined") {
				t.Errorf("%s %s is empty or has a gap: %q", lang, name, s)
			}
		}
		if rtl := lang == "ar" || lang == "ur"; rtl != strings.Contains(html, `dir="rtl"`) {
			t.Errorf("%s: right to left is %v but the html says otherwise", lang, rtl)
		}
	}
}

func TestTheBookingLinkMailIsInTheGuestLanguage(t *testing.T) {
	h := newHotel(t, 3)
	h.confirmationIn(t, "vi")
	code := h.row(t, `select code from reservation order by created_at desc limit 1`)
	n := len(h.w.Mail.Sent())
	h.w.Anon("POST", "/api/public/a1/manage-link", `{"code":"`+code+`","email":"mai-vi@hotel.com"}`).Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != n+1 || sent[n].Subject != "Liên kết đặt phòng của bạn" || strings.Contains(sent[n].Text, "Open your booking") {
		t.Fatalf("%+v", sent[n:])
	}
}
