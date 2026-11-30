package messaging

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Compose returns the subject and body a guest reads. It takes the checked words in the guest's language, then the
// checked English words, then the built-in English words, and fills in the booking's own words.
func Compose(ctx context.Context, tx pgx.Tx, property uuid.UUID, kind, locale string, v map[string]string) (subject, body string, err error) {
	err = tx.QueryRow(ctx, `select x.subject, x.body from message_text x join message_template t on t.id = x.template_id
		where t.property_id = $1 and t.rule_kind = $2 and x.checked_at is not null and x.language in ($3::text, 'en')
		order by (x.language = $3::text) desc limit 1`, property, kind, locale).Scan(&subject, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		subject, body, err = defaults[kind].subject, defaults[kind].body, nil
	}
	return Fill(subject, v), Fill(body, v), err
}
