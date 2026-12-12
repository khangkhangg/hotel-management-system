package demoseed

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/tenant"
)

// DemoMailDomain ends the email address of every demo team member. It is reserved for examples, so nothing sent there goes anywhere.
const DemoMailDomain = "riverside.invalid"

// Login is one demo person a visitor can become. None of them has a password.
type Login struct{ Role, Local, Name string }

var Logins = []Login{
	{"owner", "owner", "Linh Nguyen"},
	{"manager", "mai", "Mai Pham"},
	{"front_desk", "lan", "Lan Vo"},
	{"revenue", "rita", "Rita Ho"},
	{"housekeeping", "tuan", "Tuan Le"},
	{"kitchen", "kitchen", "Bao Tran"},
}

// Email is the sign-in address of a demo login.
func (l Login) Email() string { return l.Local + "@" + DemoMailDomain }

// Accounts makes sure the demo organization, its property and the six demo logins exist, and returns the ids. It changes nothing that is there.
func Accounts(ctx context.Context, pool *pgxpool.Pool) (org, property uuid.UUID, err error) {
	err = db.WithoutOrg(ctx, pool, func(tx pgx.Tx) error {
		var o *uuid.UUID
		if e := tx.QueryRow(ctx, `select demo_org_id()`).Scan(&o); e != nil {
			return e
		}
		if o != nil {
			org = *o
			return nil
		}
		org, err = tenant.CreateOrganization(ctx, tx, "Hotel Riverside Da Nang (demo)")
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update organization set is_demo = true where id = $1`, org)
		return err
	})
	if err != nil {
		return
	}
	err = db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		e := tx.QueryRow(ctx, `select id from property where slug = 'hotel-riverside-da-nang'`).Scan(&property)
		if errors.Is(e, pgx.ErrNoRows) {
			property, e = tenant.CreateProperty(ctx, tx, org, tenant.PropertyInput{Name: "Hotel Riverside Da Nang", Slug: "hotel-riverside-da-nang",
				TimeZone: "Asia/Ho_Chi_Minh", Currency: "VND", DefaultLocale: "en", Address: "12 Bach Dang, Hai Chau, Da Nang"})
		}
		if e != nil {
			return e
		}
		for _, l := range Logins {
			id, e := account.ByEmail(ctx, tx, l.Email())
			if errors.Is(e, account.ErrNotFound) {
				var uid uuid.UUID
				if uid, e = account.Create(ctx, tx, l.Email(), l.Name); e == nil {
					id.ID = uid
				}
			}
			if e != nil {
				return e
			}
			var has bool
			if e := tx.QueryRow(ctx, `select exists (select 1 from membership where user_id = $1 and organization_id = $2)`, id.ID, org).Scan(&has); e != nil || has {
				if e != nil {
					return e
				}
				continue
			}
			var p *uuid.UUID
			if l.Role != "owner" {
				p = &property
			}
			if e := tenant.AddMembership(ctx, tx, org, id.ID, p, l.Role); e != nil {
				return e
			}
		}
		// A hotel that has been in use: people have signed in, and the owner has entered what staff are paid, so Setup and Profit read as lived in.
		if _, e := tx.Exec(ctx, `update app_user set last_sign_in_at = now() - (random() * interval '36 hours') where email like '%@' || $1 and last_sign_in_at is null`, DemoMailDomain); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `insert into profit_pay_rate (property_id, user_id, organization_id, rate)
			select m.property_id, m.user_id, m.organization_id, 45000 from membership m join app_user u on u.id = m.user_id
			where m.property_id = $1 and m.role <> 'owner' and u.email like '%@' || $2 on conflict do nothing`, property, DemoMailDomain); e != nil {
			return e
		}
		return nil
	})
	return
}
