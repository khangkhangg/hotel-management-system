package guestbooking

import (
	"context"
	"fmt"
	"html"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/messaging"
	"hotelpms/api/internal/money"
	"hotelpms/api/internal/siteprofile"
)

// confirmation builds the mail a guest gets after booking: plain text, and HTML with the hotel logo.
// The opening words come from the messaging package in the guest's language; the detail labels come from messaging.WordsFor, and the total is written by the money package like every other amount.
func (h *handler) confirmation(ctx context.Context, org uuid.UUID, to string, m madeOut, bank string) (mail.Message, error) {
	var hotel, slug, locale, name, from, until, rooms, logo, subject, intro, manage string
	err := db.WithOrg(ctx, h.Pool, org, func(tx pgx.Tx) error {
		var res, prop uuid.UUID
		if err := tx.QueryRow(ctx, `select r.id, r.property_id, g.name, coalesce(nullif(r.locale, ''), g.locale), coalesce(nullif(p.display_name, ''), p.name), p.slug,
				min(lower(x.stay))::text, max(upper(x.stay))::text, string_agg(distinct t.name, ', ')
			from reservation r join guest g on g.id = r.guest_id join property p on p.id = r.property_id
			join reservation_room x on x.reservation_id = r.id join room_type t on t.id = x.room_type_id
			where r.code = $1 group by r.id, g.name, coalesce(nullif(r.locale, ''), g.locale), p.display_name, p.name, p.slug`, m.Code).
			Scan(&res, &prop, &name, &locale, &hotel, &slug, &from, &until, &rooms); err != nil {
			return err
		}
		site, err := siteprofile.LoadPublic(ctx, tx, prop)
		if err != nil {
			return err
		}
		if site.Logo != "" {
			logo = h.BaseURL + "/api/public/" + slug + "/photos/" + site.Logo
		}
		if subject, intro, err = messaging.Compose(ctx, tx, prop, "booking_confirmation", locale, map[string]string{"guest name": name, "booking code": m.Code, "arrival date": from, "hotel": hotel}); err != nil {
			return err
		}
		manage, err = MintLink(ctx, tx, h.BaseURL, slug, org, res, h.Clock().Add(LinkLife))
		return err
	})
	if err != nil {
		return mail.Message{}, err
	}
	policies := h.BaseURL + "/book/" + slug + "/terms?lang=" + locale
	manage += "&lang=" + locale
	w := messaging.WordsFor(locale)
	rows := [][2]string{{w.Hotel, hotel}, {w.Room, rooms}, {w.CheckIn, from}, {w.CheckOut, until}, {w.BookingCode, m.Code}, {w.Status, w.StatusWord(m.Status)},
		{w.Total, money.Format(m.Total, m.Currency)}}
	extra := []string{}
	if bank != "" {
		extra = append(extra, w.SendTransfer+"\n"+bank)
	}
	if !m.HoldUntil.IsZero() {
		extra = append(extra, fmt.Sprintf(w.HoldUntil, m.HoldUntil.UTC().Format("2006-01-02 15:04 MST")))
	}
	links := [][2]string{{w.Manage, manage}, {w.Policies, policies}}

	var text, page strings.Builder
	text.WriteString(intro + "\n\n")
	for _, r := range rows {
		text.WriteString(r[0] + ": " + r[1] + "\n")
	}
	dir := "ltr"
	if messaging.RightToLeft(locale) {
		dir = "rtl"
	}
	page.WriteString(`<div lang="` + html.EscapeString(locale) + `" dir="` + dir + `" style="font-family:Arial,sans-serif;font-size:15px;line-height:1.5;color:#1a1a1a;max-width:560px">`)
	if logo != "" {
		page.WriteString(`<img src="` + html.EscapeString(logo) + `" alt="` + html.EscapeString(hotel) + `" style="display:block;width:auto;height:auto;max-width:200px;max-height:64px;margin:0 0 16px">`)
	}
	page.WriteString(`<h1 style="font-size:20px;margin:0 0 12px">` + html.EscapeString(hotel) + `</h1><p>` + strings.ReplaceAll(html.EscapeString(intro), "\n", "<br>") + `</p><table style="border-collapse:collapse">`)
	for _, r := range rows {
		page.WriteString(`<tr><td style="padding:2px 16px 2px 0;color:#555">` + html.EscapeString(r[0]) + `</td><td>` + html.EscapeString(r[1]) + `</td></tr>`)
	}
	page.WriteString(`</table>`)
	for _, e := range extra {
		text.WriteString("\n" + e + "\n")
		page.WriteString(`<p>` + strings.ReplaceAll(html.EscapeString(e), "\n", "<br>") + `</p>`)
	}
	text.WriteString("\n" + w.LinkLife + "\n")
	page.WriteString(`<p>`)
	for i, l := range links {
		text.WriteString(l[0] + ": " + l[1] + "\n")
		if i > 0 {
			page.WriteString(` &middot; `)
		}
		page.WriteString(`<a href="` + html.EscapeString(l[1]) + `">` + l[0] + `</a>`)
	}
	page.WriteString(`</p><p style="color:#555;font-size:13px">` + html.EscapeString(w.LinkLife) + `</p></div>`)
	return mail.Message{To: to, Subject: subject, Text: text.String(), HTML: page.String()}, nil
}

// mailGuest sends the confirmation after the booking is saved. A failed send never undoes a booking.
func (h *handler) mailGuest(org uuid.UUID, to string, m madeOut, bank string) {
	if h.Mail == nil {
		return
	}
	msg, err := h.confirmation(context.Background(), org, to, m, bank)
	if err != nil {
		return
	}
	h.Spawn(func() { _ = h.Mail.Send(context.Background(), msg) })
}
