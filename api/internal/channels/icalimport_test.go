package channels_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/channels"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"
)

// feeds stands in for the booking sites: the test sets the calendar text or an error per address.
type feeds map[string]any

func (f feeds) fetch(_ context.Context, url string) ([]byte, error) {
	switch v := f[url].(type) {
	case error:
		return nil, v
	case string:
		return []byte(v), nil
	}
	return nil, errors.New("no such feed")
}

func cal(events ...string) string {
	s := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n"
	for i, e := range events {
		from, to, _ := strings.Cut(e, "-")
		s += fmt.Sprintf("BEGIN:VEVENT\r\nUID:e%d@airbnb.com\r\nDTSTART;VALUE=DATE:%s\r\nDTEND;VALUE=DATE:%s\r\nSUMMARY:Reserved\r\nDESCRIPTION:Jane Doe 0901234567\r\nEND:VEVENT\r\n", i, from, to)
	}
	return s + "END:VCALENDAR\r\n"
}

const feedURL = "https://www.airbnb.com/calendar/ical/1.ics?s=x"

func (h *hotel) blocked(t *testing.T, day string) string {
	return h.row(t, `select blocked::text from inventory where room_type_id = $1 and date = $2::date`, h.rt, day)
}

type importOut struct {
	ID, Name, URL, LastError string
	RoomTypeID, RoomNumber   string
	LastSyncAt               *string
	Nights, Conflicts        int
}

func (h *hotel) imports(t *testing.T) []importOut {
	var out []importOut
	testkit.Must(t, json.Unmarshal([]byte(h.manager.Do("GET", "/api/channel/ical-imports", &h.w.A1, "").Want(t, 200).Body), &out))
	return out
}

func (h *hotel) addImport(t *testing.T, url string) string {
	return idOf(t, h.manager.Do("POST", "/api/channel/ical-imports", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"Airbnb","url":%q}`, h.rt, url)).Want(t, 201))
}

func TestImportLinksAreChecked(t *testing.T) {
	h := newHotel(t, 1)
	body := func(u string) string { return fmt.Sprintf(`{"roomTypeId":%q,"name":"Airbnb","url":%q}`, h.rt, u) }
	h.desk.Do("POST", "/api/channel/ical-imports", &h.w.A1, body(feedURL)).Want(t, 403)
	h.manager.Do("POST", "/api/channel/ical-imports", &h.w.A1, body("http://www.airbnb.com/a.ics")).Want(t, 400)
	h.manager.Do("POST", "/api/channel/ical-imports", &h.w.A1, body("https://hotel.example/api/ical/abc.ics")).Want(t, 400) // our own feed
	h.manager.Do("POST", "/api/channel/ical-imports", &h.w.A1, `{"roomTypeId":"`+h.rt+`","name":"","url":"`+feedURL+`"}`).Want(t, 400)
	h.manager.Do("POST", "/api/channel/ical-imports", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q,"name":"A","url":%q}`, "00000000-0000-0000-0000-000000000000", feedURL)).Want(t, 404)
	h.addImport(t, feedURL)
	if got := h.imports(t); len(got) != 1 || got[0].LastSyncAt != nil || got[0].Name != "Airbnb" {
		t.Fatalf("new import: %+v", got)
	}
}

func TestSyncClosesTheNightsAndReleasesThemWhenTheEventsVanish(t *testing.T) {
	h := newHotel(t, 1)
	f := feeds{feedURL: cal("20261210-20261212", "20261220-20261221")}
	h.addImport(t, feedURL)
	n, err := channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	testkit.Must(t, err)
	if n != 1 {
		t.Fatalf("synced %d feeds", n)
	}
	for day, want := range map[string]string{"2026-12-09": "0", "2026-12-10": "1", "2026-12-11": "1", "2026-12-12": "0", "2026-12-20": "1"} {
		if got := h.blocked(t, day); got != want {
			t.Errorf("%s blocked %s, want %s", day, got, want)
		}
	}
	if got := h.imports(t)[0]; got.LastSyncAt == nil || got.LastError != "" || got.Nights != 3 {
		t.Fatalf("status after sync: %+v", got)
	}
	// Our own calendar does not repeat the imported nights, so the other site never gets its own booking back.
	h.manager.Do("POST", "/api/channel/ical", &h.w.A1, fmt.Sprintf(`{"roomTypeId":%q}`, h.rt)).Want(t, 200)
	var l []struct{ Token string }
	testkit.Must(t, json.Unmarshal([]byte(h.manager.Do("GET", "/api/channel/ical", &h.w.A1, "").Body), &l))
	if got := h.w.Anon("GET", "/api/ical/"+l[0].Token+".ics", "").Want(t, 200).Body; strings.Contains(got, "BEGIN:VEVENT") {
		t.Fatalf("imported nights leak into our feed: %s", got)
	}
	// Syncing again changes nothing.
	_, err = channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	testkit.Must(t, err)
	if got := h.blocked(t, "2026-12-10"); got != "1" {
		t.Fatalf("second sync blocked %s", got)
	}
	// One event vanishes, the other stays.
	f[feedURL] = cal("20261210-20261212")
	_, err = channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	testkit.Must(t, err)
	if a, b := h.blocked(t, "2026-12-20"), h.blocked(t, "2026-12-11"); a != "0" || b != "1" {
		t.Fatalf("after one event vanished: %s %s", a, b)
	}
}

