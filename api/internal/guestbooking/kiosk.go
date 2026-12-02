package guestbooking

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// Self check-in (spec: docs/superpowers/plans/2026-12-02-self-check-in.md). A tablet in the lobby has a
// device key and no staff session. Guests find their booking and fill in their registration there; the
// desk still confirms the check-in.

const (
	pairLife   = 10 * time.Minute
	deviceCook = "kiosk"
)

// tablet is the paired device a public kiosk request came from.
type tablet struct{ org, prop, device uuid.UUID }

type kioskSettings struct {
	Enabled      bool   `json:"enabled"`
	Rules        string `json:"rules"`
	KeyText      string `json:"keyText"`
	WifiName     string `json:"wifiName"`
	WifiPassword string `json:"wifiPassword"`
	Breakfast    string `json:"breakfast"`
}

func (h *handler) mountKiosk(mux *http.ServeMux) {
	owner := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.BrandingConfigure)(f))
	}
	mux.HandleFunc("/api/kiosk/settings", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: owner(h.getKiosk), http.MethodPut: owner(h.putKiosk)}))
	mux.HandleFunc("/api/kiosk/pairing-codes", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: owner(h.newPairingCode)}))
	mux.HandleFunc("/api/kiosk/devices", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: owner(h.listDevices)}))
	mux.HandleFunc("/api/kiosk/devices/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodDelete: owner(h.revokeDevice)}))
	mux.HandleFunc("/api/public/{slug}/kiosk/status", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.kioskStatus}))
	mux.HandleFunc("/api/public/{slug}/kiosk/pair", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.kioskPair}))
	h.mountKioskGuest(mux)
	h.mountKioskDesk(mux)
	h.mountArrival(mux)
}

func readKiosk(ctx pgx.Tx, r *http.Request, prop uuid.UUID) (s kioskSettings, err error) {
	err = ctx.QueryRow(r.Context(), `select enabled, rules, key_text, wifi_name, wifi_password, breakfast from kiosk_settings where property_id = $1`, prop).
		Scan(&s.Enabled, &s.Rules, &s.KeyText, &s.WifiName, &s.WifiPassword, &s.Breakfast)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return
}

func (h *handler) getKiosk(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var s kioskSettings
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) { s, e = readKiosk(tx, r, a.PropertyID); return })
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

