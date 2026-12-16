// Package guestbooking is the public side of booking: a guest with no sign-in finds a hotel by its address, asks for a price,
// books and pays (spec 05 and 06). The owner decides which payment types are offered.
package guestbooking

import (
	"unicode/utf8"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	netmail "net/mail"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/extras"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/heartbeat"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
	"hotelpms/api/internal/meals"
	"hotelpms/api/internal/payments"
	"hotelpms/api/internal/promo"
	"hotelpms/api/internal/ratelimit"
	"hotelpms/api/internal/risk"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/siteprofile"
)

// CardHold is how long a room waits for a card payment (spec 05).
const CardHold = 30 * time.Minute // Stripe will not expire a payment page sooner

var kinds = []string{"hotel", "bank_transfer", "card"}

var (
	errTypeOff       = errors.New("guestbooking: that payment type is not offered")
	errPolicyNeeded  = errors.New("guestbooking: the hotel policies were not acknowledged")
	errPolicyChanged = errors.New("guestbooking: the hotel policies changed since the guest read them")
	errNeedOne       = errors.New("guestbooking: at least one payment type must stay on")
	errRollback      = errors.New("guestbooking: roll back")
)

type handler struct {
	httpx.Deps
	card    payments.Provider // nil when no card provider is configured
	cardOrg uuid.UUID         // the one organization whose Stripe account the keys belong to
}

func (h *handler) throttled(w http.ResponseWriter, r *http.Request, what string, max int, window time.Duration) bool {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	if ratelimit.Allow(r.Context(), h.Pool, what+":"+ip, h.Clock(), max, window) {
		return false
	}
	httpx.Error(w, http.StatusTooManyRequests, "slow_down", "Too many requests. Wait a few minutes and try again.")
	return true
}

// cardCurrencies are the currencies whose Stripe amounts were checked against our minor units.
var cardCurrencies = []string{"USD", "EUR", "GBP", "VND", "JPY", "KRW", "IDR", "SGD", "THB", "AUD", "CAD"}

// Mount registers the routes. card is the provider behind the "card" payment type, and cardOrg the organization its account belongs to;
// card payment is offered to no other organization, so one hotel's guests can never pay into another hotel's account.
func Mount(card payments.Provider, cardOrg uuid.UUID) httpx.Mount {
	return func(mux *http.ServeMux, d httpx.Deps) {
		h := &handler{Deps: d, card: card, cardOrg: cardOrg}
		owner := func(f http.HandlerFunc, method string) http.HandlerFunc {
			return httpx.Methods(map[string]http.HandlerFunc{method: httpx.Wrap(access.Require(d, access.PaymentsConfigure)(f))})
		}
		public := func(f http.HandlerFunc, method string) http.HandlerFunc {
			return httpx.Methods(map[string]http.HandlerFunc{method: f})
		}
		mux.HandleFunc("/api/payment-types", owner(h.listTypes, http.MethodGet))
		ownerRW := func(get, put http.HandlerFunc) http.HandlerFunc {
			guard := access.Require(d, access.PaymentsConfigure)
			return httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: httpx.Wrap(guard(get)), http.MethodPut: httpx.Wrap(guard(put))})
		}
		mux.HandleFunc("/api/vat-periods", ownerRW(h.getVat, h.putVat))
		mux.HandleFunc("/api/public-contact", ownerRW(h.getContact, h.putContact))
		mux.HandleFunc("/api/payment-types/{kind}", owner(h.putType, http.MethodPut))
		mux.HandleFunc("/api/public", public(h.slugs, http.MethodGet))
		mux.HandleFunc("/api/public/{slug}", public(h.info, http.MethodGet))
		mux.HandleFunc("/api/public/{slug}/photos/{id}", public(h.photo, http.MethodGet))
		mux.HandleFunc("/api/public/{slug}/quote", public(h.quote, http.MethodPost))
		mux.HandleFunc("/api/public/{slug}/availability", public(h.availability, http.MethodPost))
		mux.HandleFunc("/api/public/{slug}/bookings", public(h.create, http.MethodPost))
		mux.HandleFunc("/api/public/{slug}/bookings/{code}", public(h.status, http.MethodGet))
		mux.HandleFunc("/api/public/{slug}/bookings/{code}/calendar.ics", public(h.calendarFile, http.MethodGet))
		mux.HandleFunc("/api/public/{slug}/bookings/{code}/verify", public(h.verify, http.MethodPost))
		h.mountManage(mux)
		h.mountStay(mux)
		h.mountRequests(mux)
		mux.HandleFunc("/api/public/{slug}/bookings/{code}/retry-card", public(h.retryCard, http.MethodPost))
		mux.HandleFunc("/api/reservations/{id}/confirm-payment", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: httpx.Wrap(access.Require(d, access.PaymentsTake)(http.HandlerFunc(h.confirmPayment)))}))
		mux.HandleFunc("/api/webhooks/{provider}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: h.webhook, http.MethodGet: h.webhook}))
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	dec.DisallowUnknownFields() // a card number sent by mistake is refused, never stored
	if err := dec.Decode(dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the details and try again.")
		return false
	}
	return true
}

func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

type typeOut struct {
	Kind        string `json:"kind"`
	Enabled     bool   `json:"enabled"`
	HoldHours   int    `json:"holdHours"`
	BankDetails string `json:"bankDetails"`
	DepositPercent int `json:"depositPercent"`
	// Available is false for card online until the server has the provider keys for this hotel.
	Available bool `json:"available"`
}

var errCardUnavailable = errors.New("card unavailable")

func (h *handler) cardReady(org uuid.UUID, currency string) bool {
	return h.card != nil && org == h.cardOrg && slices.Contains(cardCurrencies, currency)
}