func TestAFailedFetchKeepsTheNightsClosedAndShowsTheError(t *testing.T) {
	h := newHotel(t, 1)
	f := feeds{feedURL: cal("20261210-20261212")}
	h.addImport(t, feedURL)
	_, _ = channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	f[feedURL] = errors.New("the site answered 403")
	_, err := channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	testkit.Must(t, err)
	got := h.imports(t)[0]
	if got.LastError != "the site answered 403" || got.LastSyncAt == nil || h.blocked(t, "2026-12-10") != "1" {
		t.Fatalf("after failure: %+v blocked %s", got, h.blocked(t, "2026-12-10"))
	}
	f[feedURL] = "<html>sign in</html>"
	_, _ = channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	if got := h.imports(t)[0]; got.LastError == "" || h.blocked(t, "2026-12-10") != "1" {
		t.Fatalf("a page that is not a calendar: %+v", got)
	}
	f[feedURL] = cal("20261210-20261212")
	_, _ = channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	if got := h.imports(t)[0]; got.LastError != "" {
		t.Fatalf("error not cleared: %+v", got)
	}
}

func TestANightAlreadySoldHereIsCountedAsAConflictAndNeverGoesNegative(t *testing.T) {
	h := newHotel(t, 1)
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update inventory set sold = 1 where room_type_id = $1 and date = '2026-12-10'`, h.rt)
		return err
	}))
	f := feeds{feedURL: cal("20261210-20261212")}
	h.addImport(t, feedURL)
	_, _ = channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	if got := h.imports(t)[0]; got.Conflicts != 1 || got.Nights != 1 || h.blocked(t, "2026-12-10") != "0" || h.blocked(t, "2026-12-11") != "1" {
		t.Fatalf("conflict: %+v", got)
	}
	f[feedURL] = cal()
	_, _ = channels.SyncImports(testkit.Ctx, h.w.Pool, f.fetch, h.w.Now)
	if a, b := h.blocked(t, "2026-12-10"), h.blocked(t, "2026-12-11"); a != "0" || b != "0" {
		t.Fatalf("after release: %s %s", a, b)
	}
}

func TestDeletingAnImportReleasesItsNightsAndSyncNowWorksForManagersOnly(t *testing.T) {
	h := newHotel(t, 1)
	id := h.addImport(t, feedURL)
	channels.ImportFetch = feeds{feedURL: cal("20261210-20261212")}.fetch
	defer func() { channels.ImportFetch = channels.SafeFetch }()
	h.desk.Do("POST", "/api/channel/ical-imports/"+id+"/sync", &h.w.A1, "").Want(t, 403)
	h.manager.Do("POST", "/api/channel/ical-imports/"+id+"/sync", &h.w.A1, "").Want(t, 200)
	if h.blocked(t, "2026-12-10") != "1" {
		t.Fatal("sync now did not close the nights")
	}
	h.desk.Do("DELETE", "/api/channel/ical-imports/"+id, &h.w.A1, "").Want(t, 403)
	h.manager.Do("DELETE", "/api/channel/ical-imports/"+id, &h.w.A1, "").Want(t, 200)
	if h.blocked(t, "2026-12-10") != "0" || len(h.imports(t)) != 0 {
		t.Fatal("delete left nights closed")
	}
	h.manager.Do("DELETE", "/api/channel/ical-imports/"+id, &h.w.A1, "").Want(t, 404)
}
