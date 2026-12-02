package messaging

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Compose returns the subject and body a guest reads. It takes the checked words in the guest's language, then the checked English words,
// then the built-in English words, and fills in the booking's own words. While the hotel's English words are still the built-in ones,
// a guest whose language has a built-in text gets that instead; a hotel's own English words are never replaced.
func Compose(ctx context.Context, tx pgx.Tx, property uuid.UUID, kind, locale string, v map[string]string) (subject, body string, err error) {
	var language string
	err = tx.QueryRow(ctx, `select x.language, x.subject, x.body from message_text x join message_template t on t.id = x.template_id
		where t.property_id = $1 and t.rule_kind = $2 and x.checked_at is not null and x.language in ($3::text, 'en')
		order by (x.language = $3::text) desc limit 1`, property, kind, locale).Scan(&language, &subject, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		subject, body, err = defaults[kind].subject, defaults[kind].body, nil
		language = "en"
	}
	if err != nil {
		return "", "", err
	}
	if t, ok := translated[locale][kind]; ok && language == "en" && subject == defaults[kind].subject && body == defaults[kind].body {
		subject, body = t.subject, t.body
	}
	return Fill(subject, v), Fill(body, v), nil
}
