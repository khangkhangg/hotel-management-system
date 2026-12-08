// Package booking holds guests and reservations, and keeps inventory right while they are made and cancelled (spec 03).
package booking

import (
	"unicode/utf8"
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/promo"
	"hotelpms/api/internal/rooms"
)

var (
	ErrSoldOut          = errors.New("booking: a night is full")
	ErrStayRule         = errors.New("booking: the stay breaks a rate rule")
	ErrPast             = errors.New("booking: the stay starts in the past")
	ErrNotFound         = errors.New("booking: not found")
	ErrBad              = errors.New("booking: bad input")
	ErrAlreadyCancelled = errors.New("booking: already cancelled")
	ErrCannotCancel     = errors.New("booking: this booking cannot be cancelled now")
	ErrTooFar           = errors.New("booking: the stay ends past the inventory window")
	ErrLongStayRooms    = errors.New("booking: a long stay is one room")
	ErrLongStayMove     = errors.New("booking: a stay cannot change between long stay and nightly")
)

// MaxNights is the longest stay the desk and the channels can quote, book or reschedule.
const MaxNights = 365

// tooFar reports a departure whose last night has no inventory row yet, which would otherwise read as sold out.
func tooFar(to, today time.Time) bool { return to.After(today.AddDate(0, 0, rooms.InventoryDays+1)) }

const day = "2006-01-02"

type GuestInput struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Country string `json:"country"`
	Locale  string `json:"locale"`
	// Requests and ArrivalTime are optional notes from the public booking form.
	Requests    string `json:"requests"`
	ArrivalTime string `json:"arrivalTime"`
}

type RoomRequest struct {
	RoomTypeID uuid.UUID `json:"roomTypeId"`
	RatePlanID uuid.UUID `json:"ratePlanId"`
	From       string    `json:"from"`
	To         string    `json:"to"`
	Adults     int       `json:"adults"`
	Children   int       `json:"children"`
	ChildAges  []int     `json:"childAges,omitempty"` // public booking only: read, then folded into Adults and Children
	// A room offer sold with the room, from the desk or from a hotel that sells offers online.
	OfferID *uuid.UUID `json:"offerId,omitempty"`
	// Why the offer is sold inside the notice of its occasion.
	LateReason string       `json:"lateReason,omitempty"`
	Picks      []meals.Pick `json:"picks,omitempty"` // dishes of the offer
}

type CreateInput struct {
	Guest       GuestInput    `json:"guest"`
	Rooms       []RoomRequest `json:"rooms"`
	Source      string        `json:"source"`
	By          uuid.UUID     `json:"-"` // the person at the desk, nil for a website or channel booking
	GuestOffers bool          `json:"-"` // the caller checked that this guest may book offers
}

type Reservation struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Total    int64     `json:"total"`
	Currency string    `json:"currency"`
}

// AutomationJob is the job name of automatic actions; the audit trail shows it as actor role "system:automation".
const AutomationJob = "automation"

type autoKey struct{}

// AsAutomation marks ctx so the stay changes made with it are written as done by "Automatic".
func AsAutomation(ctx context.Context) context.Context {
	return context.WithValue(ctx, autoKey{}, true)
}

// record writes the audit row for the person in ctx, or for the guest site when nobody is signed in.
func record(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, e audit.Entry) error {
	if audit.WhoFrom(ctx).UserID == uuid.Nil {
		job := "guest-site"
		if ctx.Value(autoKey{}) != nil {
			job = AutomationJob
		}
		return audit.RecordSystem(ctx, tx, orgID, job, e)
	}
	return audit.Record(ctx, tx, e)
}

// NormalizeEmail lowercases and trims an address, so one person is one guest however it is typed.
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// HotelZone is the hotel's time zone, or UTC when it is not set or unknown.
func HotelZone(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID) (*time.Location, error) {
	var zone string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, propertyID).Scan(&zone); err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	return loc, nil
}

// HotelToday is the date now in the property's time zone.
func HotelToday(ctx context.Context, tx pgx.Tx, orgID, propertyID uuid.UUID, now time.Time) (today time.Time, currency string, err error) {
	var zone string
	if err = tx.QueryRow(ctx, `select time_zone, currency from property where id = $1`, propertyID).Scan(&zone, &currency); err != nil {
		return
	}
	loc, lerr := time.LoadLocation(zone)
	if lerr != nil {
		loc = time.UTC
	}
	n := now.In(loc)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC), currency, nil
}

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no letters that look like digits