func (h *handler) listTypes(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []typeOut{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var currency string
		if err := tx.QueryRow(r.Context(), `select currency from property where id = $1`, a.PropertyID).Scan(&currency); err != nil {
			return err
		}
		have := map[string]typeOut{}
		rows, err := tx.Query(r.Context(), `select kind, enabled, hold_hours, bank_details, deposit_percent from payment_type where property_id = $1`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t typeOut
			if err := rows.Scan(&t.Kind, &t.Enabled, &t.HoldHours, &t.BankDetails, &t.DepositPercent); err != nil {
				return err
			}
			have[t.Kind] = t
		}
		for _, k := range kinds {
			t, ok := have[k]
			if !ok {
				t = typeOut{Kind: k, HoldHours: 48}
			}
			t.Available = k != "card" || h.cardReady(a.OrgID, currency)
			out = append(out, t)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) putType(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	kind := r.PathValue("kind")
	var in struct {
		Enabled     bool   `json:"enabled"`
		HoldHours   int    `json:"holdHours"`
		BankDetails string `json:"bankDetails"`
	DepositPercent *int `json:"depositPercent"`
	}
	if !slices.Contains(kinds, kind) || !readJSON(w, r, &in) || in.HoldHours < 1 || in.HoldHours > 336 || utf8.RuneCountInString(in.BankDetails) > 1000 || in.DepositPercent != nil && (*in.DepositPercent < 0 || *in.DepositPercent > 100) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the payment type and its hours.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if kind == "card" && in.Enabled {
			var currency string
			if err := tx.QueryRow(r.Context(), `select currency from property where id = $1`, a.PropertyID).Scan(&currency); err != nil {
				return err
			}
			if !h.cardReady(a.OrgID, currency) {
				return errCardUnavailable
			}
		}
		if _, err := tx.Exec(r.Context(),
			`insert into payment_type (property_id, kind, organization_id, enabled, hold_hours, bank_details, deposit_percent) values ($1, $2, $3, $4, $5, $6, coalesce($7, 0))
			 on conflict (property_id, kind) do update set enabled = $4, hold_hours = $5, bank_details = $6, deposit_percent = coalesce($7, payment_type.deposit_percent)`,
			a.PropertyID, kind, a.OrgID, in.Enabled, in.HoldHours, strings.TrimSpace(in.BankDetails), in.DepositPercent); err != nil {
			return err
		}
		var on int
		if err := tx.QueryRow(r.Context(), `select count(*) from payment_type where property_id = $1 and enabled`, a.PropertyID).Scan(&on); err != nil {
			return err
		}
		if on == 0 {
			return errNeedOne
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "payment_type.updated", TargetType: "property", TargetID: a.PropertyID, TargetLabel: kind, After: map[string]any{"enabled": in.Enabled, "holdHours": in.HoldHours}})
	})
	switch {
	case errors.Is(err, errCardUnavailable):
		httpx.Error(w, http.StatusConflict, "card_unavailable", "Card online needs the payment provider keys in the server settings first.")
	case errors.Is(err, errNeedOne):
		httpx.Error(w, http.StatusConflict, "need_one", "At least one payment type must stay on for the booking page.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// resolve turns the public address into an organization and property, or answers 404.
func (h *handler) resolve(w http.ResponseWriter, r *http.Request) (org, prop uuid.UUID, ok bool) {
	err := h.Pool.QueryRow(r.Context(), `select organization_id, property_id from property_by_slug($1)`, r.PathValue("slug")).Scan(&org, &prop)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return org, prop, false
	}
	if err != nil {
		httpx.InternalError(w, err)
		return org, prop, false
	}
	return org, prop, true
}

// offered lists the enabled payment types the guest may use. Card needs a configured provider.
func (h *handler) offered(ctx context.Context, tx pgx.Tx, org, prop uuid.UUID) ([]string, error) {
	var currency string
	if err := tx.QueryRow(ctx, `select currency from property where id = $1`, prop).Scan(&currency); err != nil {
		return nil, err
	}
	cardOK := h.card != nil && org == h.cardOrg && slices.Contains(cardCurrencies, currency)
	rows, err := tx.Query(ctx, `select kind from payment_type where property_id = $1 and enabled order by kind`, prop)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		if k != "card" || cardOK {
			out = append(out, k)
		}
	}
	return out, rows.Err()
}

func (h *handler) info(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok {
		return
	}
	type roomType struct {
		ID               uuid.UUID               `json:"id"`
		Name             string                  `json:"name"`
		BaseGuests       int                     `json:"baseGuests"`
		MaxGuests        int                     `json:"maxGuests"`
		SizeM2           int                     `json:"sizeM2"`
		Beds             string                  `json:"beds"`
		Amenities        []string                `json:"amenities"`
		Photos           []siteprofile.RoomPhoto `json:"photos"`
		Descriptions     map[string]string       `json:"descriptions"`
		AutoDescriptions []string                `json:"autoDescriptions"`
	}
	type ratePlan struct {
		ID         uuid.UUID `json:"id"`
		RoomTypeID uuid.UUID `json:"roomTypeId"`
		Name       string    `json:"name"`
		// Cancellation terms, so a guest sees the rule before choosing a room.
		FreeCancelUntilDays int    `json:"freeCancelUntilDays"`
		LateCancelPenalty   string `json:"lateCancelPenalty"`
		LateCancelPercent   int    `json:"lateCancelPercent"`
		Monthly             bool   `json:"monthly,omitempty"` // a long stay plan
	}
	out := struct {
		Name          string             `json:"name"`
		Currency      string             `json:"currency"`
		DefaultLocale string             `json:"defaultLocale"`
		Address       string             `json:"address"`
		Payments      []string           `json:"payments"`
		BankDeposit   int                `json:"bankDeposit,omitempty"` // percent sent now by bank transfer, so the form can show the amount before booking
		RoomTypes     []roomType         `json:"roomTypes"`
		RatePlans     []ratePlan         `json:"ratePlans"`
		Extras        []extraOut         `json:"extras"`
		Services      []extras.Extra     `json:"services"`
		LongStay      *longLimits        `json:"longStay,omitempty"` // only when long stays are sold here
		Site          siteprofile.Public `json:"site"`
		Reviews       reviewsOut         `json:"reviews"`
		Legal         legalOut           `json:"legal"`
		Visit         visitOut           `json:"visit"`
		CheckIn       string             `json:"checkIn"`
		CheckOut      string             `json:"checkOut"`
		Whatsapp      string             `json:"whatsapp"`
		MapLink       string             `json:"mapLink"`
		DirectSaving  int                `json:"directSaving"` // percent the website price is under the booking sites' price, 0 when unknown
		SellerName    string             `json:"sellerName"`   // the tour agency of the link, empty on the hotel's own page
		Today         string             `json:"today"`        // the date at the hotel
		TimeZone      string             `json:"timeZone"`     // the hotel's, so times on the page are told in it
	}{RoomTypes: []roomType{}, RatePlans: []ratePlan{}, Extras: []extraOut{}, Services: []extras.Extra{}}
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		ctx := r.Context()
		var zone string
		if err := tx.QueryRow(ctx, `select coalesce(nullif(display_name, ''), name), currency, default_locale, address, time_zone from property where id = $1`, prop).Scan(&out.Name, &out.Currency, &out.DefaultLocale, &out.Address, &zone); err != nil {
			return err
		}
		loc, err := time.LoadLocation(zone)
		if err != nil {
			loc = time.UTC
		}
		out.Today = h.Clock().In(loc).Format(time.DateOnly)
		out.TimeZone = loc.String()
		out.SellerName = sellerName(ctx, tx, prop, r.URL.Query().Get("seller"))
		// A booking site sells at the base price plus its percent rule, so the website is v/(100+v) under it. The smallest gap is the safe claim.
		if err := tx.QueryRow(ctx, `select coalesce(min(round(100.0 * price_rule_value / (10000 + price_rule_value)))::int, 0) from sales_channel where property_id = $1 and kind = 'booking_site' and active and price_rule_kind = 'percent' and price_rule_value > 0`, prop).Scan(&out.DirectSaving); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `select seller_legal_name, seller_tax_code, seller_address, vat_percent, contact_phone, contact_email, check_in_time, check_out_time, contact_whatsapp, map_link from property where id = $1`, prop).Scan(&out.Legal.Name, &out.Legal.TaxCode, &out.Legal.Address, &out.Legal.VATPercent, &out.Legal.Phone, &out.Legal.Email, &out.CheckIn, &out.CheckOut, &out.Whatsapp, &out.MapLink); err != nil {
			return err
		}
		if out.Legal.VATPeriods, err = loadVatPeriods(ctx, tx, prop); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `select map_link, contact_whatsapp, coalesce(nullif(check_out_time, ''), to_char(checkout_cutoff, 'HH24:MI')), desk_hours, distances from property where id = $1`, prop).Scan(&out.Visit.MapUrl, &out.Visit.Whatsapp, &out.Visit.CheckOut, &out.Visit.DeskHours, &out.Visit.Distances); err != nil {
			return err
		}
		if out.Visit.Distances == nil {
			out.Visit.Distances = []distance{}
		}
		if out.Site, err = siteprofile.LoadPublic(ctx, tx, prop); err != nil {
			return err
		}
		if out.Reviews, err = loadReviews(ctx, tx, prop); err != nil {
			return err
		}
		if out.Payments, err = h.offered(ctx, tx, org, prop); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `select coalesce(deposit_percent, 0) from payment_type where property_id = $1 and kind = 'bank_transfer' and enabled`, prop).Scan(&out.BankDeposit); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		content, err := siteprofile.LoadRooms(ctx, tx, prop)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `select id, name, base_guests, max_guests, size_m2, beds, amenities from room_type where property_id = $1 order by name`, prop)
		if err != nil {
			return err
		}
		for rows.Next() {
			var t roomType
			if err := rows.Scan(&t.ID, &t.Name, &t.BaseGuests, &t.MaxGuests, &t.SizeM2, &t.Beds, &t.Amenities); err != nil {
				rows.Close()
				return err
			}
			if c := content[t.ID]; c != nil {
				t.Photos, t.Descriptions, t.AutoDescriptions = c.Photos, c.Descriptions, c.Auto
			}
			out.RoomTypes = append(out.RoomTypes, t)
		}
		rows.Close()
		if out.SellerName == "" {
			if out.LongStay, err = onlineLongStay(ctx, tx, prop); err != nil {
				return err
			}
		}
		rows, err = tx.Query(ctx, `select id, room_type_id, name, coalesce(free_cancel_until_days, 0), late_cancel_penalty::text, coalesce(late_cancel_percent, 0)::int, exists (select 1 from long_stay_plan l where l.rate_plan_id = p.id) from rate_plan p
			where property_id = $1 and ($2 or not exists (select 1 from long_stay_plan l where l.rate_plan_id = p.id)) order by name`, prop, out.LongStay != nil)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p ratePlan
			if err := rows.Scan(&p.ID, &p.RoomTypeID, &p.Name, &p.FreeCancelUntilDays, &p.LateCancelPenalty, &p.LateCancelPercent, &p.Monthly); err != nil {
				return err
			}
			out.RatePlans = append(out.RatePlans, p)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		// the same price the desk charges a stay that came through the hotel's own page
		list, err := extras.ListFor(ctx, tx, prop, "website", false, false)
		for _, x := range list {
			if x.Unit == "per_month" { // the desk starts these on a long stay
				continue
			}
			if x.ByRequest { // asked for after booking, never put on the bill by the booking
				out.Services = append(out.Services, x)
				continue
			}
			out.Extras = append(out.Extras, extraOut{ID: x.ID, Name: x.Name, Kind: x.Kind, Unit: x.Unit, Price: x.Price})
		}
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// visitOut is how a guest finds the hotel, beside the address and phone in legal.
type visitOut struct {
	MapUrl   string `json:"mapUrl"`
	Whatsapp string `json:"whatsapp"`
	CheckOut string `json:"checkOut"`
	// DeskHours and Distances are what the owner typed on the Setup screen; both are empty when not set.
	DeskHours string     `json:"deskHours"`
	Distances []distance `json:"distances"`
}

