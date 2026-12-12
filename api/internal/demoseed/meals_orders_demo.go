package demoseed

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/meals"
)

// seedMealOrders books hotel breakfasts for the guests in the house, so the kitchen has meals to cook and food to buy.
func seedMealOrders(ctx context.Context, pool *pgxpool.Pool, org, property, owner uuid.UUID, today time.Time) error {
	who := audit.WithWho(ctx, audit.Who{UserID: owner, OrgID: org, PropertyID: property, Role: "owner"})
	return db.WithOrg(who, pool, org, func(tx pgx.Tx) error {
		var pkg, dish uuid.UUID
		if err := tx.QueryRow(who, `select e.id, (select d.id from dish d where d.property_id = $1 and d.name = 'Pho bo') from extra e where e.property_id = $1 and e.name = 'Hotel breakfast'`, property).Scan(&pkg, &dish); err != nil {
			return err
		}
		rows, err := tx.Query(who, `select r.id from reservation r where r.property_id = $1 and r.status in ('checked_in', 'confirmed') and r.code not like 'HIST%'
			and exists (select 1 from reservation_room rr where rr.reservation_id = r.id and rr.stay @> $2::date) order by r.created_at limit 4`, property, today.AddDate(0, 0, 1))
		if err != nil {
			return err
		}
		stays, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, r := range stays {
			if _, err := meals.Order(who, tx, meals.OrderInput{Org: org, Property: property, Reservation: r, PackageID: pkg, Slot: "breakfast",
				Dates: []string{today.AddDate(0, 0, 1).Format("2006-01-02")}, Portions: 2, Dishes: []meals.DishPick{{DishID: dish, Portions: 2}},
				Key: "demo-" + r.String(), Source: "staff", Role: access.Owner, By: owner, Now: today}); err != nil {
				return err
			}
		}
		return nil
	})
}
