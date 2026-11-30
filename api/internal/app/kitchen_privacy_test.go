package app_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/notify"
	"hotelpms/api/internal/tenant"
	"hotelpms/api/internal/testkit"
)

func TestOldNotificationsAreRemovedFromSomeoneWhoBecomesACook(t *testing.T) {
	w := everything(t)
	owner := w.Member(w.OrgA, nil, "owner")
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	both := w.Member(w.OrgA, &w.A1, "front_desk")
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		testkit.Must(t, tenant.AddMembership(testkit.Ctx, tx, w.OrgA, both.ID, &w.A2, "front_desk"))
		for property, guest := range map[uuid.UUID]string{w.A1: "Zelda Quorn", w.A2: "Yann Brel"} {
			for _, p := range []*testkit.Person{desk, both} {
				testkit.Must(t, notify.Send(testkit.Ctx, tx, notify.Input{OrgID: w.OrgA, PropertyID: property, ToUser: &p.ID,
					Level: notify.Urgent, Key: "late:" + guest, Title: guest + " arrives late", Body: "+84 90 765 4321"}))
			}
		}
		return nil
	}))
	read := func(p *testkit.Person) string { return p.Do("GET", "/api/notifications", &w.A1, "").Want(t, 200).Body }
	for _, p := range []*testkit.Person{desk, both} {
		owner.Do("PATCH", "/api/staff/"+p.ID.String(), &w.A1, `{"role":"kitchen"}`).Want(t, 204)
	}
	if got := read(desk); strings.Contains(got, "Zelda") || strings.Contains(got, "Yann") || strings.Contains(got, "765 4321") {
		t.Errorf("the cook still reads guests: %s", got)
	}
	// Still front desk at the other property, so that property's news stays.
	if got := read(both); strings.Contains(got, "Zelda") || !strings.Contains(got, "Yann") {
		t.Errorf("cook here, desk there: %s", got)
	}
	// Once that other job ends, its news goes too.
	owner.Do("POST", "/api/staff/"+both.ID.String()+"/deactivate", &w.A2, "").Want(t, 204)
	if n := kept(t, w, both.ID, "Yann%"); n != 0 {
		t.Errorf("%d notifications of the ended desk job kept", n)
	}
}

// kept counts the person's stored notifications, because deactivating them ends their session.
func kept(t *testing.T, w *testkit.World, user uuid.UUID, title string) (n int) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from notification where user_id = $1 and title like $2`, user, title).Scan(&n)
	}))
	return n
}

func TestInvitingAFormerDeskPersonAsACookRemovesTheirOldNotifications(t *testing.T) {
	w := everything(t)
	owner := w.Member(w.OrgA, nil, "owner")
	desk := w.Member(w.OrgA, &w.A1, "front_desk")
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return notify.Send(testkit.Ctx, tx, notify.Input{OrgID: w.OrgA, PropertyID: w.A1, ToUser: &desk.ID,
			Level: notify.Info, Key: "late", Title: "Zelda Quorn arrives late"})
	}))
	owner.Do("POST", "/api/staff/"+desk.ID.String()+"/deactivate", &w.A1, "").Want(t, 204)
	owner.Do("POST", "/api/staff/invites", &w.A2, `{"email":"`+desk.Email+`","role":"kitchen"}`).Want(t, 201)
	sent := w.Mail.Sent()
	_, link, _ := strings.Cut(sent[len(sent)-1].Text, "/invite/")
	token, _, _ := strings.Cut(link, "\n")
	w.Anon("POST", "/api/invites/"+token+"/accept", `{}`).Want(t, 200)
	if n := kept(t, w, desk.ID, "Zelda%"); n != 0 {
		t.Errorf("%d old notifications kept", n)
	}
}
