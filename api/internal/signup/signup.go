// Package signup lets a new hotel start itself: it makes the organization, its first property and an owner invite,
// and emails the invite. The link proves the address is the owner's, so nothing is returned to the browser.
package signup

import (
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/account"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	mailer "hotelpms/api/internal/mail"
	"hotelpms/api/internal/onboarding"
	"hotelpms/api/internal/staff"
	"hotelpms/api/internal/tenant"
)

var (
	currencyRE = regexp.MustCompile(`^[A-Z]{3}$`)
	slugRE     = regexp.MustCompile(`[^a-z0-9]+`)
	errEmail   = errors.New("signup: email failed")
)

func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	mux.HandleFunc("/api/sign-up", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: httpx.Wrap(http.HandlerFunc(h.signUp))}))
}

type handler struct{ httpx.Deps }

func (h *handler) signUp(w http.ResponseWriter, r *http.Request) {
	var in struct{ Hotel, Email, TimeZone, Currency string }
	if !httpx.Decode(w, r, &in) {
		return
	}
	hotel := strings.TrimSpace(in.Hotel)
	email := account.NormalizeEmail(in.Email)
	slug := strings.Trim(slugRE.ReplaceAllString(strings.ToLower(hotel), "-"), "-")
	if _, err := mail.ParseAddress(email); err != nil || strings.ContainsAny(email, " <>") {
		httpx.Error(w, http.StatusBadRequest, "bad_email", "Enter an email address.")
		return
	}
	if slug == "" {
		slug = "hotel" // a name in Thai, Chinese or Arabic has no letter a web address can hold
	}
	if hotel == "" || len(hotel) > 100 || !strings.ContainsFunc(hotel, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		httpx.Error(w, http.StatusBadRequest, "bad_hotel", "Enter the hotel name, with letters or digits.")
		return
	}
	if _, err := time.LoadLocation(in.TimeZone); err != nil || in.TimeZone == "" || in.TimeZone == "Local" {
		httpx.Error(w, http.StatusBadRequest, "bad_time_zone", "That is not a time zone name, such as Asia/Ho_Chi_Minh.")
		return
	}
	if !currencyRE.MatchString(in.Currency) {
		httpx.Error(w, http.StatusBadRequest, "bad_currency", "Use a three-letter currency code such as USD.")
		return
	}

	now := h.Clock()
	// The mail goes out before the commit, so a failed send leaves nothing behind and the same address can try again.
	var err error
	var pg *pgconn.PgError
	for try := 1; try <= 20; try++ { // another hotel may already hold the address: sunrise-hotel, then sunrise-hotel-2
		candidate := slug
		if try > 1 {
			candidate = fmt.Sprintf("%s-%d", slug, try)
		}
		err = db.WithoutOrg(r.Context(), h.Pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(r.Context(), `insert into setup_owner (email, created_at) values ($1, $2)`, email, now); err != nil {
				return err
			}
			org, err := tenant.CreateOrganization(r.Context(), tx, hotel)
			if err != nil {
				return err
			}
			propertyID, err := tenant.CreateProperty(r.Context(), tx, org, tenant.PropertyInput{Name: hotel, Slug: candidate, TimeZone: in.TimeZone, Currency: in.Currency, DefaultLocale: "en"})
			if err != nil {
				return err
			}
			if err := onboarding.Start(r.Context(), tx, org, propertyID, now); err != nil {
				return err
			}
			token, err := staff.NewOwnerInvite(r.Context(), tx, org, email, now)
			if err != nil {
				return err
			}
			text := fmt.Sprintf("Open this link to choose a password and start setting up %s. It works once, for 7 days.\n\n%s/invite/%s\n\nIf you did not ask for this, ignore this email.\n", hotel, strings.TrimRight(h.BaseURL, "/"), token)
			if err := h.Mail.Send(r.Context(), mailer.Message{To: email, Subject: "Finish setting up " + hotel, Text: text}); err != nil {
				return fmt.Errorf("%w: %v", errEmail, err)
			}
			return nil
		})
		if !errors.As(err, &pg) || pg.ConstraintName != "property_slug_key" {
			break
		}
	}
	switch {
	case err == nil, errors.As(err, &pg) && pg.Code == "23505": // the address already started a hotel: say the same thing
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, errEmail):
		httpx.Error(w, http.StatusServiceUnavailable, "signup_email_failed", "We could not send the email. Try again.")
	default:
		httpx.InternalError(w, err)
	}
}
