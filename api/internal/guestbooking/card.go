package guestbooking

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/payments"
)

// retryCard opens a new payment page for a booking whose card payment failed, while its hold has not ended.
// The booking, its room and its price stay as they were, and the failed mark is cleared so the status reads pending again.
func (h *handler) retryCard(w http.ResponseWriter, r *http.Request) {
	org, prop, ok := h.resolve(w, r)
	if !ok || h.throttled(w, r, "retry", 5, 10*time.Minute) {
		return
	}
	if h.card == nil {
		httpx.Error(w, http.StatusConflict, "not_failed", "Card payment is not offered here.")
		return
	}
	code, slug := r.PathValue("code"), r.PathValue("slug")
	var out struct {
		URL string `json:"checkoutUrl"`
	}
	var notFailed, noProvider bool
	err := db.WithOrg(r.Context(), h.Pool, org, func(tx pgx.Tx) error {
		var id uuid.UUID
		var cur string
		var hold time.Time
		var failed bool
		now := h.Clock()
		if err := tx.QueryRow(r.Context(), `select id, currency, coalesce(hold_until, 'epoch'), card_failed_at is not null and status = 'pending' and payment_kind = 'card' from reservation where code = $1 and property_id = $2 for update`, code, prop).Scan(&id, &cur, &hold, &failed); err != nil {
			return err
		}
		if !failed || !hold.After(now) {
			notFailed = true
			return nil
		}
		due, _, err := folio.Balance(r.Context(), tx, org, prop, id, now)
		if err != nil {
			return err
		}
		c, err := h.card.CreateCheckout(r.Context(), payments.CheckoutRequest{
			Reference: org.String() + ":" + code, Amount: due, Currency: cur, Description: "Booking " + code,
			SuccessURL: h.BaseURL + "/book/" + slug + "?done=" + code, CancelURL: h.BaseURL + "/book/" + slug,
			Key: "retry-" + uuid.NewString(), ExpiresAt: hold, ThreeDS: true, ClientIP: clientIP(r),
		})
		if err != nil {
			noProvider = true
			return nil
		}
		out.URL = c.URL
		_, err = tx.Exec(r.Context(), `update reservation set card_failed_at = null where id = $1`, id)
		return err
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no booking with that code.")
	case err != nil:
		httpx.InternalError(w, err)
	case notFailed:
		httpx.Error(w, http.StatusConflict, "not_failed", "This booking is not waiting for a new payment. Check the status again.")
	case noProvider:
		httpx.Error(w, http.StatusBadGateway, "provider_unavailable", "The payment page could not be opened. Try again in a moment.")
	default:
		httpx.JSON(w, http.StatusOK, out)
	}
}
