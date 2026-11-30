package guestbooking

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MintLink makes the manage link a guest mail carries, good until expires. The guest registers online from it.
func MintLink(ctx context.Context, tx pgx.Tx, baseURL, slug string, org, res uuid.UUID, expires time.Time) (string, error) {
	secret, err := mintToken(ctx, tx, org, res, expires)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(baseURL, "/") + "/book/" + slug + "/manage?token=" + org.String() + "." + secret, nil
}