// legalOut is the seller line the law wants under every public page.
type legalOut struct {
	Name       string      `json:"name"`
	TaxCode    string      `json:"taxCode"`
	Address    string      `json:"address"`
	VATPercent int         `json:"vatPercent"`
	VATPeriods []vatPeriod `json:"vatPeriods"`
	Phone      string      `json:"phone"`
	Email      string      `json:"email"`
}

type extraReq struct {
	ID       uuid.UUID `json:"id"`
	Quantity int       `json:"quantity"`
}

type extraOut struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Kind  string    `json:"kind"`
	Unit  string    `json:"unit"`
	Price int64     `json:"price"`
}

type bookIn struct {
	Guest         booking.GuestInput    `json:"guest"`
	Rooms         []booking.RoomRequest `json:"rooms"`
	PaymentKind   string                `json:"paymentKind"`
	Key           string                `json:"key"`
	Extras        []extraReq            `json:"extras"`
	Attribution   attribution           `json:"attribution"`
	Promo         string                `json:"promo"`
	Seller        string                `json:"seller"` // a tour agency's channel id, from its link
	Diet          []meals.GuestDiet     `json:"diet"`
	PolicyVersion string                `json:"policyVersion"` // the policy words the guest ticked: the version the public page gave
	Consent       bool                  `json:"consent"`       // to the use of the allergy answers
	ConsentText   string                `json:"consentText"`
	ConsentLang   string                `json:"consentLang"`
}

type lineOut struct {
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
}

