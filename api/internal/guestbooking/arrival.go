package guestbooking

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/invoices"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/messaging"
)

// Arrival information: the room, door code and wifi a guest needs on arrival. The guest sees it on the booking page
// only after the hotel's release rule is met. The door code is sealed in the database and is never logged or mailed.

var releaseRules = []string{"after_checkin", "arrival_day_after_id", "after_payment"}

type arrivalRoom struct {
	Number       string `json:"number"`
	DoorCode     string `json:"doorCode"`
	WifiName     string `json:"wifiName"`
	WifiPassword string `json:"wifiPassword"`
	Note         string `json:"note"`
}

// Arrival is what the guest sees. Wifi is the hotel's, unless the room has its own.
type Arrival struct {
	Text         string        `json:"text"`
	WifiName     string        `json:"wifiName"`
	WifiPassword string        `json:"wifiPassword"`
	Rooms        []arrivalRoom `json:"rooms"`
}

// sealKey is the key that seals secrets; nil when the server has none.
func sealKey() []byte {
	v := os.Getenv("SECRETS_KEY")
	if v == "" {
		return nil
	}
	sum := sha256.Sum256([]byte(v))
	return sum[:]
}

// shortcut: one checked person is enough, require every guest when hotels ask.
// arrivalOf is nil until the guest may see the arrival information: the desk has checked an identity, the arrival day
// has come in the hotel's time zone, the booking is still live, and the hotel's release rule is met.
func arrivalOf(ctx context.Context, tx pgx.Tx, org, prop, res uuid.UUID, now time.Time) (*Arrival, error) {
	a := &Arrival{Rooms: []arrivalRoom{}}
	var status, rule, from string
	var verified bool
	err := tx.QueryRow(ctx, `select r.status, coalesce(k.release_rule, 'after_checkin'), coalesce(k.key_text, ''), coalesce(k.wifi_name, ''), coalesce(k.wifi_password, ''),
		coalesce((select to_char(min(lower(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id and active), ''),
		exists (select 1 from stay_registration s where s.reservation_id = r.id and s.status = 'verified')
		from reservation r left join kiosk_settings k on k.property_id = r.property_id where r.id = $1 and r.property_id = $2`,
		res, prop).Scan(&status, &rule, &a.Text, &a.WifiName, &a.WifiPassword, &from, &verified)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	today, _, err := booking.HotelToday(ctx, tx, org, prop, now)
	if err != nil {
		return nil, err
	}
	if !verified || from == "" || from > today.Format("2006-01-02") || (status != "confirmed" && status != "checked_in") {
		return nil, nil
	}
	switch rule {
	case "after_checkin":
		if status != "checked_in" {
			return nil, nil
		}
	case "after_payment":
		balance, _, err := folio.Balance(ctx, tx, org, prop, res, now)
		if err != nil || balance < 0 {
			return nil, err
		}
	}
	rows, err := tx.Query(ctx, `select rm.number, a.door_pin_sealed, coalesce(a.note, ''),
			case when coalesce(a.wifi_name, '') <> '' then a.wifi_name else $2 end,
			case when coalesce(a.wifi_name, '') <> '' then a.wifi_password else $3 end
		from reservation_room rr join room rm on rm.id = rr.room_id and rm.organization_id = rr.organization_id
		left join room_access a on a.room_id = rm.id
		where rr.reservation_id = $1 and rr.active order by rm.number`, res, a.WifiName, a.WifiPassword)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var rm arrivalRoom
		var sealed []byte
		if err := rows.Scan(&rm.Number, &sealed, &rm.Note, &rm.WifiName, &rm.WifiPassword); err != nil {
			return nil, err
		}
		if len(sealed) > 0 && sealKey() != nil {
			if pin, err := invoices.Open(sealKey(), sealed); err == nil {
				rm.DoorCode = string(pin)
			}
		}
		a.Rooms = append(a.Rooms, rm)
	}
	return a, rows.Err()
}

