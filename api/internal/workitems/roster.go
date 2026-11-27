package workitems

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/duty"
)

// DutyRoster is the real roster, read from the duty area: people on an open shift (not on a break).
// A property that has never recorded a shift has no shift data, so everyone in a role counts.
type DutyRoster struct{}

func (DutyRoster) Today(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, now time.Time) ([]Member, error) {
	var used bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from duty_shift where property_id = $1)`, property).Scan(&used); err != nil {
		return nil, err
	}
	if !used {
		return roleRoster(ctx, tx, property)
	}
	people, err := duty.OnDuty(ctx, tx, property, "")
	if err != nil {
		return nil, err
	}
	out := make([]Member, 0, len(people))
	for _, p := range people {
		since := p.Since
		out = append(out, Member{ID: p.UserID, Name: p.Name, Role: access.Role(p.Role), Status: "on_shift", At: &since, Languages: p.Languages})
	}
	return out, nil
}

// roleRoster lists every active member of the property as on shift: the fallback when no shifts exist.
func roleRoster(ctx context.Context, tx pgx.Tx, property uuid.UUID) ([]Member, error) {
	rows, err := tx.Query(ctx, `select u.id, u.name, m.role from membership m join app_user u on u.id = m.user_id
		where (m.property_id = $1 or m.property_id is null) and u.status = 'active' order by u.name`, property)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		m := Member{Status: "on_shift"}
		var role string
		if err := rows.Scan(&m.ID, &m.Name, &role); err != nil {
			return nil, err
		}
		m.Role = access.Role(role)
		out = append(out, m)
	}
	return out, rows.Err()
}
