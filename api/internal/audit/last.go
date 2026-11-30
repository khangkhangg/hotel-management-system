package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// LastChange names the person behind the newest entry of a target whose action starts with the prefix,
// so a second save can say who got there first. The name is empty when no person is behind it.
func LastChange(ctx context.Context, tx pgx.Tx, org uuid.UUID, targetType string, target uuid.UUID, actionPrefix string) (string, time.Time) {
	var name string
	var at time.Time
	_ = tx.QueryRow(ctx, `select coalesce(u.name, ''), a.occurred_at from audit_log a left join app_user u on u.id = a.actor_user_id
		where a.organization_id = $1 and a.target_type = $2 and a.target_id = $3 and a.action like $4 || '%'
		order by a.seq desc limit 1`, org, targetType, target, actionPrefix).Scan(&name, &at)
	return name, at
}
