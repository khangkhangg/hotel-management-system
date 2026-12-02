package guestbooking

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/notify"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/ratelimit"
)

// sessionLife is how long a guest's session lasts after its last request.
const sessionLife = 15 * time.Minute

var errNoMatch = errors.New("guestbooking: no such booking")

// visitBody is what the shared tablet may show about a stay. It never holds an email, phone, last name,
// date of birth or document number.
type visitBody struct {
	FirstName string `json:"firstName"`
	Arrival   string `json:"arrival"`
	Departure string `json:"departure"`
	RoomType  string `json:"roomType"`
	Adults    int    `json:"adults"`
	Children  int    `json:"children"`
	Done      []struct {
		FirstName string `json:"firstName"`
	} `json:"done"`
	Form   formRules `json:"form"`
	Rules  string    `json:"rules"`
	Signed bool      `json:"signed"`
	Due    *struct {
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	} `json:"due"`
}

// visit is a stay that is not ok has only its state and the session.
type visit struct {
	State   string `json:"state"`
	Session string `json:"session,omitempty"`
	*visitBody
}

// fold lowers a name and drops accents, so "Nguyễn" and "nguyen" are the same.
func fold(s string) string {
	s = strings.NewReplacer("đ", "d", "Đ", "D").Replace(s)
	out, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), s)
	if err != nil {
		out = s
	}
	return strings.Join(strings.Fields(strings.ToLower(out)), " ")
}

// nameMatches takes the first or last word of the booker's name, or all of it. Name order differs by country.
func nameMatches(booker, typed string) bool {
	typed, words := fold(typed), strings.Fields(fold(booker))
	return typed != "" && len(words) > 0 && (typed == words[0] || typed == words[len(words)-1] || typed == strings.Join(words, " "))
}

func (h *handler) mountKioskGuest(mux *http.ServeMux) {
	post := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: f})
	}
	mux.HandleFunc("/api/public/{slug}/kiosk/find", post(h.withDevice(h.kioskFind)))
	mux.HandleFunc("/api/public/{slug}/kiosk/visit", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.withVisit(h.kioskVisit)}))
	mux.HandleFunc("/api/public/{slug}/kiosk/end", post(h.withDevice(h.kioskEnd)))
	mux.HandleFunc("/api/public/{slug}/kiosk/people", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: h.withVisit(h.kioskPeople)}))
	mux.HandleFunc("/api/public/{slug}/kiosk/sign", post(h.withVisit(h.kioskSign)))
	mux.HandleFunc("/api/public/{slug}/kiosk/finish", post(h.withVisit(h.kioskFinish)))
	mux.HandleFunc("/api/public/{slug}/kiosk/help", post(h.withDevice(h.kioskHelp)))
}

// sess is the guest session a request holds: the visit, and the one booking it may touch.
type sess struct{ visit, res uuid.UUID }

// withVisit runs f for a request that holds a live session of this tablet. A session belongs to one
// booking, one hotel and one device, so it cannot read or write anything else.
func (h *handler) withVisit(f func(http.ResponseWriter, *http.Request, tablet, sess)) http.HandlerFunc {
	return h.withDevice(func(w http.ResponseWriter, r *http.Request, t tablet) {
		token := r.Header.Get("X-Kiosk-Session")
		var s sess
		var err error
		if token != "" {
			now := h.Clock()
			err = db.WithOrg(r.Context(), h.Pool, t.org, func(tx pgx.Tx) error {
				return tx.QueryRow(r.Context(), `update kiosk_visit set expires_at = $4
					where token_hash = $1 and device_id = $2 and property_id = $3 and state <> 'closed' and expires_at > $5 and reservation_id is not null
					returning id, reservation_id`, hashOf(token), t.device, t.prop, now.Add(sessionLife), now).Scan(&s.visit, &s.res)
			})
		} else {
			err = pgx.ErrNoRows
		}
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			httpx.Error(w, http.StatusUnauthorized, "session_over", "Your session ended. Please start again.")
		case err != nil:
			httpx.InternalError(w, err)
		default:
			f(w, r, t, s)
		}
	})
}

