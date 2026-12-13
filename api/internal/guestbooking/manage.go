package guestbooking

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	netmail "net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/mail"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/messaging"
)

// LinkLife is how long an emailed manage link works.
const LinkLife = time.Hour

var errRollbackPreview = errors.New("guestbooking: preview rolled back")

func hashOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// mount adds the manage routes next to the booking routes.
func (h *handler) mountManage(mux *http.ServeMux) {
	mux.HandleFunc("/api/public/{slug}/manage-link", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.requestLink}))
	mux.HandleFunc("/api/public/{slug}/bookings/{code}/email", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.sendToAnother}))
	mux.HandleFunc("/api/manage/{token}", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.withToken(h.view)}))
	mux.HandleFunc("/api/manage/{token}/extras", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.withToken(h.addExtra)}))
	mux.HandleFunc("/api/manage/{token}/resend", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.withToken(h.resend)}))
	mux.HandleFunc("/api/manage/{token}/cancel", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.cancel}))
	mux.HandleFunc("/api/manage/{token}/review", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.withToken(h.reviewState), http.MethodPost: h.withToken(h.postReview)}))
	mux.HandleFunc("/api/manage/{token}/meals", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: h.withToken(h.meals), http.MethodPost: h.withToken(h.orderMeal)}))
	mux.HandleFunc("/api/manage/{token}/meals/{id}/cancel", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.withToken(h.cancelMeal)}))
	h.mountReviews(mux)
	h.mountBills(mux)
	h.mountChat(mux)
	h.mountInbox(mux)
	h.mountRegistration(mux)
	h.mountKiosk(mux)
	h.mountGuestProfile(mux)
	h.mountGroups(mux)
}

// requestLink emails a manage link when the code and email match. It always answers 204, so it cannot be used to find out which codes exist.
func (h *handler) requestLink(w http.ResponseWriter, r *http.Request) {
	org, _, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "link", 5, 10*time.Minute) {
		return
	}
	var in struct{ Code, Email string }
	if !readJSON(w, r, &in) {
		return
	}
	now := h.Clock()
	var to, subject, text string
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		var id uuid.UUID
		err := tx.QueryRow(r.Context(), `select r.id from reservation r join guest g on g.id = r.guest_id join property p on p.id = r.property_id
			where r.code = $1 and p.slug = $2 and g.email = $3`, strings.TrimSpace(in.Code), r.PathValue("slug"), booking.NormalizeEmail(in.Email)).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		long, err := longstay.Booked(r.Context(), tx, id)
		if err != nil {
			return err
		}
		var secret string
		key := "link_hour"
		if long != nil {
			key = "link_stay"
			secret, err = longstay.Link(r.Context(), tx, org, id)
		} else {
			secret, err = mintToken(r.Context(), tx, org, id, now.Add(LinkLife))
		}
		if err != nil {
			return err
		}
		to = booking.NormalizeEmail(in.Email)
		locale, err := messaging.GuestLocale(r.Context(), tx, id)
		if err != nil {
			return err
		}
		subject, text = messaging.Note(locale, key, map[string]string{"link": h.BaseURL + "/book/" + r.PathValue("slug") + "/manage?token=" + org.String() + "." + secret})
		return nil
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	if to != "" && h.Mail != nil {
		h.Spawn(func() {
			_ = h.Mail.Send(context.Background(), mail.Message{To: to, Subject: subject, Text: text})
		})
	}
	w.WriteHeader(http.StatusNoContent)
}

type booked struct {
	org, prop, res uuid.UUID
	code, email    string
}

// mintToken stores a new manage token and returns its secret half.
func mintToken(ctx context.Context, tx pgx.Tx, org, res uuid.UUID, expires time.Time) (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	secret := base64.RawURLEncoding.EncodeToString(raw)
	_, err := tx.Exec(ctx, `insert into manage_token (token_hash, organization_id, reservation_id, expires_at) values ($1, $2, $3, $4)`, hashOf(secret), org, res, expires)
	return secret, err
}

