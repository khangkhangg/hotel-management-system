package guestbooking

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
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
	"hotelpms/api/internal/folio"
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
	if bal, cur, err := folio.Balance(ctx, tx, t.org, t.prop, res, now); err != nil {
		return visit{}, err
	} else if bal < 0 {
		if cur == "" {
			cur = currency
		}
		b.Due = &struct {
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		}{-bal, cur}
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
