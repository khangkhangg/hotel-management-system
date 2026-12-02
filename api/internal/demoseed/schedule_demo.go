package demoseed

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/tenant"
)

// PopulateSchedule drafts next week's staff schedule as the design facts have it: Thursday waits on
// Tuan Le's leave, Tuesday has 4 hours to spare and Saturday is short from 11:00 to 15:00.
func PopulateSchedule(ctx context.Context, pool *pgxpool.Pool, org, property uuid.UUID, today time.Time) error {
	type person struct {
		email, name, role, team, kind, label string
		maxHours                             int
		freeDays                             []int16
	}
	people := []person{
		{staffMail("tuan"), "Tuan Le", "housekeeping", "housekeeping", "full", "", 52, nil},
		{staffMail("hoa"), "Hoa Dang", "housekeeping", "housekeeping", "full", "", 52, nil},
		{staffMail("bao"), "Bao Tran", "housekeeping", "housekeeping", "part", "Part time", 40, nil},
		{staffMail("nhi"), "Nhi Vu", "housekeeping", "housekeeping", "casual", "Casual", 24, []int16{6}},
		{staffMail("lan"), "Lan Vo", "front_desk", "front_desk", "full", "", 48, nil},
		{staffMail("daniel"), "Daniel Tran", "front_desk", "front_desk", "full", "", 48, nil},
		{staffMail("minh"), "Minh Hoang", "front_desk", "front_desk", "part", "Part time", 32, nil},
		{staffMail("mai"), "Mai Pham", "manager", "front_desk", "full", "Manager", 48, nil},
	}
	id := map[string]uuid.UUID{}
	for _, p := range people {
		err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
			u, err := account.ByEmail(ctx, tx, p.email)
			if err == nil {
				id[p.email] = u.ID
				return nil
			}
			id[p.email], err = account.Create(ctx, tx, p.email, p.name)
			return err
		})
		if err != nil {
			return err
		}
	}
	monday := today.AddDate(0, 0, 7-(int(today.Weekday())+6)%7)
	d := func(n int) string { return monday.AddDate(0, 0, n).Format(time.DateOnly) }
	return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		var done bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from schedule_person where property_id = $1)`, property).Scan(&done); err != nil || done {
			return err
		}
		for _, p := range people {
			var member bool
			if err := tx.QueryRow(ctx, `select exists (select 1 from membership where user_id = $1 and organization_id = $2)`, id[p.email], org).Scan(&member); err != nil {
				return err
			}
			if !member {
				if err := tenant.AddMembership(ctx, tx, org, id[p.email], &property, p.role); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `insert into schedule_person (organization_id, property_id, user_id, team, kind, label, max_week_minutes, free_days)
				values ($1, $2, $3, $4, $5, $6, $7, coalesce($8, '{}'::smallint[]))`, org, property, id[p.email], p.team, p.kind, p.label, p.maxHours*60, p.freeDays); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `insert into schedule_setting (property_id, organization_id, budget_minutes, night_user_id) values ($1, $2, $3, $4)`,
			property, org, 295*60, id[staffMail("mai")]); err != nil {
			return err
		}
		// Housekeeping need per day in people: everyone 07 to 15; Tuesday's second person until 11, Saturday's 4th for the 11 to 15 peak.
		need := []struct{ day, from, to, people int }{
			{0, 7, 15, 2}, {1, 7, 11, 2}, {1, 11, 15, 1}, {2, 7, 15, 2}, {3, 7, 15, 2}, {4, 7, 15, 3}, {5, 7, 15, 3}, {5, 11, 15, 1}, {6, 7, 15, 2},
		}
		for _, n := range need {
			if _, err := tx.Exec(ctx, `insert into schedule_need (organization_id, property_id, day, team, start_minute, end_minute, people)
				values ($1, $2, $3, 'housekeeping', $4, $5, $6)`, org, property, d(n.day), n.from*60, n.to*60, n.people); err != nil {
				return err
			}
		}
		plan := []struct {
			email    string
			days     []int
			from, to int
			team     string
		}{
			{staffMail("tuan"), []int{0, 1, 2, 3, 4, 5, 6}, 7, 15, "housekeeping"},
			{staffMail("hoa"), []int{0, 1, 2, 3, 4, 5}, 7, 15, "housekeeping"},
			{staffMail("bao"), []int{4, 5, 6}, 7, 15, "housekeeping"},
			{staffMail("lan"), []int{0, 1, 3, 4}, 6, 14, "front_desk"},
			{staffMail("lan"), []int{5}, 14, 22, "front_desk"},
			{staffMail("daniel"), []int{0, 1, 2, 4}, 14, 22, "front_desk"},
			{staffMail("daniel"), []int{5, 6}, 6, 14, "front_desk"},
			{staffMail("minh"), []int{2}, 6, 14, "front_desk"},
			{staffMail("minh"), []int{3, 6}, 14, 22, "front_desk"},
			{staffMail("mai"), []int{0, 1, 2, 3, 4}, 8, 17, "front_desk"},
		}
		for _, p := range plan {
			for _, n := range p.days {
				if _, err := tx.Exec(ctx, `insert into schedule_shift (id, organization_id, property_id, user_id, day, start_minute, end_minute, team)
					values ($1, $2, $3, $4, $5, $6, $7, $8)`, ids.New(), org, property, id[p.email], d(n), p.from*60, p.to*60, p.team); err != nil {
					return err
				}
			}
		}
		_, err := tx.Exec(ctx, `insert into schedule_leave (id, organization_id, property_id, user_id, first_day, last_day, note)
			values ($1, $2, $3, $4, $5, $5, 'Family wedding')`, ids.New(), org, property, id[staffMail("tuan")], d(3))
		return err
	})
}
