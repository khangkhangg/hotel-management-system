package guestbooking

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// ProofLife is how long the cookie that opens the booking page works.
const ProofLife = 30 * 24 * time.Hour

func proofCookieName(code string) string { return "bk_" + code }

// setProof gives the guest's browser the key to this booking's page, so the code alone does not open it.
func (h *handler) setProof(w http.ResponseWriter, r *http.Request, org uuid.UUID, res uuid.UUID, code string) error {
	var secret string
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) (err error) {
		secret, err = mintToken(r.Context(), tx, org, res, h.Clock().Add(ProofLife))
		return err
	})
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: proofCookieName(code), Value: org.String() + "." + secret, Path: "/", MaxAge: int(ProofLife.Seconds()), HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"})
	return nil
}

// proven answers whether the request carries the key to this booking: the cookie from the booking, or the emailed manage link.
func (h *handler) proven(w http.ResponseWriter, r *http.Request, org, prop uuid.UUID) bool {
	code := r.PathValue("code")
	token := r.URL.Query().Get("token")
	if c, err := r.Cookie(proofCookieName(code)); err == nil {
		token = c.Value
	}
	if _, secret, ok := splitToken(token); ok {
		var a booked
		err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) (err error) {
			a, err = h.lookup(r.Context(), tx, org, secret)
			return err
		})
		if err == nil && a.prop == prop && a.code == code {
			return true
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			httpx.InternalError(w, err)
			return false
		}
	}
	httpx.Error(w, http.StatusForbidden, "proof_needed", "Enter the email you booked with to open this booking.")
	return false
}

// verify gives the proof again to a guest who has the code and the booking email, for a new browser or a cleared cookie.
func (h *handler) verify(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "verify", 10, 10*time.Minute) {
		return
	}
	var in struct{ Email string }
	if !readJSON(w, r, &in) {
		return
	}
	var res uuid.UUID
	code := strings.TrimSpace(r.PathValue("code"))
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select r.id from reservation r join guest g on g.id = r.guest_id where r.code = $1 and r.property_id = $2 and g.email = $3`, code, prop, booking.NormalizeEmail(in.Email)).Scan(&res)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "no_match", "That email does not match this booking.")
		return
	}
	if err == nil {
		err = h.setProof(w, r, org, res, code)
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
