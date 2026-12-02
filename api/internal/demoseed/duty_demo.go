package demoseed

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/password"
)

// SeedDuty gives the sample hotel a team that is working: phones, languages, a desk PIN of 4821 for everyone,
// four people on a shift and one who forgot to clock out. Hoa Dang has no shift so the clock-in can be tried.
func SeedDuty(ctx context.Context, pool *pgxpool.Pool, org, property uuid.UUID, now time.Time) error {
	pin, err := password.Hash("4821")
	if err != nil {
		return err
	}
	staff := []struct {
		email, phone  string
		langs, skills []string
		hoursAgo      float64 // 0 means no shift
	}{
		{staffMail("lan"), "+84 90 100 0001", []string{"vi", "en"}, []string{"checkin"}, 6},
		{staffMail("mai"), "+84 90 100 0002", []string{"vi", "en"}, []string{"checkin"}, 4},
		{staffMail("daniel"), "+84 90 100 0003", []string{"en", "fr"}, []string{"checkin"}, 0},
		{staffMail("minh"), "+84 90 100 0004", []string{"vi", "en"}, []string{"checkin"}, 0},
		{staffMail("tuan"), "+84 90 100 0005", []string{"vi"}, []string{"laundry"}, 5},
		{staffMail("hoa"), "+84 90 100 0006", []string{"vi"}, []string{"laundry"}, 0},
		{staffMail("bao"), "+84 90 100 0007", []string{"vi"}, []string{"laundry"}, 8.2}, // forgot to clock out
	}
	return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		for _, s := range staff {
			var id uuid.UUID
			if err := tx.QueryRow(ctx, `select id from app_user where email = $1`, s.email).Scan(&id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into duty_staff (organization_id, user_id, phone, languages, skills, pin_hash) values ($1, $2, $3, $4, $5, $6)`,
				org, id, s.phone, s.langs, s.skills, pin); err != nil {
				return err
			}
			if s.hoursAgo == 0 {
				continue
			}
			start := now.Add(-time.Duration(s.hoursAgo * float64(time.Hour)))
			if _, err := tx.Exec(ctx, `insert into duty_shift (id, organization_id, property_id, user_id, started_at, planned_end) values ($1, $2, $3, $4, $5, $6)`,
				ids.New(), org, property, id, start, start.Add(8*time.Hour)); err != nil {
				return err
			}
		}
		return nil
	})
}