// visitOf reads what the tablet may show about a stay.
func (h *handler) visitOf(r *http.Request, tx pgx.Tx, t tablet, res uuid.UUID) (visit, error) {
	ctx, now := r.Context(), h.Clock()
	var status, booker, arrival, departure, rooms string
	var adults, children int
	if err := tx.QueryRow(ctx, `select r.status, g.name,
		coalesce((select to_char(min(lower(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id and active), ''),
		coalesce((select to_char(max(upper(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id and active), ''),
		coalesce((select string_agg(distinct t.name, ', ') from reservation_room rr join room_type t on t.id = rr.room_type_id and t.organization_id = rr.organization_id where rr.reservation_id = r.id and rr.active), ''),
		coalesce((select sum(adults) from reservation_room where reservation_id = r.id and active), 0),
		coalesce((select sum(children) from reservation_room where reservation_id = r.id and active), 0)
		from reservation r join guest g on g.id = r.guest_id and g.organization_id = r.organization_id
		where r.id = $1 and r.property_id = $2`, res, t.prop).Scan(&status, &booker, &arrival, &departure, &rooms, &adults, &children); err != nil {
		return visit{}, err
	}
	today, currency, err := booking.HotelToday(ctx, tx, t.org, t.prop, now)
	if err != nil {
		return visit{}, err
	}
	switch {
	case status == "cancelled" || status == "no_show":
		return visit{State: "cancelled"}, nil
	case status == "checked_in" || status == "checked_out":
		return visit{State: "already_in"}, nil
	case arrival > today.Format("2006-01-02"):
		return visit{State: "too_early"}, nil
	}
	b := &visitBody{Arrival: arrival, Departure: departure, RoomType: rooms, Adults: adults, Children: children}
	if w := strings.Fields(booker); len(w) > 0 {
		b.FirstName = w[0]
	}
	names, err := tx.Query(ctx, `select split_part(btrim(full_name), ' ', 1) from stay_registration where reservation_id = $1 order by created_at, id`, res)
	if err != nil {
		return visit{}, err
	}
	defer names.Close()
	b.Done = []struct {
		FirstName string `json:"firstName"`
	}{}
	for names.Next() {
		var n string
		if err := names.Scan(&n); err != nil {
			return visit{}, err
		}
		b.Done = append(b.Done, struct {
			FirstName string `json:"firstName"`
		}{n})
	}
	names.Close()
	if err := names.Err(); err != nil {
		return visit{}, err
	}
	if b.Form, err = hotelForm(ctx, tx, t.prop); err != nil {
		return visit{}, err
	}
	if s, err := readKiosk(tx, r, t.prop); err != nil {
		return visit{}, err
	} else {
		b.Rules = s.Rules
	}
	if err := tx.QueryRow(ctx, `select exists (select 1 from stay_signature where reservation_id = $1)`, res).Scan(&b.Signed); err != nil {
		return visit{}, err
	}
	// the same figures the guest sees on the manage page: what the stay costs less what was paid
	var total, paid int64
	if err := tx.QueryRow(ctx, `select coalesce((select sum(l.quantity * l.unit_price) from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = $1), 0),
		coalesce((select sum(amount) from payment where purpose = 'stay' and folio_id in (select id from folio where reservation_id = $1)), 0)
		- coalesce((select sum(f.amount) from refund f join payment py on py.id = f.payment_id join folio fo on fo.id = py.folio_id where fo.reservation_id = $1 and f.status = 'done'), 0)`, res).Scan(&total, &paid); err != nil {
		return visit{}, err
	}
	if total > paid {
		b.Due = &struct {
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		}{total - paid, currency}
	}
	return visit{State: "ok", visitBody: b}, nil
}