// price books the stay inside tx and reads what the folio says is due, so the figure shown is the figure charged.
func price(ctx context.Context, tx pgx.Tx, org, prop uuid.UUID, in bookIn, maxNightly int, now time.Time) (booking.Reservation, uuid.UUID, int64, []lineOut, error) {
	// A seller's link books under the seller's name and takes no promo code: the seller sells at the room rate.
	source := "website"
	if s := sellerName(ctx, tx, prop, in.Seller); s != "" {
		source, in.Promo = s, ""
	}
	long := false
	for _, rm := range in.Rooms {
		is, err := longstay.IsPlan(ctx, tx, rm.RatePlanID)
		if err != nil {
			return booking.Reservation{}, uuid.Nil, 0, nil, err
		}
		long = long || is
	}
	if long {
		// A long stay is sold only on the hotel's own page, at the plan's price.
		limits, err := onlineLongStay(ctx, tx, prop)
		if err == nil && (limits == nil || source != "website") {
			err = booking.ErrNotFound
		} else if err == nil && len(in.Extras) > 0 {
			err = booking.ErrBad
		}
		if err != nil {
			return booking.Reservation{}, uuid.Nil, 0, nil, err
		}
		in.Promo = ""
	} else if slices.ContainsFunc(in.Rooms, func(rm booking.RoomRequest) bool { return nightsOf(rm.From, rm.To) > maxNightly }) {
		return booking.Reservation{}, uuid.Nil, 0, nil, booking.ErrBad
	}
	offers := false
	for i, rm := range in.Rooms {
		in.Rooms[i].LateReason = "" // only staff may sell inside a notice
		offers = offers || rm.OfferID != nil || len(rm.Picks) > 0
	}
	if offers {
		rules, err := meals.Settings(ctx, tx, prop)
		// shortcut: 1 room with an offer, share the dish choices between rooms when guests ask for more
		if err == nil && (!rules.OnlineOffers || source != "website" || long || len(in.Rooms) != 1) {
			err = meals.ErrNotOffered
		}
		if err != nil {
			return booking.Reservation{}, uuid.Nil, 0, nil, err
		}
	}
	res, err := booking.Create(ctx, tx, org, prop, booking.CreateInput{Guest: in.Guest, Rooms: in.Rooms, Source: source, GuestOffers: offers}, now)
	if err != nil {
		return res, uuid.Nil, 0, nil, err
	}
	if offers {
		if err := meals.GuestSoldOut(ctx, tx, prop, res.ID); err != nil {
			return res, uuid.Nil, 0, nil, err
		}
		if len(in.Diet) > 0 {
			if err := meals.SaveGuestDiet(ctx, tx, org, prop, res.ID, in.Diet, in.ConsentText, in.ConsentLang, now); err != nil {
				return res, uuid.Nil, 0, nil, err
			}
		}
	}
	if strings.TrimSpace(in.Promo) != "" {
		nights, arrival := 0, time.Time{}
		for _, rm := range in.Rooms {
			from, e1 := time.Parse("2006-01-02", rm.From)
			to, e2 := time.Parse("2006-01-02", rm.To)
			if e1 == nil && e2 == nil {
				nights = max(nights, int(to.Sub(from).Hours()/24))
				if arrival.IsZero() || from.Before(arrival) {
					arrival = from
				}
			}
		}
		if err := promo.Apply(ctx, tx, org, prop, res.ID, in.Promo, res.Total, nights, arrival, now, tidy(in.Attribution.Source)); err != nil {
			return res, uuid.Nil, 0, nil, err
		}
	}
	for _, x := range in.Extras {
		if _, err := extras.Add(ctx, tx, org, prop, res.ID, x.ID, x.Quantity, uuid.Nil, now); err != nil {
			return res, uuid.Nil, 0, nil, err
		}
	}
	folioID, _, err := folio.Ensure(ctx, tx, org, prop, res.ID, now)
	if err != nil {
		return res, uuid.Nil, 0, nil, err
	}
	due, _, err := folio.Balance(ctx, tx, org, prop, res.ID, now)
	if err != nil {
		return res, uuid.Nil, 0, nil, err
	}
	rows, err := tx.Query(ctx, `select description, quantity * unit_price from folio_line where folio_id = $1 order by created_at, id`, folioID)
	if err != nil {
		return res, uuid.Nil, 0, nil, err
	}
	defer rows.Close()
	lines := []lineOut{}
	for rows.Next() {
		var l lineOut
		if err := rows.Scan(&l.Description, &l.Amount); err != nil {
			return res, uuid.Nil, 0, nil, err
		}
		lines = append(lines, l)
	}
	return res, folioID, due, lines, rows.Err()
}

func bookingError(w http.ResponseWriter, err error) bool {
	var length rooms.LengthError
	switch {
	case errors.As(err, &length):
		httpx.Error(w, http.StatusConflict, "stay_length", fmt.Sprintf("A monthly stay runs from %d to %d nights.", length.Min, length.Max))
	case errors.Is(err, booking.ErrLongStayRooms):
		httpx.Error(w, http.StatusConflict, "one_room", "Monthly stays are for one room.")
	case err == nil:
		return false
	case errors.Is(err, meals.ErrNotOffered), errors.As(err, new(meals.NoticeError)):
		httpx.Error(w, http.StatusConflict, "offer_gone", "That offer can no longer be booked for these dates. Choose another.")
	case errors.Is(err, meals.ErrSoldOut):
		httpx.Error(w, http.StatusConflict, "dish_sold_out", "One of those dishes is sold out. Choose again.")
	case errors.Is(err, meals.ErrChoice):
		httpx.Error(w, http.StatusBadRequest, "bad_choice", "Check the dish choices and allergy answers.")
	case errors.Is(err, rooms.ErrTooManyGuests):
		httpx.Error(w, http.StatusConflict, "too_many_guests", "No single room sleeps that many guests. Try two or more rooms.")
	case errors.Is(err, booking.ErrSoldOut):
		httpx.Error(w, http.StatusConflict, "sold_out", "The last room was just taken. Choose other dates or another room.")
	case errors.Is(err, booking.ErrStayRule), errors.Is(err, booking.ErrTooFar), errors.Is(err, rooms.ErrNoRate): // no price for a night is not a stay the hotel takes
		httpx.Error(w, http.StatusConflict, "stay_rule", "The hotel does not take that stay. Try other dates.")
	case errors.Is(err, booking.ErrPast), errors.Is(err, booking.ErrBad), errors.Is(err, folio.ErrBad):
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the dates and guests.")
	case errors.Is(err, booking.ErrNotFound), errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "That room or rate is not available here.")
	case errors.Is(err, promo.ErrInvalid):
		httpx.Error(w, http.StatusConflict, "promo_invalid", "That promo code does not work for these dates.")
	case errors.Is(err, errTypeOff):
		httpx.Error(w, http.StatusConflict, "payment_type_off", "The hotel no longer offers that way to pay. Choose another.")
	case errors.Is(err, errPolicyNeeded):
		httpx.Error(w, http.StatusBadRequest, "policy_ack_needed", "Tick that you read the hotel policies.")
	case errors.Is(err, errPolicyChanged):
		httpx.Error(w, http.StatusConflict, "policy_changed", "The hotel policies changed. Read them again and tick to confirm.")
	default:
		return false
	}
	return true
}

// quote prices a stay and answers whether it is sold out. It books inside a transaction it then rolls back, so it can never differ from a booking.
// shortcut: this locks the inventory rows for a moment per quote, fine for one hotel, replace with a read-only price when traffic grows.
func (h *handler) quote(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "quote", 30, time.Minute) {
		return
	}
	in, ok := readQuote(w, r)
	if !ok {
		return
	}
	out, err := h.priceQuote(r.Context(), org, prop, in)
	if err != nil {
		if !bookingError(w, err) {
			httpx.InternalError(w, err)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func readQuote(w http.ResponseWriter, r *http.Request) (bookIn, bool) {
	var in bookIn
	if !readJSON(w, r, &in) {
		return in, false
	}
	if !extrasOK(in) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the extras and try again.")
		return in, false
	}
	if !childAges(&in) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the children's ages and try again.")
		return in, false
	}
	in.Guest = booking.GuestInput{Name: "Quote"}
	return in, true
}

type quoteOut struct {
	Total    int64              `json:"total"`
	Currency string             `json:"currency"`
	SoldOut  bool               `json:"soldOut"`
	Free     int                `json:"free"`  // rooms of this type free on every night of the stay
	Rooms    int                `json:"rooms"` // rooms of this type the hotel has
	Lines    []lineOut          `json:"lines"`
	Monthly  *monthly           `json:"monthly,omitempty"` // a long stay is billed by the month
	Offers   []meals.GuestOffer `json:"offers,omitempty"`
}