func newCode() string {
	id := ids.New()
	b := make([]byte, 8)
	for i := range b {
		b[i] = codeAlphabet[int(id[8+i%8]^id[i])%len(codeAlphabet)]
	}
	return string(b)
}

type stay struct {
	req      RoomRequest
	from, to time.Time
	nights   []rooms.Night
	total    int64
}

// Create makes a reservation for the guest in one transaction: price each room, check the rate rules, take the
// rooms out of inventory (locked in a fixed order, so two bookings cannot deadlock), then store everything.
// Run it inside db.WithOrg for orgID. Any error rolls the whole booking back.
func Create(ctx context.Context, tx pgx.Tx, orgID, propertyID uuid.UUID, in CreateInput, now time.Time) (Reservation, error) {
	in.Guest.Name = strings.TrimSpace(in.Guest.Name)
	if in.Guest.Name == "" || utf8.RuneCountInString(in.Guest.Name) > 200 || len(in.Rooms) < 1 || len(in.Rooms) > 10 {
		return Reservation{}, ErrBad
	}
	today, currency, err := HotelToday(ctx, tx, orgID, propertyID, now)
	if err != nil {
		return Reservation{}, err
	}
	stays := make([]stay, len(in.Rooms))
	for i, r := range in.Rooms {
		s := stay{req: r}
		var e1, e2 error
		s.from, e1 = time.Parse(day, r.From)
		s.to, e2 = time.Parse(day, r.To)
		nights := int(s.to.Sub(s.from).Hours() / 24)
		if e1 != nil || e2 != nil || nights < 1 || nights > MaxNights || r.Children < 0 || (r.OfferID != nil && in.By == uuid.Nil && !in.GuestOffers) || (r.OfferID == nil && len(r.Picks) > 0) || len(r.LateReason) > 500 {
			return Reservation{}, ErrBad
		}
		if s.from.Before(today) {
			return Reservation{}, ErrPast
		}
		if tooFar(s.to, today) {
			return Reservation{}, ErrTooFar
		}
		var one int
		if err := tx.QueryRow(ctx, `select 1 from rate_plan where id = $1 and room_type_id = $2 and property_id = $3`, r.RatePlanID, r.RoomTypeID, propertyID).Scan(&one); err != nil {
			return Reservation{}, ErrNotFound
		}
		if long, err := longstay.IsPlan(ctx, tx, r.RatePlanID); err != nil {
			return Reservation{}, err
		} else if long && len(in.Rooms) > 1 {
			return Reservation{}, ErrLongStayRooms
		}
		if s.nights, s.total, err = rooms.Price(ctx, tx, r.RatePlanID, s.from, s.to, r.Adults, r.Children); err != nil {
			return Reservation{}, err
		}
		if err := checkRules(ctx, tx, r.RatePlanID, s.from, s.to); err != nil {
			return Reservation{}, err
		}
		stays[i] = s
	}

	// Take the rooms out of inventory in a fixed order (room type, then date).
	order := append([]stay(nil), stays...)
	sort.Slice(order, func(i, j int) bool {
		if order[i].req.RoomTypeID != order[j].req.RoomTypeID {
			return order[i].req.RoomTypeID.String() < order[j].req.RoomTypeID.String()
		}
		return order[i].from.Before(order[j].from)
	})
	for _, s := range order {
		tag, err := tx.Exec(ctx,
			`with locked as (select date from inventory where room_type_id = $1 and date >= $2 and date < $3 order by date for update)
			 update inventory i set sold = sold + 1 from locked l
			 where i.room_type_id = $1 and i.date = l.date and i.sold + i.blocked < i.total`, s.req.RoomTypeID, s.from, s.to)
		if err != nil {
			return Reservation{}, err
		}
		if int(tag.RowsAffected()) != len(s.nights) {
			return Reservation{}, ErrSoldOut // rolled back by the caller, which also gives back the nights taken so far
		}
	}

	guestID, err := upsertGuest(ctx, tx, orgID, in.Guest, now)
	if err != nil {
		return Reservation{}, err
	}
	var total int64
	for _, s := range stays {
		total += s.total
	}
	source := in.Source
	if source == "" {
		source = "direct"
	}
	res := Reservation{ID: ids.New(), Total: total, Currency: currency}
	for attempt := 0; ; attempt++ {
		res.Code = newCode()
		_, err = tx.Exec(ctx, `savepoint code`)
		if err == nil {
			_, err = tx.Exec(ctx,
				`insert into reservation (id, organization_id, property_id, code, guest_id, source_channel, total, currency, created_at, locale) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
				res.ID, orgID, propertyID, res.Code, guestID, source, total, currency, now, in.Guest.Locale)
		}
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" && attempt < 5 {
			if _, rerr := tx.Exec(ctx, `rollback to savepoint code`); rerr != nil {
				return Reservation{}, rerr
			}
			continue
		}
		if err != nil {
			return Reservation{}, err
		}
		break
	}
	// A long stay is the only room, and a nightly plan copies nothing.
	if err := longstay.Book(ctx, tx, propertyID, res.ID, stays[0].req.RatePlanID); err != nil {
		return Reservation{}, err
	}
	var roomIDs []uuid.UUID
	for _, s := range stays {
		roomID := ids.New()
		roomIDs = append(roomIDs, roomID)
		if _, err := tx.Exec(ctx,
			`insert into reservation_room (id, organization_id, reservation_id, room_type_id, rate_plan_id, stay, adults, children)
			 values ($1, $2, $3, $4, $5, daterange($6, $7, '[)'), $8, $9)`,
			roomID, orgID, res.ID, s.req.RoomTypeID, s.req.RatePlanID, s.from, s.to, s.req.Adults, s.req.Children); err != nil {
			return Reservation{}, err
		}
		if err := meals.CopyPlan(ctx, tx, res.ID, roomID, s.req.RatePlanID); err != nil {
			return Reservation{}, err
		}
		for _, n := range s.nights {
			if _, err := tx.Exec(ctx, `insert into reservation_night (reservation_room_id, date, organization_id, price) values ($1, $2, $3, $4)`, roomID, n.Date, orgID, n.Price); err != nil {
				return Reservation{}, err
			}
		}
	}
	// A long stay's months exist from the booking on.
	if long, err := longstay.Booked(ctx, tx, res.ID); err != nil {
		return Reservation{}, err
	} else if long != nil {
		if _, _, err := folio.Ensure(ctx, tx, orgID, propertyID, res.ID, now); err != nil {
			return Reservation{}, err
		}
	}
	// Offers are billed after the stay exists, so the folio and the sale record can point at it.
	for i, st := range stays {
		if st.req.OfferID == nil {
			continue
		}
		if err := meals.SellOffer(ctx, tx, meals.Sale{Org: orgID, Property: propertyID, Reservation: res.ID, Room: roomIDs[i], RatePlan: st.req.RatePlanID, Offer: *st.req.OfferID,
			By: in.By, Now: now, LateReason: st.req.LateReason, Picks: st.req.Picks, Stay: meals.OfferStay{Property: propertyID, RoomType: st.req.RoomTypeID, From: st.from, To: st.to, Adults: st.req.Adults, Children: st.req.Children}}); err != nil {
			return Reservation{}, err
		}
	}
	return res, record(ctx, tx, orgID, audit.Entry{Action: "reservation.created", TargetType: "reservation", TargetID: res.ID, TargetLabel: res.Code,
		After: map[string]any{"total": total, "currency": currency, "rooms": len(stays), "source": source}})
}

// checkRules applies the rate plan's sales rules to a stay: a closed night, minimum nights, closed to arrival
// and closed to departure.
func checkRules(ctx context.Context, tx pgx.Tx, ratePlanID uuid.UUID, from, to time.Time) error {
	rows, err := tx.Query(ctx, `select date, min_nights, closed, closed_to_arrival, closed_to_departure from rate where rate_plan_id = $1 and date >= $2 and date <= $3`, ratePlanID, from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	nights := int(to.Sub(from).Hours() / 24)
	for rows.Next() {
		var d time.Time
		var minNights int
		var closed, cta, ctd bool
		if err := rows.Scan(&d, &minNights, &closed, &cta, &ctd); err != nil {
			return err
		}
		switch {
		case d.Before(to) && closed:
			return ErrStayRule
		case d.Equal(from) && (cta || nights < minNights):
			return ErrStayRule
		case d.Equal(to) && ctd:
			return ErrStayRule
		}
	}
	return rows.Err()
}

func upsertGuest(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, g GuestInput, now time.Time) (uuid.UUID, error) {
	email := NormalizeEmail(g.Email)
	locale := g.Locale
	if locale == "" {
		locale = "en"
	}
	id := ids.New()
	if email == "" {
		_, err := tx.Exec(ctx, `insert into guest (id, organization_id, name, phone, country, locale, created_at) values ($1, $2, $3, $4, $5, $6, $7)`,
			id, orgID, g.Name, g.Phone, g.Country, locale, now)
		return id, err
	}
	err := tx.QueryRow(ctx,
		`insert into guest (id, organization_id, name, email, phone, country, locale, created_at) values ($1, $2, $3, $4, $5, $6, $7, $8)
		 on conflict (organization_id, email) where email is not null
		 do update set phone = coalesce(nullif(excluded.phone, ''), guest.phone), country = coalesce(nullif(excluded.country, ''), guest.country)
		 returning id`, id, orgID, g.Name, email, g.Phone, g.Country, locale, now).Scan(&id)
	return id, err
}

// Cancel gives the rooms back to inventory and marks the reservation cancelled. A second cancel changes nothing.
func Cancel(ctx context.Context, tx pgx.Tx, orgID, propertyID, id uuid.UUID, now time.Time) error {
	var status, code string
	if err := tx.QueryRow(ctx, `select status, code from reservation where id = $1 and property_id = $2 for update`, id, propertyID).Scan(&status, &code); err != nil {
		return ErrNotFound
	}
	switch status {
	case "cancelled":
		return ErrAlreadyCancelled
	case "checked_in", "checked_out", "no_show":
		return ErrCannotCancel
	}
	if err := release(ctx, tx, id, nil); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update reservation_room set active = false where reservation_id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update reservation set status = 'cancelled', cancelled_at = $2 where id = $1`, id, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update stay_registration set document_photo = null, document_photo_type = '' where reservation_id = $1`, id); err != nil {
		return err
	}
	if err := promo.Return(ctx, tx, id, now); err != nil {
		return err
	}
	if err := meals.OnStayChanged(ctx, tx, id, now); err != nil {
		return err
	}
	if err := voidExtras(ctx, tx, id, now); err != nil {
		return err
	}
	return record(ctx, tx, orgID, audit.Entry{Action: "reservation.cancelled", TargetType: "reservation", TargetID: id, TargetLabel: code,
		Before: map[string]string{"status": status}, After: map[string]string{"status": "cancelled"}})
}

// voidExtras takes the extras that were not delivered off a cancelled booking's bill, so the guest pays the fee only.
// Only one-off extras sold from the catalog are voided, not hand-typed lines or monthly charges.
// shortcut: an extra counts as delivered when its service request is done, every other extra is voided.
func voidExtras(ctx context.Context, tx pgx.Tx, res uuid.UUID, now time.Time) error {
	rows, err := tx.Query(ctx, `select l.id, l.quantity * l.unit_price from folio_line l join folio f on f.id = l.folio_id join extra_sale es on es.folio_line_id = l.id
		where f.reservation_id = $1 and l.kind = 'extra' and l.recurring_charge_id is null and l.billing_period_id is null and l.reverses is null and l.meal_order_id is null and l.quantity * l.unit_price > 0
		and not exists (select 1 from folio_line r where r.reverses = l.id)
		and not exists (select 1 from extra_sale s join service_request q on q.reservation_id = s.reservation_id and q.extra_id = s.extra_id and q.status = 'done' where s.folio_line_id = l.id)`, res)
	if err != nil {
		return err
	}
	type line struct {
		id     uuid.UUID
		amount int64
	}
	var lines []line
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.id, &l.amount); err != nil {
			return err
		}
		lines = append(lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, l := range lines {
		if err := folio.Reverse(ctx, tx, l.id, nil, l.amount, true, uuid.Nil, now); err != nil {
			return err
		}
	}
	// What the desk has not done yet will not be done, so the guest reads "declined", not "waiting".
	_, err = tx.Exec(ctx, `update service_request set status = 'declined', reason = 'The booking was cancelled.', decided_at = $2 where reservation_id = $1 and status in ('pending', 'confirmed')`, res, now)
	return err
}