func (h *handler) putKiosk(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in kioskSettings
	if !readJSON(w, r, &in) {
		return
	}
	long := func(s string, n int) bool { return utf8.RuneCountInString(s) > n }
	if long(in.Rules, 4000) || long(in.KeyText, 500) || long(in.WifiName, 200) || long(in.WifiPassword, 200) || long(in.Breakfast, 500) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "One of the texts is too long.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into kiosk_settings (property_id, organization_id, enabled, rules, key_text, wifi_name, wifi_password, breakfast)
			values ($1, $2, $3, $4, $5, $6, $7, $8)
			on conflict (property_id) do update set enabled = excluded.enabled, rules = excluded.rules, key_text = excluded.key_text,
			wifi_name = excluded.wifi_name, wifi_password = excluded.wifi_password, breakfast = excluded.breakfast`,
			a.PropertyID, a.OrgID, in.Enabled, in.Rules, in.KeyText, in.WifiName, in.WifiPassword, in.Breakfast); err != nil {
			return err
		}
		if !in.Enabled { // turning it off ends the sessions in progress
			if _, err := tx.Exec(r.Context(), `update kiosk_visit set state = 'closed' where property_id = $1 and state <> 'closed'`, a.PropertyID); err != nil {
				return err
			}
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "kiosk.settings", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"enabled": in.Enabled}})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}

func (h *handler) newPairingCode(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct{ Name string }
	if !readJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give the tablet a name.")
		return
	}
	n, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	code := fmt.Sprintf("%08d", n)
	expires := h.Clock().Add(pairLife)
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `insert into kiosk_pairing (id, organization_id, property_id, code_hash, name, expires_at) values ($1, $2, $3, $4, $5, $6)`,
			ids.New(), a.OrgID, a.PropertyID, hashOf(code), name, expires)
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"code": code, "expiresAt": expires})
}

func (h *handler) listDevices(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	type device struct {
		ID         uuid.UUID `json:"id"`
		Name       string    `json:"name"`
		LastSeenAt time.Time `json:"lastSeenAt"`
	}
	out := []device{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select id, name, last_seen_at from kiosk_device where property_id = $1 and revoked_at is null order by created_at`, a.PropertyID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[device])
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) revokeDevice(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(r.Context(), `update kiosk_device set revoked_at = $3 where id = $1 and property_id = $2 and revoked_at is null returning name`, id, a.PropertyID, h.Clock()).Scan(&name); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update kiosk_visit set state = 'closed' where device_id = $1`, id); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "kiosk.revoked", TargetType: "kiosk_device", TargetID: id, TargetLabel: name})
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// deviceOf finds the paired, not revoked tablet the cookie belongs to, in this hotel only.
func (h *handler) deviceOf(r *http.Request, tx pgx.Tx, prop uuid.UUID) (uuid.UUID, bool, error) {
	c, err := r.Cookie(deviceCook)
	if err != nil || c.Value == "" {
		return uuid.Nil, false, nil
	}
	var id uuid.UUID
	err = tx.QueryRow(r.Context(), `update kiosk_device set last_seen_at = $3 where property_id = $1 and key_hash = $2 and revoked_at is null returning id`, prop, hashOf(c.Value), h.Clock()).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	return id, err == nil, err
}

// withDevice runs f for a request from a paired tablet of an hotel that has self check-in turned on.
// The device is checked on every request, so a removed tablet stops at once, even in a guest's session.
func (h *handler) withDevice(f func(http.ResponseWriter, *http.Request, tablet)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		org, prop, ok := h.resolve(w, r)
		if !ok {
			return
		}
		var t tablet
		var on, paired bool
		err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
			id, p, err := h.deviceOf(r, tx, prop)
			if err != nil {
				return err
			}
			s, err := readKiosk(tx, r, prop)
			t, paired, on = tablet{org, prop, id}, p, s.Enabled
			return err
		})
		switch {
		case err != nil:
			httpx.InternalError(w, err)
		case !paired:
			httpx.Error(w, http.StatusUnauthorized, "unpaired", "This tablet is not set up.")
		case !on:
			httpx.Error(w, http.StatusForbidden, "off", "Self check-in is turned off.")
		default:
			f(w, r, t)
		}
	}
}

func (h *handler) kioskStatus(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok {
		return
	}
	state := "ready"
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		s, err := readKiosk(tx, r, prop)
		if err != nil {
			return err
		}
		if !s.Enabled {
			state = "off"
			return nil
		}
		if _, paired, err := h.deviceOf(r, tx, prop); err != nil || !paired {
			state = "unpaired"
			return err
		}
		return nil
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"state": state})
}

func (h *handler) kioskPair(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "kiosk-pair:"+prop.String(), 5, 10*time.Minute) {
		return
	}
	var in struct{ Code string }
	if !readJSON(w, r, &in) {
		return
	}
	key := make([]byte, 24)
	if _, err := rand.Read(key); err != nil {
		httpx.InternalError(w, err)
		return
	}
	secret := base64.RawURLEncoding.EncodeToString(key)
	now := h.Clock()
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(r.Context(), `update kiosk_pairing set used_at = $3 where id = (select id from kiosk_pairing where property_id = $1 and code_hash = $2 and used_at is null and expires_at > $3 for update) returning name`,
			prop, hashOf(strings.TrimSpace(in.Code)), now).Scan(&name); err != nil {
			return err
		}
		id := ids.New()
		if _, err := tx.Exec(r.Context(), `insert into kiosk_device (id, organization_id, property_id, name, key_hash, last_seen_at, created_at) values ($1, $2, $3, $4, $5, $6, $6)`,
			id, org, prop, name, hashOf(secret), now); err != nil {
			return err
		}
		return audit.RecordSystem(r.Context(), tx, org, "kiosk", audit.Entry{Action: "kiosk.paired", TargetType: "kiosk_device", TargetID: id, TargetLabel: name})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "no_match", "That code did not work.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: deviceCook, Value: secret, Path: "/api/public/" + r.PathValue("slug") + "/kiosk", MaxAge: 5 * 365 * 24 * 3600, HttpOnly: true, Secure: h.CookieSecure, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}
