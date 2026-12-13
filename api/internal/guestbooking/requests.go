package guestbooking

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/messaging"
	"hotelpms/api/internal/notify"
)

// Service requests: the guest asks for a service (an extra by request) and the desk answers.

func (h *handler) mountRequests(mux *http.ServeMux) {
	view := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.ReservationsView)(f))
	}
	edit := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.ReservationsEdit)(f))
	}
	mux.HandleFunc("/api/manage/{token}/stay", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.withToken(h.stayPage)}))
	mux.HandleFunc("/api/manage/{token}/requests", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.withToken(h.askService)}))
	mux.HandleFunc("/api/service-requests", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: view(h.serviceRequests)}))
	for _, act := range []string{"accept", "decline", "move", "done"} {
		mux.HandleFunc("/api/service-requests/{id}/"+act, httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.decideRequest(act))}))
	}
}

type requestOut struct {
	ID        uuid.UUID  `json:"id"`
	Service   string     `json:"service"`
	Date      string     `json:"date"`
	Time      string     `json:"time"`
	People    int        `json:"people"`
	Note      string     `json:"note"`
	Status    string     `json:"status"`
	Reason    string     `json:"reason"`
	Price     int64      `json:"price"`
	Unit      string     `json:"unit"`
	CreatedAt time.Time  `json:"createdAt"`
	Line      *uuid.UUID `json:"folioLineId"` // the bill line an extra booked with the stay put on the bill
}

const requestCols = `q.id, e.name, coalesce(to_char(q.slot_date, 'YYYY-MM-DD'), ''), coalesce(to_char(q.slot_time, 'HH24:MI'), ''), q.people, q.note, q.status, q.reason, e.price, e.unit, q.created_at, q.folio_line_id`

func (r *requestOut) scan(row pgx.Row) error {
	return row.Scan(&r.ID, &r.Service, &r.Date, &r.Time, &r.People, &r.Note, &r.Status, &r.Reason, &r.Price, &r.Unit, &r.CreatedAt, &r.Line)
}