// priceQuote answers /quote and each plan of /availability, so the two never differ.
func (h *handler) priceQuote(ctx context.Context, org, prop uuid.UUID, in bookIn) (quoteOut, error) {
	out := quoteOut{Lines: []lineOut{}}
	err := db.WithOrg(ctx, h.Pool, org, func(tx pgx.Tx) error {
		if len(in.Rooms) > 0 && validDay(in.Rooms[0].From) && validDay(in.Rooms[0].To) {
			rq := in.Rooms[0]
			if err := tx.QueryRow(ctx, `select coalesce(min(greatest(total - sold - blocked, 0)), 0), coalesce(min(total), 0) from inventory where room_type_id = $1 and date >= $2::date and date < $3::date`, rq.RoomTypeID, rq.From, rq.To).Scan(&out.Free, &out.Rooms); err != nil {
				return err
			}
		}
		res, _, due, lines, err := price(ctx, tx, org, prop, in, 30, h.Clock())
		if err != nil {
			return err
		}
		out.Total, out.Currency, out.Lines = due, res.Currency, lines
		if out.Monthly, err = monthlyOffer(ctx, tx, org, prop, res.ID, h.Clock()); err != nil {
			return err
		} else if m := out.Monthly; m != nil {
			out.Total, out.Lines, m.Reference = m.StayCost, []lineOut{}, ""
		}
		if len(in.Rooms) == 1 && in.Rooms[0].OfferID == nil && out.Monthly == nil && sellerName(ctx, tx, prop, in.Seller) == "" {
			if out.Offers, err = offersBeside(ctx, tx, prop, in.Rooms[0], due, in.Guest.Locale, h.Clock()); err != nil {
				return err
			}
		}
		return errRollback
	})
	if errors.Is(err, booking.ErrSoldOut) {
		out.SoldOut = true
	} else if !errors.Is(err, errRollback) {
		return out, err
	}
	return out, nil
}

// refused reports whether bookingError has an answer for err, as opposed to a server fault.
func refused(err error) bool { return bookingError(noReply{}, err) }

type noReply struct{}

func (noReply) Header() http.Header         { return http.Header{} }
func (noReply) Write(b []byte) (int, error) { return len(b), nil }
func (noReply) WriteHeader(int)             {}

func offersBeside(ctx context.Context, tx pgx.Tx, prop uuid.UUID, rm booking.RoomRequest, due int64, lang string, now time.Time) ([]meals.GuestOffer, error) {
	from, e1 := time.Parse(time.DateOnly, rm.From)
	to, e2 := time.Parse(time.DateOnly, rm.To)
	if e1 != nil || e2 != nil {
		return nil, nil
	}
	return meals.GuestOffers(ctx, tx, rm.RatePlanID, meals.OfferStay{Property: prop, RoomType: rm.RoomTypeID, From: from, To: to, Adults: rm.Adults, Children: rm.Children}, due, lang, now)
}

type madeOut struct {
	Code        string    `json:"code"`
	Total       int64     `json:"total"`
	Currency    string    `json:"currency"`
	Status      string    `json:"status"`
	CheckoutURL string    `json:"checkoutUrl,omitempty"`
	BankDetails string    `json:"bankDetails,omitempty"`
DepositNow  int64     `json:"depositNow,omitempty"` // what to send now when the hotel asks only for a share
	HoldUntil   time.Time `json:"holdUntil,omitzero"`
	Monthly     *monthly  `json:"monthly,omitempty"`
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "book", 5, 10*time.Minute) {
		return
	}
	var in bookIn
	if !readJSON(w, r, &in) {
		return
	}
	if !slices.Contains(kinds, in.PaymentKind) || !childAges(&in) || !sane(in) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check your name, email and the dates, then try again.")
		return
	}
	if len(in.Diet) > 0 && (!in.Consent || in.ConsentText == "" || len(in.ConsentText) > 2000 || in.ConsentLang == "" || len(in.ConsentLang) > 20 || in.Rooms[0].OfferID == nil) {
		httpx.Error(w, http.StatusBadRequest, "consent_needed", "Tick the consent line to send allergy answers.")
		return
	}
	now := h.Clock()
	var out madeOut
	var resID uuid.UUID
	var replay bool
	var ackVersion string
	var link string
	var assessed risk.Result
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		ctx := r.Context()
		on, err := h.offered(ctx, tx, org, prop)
		if err != nil {
			return err
		}
		if !slices.Contains(on, in.PaymentKind) {
			return errTypeOff
		}
		if required, version, err := siteprofile.PolicyVersion(ctx, tx, prop); err != nil {
			return err
		} else if required && in.PolicyVersion == "" {
			return errPolicyNeeded
		} else if required && in.PolicyVersion != version {
			return errPolicyChanged
		} else if required {
			ackVersion = version
		}
		if in.Key != "" {
			// The lock makes a double click wait for the first request, so it finds that booking below.
			if _, err := tx.Exec(ctx, `select pg_advisory_xact_lock(hashtext($1))`, org.String()+in.Key); err != nil {
				return err
			}
			var code, status, cur string
			var total int64
			var hu *time.Time
			err := tx.QueryRow(ctx, `select id, code, status, currency, total, hold_until from reservation where property_id = $2 and channel_booking_ref = $1 and source_channel = 'website'`, in.Key, prop).Scan(&resID, &code, &status, &cur, &total, &hu)
			if err == nil { // shortcut: the replay leaves out bank details, the guest has them by email
				out = madeOut{Code: code, Total: total, Currency: cur, Status: status}
				if hu != nil {
					out.HoldUntil = *hu
				}
				replay = true
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		res, _, due, _, err := price(ctx, tx, org, prop, in, 30, now)
		if err != nil {
			return err
		}
		out = madeOut{Code: res.Code, Total: due, Currency: res.Currency, Status: "confirmed"}
		resID = res.ID
		if out.Monthly, err = monthlyOffer(ctx, tx, org, prop, res.ID, now); err != nil {
			return err
		} else if out.Monthly != nil {
			if in.PaymentKind != "bank_transfer" {
				return errTypeOff
			}
			out.Total = out.Monthly.StayCost
		}
		if assessed, err = h.assess(ctx, tx, org, prop, res.ID, in, r, now); err != nil {
			return err
		}
		if in.Key != "" {
			if _, err := tx.Exec(ctx, `update reservation set channel_booking_ref = $2 where id = $1`, resID, in.Key); err != nil {
				return err
			}
		}
		if err := saveAttribution(ctx, tx, resID, in.Attribution); err != nil {
			return err
		}
		var hold *time.Time
		switch in.PaymentKind {
		case "card":
			t := now.Add(CardHold)
			hold, out.Status = &t, "pending"
		case "bank_transfer":
			var hours int
			if err := tx.QueryRow(ctx, `select hold_hours, bank_details from payment_type where property_id = $1 and kind = 'bank_transfer'`, prop).Scan(&hours, &out.BankDetails); err != nil {
				return err
			}
			if out.Monthly == nil {
			}
			t := now.Add(time.Duration(hours) * time.Hour)
			hold, out.Status = &t, "pending"
			if m := out.Monthly; m != nil {
				var payBy time.Time
				if hold, payBy, err = longHold(ctx, tx, prop, resID, m.holdDays, now); err != nil {
					return err
				}
				m.PayBy = payBy.UTC().Format(time.RFC3339)
				secret, err := longstay.Link(ctx, tx, org, resID)
				if err != nil {
					return err
				}
				link = h.BaseURL + "/book/" + r.PathValue("slug") + "/manage?token=" + org.String() + "." + secret
			}
		}
		if hold != nil {
			out.HoldUntil = *hold
		}
		_, err = tx.Exec(ctx, `update reservation set status = $2, payment_kind = $3, hold_until = $4, guest_requests = $5, arrival_time = $6, policy_version = $7 where id = $1`, res.ID, out.Status, in.PaymentKind, hold, strings.TrimSpace(in.Guest.Requests), in.Guest.ArrivalTime, ackVersion)
		if err != nil {
			return err
		}
		if in.PaymentKind == "bank_transfer" && out.Monthly == nil {
			pct, err := depositPercent(ctx, tx, "r.id = $1", res.ID)
			if err != nil {
				return err
			}
			out.DepositNow = folio.DepositShare(out.Total, pct)
		}
		return nil
	})
	if bookingError(w, err) {
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	if in.PaymentKind == "card" && out.Status == "pending" {
		c, err := h.card.CreateCheckout(r.Context(), payments.CheckoutRequest{
			Reference: org.String() + ":" + out.Code, Amount: out.Total, Currency: out.Currency, Description: "Booking " + out.Code,
			SuccessURL: h.BaseURL + "/book/" + r.PathValue("slug") + "?done=" + out.Code, CancelURL: h.BaseURL + "/book/" + r.PathValue("slug"),
			Key: "booking-" + resID.String(), ExpiresAt: out.HoldUntil, ThreeDS: assessed.Level != "low", ClientIP: clientIP(r),
		})
		if err != nil {
			// Give the room back at once, so the guest's retry is not turned away by their own hold.
			_ = db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error { return booking.Cancel(r.Context(), tx, org, prop, resID, now) })
			httpx.Error(w, http.StatusBadGateway, "provider_unavailable", "The payment page could not be opened. Try again in a moment.")
			return
		}
		out.CheckoutURL = c.URL
	} else if !replay {
		if out.Monthly != nil {
			h.mailLongStay(in.Guest.Email, out, link)
		} else {
			h.mailGuest(org, in.Guest.Email, out, out.BankDetails)
		}
	}
	if err := h.setProof(w, r, org, resID, out.Code); err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, out)
}

