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
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/messaging"
	"hotelpms/api/internal/notify"
	"hotelpms/api/internal/rooms"
)

const day = "2006-01-02"

// StarLife is how long the stars in the review email keep working.
const StarLife = 14 * 24 * time.Hour

// mountInbox adds what the Inbox needs: the guest's change-dates request, the desk's answer to it,
// an issue raised from a thread, and the one-tap star email.
func (h *handler) mountInbox(mux *http.ServeMux) {
	view := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.ReservationsView)(f))
	}
	edit := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.ReservationsEdit)(f))
	}
	mux.HandleFunc("/api/manage/{token}/change-request", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.withToken(h.askDates)}))
	mux.HandleFunc("/api/change-requests", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: view(h.changeRequests)}))
	mux.HandleFunc("/api/change-requests/{id}/approve", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.decideDates(true))}))
	mux.HandleFunc("/api/change-requests/{id}/decline", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.decideDates(false))}))
	mux.HandleFunc("/api/reservations/{id}/issues", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.raiseIssue)}))
	mux.HandleFunc("/api/reservations/{id}/review-request", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.reviewRequest)}))
}

func (h *handler) askDates(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var in struct {
		From string `json:"from"`
		To   string `json:"to"`
		Note string `json:"note"`
	}
	if !readJSON(w, r, &in) {
		return errRollbackPreview
	}
	from, e1 := time.Parse(day, in.From)
	to, e2 := time.Parse(day, in.To)
	in.Note = strings.TrimSpace(in.Note)
	if e1 != nil || e2 != nil || !to.After(from) || to.Sub(from) > booking.MaxNights*24*time.Hour || utf8.RuneCountInString(in.Note) > 1000 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give a first night and a later last day, up to 60 nights, and a note of up to 1000 characters.")
		return errRollbackPreview
	}
	var status string
	var long bool
	if err := tx.QueryRow(r.Context(), `select status, exists (select 1 from long_stay where reservation_id = $1) from reservation where id = $1`, a.res).Scan(&status, &long); err != nil {
		return err
	}
	if status != "confirmed" && status != "pending" {
		httpx.Error(w, http.StatusConflict, "cannot_change", "The dates of this booking can no longer be changed here. Contact the hotel.")
		return errRollbackPreview
	}
	if !long && to.Sub(from) > 60*24*time.Hour {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give a first night and a later last day, up to 60 nights.")
		return errRollbackPreview
	}
	id, now := ids.New(), h.Clock()
	tag, err := tx.Exec(r.Context(), `insert into date_change_request (id, organization_id, property_id, reservation_id, new_from, new_to, note, created_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8) on conflict (reservation_id) where status = 'pending' do nothing`, id, a.org, a.prop, a.res, from, to, in.Note, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusConflict, "already_asked", "You have asked for new dates already. The hotel will answer soon.")
		return errRollbackPreview
	}
	if err := notify.Send(r.Context(), tx, notify.Input{OrgID: a.org, PropertyID: a.prop, ToRole: access.FrontDesk, Level: notify.ActionNeeded,
		Key: "change-request:" + id.String(), Title: "A guest asked for new dates on booking " + a.code, ActionURL: "/inbox", Now: now}); err != nil {
		return err
	}
	w.WriteHeader(http.StatusCreated)
	return nil
}

type changeRequestOut struct {
	ID    uuid.UUID `json:"id"`
	Code  string    `json:"code"`
	Guest string    `json:"guest"`
	From  string    `json:"from"`
	To    string    `json:"to"`
	// OldFrom and OldTo are the dates the booking has now.
	OldFrom   string    `json:"oldFrom"`
	OldTo     string    `json:"oldTo"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"createdAt"`
	ResID     uuid.UUID `json:"reservationId"`
}

