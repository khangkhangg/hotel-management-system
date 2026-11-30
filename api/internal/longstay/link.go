package longstay

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Link makes the secret half of a guest link that lasts the whole stay. Only its hash is kept.
func Link(ctx context.Context, tx pgx.Tx, orgID, reservationID uuid.UUID) (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	secret := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(secret))
	_, err := tx.Exec(ctx, `insert into manage_token (token_hash, organization_id, reservation_id, expires_at, whole_stay) values ($1, $2, $3, now(), true)`,
		hex.EncodeToString(sum[:]), orgID, reservationID)
	return secret, err
}