// sane refuses bookings no real guest would send: a bad email, oversized text, or a stay no hotel takes online.
// arrivalOK accepts no time, or a time of day as HH:MM.
func arrivalOK(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse("15:04", s)
	return err == nil && len(s) == 5
}

func sane(in bookIn) bool {
	a, err := netmail.ParseAddress(in.Guest.Email)
	if err != nil || a.Address != in.Guest.Email || len(in.Guest.Email) > 200 || len(in.Guest.Phone) > 50 || utf8.RuneCountInString(in.Guest.Name) > 200 || len(in.Guest.Country) > 100 || len([]rune(in.Guest.Requests)) > 1000 || !arrivalOK(in.Guest.ArrivalTime) {
		return false
	}
	if len(in.Key) > 64 || len(in.Promo) > 20 || !extrasOK(in) {
		return false
	}
	if len(in.Rooms) < 1 || len(in.Rooms) > 4 || len(in.Diet) > 40 || slices.ContainsFunc(in.Rooms, func(r booking.RoomRequest) bool { return len(r.Picks) > 100 }) {
		return false
	}
	for _, r := range in.Rooms {
		from, e1 := time.Parse("2006-01-02", r.From)
		to, e2 := time.Parse("2006-01-02", r.To)
		if e1 != nil || e2 != nil || to.Sub(from) > booking.MaxNights*24*time.Hour || r.Adults < 1 || r.Adults > 10 || r.Children < 0 || r.Children > 10 {
			return false
		}
	}
	return true
}

// webhook records a payment the provider reports. The signature is the only proof, so nothing is read before it is checked.
func (h *handler) webhook(w http.ResponseWriter, r *http.Request) {
	if h.card == nil || r.PathValue("provider") != h.card.Name() {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	now := h.Clock()
	ev, err := h.card.ParseWebhook(r, now)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_signature", "The signature could not be verified.")
		return
	}
	orgText, code, found := strings.Cut(ev.Reference, ":")
	org, perr := uuid.Parse(orgText)
	if ev.Type == payments.Failed && found && perr == nil {
		if err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
			_, err := tx.Exec(r.Context(), `update reservation set card_failed_at = $2 where code = $1 and status = 'pending'`, code, now)
			return err
		}); err != nil {
			httpx.InternalError(w, err)
			return
		}
	}
	if ev.Type != payments.Paid || !found || perr != nil {
		h.ack(w) // nothing for us to do, and an error would only make the provider retry
		return
	}
	var confirmed *madeOut
	var guestEmail string
	err = db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		ctx := r.Context()
		tag, err := tx.Exec(ctx, `insert into payment_event (provider, event_id, organization_id, received_at) values ($1, $2, $3, $4) on conflict do nothing`, h.card.Name(), ev.ID, org, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil // the provider sent this event before
		}
		var id, prop uuid.UUID
		var status string
		if err := tx.QueryRow(ctx, `select id, property_id, status from reservation where code = $1 for update`, code).Scan(&id, &prop, &status); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		folioID, currency, err := folio.Ensure(ctx, tx, org, prop, id, now)
		if err != nil {
			return err
		}
		due, _, err := folio.Balance(ctx, tx, org, prop, id, now)
		if err != nil {
			return err
		}
		payID := ids.New()
		if _, err := tx.Exec(ctx,
			`insert into payment (id, organization_id, folio_id, method, amount, note, created_at, provider, provider_ref) values ($1, $2, $3, 'card_online', $4, '', $5, $6, $7)`,
			payID, org, folioID, ev.Amount, now, h.card.Name(), ev.PaymentRef); err != nil {
			return err
		}
		entry := audit.Entry{Action: "payment.recorded", TargetType: "folio", TargetID: folioID, TargetLabel: "card_online", After: map[string]any{"paymentId": payID, "amount": ev.Amount}}
		switch status {
		case "pending":
			if !strings.EqualFold(ev.Currency, currency) || ev.Amount < due {
				// Money arrived but does not cover the booking: keep it pending and tell staff instead of confirming.
				if _, err := tx.Exec(ctx, `update reservation set paid_late = true where id = $1`, id); err != nil {
					return err
				}
				entry.Action = "payment.short"
				break
			}
			if _, err := tx.Exec(ctx, `update reservation set status = 'confirmed', hold_until = null where id = $1`, id); err != nil {
				return err
			}
			confirmed = &madeOut{Code: code, Total: due, Currency: currency, Status: "confirmed"}
			if err := tx.QueryRow(ctx, `select g.email from reservation r join guest g on g.id = r.guest_id where r.id = $1`, id).Scan(&guestEmail); err != nil {
				return err
			}
		case "cancelled":
			// The hold ran out before the guest paid. The money is on the folio and staff must decide: restore the booking or refund.
			if _, err := tx.Exec(ctx, `update reservation set paid_late = true where id = $1`, id); err != nil {
				return err
			}
			entry.Action = "payment.late"
		}
		return audit.RecordSystem(ctx, tx, org, "payments", entry)
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	if confirmed != nil && guestEmail != "" {
		h.mailGuest(org, guestEmail, *confirmed, "")
	}
	h.ack(w)
}

