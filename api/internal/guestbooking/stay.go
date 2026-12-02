package guestbooking

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// A room's QR opens /stay/<code>. The code only names the room, so the guest still proves the booking before anything opens.

const codeAlphabet = "abcdefghjkmnpqrstuvwxyz23456789" // no look-alikes, all in [a-z2-9]

func newRoomCode() string {
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(b)
}

func (h *handler) mountStay(mux *http.ServeMux) {
	view := httpx.Wrap(access.Require(h.Deps, access.ReservationsView)(http.HandlerFunc(h.roomCards)))
	mux.HandleFunc("/api/room-qr", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: view}))
	mux.HandleFunc("/api/stay/{code}", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.stayRoom}))
	mux.HandleFunc("/api/stay/{code}/enter", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.stayEnter}))
}

type roomCard struct {
	RoomID uuid.UUID `json:"roomId"`
	Number string    `json:"number"`
	Code   string    `json:"code"`
	URL    string    `json:"url"`
}

// roomCards lists the rooms with their codes and gives a code to each room that has none yet.
func (h *handler) roomCards(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return
	}
	out := struct {
		Hotel string     `json:"hotel"`
		Rooms []roomCard `json:"rooms"`
	}{Rooms: []roomCard{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `select name from property where id = $1`, a.PropertyID).Scan(&out.Hotel); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select r.id, r.number, coalesce(q.code, '') from room r left join room_qr q on q.room_id = r.id where r.property_id = $1 order by r.floor, r.number`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c roomCard
			if err := rows.Scan(&c.RoomID, &c.Number, &c.Code); err != nil {
				return err
			}
			out.Rooms = append(out.Rooms, c)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		for i := range out.Rooms {
			c := &out.Rooms[i]
			if c.Code == "" {
				c.Code = newRoomCode()
				if _, err := tx.Exec(r.Context(), `insert into room_qr (room_id, organization_id, property_id, code) values ($1, $2, $3, $4)`, c.RoomID, a.OrgID, a.PropertyID, c.Code); err != nil {
					return err
				}
			}
			c.URL = strings.TrimRight(h.BaseURL, "/") + "/stay/" + c.Code
		}
		return nil
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

type stayRoomRef struct{ org, prop, room uuid.UUID }

// roomByCode answers false for a code nobody printed.
func (h *handler) roomByCode(w http.ResponseWriter, r *http.Request) (stayRoomRef, bool) {
	var s stayRoomRef
	err := h.Pool.QueryRow(r.Context(), `select organization_id, property_id, room_id from room_by_qr($1)`, r.PathValue("code")).Scan(&s.org, &s.prop, &s.room)
	if errors.Is(err, pgx.ErrNoRows) {
		notValid(w)
		return s, false
	}
	if err != nil {
		httpx.InternalError(w, err)
		return s, false
	}
	return s, true
}

// stayRoom names the hotel and the room, so the page can wear the hotel's look before the guest signs in.
func (h *handler) stayRoom(w http.ResponseWriter, r *http.Request) {
	s, ok := h.roomByCode(w, r)
	if !ok {
		return
	}
	var out struct {
		Hotel string `json:"hotel"`
		Slug  string `json:"slug"`
		Room  string `json:"room"`
	}
	err := db.WithOrg(r.Context(), h.Pool, s.org, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select p.name, p.slug, r.number from room r join property p on p.id = r.property_id where r.id = $1`, s.room).Scan(&out.Hotel, &out.Slug, &out.Room)
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// stayEnter checks the guest is staying in this room today, by booking code and last name or by the manage link, and answers a manage token for the stay.
// Every miss is the same 404, so the page cannot be used to find booking codes.
func (h *handler) stayEnter(w http.ResponseWriter, r *http.Request) {
	s, ok := h.roomByCode(w, r)
	if !ok || h.throttled(w, r, "stay", 10, 10*time.Minute) {
		return
	}
	var in struct{ Code, Name, Token string }
	if !readJSON(w, r, &in) {
		return
	}
	now := h.Clock()
	var slug, secret string
	var org uuid.UUID
	err := db.WithOrg(r.Context(), h.Pool, s.org, func(tx pgx.Tx) error {
		var res uuid.UUID
		var err error
		if in.Token != "" {
			_, sec, found := splitToken(in.Token)
			if !found {
				return pgx.ErrNoRows
			}
			var a booked
			if a, err = h.lookup(r.Context(), tx, s.org, sec); err != nil {
				return err
			}
			res = a.res
		} else {
			name := strings.TrimSpace(in.Name)
			if name == "" || strings.TrimSpace(in.Code) == "" {
				return pgx.ErrNoRows
			}
			err = tx.QueryRow(r.Context(), `select r.id from reservation r join guest g on g.id = r.guest_id where r.property_id = $1 and r.code = $2
				and (lower(btrim(g.name)) = lower($3) or lower(substring(btrim(g.name) from '[^ ]+$')) = lower($3))`,
				s.prop, strings.TrimSpace(in.Code), name).Scan(&res)
			if err != nil {
				return err
			}
		}
		// The booking must hold this room, be live, and cover today in the hotel's time zone.
		var n int
		if err := tx.QueryRow(r.Context(), `select count(*) from reservation r join property p on p.id = r.property_id join reservation_room rr on rr.reservation_id = r.id and rr.active
			where r.id = $1 and rr.room_id = $2 and r.status in ('confirmed', 'checked_in')
			  and lower(rr.stay) <= (($3::timestamptz at time zone p.time_zone)::date) and upper(rr.stay) >= (($3::timestamptz at time zone p.time_zone)::date)`, res, s.room, now).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return pgx.ErrNoRows
		}
		if secret, err = mintToken(r.Context(), tx, s.org, res, now.Add(72*time.Hour)); err != nil {
			return err
		}
		org = s.org
		return tx.QueryRow(r.Context(), `select slug from property where id = $1`, s.prop).Scan(&slug)
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		notValid(w)
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, map[string]string{"token": org.String() + "." + secret, "slug": slug})
	}
}
