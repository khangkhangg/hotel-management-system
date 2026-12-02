package messaging_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/messaging"
	"hotelpms/api/internal/testkit"
)

type item struct {
	Kind    string `json:"kind"`
	Enabled bool   `json:"enabled"`
	Locked  bool   `json:"locked"`
	Channel string `json:"channel"`
}

type list struct {
	Country   string   `json:"country"`
	Languages []string `json:"languages"`
	CanEdit   bool     `json:"canEdit"`
	Items     []item   `json:"items"`
}

func get(t *testing.T, p *testkit.Person, w *testkit.World, path string, out any) {
	t.Helper()
	if err := json.Unmarshal([]byte(p.Do("GET", path, &w.A1, "").Want(t, 200).Body), out); err != nil {
		t.Fatal(err)
	}
}

func find(l list, kind string) item {
	for _, i := range l.Items {
		if i.Kind == kind {
			return i
		}
	}
	return item{}
}

func setup(t *testing.T) (*testkit.World, *testkit.Person, *testkit.Person) {
	w := testkit.New(t, messaging.Mount)
	return w, w.Member(w.OrgA, &w.A1, "manager"), w.Member(w.OrgA, &w.A1, "front_desk")
}

// checkAll writes and checks a text in every language, so a switch can go on.
func checkAll(t *testing.T, m *testkit.Person, w *testkit.World, tmpl string, langs []string) {
	for _, l := range langs {
		m.Do("PUT", "/api/messages/templates/"+tmpl+"/texts/"+l, &w.A1, `{"subject":"Hello","body":"Hello {guest name}, room {booking code}"}`).Want(t, 204)
		m.Do("POST", "/api/messages/templates/"+tmpl+"/texts/"+l+"/check", &w.A1, "").Want(t, 204)
	}
}

func templateID(t *testing.T, m *testkit.Person, w *testkit.World, rule string) string {
	var ts []struct {
		ID       string `json:"id"`
		RuleKind string `json:"ruleKind"`
	}
	get(t, m, w, "/api/messages/templates", &ts)
	for _, x := range ts {
		if x.RuleKind == rule {
			return x.ID
		}
	}
	t.Fatalf("no template for %s", rule)
	return ""
}

func TestListShowsSevenAutomaticMessagesWithTodaysBehaviour(t *testing.T) {
	w, m, _ := setup(t)
	var l list
	get(t, m, w, "/api/messages/automatic", &l)
	if len(l.Items) != 7 {
		t.Fatalf("%d items, want 7", len(l.Items))
	}
	if find(l, "arrival_info").Enabled {
		t.Fatal("arrival information must be off until the hotel switches it on")
	}
	if !find(l, "booking_confirmation").Enabled || find(l, "room_ready").Enabled || !find(l, "reconfirm").Enabled {
		t.Fatalf("defaults wrong: %+v", l.Items)
	}
	if strings.Join(l.Languages, ",") != "en,vi,ru" || !l.CanEdit {
		t.Fatalf("languages %v canEdit %v", l.Languages, l.CanEdit)
	}
}

func TestSwitchOnIsLockedUntilEveryLanguageIsChecked(t *testing.T) {
	w, m, _ := setup(t)
	m.Do("PUT", "/api/messages/automatic/room_ready", &w.A1, `{"enabled":true}`).Want(t, 409, "locked")
	var l list
	get(t, m, w, "/api/messages/automatic", &l)
	if i := find(l, "room_ready"); !i.Locked || i.Enabled {
		t.Fatalf("room_ready %+v", i)
	}
	checkAll(t, m, w, templateID(t, m, w, "room_ready"), []string{"en", "vi", "ru"})
	m.Do("PUT", "/api/messages/automatic/room_ready", &w.A1, `{"enabled":true}`).Want(t, 204)
	get(t, m, w, "/api/messages/automatic", &l)
	if i := find(l, "room_ready"); !i.Enabled || i.Locked {
		t.Fatalf("room_ready %+v", i)
	}
}

