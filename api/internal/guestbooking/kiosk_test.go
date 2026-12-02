package guestbooking_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/testkit"

	"github.com/jackc/pgx/v5"
)

func TestKioskTablesHideOtherOrganizations(t *testing.T) {
	w := testkit.New(t)
	err := db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into kiosk_settings (property_id, organization_id, enabled) values ($1, $2, true)`, w.A1, w.OrgA)
		if err != nil {
			return err
		}
		_, err = tx.Exec(testkit.Ctx, `insert into kiosk_device (id, organization_id, property_id, name, key_hash, last_seen_at, created_at) values ($1, $2, $3, 'Lobby', 'x', $4, $4)`, ids.New(), w.OrgA, w.A1, time.Now())
		return err
	})
	testkit.Must(t, err)
	for _, table := range []string{"kiosk_settings", "kiosk_pairing", "kiosk_device", "kiosk_visit", "stay_signature"} {
		var n int
		testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgB, func(tx pgx.Tx) error {
			return tx.QueryRow(testkit.Ctx, `select count(*) from `+table).Scan(&n)
		}))
		if n != 0 {
			t.Fatalf("org B read %d rows of %s", n, table)
		}
	}
	var n int
	testkit.Must(t, db.WithOrg(testkit.Ctx, w.Pool, w.OrgA, func(tx pgx.Tx) error {
		return tx.QueryRow(testkit.Ctx, `select count(*) from kiosk_device`).Scan(&n)
	}))
	if n != 1 {
		t.Fatalf("org A lost its own device: %d", n)
	}
}

type tabReply struct {
	Status  int
	Body    string
	Cookies []*http.Cookie
}

func (r tabReply) Want(t *testing.T, status int, contains ...string) tabReply {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status %d, want %d; body %s", r.Status, status, r.Body)
	}
	for _, c := range contains {
		if !strings.Contains(r.Body, c) {
			t.Fatalf("body %s does not contain %q", r.Body, c)
		}
	}
	return r
}

// call sends a request as a tablet: no staff session, the device cookie and the visit header when given.
func (h *hotel) call(t *testing.T, method, path, body, device, session string) tabReply {
	t.Helper()
	req, err := http.NewRequest(method, h.w.Srv.URL+"/api/public/a1/kiosk"+path, strings.NewReader(body))
	testkit.Must(t, err)
	if device != "" {
		req.AddCookie(&http.Cookie{Name: "kiosk", Value: device})
	}
	if session != "" {
		req.Header.Set("X-Kiosk-Session", session)
	}
	if method != http.MethodGet {
		req.Header.Set("X-CSRF-Token", "t")
		req.AddCookie(&http.Cookie{Name: "csrf", Value: "t"})
	}
	res, err := http.DefaultClient.Do(req)
	testkit.Must(t, err)
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return tabReply{res.StatusCode, string(b), res.Cookies()}
}

func (h *hotel) code(t *testing.T, name string) string {
	t.Helper()
	r := h.owner.Do("POST", "/api/kiosk/pairing-codes", h.prop, fmt.Sprintf(`{"name":%q}`, name)).Want(t, 200)
	var out struct{ Code string }
	testkit.Must(t, json.Unmarshal([]byte(r.Body), &out))
	return out.Code
}

// pairTablet pairs a tablet and returns its device key.
func (h *hotel) pairTablet(t *testing.T) string {
	t.Helper()
	r := h.call(t, "POST", "/pair", fmt.Sprintf(`{"code":%q}`, h.code(t, "Lobby")), "", "").Want(t, 204)
	for _, c := range r.Cookies {
		if c.Name == "kiosk" {
			if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
				t.Fatalf("the device cookie must be HttpOnly and SameSite=Strict: %+v", c)
			}
			return c.Value
		}
	}
	t.Fatal("pairing set no device cookie")
	return ""
}

func (h *hotel) kioskOn(t *testing.T) {
	t.Helper()
	h.owner.Do("PUT", "/api/kiosk/settings", h.prop, `{"enabled":true,"rules":"No smoking.","keyText":"At the desk","wifiName":"Guest","wifiPassword":"s3cret-pw","breakfast":"07:00 to 10:00"}`).Want(t, 200)
}

func TestKioskIsOffByDefault(t *testing.T) {
	h := newHotel(t, 1)
	h.call(t, "GET", "/status", "", "", "").Want(t, 200, `"state":"off"`)
	dev := h.pairTablet(t)
	h.kioskOn(t)
	h.call(t, "GET", "/status", "", "", "").Want(t, 200, `"state":"unpaired"`)
	h.call(t, "GET", "/status", "", dev, "").Want(t, 200, `"state":"ready"`)
}

func TestOnlyTheOwnerChangesKioskSettings(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	for _, p := range []*testkit.Person{h.mgr, desk} {
		p.Do("GET", "/api/kiosk/settings", h.prop, "").Want(t, 403)
		p.Do("PUT", "/api/kiosk/settings", h.prop, `{"enabled":true}`).Want(t, 403)
		p.Do("POST", "/api/kiosk/pairing-codes", h.prop, `{"name":"x"}`).Want(t, 403)
		p.Do("GET", "/api/kiosk/devices", h.prop, "").Want(t, 403)
	}
	h.kioskOn(t)
	h.owner.Do("GET", "/api/kiosk/settings", h.prop, "").Want(t, 200, `"enabled":true`, `"wifiName":"Guest"`)
}

func TestAPairingCodeWorksOnce(t *testing.T) {
	h := newHotel(t, 1)
	code := h.code(t, "Lobby")
	h.call(t, "POST", "/pair", fmt.Sprintf(`{"code":%q}`, code), "", "").Want(t, 204)
	h.call(t, "POST", "/pair", fmt.Sprintf(`{"code":%q}`, code), "", "").Want(t, 404)
	h.owner.Do("GET", "/api/kiosk/devices", h.prop, "").Want(t, 200, `"name":"Lobby"`)
}

func TestAnOldPairingCodeFails(t *testing.T) {
	h := newHotel(t, 1)
	code := h.code(t, "Lobby")
	h.w.Advance(11 * time.Minute)
	h.call(t, "POST", "/pair", fmt.Sprintf(`{"code":%q}`, code), "", "").Want(t, 404)
}

func TestPairingStopsAfter5Tries(t *testing.T) {
	h := newHotel(t, 1)
	code := h.code(t, "Lobby")
	for i := 0; i < 5; i++ {
		h.call(t, "POST", "/pair", `{"code":"00000000"}`, "", "").Want(t, 404)
	}
	h.call(t, "POST", "/pair", fmt.Sprintf(`{"code":%q}`, code), "", "").Want(t, 429, "slow_down")
}

func TestARevokedTabletIsUnpaired(t *testing.T) {
	h := newHotel(t, 1)
	h.kioskOn(t)
	dev := h.pairTablet(t)
	h.call(t, "GET", "/status", "", dev, "").Want(t, 200, `"ready"`)
	id := h.row(t, `select id::text from kiosk_device`)
	h.owner.Do("DELETE", "/api/kiosk/devices/"+id, h.prop, "").Want(t, 204)
	h.call(t, "GET", "/status", "", dev, "").Want(t, 200, `"unpaired"`)
}

func TestAnotherHotelsCookieIsUnpaired(t *testing.T) {
	h := newHotel(t, 1)
	h.kioskOn(t)
	dev := h.pairTablet(t)
	// a2 is another property of the same organization and has its own device list
	h.owner.Do("PUT", "/api/kiosk/settings", &h.w.A2, `{"enabled":true}`).Want(t, 200)
	req, _ := http.NewRequest("GET", h.w.Srv.URL+"/api/public/a2/kiosk/status", nil)
	req.AddCookie(&http.Cookie{Name: "kiosk", Value: dev})
	res, err := http.DefaultClient.Do(req)
	testkit.Must(t, err)
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(b), `"unpaired"`) {
		t.Fatalf("a2 accepted a1's tablet: %s", b)
	}
}

func TestKioskChangesAreAudited(t *testing.T) {
	h := newHotel(t, 1)
	h.kioskOn(t)
	h.pairTablet(t)
	h.owner.Do("DELETE", "/api/kiosk/devices/"+h.row(t, `select id::text from kiosk_device`), h.prop, "").Want(t, 204)
	for _, a := range []string{"kiosk.settings", "kiosk.paired", "kiosk.revoked"} {
		if h.row(t, `select count(*)::text from audit_log where action = $1`, a) == "0" {
			t.Fatalf("no audit entry %s", a)
		}
	}
	if n := h.row(t, `select count(*)::text from audit_log where action like 'kiosk.%' and (coalesce(after::text, '') like '%s3cret%' or coalesce(before::text, '') like '%s3cret%')`); n != "0" {
		t.Fatal("the Wi-Fi password is in the audit trail")
	}
}
