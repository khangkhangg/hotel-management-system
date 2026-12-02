package workitems

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/notify"
)

// ownerAfter is how long past the target an item waits before the owner is told.
const ownerAfter = 30 * time.Minute

// Escalate tells the managers about unclaimed items past their target, and the owners 30 minutes later.
// Each step is sent once per item.
func Escalate(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	type pair struct{ org, prop uuid.UUID }
	var pairs []pair
	if err := db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select organization_id, property_id from all_properties()`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p pair
			if err := rows.Scan(&p.org, &p.prop); err != nil {
				return err
			}
			pairs = append(pairs, p)
		}
		return rows.Err()
	}); err != nil {
		return err
	}
	for _, p := range pairs {
		org, prop := p.org, p.prop
		err := db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
			l, err := load(ctx, tx, prop, now)
			if err != nil {
				return err
			}
			team, err := roster.Today(ctx, tx, org, prop, now)
			if err != nil {
				return err
			}
			for _, it := range l.items {
				if it.Owner != nil || it.Due == nil || !now.After(*it.Due) {
					continue
				}
				level := 1
				if it.Role != access.Manager && now.After(it.Due.Add(ownerAfter)) {
					level = 2
				}
				if l.level[it.Kind+"/"+it.ID] >= level {
					continue
				}
				to, body := access.Manager, fmt.Sprintf("%s has waited %d minutes past the %d minute target.", it.Subject, it.WaitingMinutes, targetMinutes)
				if level == 2 || it.Role == access.Manager {
					to = access.Owner
				} else if len(team) > 0 && suggest(it, team, nil) == nil {
					body += " Nobody is on duty for it."
				}
				if err := notify.Send(ctx, tx, notify.Input{OrgID: org, PropertyID: prop, ToRole: to, Level: notify.ActionNeeded,
					Key: fmt.Sprintf("workitem:%s:%s:%d", it.Kind, it.ID, level), Title: "An item waits past its target", Body: body, ActionURL: "/team", Now: now}); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `
					insert into work_item_state (organization_id, property_id, kind, subject_id, escalated, updated_at) values ($1, $2, $3, $4::uuid, $5, $6)
					on conflict (property_id, kind, subject_id) do update set escalated = excluded.escalated, updated_at = excluded.updated_at`,
					org, prop, it.Kind, it.ID, level, now); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// RunSweeper runs Escalate every interval until ctx ends.
func RunSweeper(ctx context.Context, pool *pgxpool.Pool, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			heartbeat.Beat("workitems")
			if err := Escalate(ctx, pool, time.Now()); err != nil {
				log.Printf("team escalation: %v", err)
			}
		}
	}
}
