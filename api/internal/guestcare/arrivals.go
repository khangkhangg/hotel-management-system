package guestcare

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/guestbooking"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/messaging"
)

// runArrivals mails the arrival information once to each guest who may see it now, when the hotel switched it on.
// The mail holds a link to the booking page, never the door code.
func runArrivals(ctx context.Context, pool *pgxpool.Pool, sender mail.Sender, baseURL string, now time.Time) (int, error) {
	props, err := properties(ctx, pool)
	if err != nil {
		return 0, err
	}
	sent := 0
	var failures []error
	for _, p := range props {
		var todo []letter
		err := db.WithOrg(ctx, pool, p.org, func(tx pgx.Tx) error {
			if on, err := messaging.Enabled(ctx, tx, p.prop, "arrival_info"); err != nil || !on {
				return err
			}
			rows, err := tx.Query(ctx, `select r.id from reservation r where r.property_id = $1 and r.status in ('confirmed', 'checked_in')
				and exists (select 1 from reservation_room x where x.reservation_id = r.id and x.active and lower(x.stay) <= $2::date and upper(x.stay) > $2::date)
				and not exists (select 1 from message_log l where l.reservation_id = r.id and l.kind = 'arrival_info')`, p.prop, now)
			if err != nil {
				return err
			}
			ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil {
				return err
			}
			for _, id := range ids {
				l := letter{res: id, kind: "arrival_info"}
				var ready bool
				if l.to, l.name, l.subject, l.text, ready, err = guestbooking.ArrivalLetter(ctx, tx, baseURL, p.org, p.prop, id, now); err != nil {
					return err
				}
				if ready && l.to != "" {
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
	return sent, errors.Join(failures...)
}
