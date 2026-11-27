package main

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/access"
	"hotelpms/api/internal/workitems"
)

// demoRoster puts every active member of the property on shift, so Team now has people to suggest in the browser tests.
// The real roster comes from the duty area.
type demoRoster struct{}

func (demoRoster) Today(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, now time.Time) ([]workitems.Member, error) {
	rows, err := tx.Query(ctx, `select u.id, u.name, m.role from membership m join app_user u on u.id = m.user_id
		where m.organization_id = $1 and m.property_id = $2 and u.status = 'active' order by u.name`, org, property)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workitems.Member
	for rows.Next() {
		m := workitems.Member{Status: "on_shift", Languages: []string{"en"}}
		var role string
		if err := rows.Scan(&m.ID, &m.Name, &role); err != nil {
			return nil, err
		}
		m.Role = access.Role(role)
		out = append(out, m)
	}
	return out, rows.Err()
}