func (h *handler) changeRequests(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	out := []changeRequestOut{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select c.id, r.code, g.name, to_char(c.new_from, 'YYYY-MM-DD'), to_char(c.new_to, 'YYYY-MM-DD'),
			(select to_char(min(lower(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id and active),
			(select to_char(max(upper(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id and active),
			c.note, c.created_at, r.id
			from date_change_request c join reservation r on r.id = c.reservation_id join guest g on g.id = r.guest_id
			where c.property_id = $1 and c.status = 'pending' order by c.created_at, c.id`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x changeRequestOut
			if err := rows.Scan(&x.ID, &x.Code, &x.Guest, &x.From, &x.To, &x.OldFrom, &x.OldTo, &x.Note, &x.CreatedAt, &x.ResID); err != nil {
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

var errDecided = errors.New("guestbooking: the request is answered already")

// decideDates approves a request, which moves the stay through the same change the calendar uses, or declines it.
// A change that does not fit rolls back and leaves the request open.
func (h *handler) decideDates(approve bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a := access.ActorFrom(r.Context())
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil || a.PropertyID == uuid.Nil {
			notFoundHere(w)
			return
		}
		var email, code, hotel, locale string
		err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			var res uuid.UUID
			var status, from, to string
			if err := tx.QueryRow(r.Context(), `select c.reservation_id, c.status, to_char(c.new_from, 'YYYY-MM-DD'), to_char(c.new_to, 'YYYY-MM-DD'), g.email, r.code, p.name, coalesce(nullif(r.locale, ''), g.locale)
				from date_change_request c join reservation r on r.id = c.reservation_id join guest g on g.id = r.guest_id join property p on p.id = c.property_id
				where c.id = $1 and c.property_id = $2 for update of c`, id, a.PropertyID).Scan(&res, &status, &from, &to, &email, &code, &hotel, &locale); err != nil {
				return err
			}
			if status != "pending" {
				return errDecided
			}
			now, action := h.Clock(), "reservation.change_declined"
			if approve {
				action = "reservation.change_approved"
				if _, err := booking.Reschedule(r.Context(), tx, a.OrgID, a.PropertyID, res, nil, from, to, nil, now); err != nil {
					return err
				}
			}
			state := map[bool]string{true: "approved", false: "declined"}[approve]
			if _, err := tx.Exec(r.Context(), `update date_change_request set status = $2, decided_at = $3 where id = $1`, id, state, now); err != nil {
				return err
			}
			return audit.Record(r.Context(), tx, audit.Entry{Action: action, TargetType: "reservation", TargetID: res, TargetLabel: code,
				After: map[string]any{"from": from, "to": to}})
		})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			notFoundHere(w)
		case errors.Is(err, errDecided):
			httpx.Error(w, http.StatusConflict, "already_decided", "Someone answered this request already.")
		case errors.Is(err, booking.ErrSoldOut):
			httpx.Error(w, http.StatusConflict, "sold_out", "There is no room left on one of those nights.")
		case errors.Is(err, booking.ErrStayRule), errors.Is(err, booking.ErrPast), errors.Is(err, booking.ErrBad), errors.Is(err, booking.ErrTooFar), errors.Is(err, rooms.ErrNoRate):
			httpx.Error(w, http.StatusConflict, "stay_rule", "Those dates break a rule of the rate or have no price. Decline the request, or change the stay by hand.")
		case errors.Is(err, booking.ErrBadStatus), errors.Is(err, booking.ErrRoomNotReady), errors.Is(err, booking.ErrRoomTaken):
			httpx.Error(w, http.StatusConflict, "bad_status", "The stay cannot take those dates now.")
		case err != nil:
			httpx.InternalError(w, err)
		default:
			if email != "" && h.Mail != nil {
				key := "dates_declined"
				if approve {
					key = "dates_approved"
				}
				subject, text := messaging.Note(locale, key, map[string]string{"hotel": hotel, "code": code})
				h.Spawn(func() {
					_ = h.Mail.Send(context.Background(), mail.Message{To: email, Subject: subject, Text: text})
				})
			}
			w.WriteHeader(http.StatusNoContent)
		}
	}
}

// raiseIssue opens a maintenance ticket for the room the stay is in, so the problem is tied to the guest who reported it.
func (h *handler) raiseIssue(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil || a.PropertyID == uuid.Nil {
		notFoundHere(w)
		return
	}
	var in struct {
		Description string `json:"description"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	in.Description = strings.TrimSpace(in.Description)
	if in.Description == "" || utf8.RuneCountInString(in.Description) > 1000 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Describe the problem in up to 1000 characters.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var room *uuid.UUID
		if err := tx.QueryRow(r.Context(), `select (select room_id from reservation_room where reservation_id = r.id and active and room_id is not null order by lower(stay) limit 1)
			from reservation r where r.id = $1 and r.property_id = $2`, id, a.PropertyID).Scan(&room); err != nil {
			return err
		}
		if room == nil {
			return booking.ErrNoRoom
		}
		_, err := tx.Exec(r.Context(), `insert into maintenance_ticket (id, organization_id, property_id, room_id, description, created_by, created_at, reservation_id)
			values ($1, $2, $3, $4, $5, $6, $7, $8)`, ids.New(), a.OrgID, a.PropertyID, *room, in.Description, a.UserID, h.Clock(), id)
		return err
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		notFoundHere(w)
	case errors.Is(err, booking.ErrNoRoom):
		httpx.Error(w, http.StatusConflict, "stay_without_room", "Assign a room to this stay first, so the ticket knows where the problem is.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		w.WriteHeader(http.StatusCreated)
	}
}

// reviewRequest emails a guest who has checked out five stars. Each star is a link that opens the review page
// with that rating chosen, and the page sends it at once.
func (h *handler) reviewRequest(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil || a.PropertyID == uuid.Nil {
		notFoundHere(w)
		return
	}
	var email, subject, text string
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var status, name, hotel, slug string
		if err := tx.QueryRow(r.Context(), `select r.status, g.email, g.name, p.name, p.slug from reservation r join guest g on g.id = r.guest_id join property p on p.id = r.property_id
			where r.id = $1 and r.property_id = $2`, id, a.PropertyID).Scan(&status, &email, &name, &hotel, &slug); err != nil {
			return err
		}
		if status != "checked_out" {
			return errNotStayed
		}
		secret, err := mintToken(r.Context(), tx, a.OrgID, id, h.Clock().Add(StarLife))
		if err != nil {
			return err
		}
		base := h.BaseURL + "/book/" + slug + "/manage?token=" + a.OrgID.String() + "." + secret
		locale, err := messaging.GuestLocale(r.Context(), tx, id)
		if err != nil {
			return err
		}
		var stars []string
		for s := 1; s <= 5; s++ {
			stars = append(stars, strings.Repeat("*", s)+"  "+base+"&stars="+string(rune('0'+s)))
		}
		subject, text = messaging.Note(locale, "stars", map[string]string{"hotel": hotel, "name": strings.Fields(name + " guest")[0], "stars": strings.Join(stars, "\n")})
		return nil
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		notFoundHere(w)
	case errors.Is(err, errNotStayed):
		httpx.Error(w, http.StatusConflict, "not_stayed", "Ask for a review after the guest has checked out.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		if email != "" && h.Mail != nil {
			h.Spawn(func() {
				_ = h.Mail.Send(context.Background(), mail.Message{To: email, Subject: subject, Text: text})
			})
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
