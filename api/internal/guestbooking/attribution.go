package guestbooking

import (
	"context"
	"net/url"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// attribution is what the booking page learned about how the guest arrived. Every part is optional.
type attribution struct {
	Source   string `json:"source"`
	Medium   string `json:"medium"`
	Campaign string `json:"campaign"`
	Referrer string `json:"referrer"`
}

// tidy keeps printable text, trims it and cuts it to 100 characters, so a link cannot store a novel or control codes.
func tidy(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	r := []rune(strings.TrimSpace(s))
	if len(r) > 100 {
		r = r[:100]
	}
	return string(r)
}

// host keeps only the site name of a referrer: never the path or the search words in it.
func host(ref string) string {
	u, err := url.Parse(strings.TrimSpace(ref))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	return tidy(strings.ToLower(u.Hostname()))
}

func saveAttribution(ctx context.Context, tx pgx.Tx, reservation uuid.UUID, a attribution) error {
	_, err := tx.Exec(ctx, `update reservation set utm_source = $2, utm_medium = $3, utm_campaign = $4, referrer_host = $5 where id = $1`,
		reservation, tidy(a.Source), tidy(a.Medium), tidy(a.Campaign), host(a.Referrer))
	return err
}
