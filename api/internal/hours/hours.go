// Package hours is the real hours source for the profit report (spec Profit): clocked
// minutes from duty shifts for days gone, planned minutes from published schedule weeks.
// It carries minutes per person only. Pay rates stay in the profit package, owner only.
package hours

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Source struct{}

// Minutes counts per person for the days from..to, both included, in the property's time zone.
// Row level security limits every read to the signed-in organization.
func (Source) Minutes(ctx context.Context, tx pgx.Tx, property uuid.UUID, from, to time.Time, clocked bool) (map[uuid.UUID]int64, error) {
	q := `select s.user_id, sum(greatest(0, extract(epoch from coalesce(s.ended_at, s.planned_end) - s.started_at) - s.break_seconds) / 60)::bigint
		from duty_shift s join property p on p.id = s.property_id
		where s.property_id = $1 and (s.started_at at time zone p.time_zone)::date between $2 and $3 group by s.user_id`
	if !clocked {
		// shortcut: a draft week is ignored and breaks are not taken off; replace when plans carry breaks.
		q = `select (e->>'userId')::uuid, sum((e->>'end')::int - (e->>'start')::int)::bigint
			from schedule_week w, jsonb_array_elements(w.shifts) e
			where w.property_id = $1 and w.published_at is not null and w.week_start between $2::date - 6 and $3
			and (e->>'day')::date between $2 and $3 and e->>'userId' is not null group by 1`
	}
	rows, err := tx.Query(ctx, q, property, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[uuid.UUID]int64{}
	for rows.Next() {
		var u uuid.UUID
		var n int64
		if err := rows.Scan(&u, &n); err != nil {
			return nil, err
		}
		out[u] = n
	}
	return out, rows.Err()
}
