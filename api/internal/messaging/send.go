package messaging

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/mail"
)

// byHand are the texts staff may send from a booking. The others carry a private link, so only their own sender
// writes them.
var byHand = []string{"booking_confirmation", "room_ready", "review_request"}

// sendTemplate emails the guest of one booking the hotel's stored text, in the guest's language, and logs it.
func (h *handler) sendTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	var in struct {
		Kind string `json:"kind"`
	}
	if err != nil {
		notFound(w)
		return
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !slices.Contains(byHand, in.Kind) {
		bad(w, "Choose a message that can be sent by hand.")
		return
	}
	var to, name, subject, body, html string
	if !h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		var locale, hotel, code, arrival string
		err := tx.QueryRow(ctx, `select g.email, g.name, coalesce(nullif(r.locale, ''), g.locale), p.name, r.code,
			coalesce((select to_char(min(lower(x.stay)), 'YYYY-MM-DD') from reservation_room x where x.reservation_id = r.id and x.active), '')
			from reservation r join guest g on g.id = r.guest_id join property p on p.id = r.property_id
			where r.id = $1 and r.property_id = $2`, id, a.PropertyID).Scan(&to, &name, &locale, &hotel, &code, &arrival)
		if errors.Is(err, pgx.ErrNoRows) {
			notFound(w)
			return errDone
		}
		if err != nil {
			return err
		}
		if to == "" {
			httpx.Error(w, http.StatusConflict, "no_email", "This guest has no email address.")
			return errDone
		}
		subject, body, err = Compose(ctx, tx, a.PropertyID, in.Kind, locale,
			map[string]string{"guest name": name, "booking code": code, "arrival date": arrival, "hotel": hotel})
		if err != nil {
			return err
		}
		html = LogoHTML(ctx, tx, a.PropertyID, h.BaseURL, body)
		return nil
	}) {
		return
	}
	status := "sent"
	if err := h.Mail.Send(r.Context(), mail.Message{To: to, Subject: subject, Text: body, HTML: html}); err != nil {
		status = "bounced"
	}
	if !h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		return Log(ctx, tx, a.OrgID, a.PropertyID, id, name, in.Kind, "email", status, h.Clock())
	}) {
		return
	}
	if status == "bounced" {
		httpx.Error(w, http.StatusBadGateway, "not_sent", "The message could not be sent. Try again in a moment.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