// ArrivalLetter builds the arrival email for a booking: the hotel's words and a link to the booking page, never the door
// code. ready is false until the guest may see the arrival information.
func ArrivalLetter(ctx context.Context, tx pgx.Tx, baseURL string, org, prop, res uuid.UUID, now time.Time) (to, name, subject, text string, ready bool, err error) {
	a, err := arrivalOf(ctx, tx, org, prop, res, now)
	if err != nil || a == nil {
		return
	}
	var locale, hotel, slug, code, arrival string
	if err = tx.QueryRow(ctx, `select g.email, g.name, coalesce(nullif(r.locale, ''), g.locale), p.name, p.slug, r.code,
		coalesce((select to_char(min(lower(x.stay)), 'YYYY-MM-DD') from reservation_room x where x.reservation_id = r.id and x.active), '')
		from reservation r join guest g on g.id = r.guest_id join property p on p.id = r.property_id where r.id = $1`, res).
		Scan(&to, &name, &locale, &hotel, &slug, &code, &arrival); err != nil {
		return
	}
	var rooms []string
	wifi, pass := a.WifiName, a.WifiPassword
	for i, rm := range a.Rooms {
		rooms = append(rooms, rm.Number)
		if i == 0 {
			wifi, pass = rm.WifiName, rm.WifiPassword
		}
	}
	subject, text, err = messaging.Compose(ctx, tx, prop, "arrival_info", locale, map[string]string{
		"guest name": name, "booking code": code, "arrival date": arrival, "hotel": hotel,
		"door code": messaging.OnPage(locale), "wifi name": wifi, "wifi password": pass, "room": strings.Join(rooms, ", "), "instructions": a.Text,
	})
	if err != nil {
		return
	}
	link, err := MintLink(ctx, tx, baseURL, slug, org, res, now.AddDate(0, 0, 14))
	text += "\n\n" + link + "\n"
	return to, name, subject, text, true, err
}

func (h *handler) mountArrival(mux *http.ServeMux) {
	guard := func(p access.Permission, f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, p)(f))
	}
	mux.HandleFunc("/api/arrival/settings", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: guard(access.RoomsEdit, h.getArrival), http.MethodPut: guard(access.RoomsEdit, h.putArrival)}))
	mux.HandleFunc("/api/arrival/rooms", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: guard(access.RoomsEdit, h.listAccess)}))
	mux.HandleFunc("/api/arrival/rooms/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: guard(access.RoomsEdit, h.putAccess)}))
	mux.HandleFunc("/api/reservations/{id}/arrival", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: guard(access.CheckIn, h.deskArrival)}))
	mux.HandleFunc("/api/reservations/{id}/arrival/send", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: guard(access.CheckIn, h.sendArrival)}))
}

type arrivalSettings struct {
	ReleaseRule  string `json:"releaseRule"`
	KeyText      string `json:"keyText"`
	WifiName     string `json:"wifiName"`
	WifiPassword string `json:"wifiPassword"`
}

func (h *handler) getArrival(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	s := arrivalSettings{ReleaseRule: "after_checkin"}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `select release_rule, key_text, wifi_name, wifi_password from kiosk_settings where property_id = $1`, a.PropertyID).
			Scan(&s.ReleaseRule, &s.KeyText, &s.WifiName, &s.WifiPassword)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