// status tells a guest where their booking stands, by the code they were given. It holds no personal data.
func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "status", 60, time.Minute) || !h.proven(w, r, org, prop) {
		return
	}
	var out struct {
		Code        string    `json:"code"`
		Status      string    `json:"status"`
		Currency    string    `json:"currency"`
		HoldUntil   time.Time `json:"holdUntil,omitzero"`
		Card        string    `json:"card"`
		Total       int64     `json:"total"`
		BankDetails string    `json:"bankDetails,omitempty"`
DepositNow  int64     `json:"depositNow,omitempty"` // what to send now when the hotel asks only for a share
		Hotel       string    `json:"hotel"`
		Address     string    `json:"address"`
		Room        string    `json:"room"`
		From        string    `json:"from"`
		To          string    `json:"to"`
		Requests    string    `json:"requests,omitempty"`
		ArrivalTime string    `json:"arrivalTime,omitempty"`
		PaymentKind string    `json:"paymentKind"`
		Lines       []lineOut `json:"lines"`
		Rooms       int       `json:"rooms"`
	}
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		var hold *time.Time
		err := tx.QueryRow(r.Context(), `select r.code, r.status, r.currency, r.hold_until, case when r.status = 'pending' and r.payment_kind = 'card' then case when r.card_failed_at is null then 'pending' else 'failed' end else '' end, coalesce((select sum(l.quantity * l.unit_price) from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = r.id and r.status in ('confirmed', 'pending')), r.total), case when r.payment_kind = 'bank_transfer' then coalesce((select bank_details from payment_type t where t.property_id = r.property_id and t.kind = 'bank_transfer'), '') else '' end,
			coalesce(nullif(p.display_name, ''), p.name), p.address,
			coalesce((select string_agg(distinct t.name, ', ') from reservation_room rr join room_type t on t.id = rr.room_type_id where rr.reservation_id = r.id), ''),
			coalesce((select to_char(min(lower(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id), ''),
			coalesce((select to_char(max(upper(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id), ''),
			r.guest_requests, r.arrival_time, coalesce(r.payment_kind, '')
			from reservation r join property p on p.id = r.property_id where r.code = $1 and p.slug = $2`, r.PathValue("code"), r.PathValue("slug")).Scan(&out.Code, &out.Status, &out.Currency, &hold, &out.Card, &out.Total, &out.BankDetails, &out.Hotel, &out.Address, &out.Room, &out.From, &out.To, &out.Requests, &out.ArrivalTime, &out.PaymentKind)
		if hold != nil {
			out.HoldUntil = *hold
		}
		if err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `select count(*) from reservation_room rr join reservation r on r.id = rr.reservation_id where r.code = $1 and rr.active`, out.Code).Scan(&out.Rooms); err != nil {
			return err
		}
		if out.Status == "pending" {
			pct, err := depositPercent(r.Context(), tx, "r.code = $1 and p.slug = $2", r.PathValue("code"), r.PathValue("slug"))
			if err != nil {
				return err
			}
			out.DepositNow = folio.DepositShare(out.Total, pct)
		}
		// The charges the total is made of, so the confirmation can list rooms and extras.
		rows, err := tx.Query(r.Context(), `select l.description, l.quantity * l.unit_price from folio_line l join folio f on f.id = l.folio_id join reservation r on r.id = f.reservation_id where r.code = $1 order by l.created_at, l.id`, out.Code)
		if err != nil {
			return err
		}
		defer rows.Close()
		out.Lines = []lineOut{}
		for rows.Next() {
			var l lineOut
			if err := rows.Scan(&l.Description, &l.Amount); err != nil {
				return err
			}
			out.Lines = append(out.Lines, l)
		}
		return rows.Err()
	})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no booking with that code.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// calendarFile is the stay as a one-event calendar file, for the guest to add to their own calendar. The code is the only key, as on the status page.
func (h *handler) calendarFile(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "status", 60, time.Minute) || !h.proven(w, r, org, prop) {
		return
	}
	var code, hotel, address, room, zone, in, out string
	var from, to time.Time
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select r.code, coalesce(nullif(p.display_name, ''), p.name), p.address,
			coalesce((select string_agg(distinct t.name, ', ') from reservation_room rr join room_type t on t.id = rr.room_type_id where rr.reservation_id = r.id), ''),
			p.time_zone, coalesce(nullif(p.check_in_time, ''), '14:00'), coalesce(nullif(p.check_out_time, ''), to_char(p.checkout_cutoff, 'HH24:MI')),
			(select min(lower(stay)) from reservation_room where reservation_id = r.id),
			(select max(upper(stay)) from reservation_room where reservation_id = r.id)
			from reservation r join property p on p.id = r.property_id where r.code = $1 and p.slug = $2 and r.status <> 'cancelled'`,
			r.PathValue("code"), r.PathValue("slug")).Scan(&code, &hotel, &address, &room, &zone, &in, &out, &from, &to)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no booking with that code.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	esc := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\n", `\n`)
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	// the check-in and check-out times are clock times at the hotel, so the file holds the matching UTC moment
	at := func(day time.Time, clock string) string {
		t, err := time.ParseInLocation("2006-01-02 15:04", day.Format(time.DateOnly)+" "+clock, loc)
		if err != nil {
			t = day
		}
		return t.UTC().Format("20060102T150405Z")
	}
	summary := hotel
	if room != "" {
		summary += ": " + room
	}
	lines := []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Hotel PMS//Booking//EN", "BEGIN:VEVENT",
		"UID:" + code + "@hotelpms", "DTSTAMP:" + h.Clock().UTC().Format("20060102T150405Z"),
		"DTSTART:" + at(from, in), "DTEND:" + at(to, out),
		"SUMMARY:" + esc.Replace(summary), "LOCATION:" + esc.Replace(address), "DESCRIPTION:" + esc.Replace("Booking code "+code+". Check-in from "+in+", check-out by "+out+"."),
		"END:VEVENT", "END:VCALENDAR"}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="stay-`+code+`.ics"`)
	_, _ = w.Write([]byte(strings.Join(lines, "\r\n") + "\r\n"))
}

var errNotPending = errors.New("guestbooking: nothing is waiting for a transfer")