// lookup finds the booking a valid, unexpired token opens, inside the organization the token names.
func (h *handler) lookup(ctx context.Context, tx pgx.Tx, org uuid.UUID, secret string) (booked, error) {
	a := booked{org: org}
	err := tx.QueryRow(ctx, `select r.id, r.property_id, r.code, g.email from manage_token t
		join reservation r on r.id = t.reservation_id join guest g on g.id = r.guest_id
		where t.token_hash = $1 and case when t.whole_stay
			then ($2::timestamptz)::date <= (select max(upper(stay)) from reservation_room where reservation_id = t.reservation_id) + 60
			else t.expires_at > $2 end`, hashOf(secret), h.Clock()).Scan(&a.res, &a.prop, &a.code, &a.email)
	return a, err
}

func splitToken(token string) (uuid.UUID, string, bool) {
	orgText, secret, found := strings.Cut(token, ".")
	org, err := uuid.Parse(orgText)
	return org, secret, found && err == nil
}

func notValid(w http.ResponseWriter) {
	httpx.Error(w, http.StatusNotFound, "not_found", "This link is not valid any more. Ask for a new one.")
}

// withToken runs f for the booking a valid token opens; anything else is a 404.
func (h *handler) withToken(f func(http.ResponseWriter, *http.Request, pgx.Tx, booked) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.throttled(w, r, "manage", 60, time.Minute) {
			return
		}
		org, secret, ok := splitToken(r.PathValue("token"))
		if !ok {
			notValid(w)
			return
		}
		err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
			a, err := h.lookup(r.Context(), tx, org, secret)
			if err != nil {
				return err
			}
			return f(w, r, tx, a)
		})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			notValid(w)
		case errors.Is(err, errRollbackPreview), err == nil:
		case reviewError(w, err):
		default:
			httpx.InternalError(w, err)
		}
	}
}

// cardShare is part of a card payment that can still go back to the guest.
type cardShare struct {
	payment uuid.UUID
	ref     string
	amount  int64
	byHotel bool // money taken at the desk or by transfer: staff return it, the provider is never asked
}

// settle cancels the booking inside tx and reads what follows: how much goes back to the card and what the hotel keeps.
// Money paid another way comes back as shares with byHotel set and is not counted in refund.
// Callers either keep the cancellation or roll it back, which is how a preview can never differ from the real thing.
func settle(ctx context.Context, tx pgx.Tx, a booked, now time.Time) (refund, penalty int64, shares []cardShare, err error) {
	if err = booking.Cancel(ctx, tx, a.org, a.prop, a.res, now); err != nil {
		return
	}
	var balance int64
	if balance, _, err = folio.Balance(ctx, tx, a.org, a.prop, a.res, now); err != nil {
		return
	}
	if balance >= 0 {
		return 0, balance, nil, nil
	}
	owed := -balance
	rows, err := tx.Query(ctx, `select p.id, coalesce(p.provider_ref, ''), p.method <> 'card_online', p.amount - coalesce((select sum(r.amount) from refund r where r.payment_id = p.id and r.status in ('done', 'pending')), 0)
		from payment p join folio f on f.id = p.folio_id
		where f.reservation_id = $1 and (p.method <> 'card_online' or p.provider_ref is not null) order by (p.method <> 'card_online'), p.created_at, p.id`, a.res)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() && owed > 0 {
		var s cardShare
		if err = rows.Scan(&s.payment, &s.ref, &s.byHotel, &s.amount); err != nil {
			return
		}
		if s.amount <= 0 {
			continue
		}
		if s.amount > owed {
			s.amount = owed
		}
		owed -= s.amount
		if !s.byHotel {
			refund += s.amount
		}
		shares = append(shares, s)
	}
	err = rows.Err()
	return
}

