package guestcare

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/messaging"
)

type letter struct {
	res                                 uuid.UUID
	to, name, kind, subject, text, code, html string
}

// reservationsFor lists the bookings a message is due for, with no earlier row in the Sent log.
// Confirmations go to bookings staff entered in the last day (an online booking mails its own confirmation, and a
// booking site hides the guest's address). Invites go to every confirmed booking arriving within the window.
const reservationsFor = `select r.id, g.email, g.name, coalesce(nullif(r.locale, ''), g.locale), p.name, p.slug, r.code, to_char(a.arrival, 'YYYY-MM-DD')
	from reservation r join guest g on g.id = r.guest_id join property p on p.id = r.property_id
	join lateral (select min(lower(x.stay)) arrival from reservation_room x where x.reservation_id = r.id) a on true
	where r.property_id = $1 and r.status = 'confirmed' and g.email <> '' and a.arrival >= $2::date and a.arrival <= $3::date
	and ($4 = 'checkin_invite' or (r.source_channel = 'direct' and r.created_at > $5))
	and not exists (select 1 from message_log l where l.reservation_id = r.id and l.kind = $4)`

// RunMessages sends the booking confirmation and the online check-in invite once to each guest, when the hotel has
// them switched on. It returns how many it sent.
func RunMessages(ctx context.Context, pool *pgxpool.Pool, sender mail.Sender, baseURL string, now time.Time) (int, error) {
	props, err := properties(ctx, pool)
	if err != nil {
		return 0, err
	}
	sent := 0
	var failures []error
	for _, p := range props {
		var todo []letter
		err := db.WithOrg(ctx, pool, p.org, func(tx pgx.Tx) error {
			today, _, err := booking.HotelToday(ctx, tx, p.org, p.prop, now)
			if err != nil {
				return err
			}
			for _, kind := range []string{"booking_confirmation", "checkin_invite"} {
				if on, err := messaging.Enabled(ctx, tx, p.prop, kind); err != nil || !on {
					if err != nil {
						return err
					}
					continue
				}
				days := 400 // a confirmation covers any arrival still to come
				if kind == "checkin_invite" {
					if days, err = messaging.Days(ctx, tx, p.prop, kind); err != nil {
						return err
					}
				}
				rows, err := tx.Query(ctx, reservationsFor, p.prop, today, today.AddDate(0, 0, days), kind, now.Add(-24*time.Hour))
				if err != nil {
					return err
				}
				var found []letter
				var locales, slugs, hotels, arrivals []string
				for rows.Next() {
					var l letter
					var locale, hotel, slug, arrival string
					if err := rows.Scan(&l.res, &l.to, &l.name, &locale, &hotel, &slug, &l.code, &arrival); err != nil {
						rows.Close()
						return err
					}
					l.kind = kind
					found = append(found, l)
					locales, slugs, hotels, arrivals = append(locales, locale), append(slugs, slug), append(hotels, hotel), append(arrivals, arrival)
				}
				rows.Close()
				if err := rows.Err(); err != nil {
					return err
				}
				for i, l := range found {
					var err error
					if l.subject, l.text, err = messaging.Compose(ctx, tx, p.prop, kind, locales[i],
						map[string]string{"guest name": l.name, "booking code": l.code, "arrival date": arrivals[i], "hotel": hotels[i]}); err != nil {
						return err
					}
					if kind == "checkin_invite" {
						link, err := guestbooking.MintLink(ctx, tx, baseURL, slugs[i], p.org, l.res, now.AddDate(0, 0, 14))
						if err != nil {
							return err
						}
						l.text += "\n\n" + link + "\n"
					}
					l.html = messaging.LogoHTML(ctx, tx, p.prop, baseURL, l.text)
					todo = append(todo, l)
				}
			}
			return nil
		})
		if err != nil {
			failures = append(failures, err)
			continue
		}
		for _, l := range todo {
			status := "sent"
			if err := sender.Send(ctx, mail.Message{To: l.to, Subject: l.subject, Text: l.text, HTML: l.html}); err != nil {
				status = "bounced"
				failures = append(failures, err)
			} else {
				sent++
			}
			if err := logSend(ctx, pool, p.org, p.prop, l.res, l.name, l.kind, status, now); err != nil {
				failures = append(failures, err)
			}
		}
	}
	n, err := runArrivals(ctx, pool, sender, baseURL, now)
	if err != nil {
		failures = append(failures, err)
	}
	return sent + n, errors.Join(failures...)
}