func (h *handler) putArrival(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in arrivalSettings
	if !readJSON(w, r, &in) {
		return
	}
	if !slices.Contains(releaseRules, in.ReleaseRule) || utf8.RuneCountInString(in.KeyText) > 500 || utf8.RuneCountInString(in.WifiName) > 200 || utf8.RuneCountInString(in.WifiPassword) > 200 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "One of the texts is too long.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into kiosk_settings (property_id, organization_id, release_rule, key_text, wifi_name, wifi_password)
			values ($1, $2, $3, $4, $5, $6)
			on conflict (property_id) do update set release_rule = excluded.release_rule, key_text = excluded.key_text,
				wifi_name = excluded.wifi_name, wifi_password = excluded.wifi_password`,
			a.PropertyID, a.OrgID, in.ReleaseRule, in.KeyText, in.WifiName, in.WifiPassword); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "arrival.settings", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"releaseRule": in.ReleaseRule}})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type roomAccess struct {
	ID           uuid.UUID `json:"id"`
	Number       string    `json:"number"`
	Pin          string    `json:"pin"`
	WifiName     string    `json:"wifiName"`
	WifiPassword string    `json:"wifiPassword"`
	Note         string    `json:"note"`
}

func (h *handler) listAccess(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []roomAccess{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select rm.id, rm.number, x.door_pin_sealed, coalesce(x.wifi_name, ''), coalesce(x.wifi_password, ''), coalesce(x.note, '')
			from room rm left join room_access x on x.room_id = rm.id where rm.property_id = $1 order by rm.number`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var ra roomAccess
			var sealed []byte
			if err := rows.Scan(&ra.ID, &ra.Number, &sealed, &ra.WifiName, &ra.WifiPassword, &ra.Note); err != nil {
				return err
			}
			if len(sealed) > 0 && sealKey() != nil {
				if pin, err := invoices.Open(sealKey(), sealed); err == nil {
					ra.Pin = string(pin)
				}
			}
			out = append(out, ra)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) putAccess(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	var in struct{ Pin, WifiName, WifiPassword, Note string }
	if !readJSON(w, r, &in) {
		return
	}
	if utf8.RuneCountInString(in.Pin) > 20 || utf8.RuneCountInString(in.WifiName) > 200 || utf8.RuneCountInString(in.WifiPassword) > 200 || utf8.RuneCountInString(in.Note) > 500 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "One of the texts is too long.")
		return
	}
	var sealed []byte
	if pin := strings.TrimSpace(in.Pin); pin != "" {
		if sealKey() == nil {
			httpx.Error(w, http.StatusServiceUnavailable, "secrets_key_missing", "Door codes cannot be saved yet: the server has no SECRETS_KEY. Ask whoever runs the server to set it.")
			return
		}
		if sealed, err = invoices.Seal(sealKey(), []byte(pin)); err != nil {
			httpx.InternalError(w, err)
			return
		}
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var number string
		if err := tx.QueryRow(r.Context(), `select number from room where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&number); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into room_access (room_id, organization_id, property_id, door_pin_sealed, wifi_name, wifi_password, note, updated_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8)
			on conflict (room_id) do update set door_pin_sealed = excluded.door_pin_sealed, wifi_name = excluded.wifi_name,
				wifi_password = excluded.wifi_password, note = excluded.note, updated_at = excluded.updated_at`,
			id, a.OrgID, a.PropertyID, sealed, in.WifiName, in.WifiPassword, in.Note, h.Clock()); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "arrival.room_saved", TargetType: "room", TargetID: id, TargetLabel: number, After: map[string]any{"pin": sealed != nil}})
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

// deskArrival shows the desk what the guest sees. Reading it is logged, without the values.
func (h *handler) deskArrival(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	id, err := uuid.Parse(r.PathValue("id"))
	if !ok || err != nil {
		if ok {
			httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		}
		return
	}
	var out *Arrival
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if out, err = arrivalOf(r.Context(), tx, a.OrgID, a.PropertyID, id, h.Clock()); err != nil || out == nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "arrival.read", TargetType: "reservation", TargetID: id})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"guestSees": out})
}

// sendArrival mails the guest the link to the arrival information now, once the guest may see it.
func (h *handler) sendArrival(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	id, err := uuid.Parse(r.PathValue("id"))
	if !ok || err != nil {
		if ok {
			httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		}
		return
	}
	var to, name, subject, text, html string
	var ready bool
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		to, name, subject, text, ready, err = ArrivalLetter(r.Context(), tx, h.BaseURL, a.OrgID, a.PropertyID, id, h.Clock())
		if err == nil {
			html = messaging.LogoHTML(r.Context(), tx, a.PropertyID, h.BaseURL, text)
		}
		return err
	})
	switch {
	case err != nil:
		httpx.InternalError(w, err)
		return
	case !ready:
		httpx.Error(w, http.StatusConflict, "not_yet", "The guest cannot see the arrival information yet.")
		return
	case to == "":
		httpx.Error(w, http.StatusConflict, "no_email", "This guest has no email address.")
		return
	}
	status := "sent"
	if h.Mail == nil || h.Mail.Send(r.Context(), mail.Message{To: to, Subject: subject, Text: text, HTML: html}) != nil {
		status = "bounced"
	}
	if err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return messaging.Log(r.Context(), tx, a.OrgID, a.PropertyID, id, name, "arrival_info", "email", status, h.Clock())
	}); err != nil {
		httpx.InternalError(w, err)
		return
	}
	if status == "bounced" {
		httpx.Error(w, http.StatusBadGateway, "not_sent", "The message could not be sent. Try again in a moment.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