// confirmPayment lets staff mark a bank transfer as received: the payment is recorded and the room is kept.
func (h *handler) confirmPayment(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	now := h.Clock()
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		var status string
		var kind *string
		var code string
		if err := tx.QueryRow(ctx, `select status, payment_kind, code from reservation where id = $1 and property_id = $2 for update`, id, a.PropertyID).Scan(&status, &kind, &code); err != nil {
			return err
		}
		if status != "pending" || kind == nil || *kind != "bank_transfer" {
			return errNotPending
		}
		folioID, _, err := folio.Ensure(ctx, tx, a.OrgID, a.PropertyID, id, now)
		if err != nil {
			return err
		}
		due, _, err := folio.Balance(ctx, tx, a.OrgID, a.PropertyID, id, now)
		if err != nil {
			return err
		}
		var deposit int64
		if due, deposit, err = firstTransfer(ctx, tx, folioID, id, due); err != nil {
			return err
		}
		if deposit == 0 { // a nightly booking: the guest sent only the share the hotel asked for
			pct, err := depositPercent(ctx, tx, "r.id = $1", id)
			if err != nil {
				return err
			}
			if pct > 0 {
				due = folio.DepositShare(due, pct)
			}
		}
		if deposit > 0 {
			if _, err := folio.TakeDeposit(ctx, tx, a.OrgID, a.PropertyID, id, a.UserID, "bank_transfer", deposit, "", now); err != nil {
				return err
			}
		}
		if due > 0 {
			if _, err := tx.Exec(ctx, `insert into payment (id, organization_id, folio_id, method, amount, note, created_at) values ($1, $2, $3, 'bank_transfer', $4, '', $5)`, ids.New(), a.OrgID, folioID, due, now); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update reservation set status = 'confirmed', hold_until = null where id = $1`, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "payment.recorded", TargetType: "reservation", TargetID: id, TargetLabel: code, After: map[string]any{"method": "bank_transfer", "amount": due + deposit}})
	})
	switch {
	case errors.Is(err, errNotPending):
		httpx.Error(w, http.StatusConflict, "not_pending", "No bank transfer is waiting on this booking.")
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// ExpireHolds cancels pending bookings whose hold has run out and gives their rooms back. It returns how many it cancelled.
func ExpireHolds(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int, error) {
	rows, err := pool.Query(ctx, `select organization_id, property_id from all_properties()`)
	if err != nil {
		return 0, err
	}
	type scope struct{ org, prop uuid.UUID }
	var all []scope
	for rows.Next() {
		var s scope
		if err := rows.Scan(&s.org, &s.prop); err != nil {
			rows.Close()
			return 0, err
		}
		all = append(all, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	var failed []error
	for _, s := range all {
		var due []uuid.UUID
		err := db.WithOrg(ctx, pool, s.org, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `select id from reservation where property_id = $1 and status = 'pending' and hold_until <= $2 order by hold_until`, s.prop, now)
			if err != nil {
				return err
			}
			due, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			return err
		})
		if err != nil {
			failed = append(failed, err) // one property's trouble must not keep the others' rooms held
		}
		// One transaction per booking: a long one keeps the audit lock while it waits for the next booking's nights.
		for _, id := range due {
			released := false
			if err := db.WithOrg(ctx, pool, s.org, func(tx pgx.Tx) error {
				// Checked again under the row lock: the guest may have paid since the list was read.
				var one int
				err := tx.QueryRow(ctx, `select 1 from reservation where id = $1 and status = 'pending' and hold_until <= $2 for update`, id, now).Scan(&one)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				} else if err != nil {
					return err
				}
				released = true
				return booking.Cancel(ctx, tx, s.org, s.prop, id, now)
			}); err != nil {
				failed = append(failed, err)
			} else if released {
				n++
			}
		}
	}
	return n, errors.Join(failed...)
}

// RunSweeper releases expired holds every interval until ctx ends.
func RunSweeper(ctx context.Context, pool *pgxpool.Pool, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			heartbeat.Beat("guest bookings")
			_, _ = ExpireHolds(ctx, pool, time.Now())
			_, _ = ReleaseGroupHolds(ctx, pool, time.Now())
			if err := DropVisits(ctx, pool, time.Now()); err != nil {
				log.Printf("drop kiosk visits: %v", err)
			}
			if err := DropPhotos(ctx, pool, time.Now()); err != nil {
				log.Printf("drop ID photos: %v", err)
			}
		}
	}
}

// extrasOK limits what a guest can ask for: at most 10 extras, 1 to 10 of each.
func extrasOK(in bookIn) bool {
	if len(in.Extras) > 10 {
		return false
	}
	for _, x := range in.Extras {
		if x.Quantity < 1 || x.Quantity > 10 {
			return false
		}
	}
	return true
}

// photo serves one picture of the hotel. The type was checked when the picture was saved, and the headers keep
// the browser from guessing another one.
func (h *handler) photo(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	width, _ := strconv.Atoi(r.URL.Query().Get("w"))
	ctype, data, err := siteprofile.PhotoData(r.Context(), h.Pool, org, prop, id, width)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

// assess scores the fraud risk of a new booking and keeps the score. A booking is never turned away because of it.
// The caller asks a risky card for a 3-D Secure check, and a high score waits in the managers' queue.
func (h *handler) assess(ctx context.Context, tx pgx.Tx, org, prop, res uuid.UUID, in bookIn, r *http.Request, now time.Time) (risk.Result, error) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	ipHash, mailHash := risk.Hash(ip), risk.Hash(in.Guest.Email)
	fromAddr, forEmail, err := risk.Counts(ctx, tx, prop, ipHash, mailHash, now)
	if err != nil {
		return risk.Result{}, err
	}
	nights, days := 0, 1<<20
	for _, rm := range in.Rooms {
		from, e1 := time.Parse("2006-01-02", rm.From)
		to, e2 := time.Parse("2006-01-02", rm.To)
		if e1 != nil || e2 != nil {
			continue
		}
		nights = max(nights, int(to.Sub(from).Hours()/24))
		days = min(days, int(from.Sub(now.UTC().Truncate(24*time.Hour)).Hours()/24))
	}
	out := risk.Score(risk.Signals{Email: in.Guest.Email, Name: in.Guest.Name, Nights: nights, DaysToArrival: days, Card: in.PaymentKind == "card",
		FromAddressLastHour: fromAddr, ForEmailLastDay: forEmail})
	return out, risk.Record(ctx, tx, org, prop, res, ipHash, mailHash, out, now)
}

// ack answers a provider's payment report. Most providers want an empty reply, and some want a reply in their own words.
func (h *handler) ack(w http.ResponseWriter) {
	if r, ok := h.card.(payments.Responder); ok {
		r.WriteAck(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func clientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// slugs lists the booking pages that search engines may be told about: the hotels that have rooms to sell.
func (h *handler) slugs(w http.ResponseWriter, r *http.Request) {
	out := []string{}
	err := db.WithoutOrg(r.Context(), h.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select slug from public_property_slugs()`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				return err
			}
			out = append(out, s)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// childAges folds each room's child ages into the counts the price rule reads: a child of 12 or more is charged as an adult (ruling in docs/specs/wave2/guest-pages.md).
func childAges(in *bookIn) bool {
	for i := range in.Rooms {
		r := &in.Rooms[i]
		if r.ChildAges == nil {
			continue
		}
		if len(r.ChildAges) != r.Children {
			return false
		}
		for _, age := range r.ChildAges {
			if age < 0 || age > 17 {
				return false
			}
			if age >= 12 {
				r.Adults++
				r.Children--
			}
		}
		r.ChildAges = nil
	}
	return true
}

// depositPercent is the share of the bill a guest sends now: what the hotel set for bank transfer, for a nightly booking only.
func depositPercent(ctx context.Context, tx pgx.Tx, where string, args ...any) (pct int, err error) {
	err = tx.QueryRow(ctx, `select coalesce((select t.deposit_percent from payment_type t where t.property_id = r.property_id and t.kind = 'bank_transfer'), 0)
		from reservation r join property p on p.id = r.property_id
		where r.payment_kind = 'bank_transfer' and not exists (select 1 from long_stay l where l.reservation_id = r.id) and `+where, args...).Scan(&pct)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return pct, err
}
