package guestbooking

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// checkInOK allows an empty time (not shown) or HH:MM on a 24 hour clock.
var checkInOK = regexp.MustCompile(`^(([01][0-9]|2[0-3]):[0-5][0-9])?$`)

func validDay(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// sellerName is the name of an active tour agency of the property, or "" for a missing, unknown or other kind of channel.
func sellerName(ctx context.Context, tx pgx.Tx, prop uuid.UUID, id string) string {
	cid, err := uuid.Parse(id)
	if err != nil {
		return ""
	}
	var name string
	_ = tx.QueryRow(ctx, `select name from sales_channel where id = $1 and property_id = $2 and kind = 'tour_agency' and active`, cid, prop).Scan(&name)
	return name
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

// contact is where the guests find the hotel and when they can come and go. Empty means not shown.
type contact struct {
	Address  string `json:"address"`
	MapLink  string `json:"mapLink"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Whatsapp string `json:"whatsapp"`
	CheckIn  string `json:"checkIn"`
	CheckOut string `json:"checkOut"`
	// DeskHours is free text such as "Open 24 hours"; Distances lists places such as the airport.
	DeskHours string     `json:"deskHours"`
	Distances []distance `json:"distances"`
}

// distance is how far a place is, in kilometres or in minutes of travel.
type distance struct {
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
	Unit   string  `json:"unit"`
}

func distancesOK(ds []distance) bool {
	if len(ds) > 6 {
		return false
	}
	for _, d := range ds {
		if l := len([]rune(strings.TrimSpace(d.Label))); l == 0 || l > 60 || d.Amount < 0 || d.Amount > 9999 || (d.Unit != "km" && d.Unit != "min") {
			return false
		}
	}
	return true
}

func loadContact(ctx context.Context, tx pgx.Tx, prop uuid.UUID, c *contact) error {
	err := tx.QueryRow(ctx, `select address, map_link, contact_phone, contact_email, contact_whatsapp, check_in_time, check_out_time, desk_hours, distances from property where id = $1`, prop).
		Scan(&c.Address, &c.MapLink, &c.Phone, &c.Email, &c.Whatsapp, &c.CheckIn, &c.CheckOut, &c.DeskHours, &c.Distances)
	if c.Distances == nil {
		c.Distances = []distance{}
	}
	return err
}

// whatsappOK allows an empty number or digits with the usual + ( ) - and spaces.
var whatsappOK = regexp.MustCompile(`^(\+?[0-9][0-9 ()-]{3,28})?$`)

// pointOK is a map point as latitude and longitude.
var pointOK = regexp.MustCompile(`^-?[0-9]{1,2}(\.[0-9]+)?, ?-?[0-9]{1,3}(\.[0-9]+)?$`)

// mapLinkOK allows an empty value, an https link or a latitude and longitude.
func mapLinkOK(s string) bool {
	return s == "" || len(s) <= 500 && (strings.HasPrefix(s, "https://") || pointOK.MatchString(s))
}

// getContact gives the owner's Setup screen the phone, email and check-in time the public page shows.
func (h *handler) getContact(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out contact
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return loadContact(r.Context(), tx, a.PropertyID, &out)
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
