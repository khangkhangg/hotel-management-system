package workitems_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

func TestGivingAnItemSendsABellMessageAndKeepsTheDraft(t *testing.T) {
	h := newHotel(t)
	r := h.reservation("Wei Chen", "en", 100)
	h.chat(r, 20*time.Minute)
	path := "/api/team/items/chat/" + r.String()
	to := h.desk2.ID.String()

	h.mgr.Do("POST", path+"/assign", &h.prop, `{"userId":"`+to+`","note":"`+strings.Repeat("x", 301)+`"}`).Want(t, 400)
	h.mgr.Do("POST", path+"/assign", &h.prop, `{"userId":"`+to+`","note":"Guest wants a late checkout","draft":"Late checkout is fine."}`).Want(t, 200)

	var body string
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select body from notification where user_id = $1 and key like 'workitem:%'`, h.desk2.ID).Scan(&body)
	}))
	if !strings.Contains(body, "Guest wants a late checkout") {
		t.Fatalf("the bell does not carry the note: %q", body)
	}

	var now struct {
		Groups []struct {
			Items []struct{ Kind, ID, Note, Draft string }
		}
	}
	testkit.Must(t, json.Unmarshal([]byte(h.desk2.Do("GET", "/api/team/now", &h.prop, "").Want(t, 200).Body), &now))
	found := false
	for _, g := range now.Groups {
		for _, i := range g.Items {
			if i.ID == r.String() && i.Note == "Guest wants a late checkout" && i.Draft == "Late checkout is fine." {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("the item does not carry its note and draft: %+v", now)
	}
}
