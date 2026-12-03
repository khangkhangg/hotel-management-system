package messaging

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/mail"
)

// LogoHTML turns a guest mail's text into an HTML mail with the hotel logo on top. It gives "" when the hotel has no logo, so the mail stays plain text.
func LogoHTML(ctx context.Context, tx pgx.Tx, prop uuid.UUID, baseURL, text string) string {
	var slug, hotel string
	var logo uuid.UUID
	if tx.QueryRow(ctx, `select p.slug, coalesce(nullif(p.display_name, ''), p.name), ph.id from property p join property_photo ph on ph.property_id = p.id and ph.kind = 'logo' where p.id = $1 limit 1`, prop).Scan(&slug, &hotel, &logo) != nil {
		return ""
	}
	return mail.HTMLBody(strings.TrimRight(baseURL, "/")+"/api/public/"+slug+"/photos/"+logo.String(), hotel, text)
}