func TestEditingATextClearsItsCheck(t *testing.T) {
	w, m, _ := setup(t)
	id := templateID(t, m, w, "room_ready")
	checkAll(t, m, w, id, []string{"en", "vi", "ru"})
	m.Do("PUT", "/api/messages/templates/"+id+"/texts/vi", &w.A1, `{"subject":"Xin chao","body":"Phong san sang"}`).Want(t, 204)
	m.Do("PUT", "/api/messages/automatic/room_ready", &w.A1, `{"enabled":true}`).Want(t, 409, "vi")
}

func TestBookingConfirmationCannotBeSwitchedOff(t *testing.T) {
	w, m, _ := setup(t)
	m.Do("PUT", "/api/messages/automatic/booking_confirmation", &w.A1, `{"enabled":false}`).Want(t, 409)
}

func TestDoorAndWifiFieldsBelongToArrivalInformationOnly(t *testing.T) {
	w, m, _ := setup(t)
	body := `{"subject":"Your room {room}","body":"Door {door code}, wifi {wifi name} {wifi password}, {instructions}"}`
	m.Do("PUT", "/api/messages/templates/"+templateID(t, m, w, "arrival_info")+"/texts/en", &w.A1, body).Want(t, 204)
	for _, kind := range []string{"booking_confirmation", "room_ready"} {
		m.Do("PUT", "/api/messages/templates/"+templateID(t, m, w, kind)+"/texts/en", &w.A1, body).Want(t, 400, "room")
	}
}

func TestUnknownPlaceholderIsRefused(t *testing.T) {
	w, m, _ := setup(t)
	id := templateID(t, m, w, "room_ready")
	m.Do("PUT", "/api/messages/templates/"+id+"/texts/en", &w.A1, `{"subject":"x","body":"Hi {passport number}"}`).Want(t, 400, "passport number")
}

func TestFrontDeskReadsButCannotChange(t *testing.T) {
	w, m, d := setup(t)
	var l list
	get(t, d, w, "/api/messages/automatic", &l)
	if l.CanEdit {
		t.Fatal("front desk can edit")
	}
	d.Do("PUT", "/api/messages/automatic/reconfirm", &w.A1, `{"enabled":false}`).Want(t, 403)
	d.Do("PUT", "/api/messages/templates/"+templateID(t, m, w, "room_ready")+"/texts/en", &w.A1, `{"subject":"x","body":"y"}`).Want(t, 403)
}

func TestHousekeepingHasNoAccess(t *testing.T) {
	w, _, _ := setup(t)
	h := w.Member(w.OrgA, &w.A1, "housekeeping")
	h.Do("GET", "/api/messages/automatic", &w.A1, "").Want(t, 403)
}

func TestBrazilNeedsPortugueseNotVietnamese(t *testing.T) {
	w, m, _ := setup(t)
	if err := db.WithOrg(context.Background(), w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `insert into duty_labour_rule (organization_id, property_id, country) values ($1, $2, 'BR') on conflict (organization_id, property_id) do update set country = 'BR'`, w.OrgA, w.A1)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var l list
	get(t, m, w, "/api/messages/automatic", &l)
	if strings.Join(l.Languages, ",") != "en,pt" || l.Country != "BR" {
		t.Fatalf("languages %v", l.Languages)
	}
}

func TestTheHotelRulesCountryDecidesTheLanguages(t *testing.T) {
	w, m, _ := setup(t)
	if err := db.WithOrg(context.Background(), w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `insert into hotel_rules (property_id, organization_id, country, vat_percent) values ($1, $2, 'US', 0)`, w.A1, w.OrgA)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var l list
	get(t, m, w, "/api/messages/automatic", &l)
	if strings.Join(l.Languages, ",") != "en" || l.Country != "US" {
		t.Fatalf("languages %v of %s", l.Languages, l.Country)
	}
}

