package demo

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/demoseed"
	"hotelpms/api/internal/mail"
)

// Seed builds the demo hotel if it is not there yet. It touches no other organization.
func Seed(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	_, _, err := demoseed.Riverside(ctx, pool, now)
	return err
}

// Reset takes everything out of the demo organization and seeds it again, so the next visitor finds the hotel as it was first built.
func Reset(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	if err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `select demo_reset()`)
		return err
	}); err != nil {
		return err
	}
	return Seed(ctx, pool, now)
}

// ExpireSessions ends the demo visits that began more than Lifetime ago. Other people's sessions are not touched.
func ExpireSessions(ctx context.Context, pool *pgxpool.Pool, now time.Time) (n int64, err error) {
	err = db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		tag, e := tx.Exec(ctx, `delete from session where created_at < $1 and user_id in (select id from app_user where email like '%@' || $2)`,
			now.Add(-Lifetime), demoseed.DemoMailDomain)
		n = tag.RowsAffected()
		return e
	})
	return
}

// Run keeps the demo tidy until ctx ends: it ends old visits every few minutes and resets the hotel every night at 3 am hotel time.
func Run(ctx context.Context, pool *pgxpool.Pool, now func() time.Time) {
	zone := time.FixedZone("ICT", 7*3600)
	nextReset := func(t time.Time) time.Time {
		t = t.In(zone)
		r := time.Date(t.Year(), t.Month(), t.Day(), 3, 0, 0, 0, zone)
		if !r.After(t) {
			r = r.AddDate(0, 0, 1)
		}
		return r
	}
	reset := nextReset(now())
	tick := time.NewTicker(5 * time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if _, err := ExpireSessions(ctx, pool, now()); err != nil {
			log.Printf("demo: end old visits: %v", err)
		}
		if !now().Before(reset) {
			if err := Reset(ctx, pool, now()); err != nil {
				log.Printf("demo: nightly reset: %v", err)
			}
			reset = nextReset(now())
		}
	}
}

type mailGuard struct {
	next mail.Sender
	pool *pgxpool.Pool
}

// GuardMail sends nothing to the demo's people: not to the demo team, not to a guest of the demo hotel, not to an address that cannot be
// real. Everything else goes through, so the real hotels on the same server keep their mail. If the check itself fails, the mail is dropped.
func GuardMail(next mail.Sender, pool *pgxpool.Pool) mail.Sender { return &mailGuard{next, pool} }

func (g *mailGuard) Send(ctx context.Context, m mail.Message) error {
	to := strings.ToLower(strings.TrimSpace(m.To))
	if at := strings.LastIndex(to, "@"); at < 0 || unreachable(to[at+1:]) {
		log.Printf("demo: mail to %s not sent: %s\n%s", to, m.Subject, m.Text) // a tester reads the link here
		return nil
	}
	var theirs bool
	var org *uuid.UUID
	err := db.WithoutOrg(ctx, g.pool, func(tx pgx.Tx) error { return tx.QueryRow(ctx, `select demo_org_id()`).Scan(&org) })
	if err == nil && org != nil {
		err = db.WithOrg(ctx, g.pool, *org, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select exists (select 1 from guest where email = $1) or exists (select 1 from waitlist where email = $1)
				or exists (select 1 from invite where email = $1) or exists (select 1 from group_booking where contact_email = $1)
				or exists (select 1 from app_user u join membership m on m.user_id = u.id where u.email = $1)`, to).Scan(&theirs)
		})
	}
	if err != nil || theirs {
		log.Printf("demo: mail to %s not sent (demo person %v, check %v)", to, theirs, err)
		return nil
	}
	return g.next.Send(ctx, m)
}

// unreachable names the domains that are reserved for examples and tests.
func unreachable(domain string) bool {
	for _, s := range []string{"example.com", "example.org", "example.net", ".test", ".invalid", ".example", ".localhost"} {
		if domain == s || strings.HasSuffix(domain, "."+strings.TrimPrefix(s, ".")) {
			return true
		}
	}
	return false
}
