package guestbooking

import (
	"net/http"
	"regexp"
	"time"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"

	"github.com/jackc/pgx/v5"
)

// checkInOK allows an empty time (not shown) or HH:MM on a 24 hour clock.
var checkInOK = regexp.MustCompile(`^(([01][0-9]|2[0-3]):[0-5][0-9])?$`)

func validDay(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// getVat gives the owner's Setup screen the periods the public page shows.
func (h *handler) getVat(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := struct {
		Periods []vatPeriod `json:"periods"`
	}{Periods: []vatPeriod{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		p, err := loadVatPeriods(r.Context(), tx, a.PropertyID)
		if p != nil {
			out.Periods = p
		}
		return err
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// getContact gives the owner's Setup screen the phone, email and check-in time the public page shows.
func (h *handler) getContact(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out struct {
		Phone   string `json:"phone"`
		Email   string `json:"email"`
		CheckIn string `json:"checkIn"`
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select contact_phone, contact_email, check_in_time from property where id = $1`, a.PropertyID).Scan(&out.Phone, &out.Email, &out.CheckIn)
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