func TestEditingACheckedTextKeepsTheOldWordsGoingOutUntilChecked(t *testing.T) {
	w, m, _ := setup(t)
	id := templateID(t, m, w, "room_ready")
	vi := "/api/messages/templates/" + id + "/texts/vi"
	m.Do("PUT", vi, &w.A1, `{"subject":"Old subject","body":"Old words"}`).Want(t, 204)
	m.Do("POST", vi+"/check", &w.A1, "").Want(t, 204)
	m.Do("PUT", vi, &w.A1, `{"subject":"New subject","body":"New words"}`).Want(t, 204)

	sends := func(subject, body string) {
		t.Helper()
		if err := db.WithOrg(context.Background(), w.Pool, w.OrgA, func(tx pgx.Tx) error {
			s, b, err := messaging.Compose(context.Background(), tx, w.A1, "room_ready", "vi", nil)
			if s != subject || b != body {
				t.Fatalf("guest gets %q %q, want %q %q", s, b, subject, body)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	sends("Old subject", "Old words")
	var d struct {
		Texts []struct {
			Language    string `json:"language"`
			Subject     string `json:"subject"`
			Body        string `json:"body"`
			PendingBody string `json:"pendingBody"`
			Checked     bool   `json:"checked"`
		} `json:"texts"`
	}
	get(t, m, w, "/api/messages/templates/"+id, &d)
	if x := d.Texts[1]; x.Language != "vi" || x.Checked || x.Subject != "New subject" || x.Body != "Old words" || x.PendingBody != "New words" {
		t.Fatalf("%+v", d.Texts)
	}
	m.Do("POST", vi+"/check", &w.A1, "").Want(t, 204)
	sends("New subject", "New words")
}

func TestAutomaticMessagesSayHowTheyReallyGo(t *testing.T) {
	w, m, _ := setup(t)
	// A WhatsApp choice saved before it was withdrawn changes nothing.
	m.Do("PUT", "/api/messages/automatic/room_ready", &w.A1, `{"enabled":false}`).Want(t, 204)
	if err := db.WithOrg(context.Background(), w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `update automation_setting set channel = 'whatsapp' where property_id = $1`, w.A1)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	m.Do("PUT", "/api/messages/automatic/reconfirm", &w.A1, `{"channel":"whatsapp"}`).Want(t, 400)
	var l list
	get(t, m, w, "/api/messages/automatic", &l)
	for _, i := range l.Items {
		want := "email"
		if i.Kind == "room_ready" || i.Kind == "review_request" {
			want = "chat"
		}
		if i.Channel != want {
			t.Fatalf("%s goes by %s, want %s", i.Kind, i.Channel, want)
		}
	}
}

func TestCustomTemplateAndSentLogStayInTheirOrganization(t *testing.T) {
	w, m, _ := setup(t)
	m.Do("POST", "/api/messages/templates", &w.A1, `{"name":"Deposit reminder"}`).Want(t, 201)
	b := w.Member(w.OrgB, &w.B1, "manager")
	if r := b.Do("GET", "/api/messages/templates", &w.B1, "").Want(t, 200); strings.Contains(r.Body, "Deposit reminder") {
		t.Fatal("org B sees org A's template")
	}
	if err := db.WithOrg(context.Background(), w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return messaging.Log(context.Background(), tx, w.OrgA, w.A1, uuid.Nil, "Ana", "reconfirm", "email", "bounced", w.Now)
	}); err != nil {
		t.Fatal(err)
	}
	if r := m.Do("GET", "/api/messages/sent", &w.A1, "").Want(t, 200, "bounced"); !strings.Contains(r.Body, "Ana") {
		t.Fatal(r.Body)
	}
	if r := b.Do("GET", "/api/messages/sent", &w.B1, "").Want(t, 200); strings.Contains(r.Body, "Ana") {
		t.Fatal("org B sees org A's log")
	}
	for _, tb := range []string{"message_template", "message_text", "message_log"} {
		var n int
		if err := db.WithOrg(context.Background(), w.Pool, w.OrgB, func(tx pgx.Tx) error {
			return tx.QueryRow(context.Background(), `select count(*) from `+tb+` where organization_id = $1`, w.OrgA).Scan(&n)
		}); err != nil || n != 0 {
			t.Fatalf("%s: org B sees %d of org A rows (%v)", tb, n, err)
		}
	}
}