func (h *handler) view(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	ctx := r.Context()
	now := h.Clock()
	out := struct {
		Code        string    `json:"code"`
		Status      string    `json:"status"`
		From        string    `json:"from"`
		To          string    `json:"to"`
		Currency    string    `json:"currency"`
		Paid        int64     `json:"paid"`
		Total       int64     `json:"total"`
		Due         int64     `json:"due"`
		Cancellable bool      `json:"cancellable"`
		Refund      int64     `json:"refund"`
		Penalty     int64     `json:"penalty"`
		HotelRefund int64     `json:"hotelRefund"` // paid at the desk or by transfer: the hotel returns it after staff approve
		HoldUntil   time.Time `json:"holdUntil,omitzero"`
		Hotel       string    `json:"hotel"`
		Address     string    `json:"address"`
		Room        string    `json:"room"`
		Email       string    `json:"email"`
		Source      string    `json:"source"`
		Requests    string    `json:"requests,omitempty"`    // what the guest asked for when booking
		ServiceRequests []requestOut `json:"serviceRequests,omitempty"` // what the guest asked the hotel to arrange, and its answer
		ArrivalTime string    `json:"arrivalTime,omitempty"` // when they expect to arrive, HH:MM
		Guest       string    `json:"guest"`
		Adults      int       `json:"adults"`
		Children    int       `json:"children"`
		Long        bool      `json:"long,omitempty"`        // billed by the month, see /bills
		HoldEnded   bool      `json:"holdEnded,omitempty"`   // the transfer hold ran out unpaid
		Arrival     *Arrival  `json:"arrival"`               // null until the hotel's release rule is met
		// ChangeRequest is the new dates the guest asked for, while the hotel has not answered.
		ChangeRequest *struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"changeRequest,omitempty"`
	}{Code: a.code}
	var hold *time.Time
	if err := tx.QueryRow(ctx, `select r.status, r.currency, r.hold_until, p.name, p.address, r.source_channel, r.guest_requests, r.arrival_time,
		coalesce((select string_agg(distinct t.name, ', ') from reservation_room rr join room_type t on t.id = rr.room_type_id and t.organization_id = rr.organization_id where rr.reservation_id = r.id), ''),
			(select to_char(min(lower(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id),
			(select to_char(max(upper(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id),
			(select coalesce(sum(amount), 0) from payment where purpose = 'stay' and folio_id in (select id from folio where reservation_id = r.id))
			- (select coalesce(sum(f.amount), 0) from refund f join payment py on py.id = f.payment_id join folio fo on fo.id = py.folio_id where fo.reservation_id = r.id and py.purpose = 'stay' and f.status = 'done')
		from reservation r join property p on p.id = r.property_id where r.id = $1`, a.res).Scan(&out.Status, &out.Currency, &hold, &out.Hotel, &out.Address, &out.Source, &out.Requests, &out.ArrivalTime, &out.Room, &out.From, &out.To, &out.Paid); err != nil {
		return err
	}
	if hold != nil {
		out.HoldUntil = *hold
	}
	if err := tx.QueryRow(r.Context(), `select coalesce(sum(l.quantity * l.unit_price), 0) from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = $1`, a.res).Scan(&out.Total); err != nil {
		return err
	}
	if out.Status != "cancelled" {
		out.Due = max(out.Total-out.Paid, 0)
	}
	var cr struct{ From, To string }
	switch err := tx.QueryRow(ctx, `select to_char(new_from, 'YYYY-MM-DD'), to_char(new_to, 'YYYY-MM-DD') from date_change_request where reservation_id = $1 and status = 'pending'`, a.res).Scan(&cr.From, &cr.To); {
	case err == nil:
		out.ChangeRequest = &struct {
			From string `json:"from"`
			To   string `json:"to"`
		}{cr.From, cr.To}
	case !errors.Is(err, pgx.ErrNoRows):
		return err
	}
	out.Email = maskEmail(a.email)
	var err error
	if err = tx.QueryRow(r.Context(), `select g.name, coalesce((select sum(adults) from reservation_room where reservation_id = r.id and (active or r.status = 'cancelled')), 0), coalesce((select sum(children) from reservation_room where reservation_id = r.id and (active or r.status = 'cancelled')), 0) from reservation r join guest g on g.id = r.guest_id and g.organization_id = r.organization_id where r.id = $1`, a.res).Scan(&out.Guest, &out.Adults, &out.Children); err != nil {
		return err
	}
	if out.ServiceRequests, err = serviceRequestsOf(r.Context(), tx, a.res); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `select exists (select 1 from long_stay where reservation_id = $1),
			coalesce((select status = 'cancelled' and hold_until <= cancelled_at from reservation where id = $1), false)`, a.res).Scan(&out.Long, &out.HoldEnded); err != nil {
		return err
	}
	arrival, err := arrivalOf(r.Context(), tx, a.org, a.prop, a.res, now)
	if err != nil {
		return err
	}
	out.Arrival = arrival
	if (out.Status == "pending" || out.Status == "confirmed") && ownSale(out.Source) {
		out.Cancellable = true
		var err error
		var shares []cardShare
		if out.Refund, out.Penalty, shares, err = settle(ctx, tx, a, now); err != nil {
			return err
		}
		for _, s := range shares {
			if s.byHotel {
				out.HotelRefund += s.amount
			}
		}
		// Nothing above may stay: this was only to read the figures.
		httpx.JSON(w, http.StatusOK, out)
		return errRollbackPreview
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}

func (h *handler) resend(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var status string
	var hold *time.Time
	var cur string
	if err := tx.QueryRow(r.Context(), `select status, hold_until, currency from reservation where id = $1`, a.res).Scan(&status, &hold, &cur); err != nil {
		return err
	}
	m := madeOut{Code: a.code, Status: status, Currency: cur}
	if hold != nil {
		m.HoldUntil = *hold
	}
	due, _, err := folio.Balance(r.Context(), tx, a.org, a.prop, a.res, h.Clock())
	if err != nil {
		return err
	}
	m.Total = due
	long, err := h.longAgain(r.Context(), tx, a.org, a.prop, a.res, true, h.Clock())
	if err != nil {
		return err
	}
	if long != "" {
		defer h.mailText(a.email, a.code, long)
	} else {
		defer h.mailGuest(a.org, a.email, m, "")
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *handler) cancel(w http.ResponseWriter, r *http.Request) {
	if h.throttled(w, r, "manage", 60, time.Minute) {
		return
	}
	org, secret, ok := splitToken(r.PathValue("token"))
	if !ok {
		notValid(w)
		return
	}
	ctx := r.Context()
	now := h.Clock()
	type waiting struct {
		id uuid.UUID
		cardShare
	}
	var refund, penalty int64
	var asked bool // a refund request waits for staff to approve
	var todo []waiting
	// Step 1: cancel and write the waiting refunds in one transaction. A provider failure later cannot undo this.
	err := db.WithOrg(ctx, h.Pool, org, func(tx pgx.Tx) error {
		a, err := h.lookup(ctx, tx, org, secret)
		if err != nil {
			return err
		}
		var source string
		if err := tx.QueryRow(ctx, `select source_channel from reservation where id = $1`, a.res).Scan(&source); err != nil {
			return err
		}
		if !ownSale(source) {
			return booking.ErrCannotCancel
		}
		var shares []cardShare
		if refund, penalty, shares, err = settle(ctx, tx, a, now); err != nil {
			return err
		}
		for _, s := range shares {
			id := ids.New()
			if _, err := tx.Exec(ctx, `insert into refund (id, organization_id, payment_id, amount, reason, status, created_at, method) values ($1, $2, $3, $4, 'Guest cancelled within the rate plan policy', 'pending', $5, (select method from payment where id = $3))`, id, org, s.payment, s.amount, now); err != nil {
				return err
			}
			if s.byHotel {
			asked = true
			continue
		}
		todo = append(todo, waiting{id, s})
		}
		return audit.RecordSystem(ctx, tx, org, "guest-site", audit.Entry{Action: "reservation.guest_cancelled", TargetType: "reservation", TargetID: a.res, TargetLabel: a.code, After: map[string]any{"refund": refund, "penalty": penalty}})
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		notValid(w)
	case errors.Is(err, booking.ErrCannotCancel), errors.Is(err, booking.ErrAlreadyCancelled):
		httpx.Error(w, http.StatusConflict, "cannot_cancel", "This booking can no longer be cancelled here. Contact the hotel.")
		return
	case err != nil:
		httpx.InternalError(w, err)
		return
	}
	// Step 2: ask the provider. What it refuses stays a waiting refund for staff.
	stuck := asked
	for _, p := range todo {
		rf, err := h.card.RefundPayment(ctx, p.ref, p.amount, "refund-"+p.id.String())
		if err != nil {
			stuck = true
			continue
		}
		if err := db.WithOrg(ctx, h.Pool, org, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `update refund set status = 'done', provider_ref = $2, decided_at = $3 where id = $1`, p.id, rf.ID, now); err != nil {
				return err
			}
			return folio.RefreshPayment(ctx, tx, p.payment)
		}); err != nil {
			stuck = true
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"status": "cancelled", "refund": refund, "penalty": penalty, "refundPending": stuck})
}

// ownSale is false for another site's booking, which only that site can cancel.
func ownSale(source string) bool { return source == "website" || source == "direct" }

// maskEmail keeps the first letter and the domain, so the guest knows which address was used.
func maskEmail(e string) string {
	i := strings.LastIndex(e, "@")
	if i < 1 {
		return ""
	}
	return e[:1] + "**" + e[i:]
}

// sendToAnother mails the confirmation to a new address when the code and the email on file match.
// It always answers 204, so it cannot be used to find out which codes exist.
// shortcut: the guest's own email stays as it was, change it when guests can edit their profile.
func (h *handler) sendToAnother(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "email", 5, 10*time.Minute) {
		return
	}
	var in struct{ Email, NewEmail string }
	if !readJSON(w, r, &in) {
		return
	}
	if a, err := netmail.ParseAddress(in.NewEmail); err != nil || a.Address != in.NewEmail || len(in.NewEmail) > 200 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the email and try again.")
		return
	}
	var m madeOut
	var bank string
	var hold *time.Time
	var long string
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		var id uuid.UUID
		if err := tx.QueryRow(r.Context(), `select r.id, r.code, r.status, r.currency, r.hold_until, coalesce(
			(select bank_details from payment_type t where t.property_id = r.property_id and t.kind = 'bank_transfer' and r.payment_kind = 'bank_transfer' and r.status = 'pending'), '')
			from reservation r join guest g on g.id = r.guest_id join property p on p.id = r.property_id
			where r.property_id = $1 and r.code = $2 and p.slug = $3 and g.email = $4`,
			prop, strings.TrimSpace(r.PathValue("code")), r.PathValue("slug"), booking.NormalizeEmail(in.Email)).Scan(&id, &m.Code, &m.Status, &m.Currency, &hold, &bank); err != nil {
			return err
		}
		var err error
		if m.Total, _, err = folio.Balance(r.Context(), tx, org, prop, id, h.Clock()); err != nil {
			return err
		}
		// No link here: this address is not the one on the booking, and the link would open the stay.
		long, err = h.longAgain(r.Context(), tx, org, prop, id, false, h.Clock())
		return err
	})
	if err == nil {
		if hold != nil {
			m.HoldUntil = *hold
		}
		if long != "" {
			h.mailText(booking.NormalizeEmail(in.NewEmail), m.Code, long)
		} else {
			h.mailGuest(org, booking.NormalizeEmail(in.NewEmail), m, bank)
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// addExtra puts a service on the guest's own bill. It prices like the website does, because extras.Add reads the booking's source.
func (h *handler) addExtra(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var in extraReq
	if !readJSON(w, r, &in) {
		return errRollbackPreview
	}
	var status string
	if err := tx.QueryRow(r.Context(), `select status from reservation where id = $1`, a.res).Scan(&status); err != nil {
		return err
	}
	if status != "pending" && status != "confirmed" && status != "checked_in" {
		httpx.Error(w, http.StatusConflict, "cannot_add", "This booking can no longer take extras.")
		return errRollbackPreview
	}
	if in.Quantity < 1 || in.Quantity > 10 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the extra and try again.")
		return errRollbackPreview
	}
	if _, err := extras.Add(r.Context(), tx, a.org, a.prop, a.res, in.ID, in.Quantity, uuid.Nil, h.Clock()); errors.Is(err, folio.ErrBad) || errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the extra and try again.")
		return errRollbackPreview
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusCreated)
	return nil
}

// meals is the stay's own meals and what it can still order.
func (h *handler) meals(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	out, err := meals.ReadGuestMeals(r.Context(), tx, a.prop, a.res, r.URL.Query().Get("lang"), h.Clock())
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}

func (h *handler) orderMeal(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var in meals.GuestAsk
	if !readJSON(w, r, &in) {
		return errRollbackPreview
	}
	requested, err := meals.GuestOrder(r.Context(), tx, a.org, a.prop, a.res, in, h.Clock())
	if err != nil {
		if meals.WriteGuestError(w, err) {
			return errRollbackPreview
		}
		return err
	}
	httpx.JSON(w, http.StatusCreated, map[string]bool{"requested": requested})
	return nil
}

func (h *handler) cancelMeal(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return pgx.ErrNoRows
	}
	if err := meals.GuestCancel(r.Context(), tx, a.org, a.prop, a.res, id, h.Clock()); err != nil {
		if meals.WriteGuestError(w, err) {
			return errRollbackPreview
		}
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