// serviceRequestsOf is what a stay asked the hotel for, newest first, and how the hotel answered.
func serviceRequestsOf(ctx context.Context, tx pgx.Tx, res uuid.UUID) ([]requestOut, error) {
	rows, err := tx.Query(ctx, `select `+requestCols+` from service_request q join extra e on e.id = q.extra_id where q.reservation_id = $1 order by q.created_at desc, q.id`, res)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []requestOut{}
	for rows.Next() {
		var q requestOut
		if err := q.scan(rows); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// stayPage is what the guest's "my stay" page shows besides the booking: what is on today, the services to ask for and the asks so far.
func (h *handler) stayPage(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var out struct {
		Hotel    string         `json:"hotel"`
		Address  string         `json:"address"`
		Currency string         `json:"currency"`
		Room     string         `json:"room"`
		CheckOut string         `json:"checkOut"`
		From     string         `json:"from"`
		To       string         `json:"to"`
		Meals    *meals.Slot    `json:"breakfast"`
		Services []extras.Extra `json:"services"`
		Requests []requestOut   `json:"requests"`
		Arrival  *Arrival       `json:"arrival"` // null until the identity is checked, the arrival day has come and the hotel's release rule is met
	}
	var err error
	if out.Arrival, err = arrivalOf(r.Context(), tx, a.org, a.prop, a.res, h.Clock()); err != nil {
		return err
	}
	err = tx.QueryRow(r.Context(), `select p.name, p.address, p.currency, coalesce(nullif(p.check_out_time, ''), to_char(p.checkout_cutoff, 'HH24:MI')),
		coalesce((select string_agg(rm.number, ', ') from reservation_room rr join room rm on rm.id = rr.room_id where rr.reservation_id = $1 and rr.active), ''),
		coalesce((select to_char(min(lower(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = $1 and active), ''),
		coalesce((select to_char(max(upper(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = $1 and active), '')
		from property p where p.id = $2`, a.res, a.prop).Scan(&out.Hotel, &out.Address, &out.Currency, &out.CheckOut, &out.Room, &out.From, &out.To)
	if err != nil {
		return err
	}
	if rules, err := meals.Settings(r.Context(), tx, a.prop); err == nil {
		for _, s := range rules.Slots {
			if s.Slot == "breakfast" {
				s := s
				out.Meals = &s
			}
		}
	}
	all, err := extras.ListFor(r.Context(), tx, a.prop, "website", false, false)
	if err != nil {
		return err
	}
	out.Services = []extras.Extra{}
	for _, x := range all {
		if x.ByRequest {
			out.Services = append(out.Services, x)
		}
	}
	if out.Requests, err = serviceRequestsOf(r.Context(), tx, a.res); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}

func (h *handler) askService(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var in struct {
		ExtraID uuid.UUID `json:"extraId"`
		Date    string    `json:"date"`
		Time    string    `json:"time"`
		People  int       `json:"people"`
		Note    string    `json:"note"`
	}
	if !readJSON(w, r, &in) {
		return errRollbackPreview
	}
	refuse := func(status int, code, text string) error {
		httpx.Error(w, status, code, text)
		return errRollbackPreview
	}
	in.Note = strings.TrimSpace(in.Note)
	if in.People < 1 || in.People > 50 || utf8.RuneCountInString(in.Note) > 1000 {
		return refuse(http.StatusBadRequest, "bad_request", "Check the number of people and the note.")
	}
	var status, zone string
	var end time.Time
	if err := tx.QueryRow(r.Context(), `select r.status, p.time_zone, (select max(upper(stay)) from reservation_room where reservation_id = r.id and active)
		from reservation r join property p on p.id = r.property_id where r.id = $1`, a.res).Scan(&status, &zone, &end); err != nil {
		return err
	}
	if status != "pending" && status != "confirmed" && status != "checked_in" {
		return refuse(http.StatusConflict, "cannot_ask", "This booking can no longer ask for services.")
	}
	var needsSlot bool
	var lead, limit int
	var from, to string
	err := tx.QueryRow(r.Context(), `select needs_slot, coalesce(notice_hours, 0), coalesce(daily_limit, 0), coalesce(to_char(open_from, 'HH24:MI'), ''), coalesce(to_char(open_to, 'HH24:MI'), '')
		from extra where id = $1 and property_id = $2 and active and needs_approval and category = ''`, in.ExtraID, a.prop).Scan(&needsSlot, &lead, &limit, &from, &to)
	if errors.Is(err, pgx.ErrNoRows) {
		return refuse(http.StatusBadRequest, "bad_request", "That service is not offered.")
	}
	if err != nil {
		return err
	}
	now := h.Clock()
	var slotDate, slotTime *string
	if needsSlot {
		loc, lerr := time.LoadLocation(zone)
		if lerr != nil {
			loc = time.UTC
		}
		d, e1 := time.ParseInLocation("2006-01-02", in.Date, loc)
		c, e2 := time.Parse("15:04", in.Time)
		if e1 != nil || e2 != nil {
			return refuse(http.StatusBadRequest, "bad_request", "Choose a date and a time.")
		}
		at := time.Date(d.Year(), d.Month(), d.Day(), c.Hour(), c.Minute(), 0, 0, loc)
		if d.After(end) || at.Before(now.Add(time.Duration(lead)*time.Hour)) || (from != "" && in.Time < from) || (to != "" && in.Time > to) {
			return refuse(http.StatusBadRequest, "bad_slot", "That time is not available. Check the opening hours, the notice needed and your dates.")
		}
		if limit > 0 {
			var n int
			if err := tx.QueryRow(r.Context(), `select count(*) from service_request where extra_id = $1 and slot_date = $2 and status in ('pending', 'confirmed', 'done')`, in.ExtraID, in.Date).Scan(&n); err != nil {
				return err
			}
			if n >= limit {
				return refuse(http.StatusConflict, "full", "That day is full. Choose another day.")
			}
		}
		slotDate, slotTime = &in.Date, &in.Time
	}
	id := ids.New()
	if _, err := tx.Exec(r.Context(), `insert into service_request (id, organization_id, property_id, reservation_id, extra_id, slot_date, slot_time, people, note, created_at)
		values ($1, $2, $3, $4, $5, $6::date, $7::time, $8, $9, $10)`, id, a.org, a.prop, a.res, in.ExtraID, slotDate, slotTime, in.People, in.Note, now); err != nil {
		return err
	}
	if err := notify.Send(r.Context(), tx, notify.Input{OrgID: a.org, PropertyID: a.prop, ToRole: access.FrontDesk, Level: notify.ActionNeeded,
		Key: "service-request:" + id.String(), Title: "A guest asked for a service on booking " + a.code, ActionURL: "/inbox/services", Now: now}); err != nil {
		return err
	}
	w.WriteHeader(http.StatusCreated)
	return nil
}

type requestRow struct {
	requestOut
	Code  string `json:"code"`
	Guest string `json:"guest"`
	Room  string `json:"room"`
	Cur   string `json:"currency"`
}

// serviceRequests lists the last 30 days of asks, so the desk can answer, move and finish them.
func (h *handler) serviceRequests(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	out := []requestRow{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select `+requestCols+`, res.code, g.name, p.currency,
			coalesce((select string_agg(rm.number, ', ') from reservation_room rr join room rm on rm.id = rr.room_id where rr.reservation_id = res.id and rr.active), '')
			from service_request q join extra e on e.id = q.extra_id join reservation res on res.id = q.reservation_id join guest g on g.id = res.guest_id join property p on p.id = q.property_id
			where q.property_id = $1 and q.created_at > $2::timestamptz - interval '30 days'
			order by (q.status = 'pending') desc, q.slot_date nulls last, q.slot_time, q.created_at limit 300`, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x requestRow
			if err := rows.Scan(&x.ID, &x.Service, &x.Date, &x.Time, &x.People, &x.Note, &x.Status, &x.Reason, &x.Price, &x.Unit, &x.CreatedAt, &x.Line, &x.Code, &x.Guest, &x.Cur, &x.Room); err != nil {
				return err
			}
			out = append(out, x)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

var errNotYours = errors.New("guestbooking: the request cannot take that answer now")

// decideRequest answers an ask: accept (the price reaches the bill), decline with a reason, move to another time, or mark done.
// The guest gets the answer in the booking chat and by email.
func (h *handler) decideRequest(act string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a := access.ActorFrom(r.Context())
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil || a.PropertyID == uuid.Nil {
			notFoundHere(w)
			return
		}
		var in struct{ Reason, Date, Time string }
		if r.ContentLength != 0 && !readJSON(w, r, &in) {
			return
		}
		in.Reason = strings.TrimSpace(in.Reason)
		_, derr := time.Parse("2006-01-02", in.Date)
		_, terr := time.Parse("15:04", in.Time)
		if (act == "decline" && (in.Reason == "" || utf8.RuneCountInString(in.Reason) > 500)) || ((act == "move" || act == "accept" && in.Time != "") && (derr != nil && act == "move" || terr != nil)) {
			httpx.Error(w, http.StatusBadRequest, "bad_request", "Give a reason of up to 500 characters, or a date and a time.")
			return
		}
		now := h.Clock()
		var email, text, subject, mailText string
		err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			var res, extra uuid.UUID
			var status, name, code, hotel, date, clock, arrive string
			var line *uuid.UUID
			var people int
			if err := tx.QueryRow(r.Context(), `select q.reservation_id, q.extra_id, q.people, q.status, e.name, res.code, g.email, p.name, q.folio_line_id,
				coalesce((select to_char(min(lower(s.stay)) at time zone p.time_zone, 'YYYY-MM-DD') from reservation_room s where s.reservation_id = q.reservation_id and s.active), ''),
					coalesce(to_char(q.slot_date, 'YYYY-MM-DD'), ''), coalesce(to_char(q.slot_time, 'HH24:MI'), '')
				from service_request q join extra e on e.id = q.extra_id join reservation res on res.id = q.reservation_id join guest g on g.id = res.guest_id join property p on p.id = q.property_id
				where q.id = $1 and q.property_id = $2 for update of q`, id, a.PropertyID).Scan(&res, &extra, &people, &status, &name, &code, &email, &hotel, &line, &arrive, &date, &clock); err != nil {
				return err
			}
			next, when := "", ""
			key := "" // which mail tells the guest
			switch act {
			case "accept":
				if status != "pending" {
					return errNotYours
				}
				if line == nil { // an extra booked with the stay is on the bill already
					if err := extras.PostService(r.Context(), tx, a.OrgID, a.PropertyID, res, extra, people, a.UserID, now); err != nil {
						return err
					}
				}
				if in.Time != "" { // the pick-up time, on the day the stay starts unless the request has a day
					clock = in.Time
					if date == "" {
						date = arrive
					}
				}
				next = "confirmed"
				if date != "" {
					when = " " + date + " at " + clock
				}
				text = hotel + ": your request for " + name + when + " is confirmed."
				key = "request_confirmed"
			case "decline":
				if status != "pending" {
					return errNotYours
				}
				next, text, key = "declined", hotel+": we cannot do "+name+" this time. "+in.Reason, "request_declined"
				if line != nil { // it was billed when booked, so the guest gets the charge back
					var amount int64
					if err := tx.QueryRow(r.Context(), `select l.quantity * l.unit_price from folio_line l where l.id = $1 and l.reverses is null
						and not exists (select 1 from folio_line x where x.reverses = l.id)`, *line).Scan(&amount); err != nil && !errors.Is(err, pgx.ErrNoRows) {
						return err
					} else if err == nil {
						if err := folio.Reverse(r.Context(), tx, *line, nil, amount, true, a.UserID, now); err != nil {
							return err
						}
					}
				}
			case "move":
				if (status != "pending" && status != "confirmed") || date == "" {
					return errNotYours
				}
				next, date, clock = status, in.Date, in.Time
				text = hotel + ": your request for " + name + " is moved to " + in.Date + " at " + in.Time + "."
				key = "request_moved"
			case "done":
				if status != "confirmed" {
					return errNotYours
				}
				next = "done"
			}
			if _, err := tx.Exec(r.Context(), `update service_request set status = $2, reason = case when $2 = 'declined' then $3 else reason end, decided_at = $4,
				slot_date = nullif($5, '')::date, slot_time = nullif($6, '')::time where id = $1`, id, next, in.Reason, now, date, clock); err != nil {
				return err
			}
			if key != "" {
				locale, err := messaging.GuestLocale(r.Context(), tx, res)
				if err != nil {
					return err
				}
				at := when
				if locale != "en" {
					at = strings.Replace(when, " at ", " ", 1)
				}
				subject, mailText = messaging.Note(locale, key, map[string]string{"hotel": hotel, "name": name, "when": at, "reason": in.Reason, "date": in.Date, "time": in.Time})
			}
			if text != "" {
				if _, err := tx.Exec(r.Context(), `insert into guest_message (id, organization_id, property_id, reservation_id, sender, body, created_at) values ($1, $2, $3, $4, 'staff', $5, $6)`,
					ids.New(), a.OrgID, a.PropertyID, res, text, now); err != nil {
					return err
				}
			}
			return audit.Record(r.Context(), tx, audit.Entry{Action: "service_request." + act, TargetType: "reservation", TargetID: res, TargetLabel: code, After: map[string]any{"service": name, "status": next}})
		})
		switch {
		case errors.Is(err, pgx.ErrNoRows) && act != "accept":
			notFoundHere(w)
		case errors.Is(err, pgx.ErrNoRows), errors.Is(err, folio.ErrBad):
			httpx.Error(w, http.StatusConflict, "cannot_accept", "The stay is closed or the service is switched off.")
		case errors.Is(err, errNotYours):
			httpx.Error(w, http.StatusConflict, "already_decided", "Someone answered this request already.")
		case err != nil:
			httpx.InternalError(w, err)
		default:
			if text != "" && email != "" && h.Mail != nil {
				h.Spawn(func() {
					_ = h.Mail.Send(context.Background(), mail.Message{To: email, Subject: subject, Text: mailText})
				})
			}
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