func (h *handler) kioskFind(w http.ResponseWriter, r *http.Request, t tablet) {
	var in struct{ Code, LastName string }
	if !readJSON(w, r, &in) {
		return
	}
	// every try counts, right or wrong, so a wrong code and a wrong name are told apart by nothing
	if !ratelimit.Allow(r.Context(), h.Pool, "kiosk-find:"+t.device.String(), h.Clock(), 5, 10*time.Minute) {
		httpx.Error(w, http.StatusTooManyRequests, "slow_down", "Too many tries. Please wait a few minutes or ask the desk.")
		return
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		httpx.InternalError(w, err)
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	var out visit
	err := db.WithOrg(r.Context(), h.Pool, t.org, func(tx pgx.Tx) error {
		var res uuid.UUID
		var booker string
		err := tx.QueryRow(r.Context(), `select r.id, g.name from reservation r join guest g on g.id = r.guest_id and g.organization_id = r.organization_id
			where r.property_id = $1 and upper(replace(r.code, ' ', '')) = $2`, t.prop, strings.ToUpper(strings.ReplaceAll(in.Code, " ", ""))).Scan(&res, &booker)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && !nameMatches(booker, in.LastName) {
			return errNoMatch
		}
		if err != nil {
			return err
		}
		now := h.Clock()
		if _, err := tx.Exec(r.Context(), `update kiosk_visit set expires_at = least(expires_at, $2) where device_id = $1`, t.device, now); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into kiosk_visit (id, organization_id, property_id, device_id, reservation_id, token_hash, expires_at, created_at) values ($1, $2, $3, $4, $5, $6, $7, $8)`,
			ids.New(), t.org, t.prop, t.device, res, hashOf(token), now.Add(sessionLife), now); err != nil {
			return err
		}
		out, err = h.visitOf(r, tx, t, res)
		out.Session = token
		return err
	})
	switch {
	case errors.Is(err, errNoMatch):
		httpx.Error(w, http.StatusNotFound, "no_match", "We could not find that booking.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, out)
	}
}

func (h *handler) kioskVisit(w http.ResponseWriter, r *http.Request, t tablet, s sess) {
	var out visit
	err := db.WithOrg(r.Context(), h.Pool, t.org, func(tx pgx.Tx) (e error) { out, e = h.visitOf(r, tx, t, s.res); return })
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// kioskEnd ends every session of this tablet, so "Done" and "Start over" work after a timeout too. A visit that
// waits for the desk stays on the desk's list.
func (h *handler) kioskEnd(w http.ResponseWriter, r *http.Request, t tablet) {
	err := db.WithOrg(r.Context(), h.Pool, t.org, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `update kiosk_visit set expires_at = least(expires_at, $2) where device_id = $1`, t.device, h.Clock())
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var (
	errNotOK         = errors.New("guestbooking: the booking is not open to the tablet")
	errGuestsMissing = errors.New("guestbooking: not every adult is registered")
	errUnsigned      = errors.New("guestbooking: not signed")
)

// kioskTx runs f on a visit whose booking the tablet may still take, and answers the errors the same way
// for people, sign and finish.
func (h *handler) kioskTx(w http.ResponseWriter, r *http.Request, t tablet, f func(tx pgx.Tx) error) bool {
	err := db.WithOrg(r.Context(), h.Pool, t.org, f)
	var miss errMissing
	switch {
	case err == nil:
		return true
	case errors.Is(err, errNotOK):
		httpx.Error(w, http.StatusConflict, "state", "This booking cannot be checked in on the tablet. Ask the desk.")
	case errors.Is(err, errGuestsMissing):
		httpx.Error(w, http.StatusConflict, "guests_missing", "Every adult must be registered first.")
	case errors.Is(err, errUnsigned), errors.As(err, &miss):
		httpx.Error(w, http.StatusBadRequest, "missing_field", "Fill in the fields marked required.")
	case errors.Is(err, errVerified):
		httpx.Error(w, http.StatusConflict, "already_verified", "The desk has already checked this registration. Tell the front desk if something changed.")
	case errors.Is(err, errTooMany):
		httpx.Error(w, http.StatusConflict, "too_many", "This booking has the most people it can add. Tell the front desk.")
	case errors.Is(err, errDuplicate):
		httpx.Error(w, http.StatusConflict, "duplicate", "Another person on this booking has this document number.")
	default:
		httpx.InternalError(w, err)
	}
	return false
}

// open checks that the stay is still ok for the tablet.
func (h *handler) open(r *http.Request, tx pgx.Tx, t tablet, s sess) (visit, error) {
	v, err := h.visitOf(r, tx, t, s.res)
	if err == nil && v.State != "ok" {
		err = errNotOK
	}
	return v, err
}

func (h *handler) kioskPeople(w http.ResponseWriter, r *http.Request, t tablet, s sess) {
	in, photo, kind, ok := readRegistration(w, r)
	if !ok {
		return
	}
	if in.ID != "" {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "The request could not be read.")
		return
	}
	var out visit
	if !h.kioskTx(w, r, t, func(tx pgx.Tx) error {
		if _, err := h.open(r, tx, t, s); err != nil {
			return err
		}
		if err := save(r.Context(), tx, t.org, t.prop, s.res, in, photo, kind, "received", nil, h.Clock()); err != nil {
			return err
		}
		if err := audit.RecordSystem(r.Context(), tx, t.org, "kiosk", audit.Entry{Action: "registration.received", TargetType: "reservation", TargetID: s.res, TargetLabel: "tablet"}); err != nil {
			return err
		}
		var err error
		out, err = h.visitOf(r, tx, t, s.res)
		return err
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// everyAdult is nil when at least as many people are registered as there are adults.
func everyAdult(r *http.Request, tx pgx.Tx, res uuid.UUID) error {
	var short bool
	if err := tx.QueryRow(r.Context(), `select (select count(*) from stay_registration where reservation_id = $1) < coalesce((select sum(adults) from reservation_room where reservation_id = $1 and active), 0)`, res).Scan(&short); err != nil {
		return err
	}
	if short {
		return errGuestsMissing
	}
	return nil
}

func (h *handler) kioskSign(w http.ResponseWriter, r *http.Request, t tablet, s sess) {
	var in struct{ Signature, Locale string }
	if json.NewDecoder(io.LimitReader(r.Body, 512<<10)).Decode(&in) != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "The signature could not be read.")
		return
	}
	head, body, found := strings.Cut(in.Signature, ";base64,")
	img, err := base64.StdEncoding.DecodeString(body)
	if !found || head != "data:image/png" || err != nil || len(img) == 0 || len(img) > 200<<10 || !bytes.HasPrefix(img, []byte(photoTypes["image/png"])) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "The signature could not be read. Sign again.")
		return
	}
	if in.Locale == "" || len(in.Locale) > 20 {
		in.Locale = "en"
	}
	if !h.kioskTx(w, r, t, func(tx pgx.Tx) error {
		if _, err := h.open(r, tx, t, s); err != nil {
			return err
		}
		if err := everyAdult(r, tx, s.res); err != nil {
			return err
		}
		k, err := readKiosk(tx, r, t.prop)
		if err != nil {
			return err
		}
		// the rules text as the guest saw it, because the hotel may change it later
		_, err = tx.Exec(r.Context(), `insert into stay_signature (reservation_id, organization_id, property_id, signature, rules, locale, signed_at) values ($1, $2, $3, $4, $5, $6, $7)
			on conflict (reservation_id) do update set signature = excluded.signature, rules = excluded.rules, locale = excluded.locale, signed_at = excluded.signed_at`,
			s.res, t.org, t.prop, img, k.Rules, in.Locale, h.Clock())
		return err
	}) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) kioskFinish(w http.ResponseWriter, r *http.Request, t tablet, s sess) {
	var in struct{ Paper bool }
	if !readJSON(w, r, &in) {
		return
	}
	var out struct {
		FirstName    string  `json:"firstName"`
		Room         *string `json:"room"`
		KeyText      string  `json:"keyText"`
		WifiName     string  `json:"wifiName"`
		WifiPassword string  `json:"wifiPassword"`
		Breakfast    string  `json:"breakfast"`
	}
	if !h.kioskTx(w, r, t, func(tx pgx.Tx) error {
		v, err := h.open(r, tx, t, s)
		if err != nil {
			return err
		}
		if err := everyAdult(r, tx, s.res); err != nil {
			return err
		}
		if !in.Paper && !v.Signed {
			return errUnsigned
		}
		k, err := readKiosk(tx, r, t.prop)
		if err != nil {
			return err
		}
		out.FirstName, out.KeyText, out.WifiName, out.WifiPassword, out.Breakfast = v.FirstName, k.KeyText, k.WifiName, k.WifiPassword, k.Breakfast
		// the room number is shown only when every room is assigned and clean
		var code string
		if err := tx.QueryRow(r.Context(), `select r.code, (select case when count(*) > 0 and bool_and(rm.id is not null and rm.status = 'clean') then string_agg(rm.number, ', ' order by rm.number) end
			from reservation_room rr left join room rm on rm.id = rr.room_id and rm.organization_id = rr.organization_id where rr.reservation_id = r.id and rr.active)
			from reservation r where r.id = $1`, s.res).Scan(&code, &out.Room); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update kiosk_visit set state = 'waiting' where id = $1`, s.visit); err != nil {
			return err
		}
		if err := audit.RecordSystem(r.Context(), tx, t.org, "kiosk", audit.Entry{Action: "kiosk.finished", TargetType: "reservation", TargetID: s.res, TargetLabel: code, After: map[string]any{"paper": in.Paper}}); err != nil {
			return err
		}
		return notify.Send(r.Context(), tx, notify.Input{OrgID: t.org, PropertyID: t.prop, ToRole: access.FrontDesk, Level: notify.ActionNeeded, Key: "kiosk-visit:" + s.visit.String(),
			Title: "A guest finished self check-in on the tablet", Body: "Booking " + code + ". Check the passport and finish the check-in.", ActionURL: "/today", Now: h.Clock()})
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// kioskHelp tells the desk that a guest at this tablet needs a person. It needs no session, so it works
// on every screen. The desk is told at most 3 times in 10 minutes per tablet.
func (h *handler) kioskHelp(w http.ResponseWriter, r *http.Request, t tablet) {
	now := h.Clock()
	tell := ratelimit.Allow(r.Context(), h.Pool, "kiosk-help:"+t.device.String(), now, 3, 10*time.Minute)
	err := db.WithOrg(r.Context(), h.Pool, t.org, func(tx pgx.Tx) error {
		var id uuid.UUID
		err := tx.QueryRow(r.Context(), `update kiosk_visit set state = 'help' where id = (select id from kiosk_visit where device_id = $1 and state <> 'closed' and expires_at > $2 order by created_at desc limit 1) returning id`, t.device, now).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			id = ids.New()
			_, err = tx.Exec(r.Context(), `insert into kiosk_visit (id, organization_id, property_id, device_id, token_hash, state, expires_at, created_at) values ($1, $2, $3, $4, $5, 'help', $6, $6)`,
				id, t.org, t.prop, t.device, hashOf(id.String()), now.Add(sessionLife))
		}
		if err != nil || !tell {
			return err
		}
		return notify.Send(r.Context(), tx, notify.Input{OrgID: t.org, PropertyID: t.prop, ToRole: access.FrontDesk, Level: notify.ActionNeeded, Key: "kiosk-help:" + t.device.String(),
			Title: "A guest needs help at the check-in tablet", ActionURL: "/today", Now: now})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DropVisits deletes the tablet visits that are a day old.
func DropVisits(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	rows, err := pool.Query(ctx, `select distinct organization_id from all_properties()`)
	if err != nil {
		return err
	}
	orgs, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	var failed []error
	for _, org := range orgs {
		failed = append(failed, db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `delete from kiosk_visit where created_at < $1`, now.Add(-24*time.Hour))
			return err
		}))
	}
	return errors.Join(failed...)
}
