package guestbooking

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	netmail "net/mail"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

var errBadContact = errors.New("bad contact")

// vatPeriod is a run of nights, both ends included, with its own VAT rate.
type vatPeriod struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Percent int    `json:"percent"`
}

func loadVatPeriods(ctx context.Context, tx pgx.Tx, prop any) ([]vatPeriod, error) {
	rows, err := tx.Query(ctx, `select to_char(from_date, 'YYYY-MM-DD'), to_char(to_date, 'YYYY-MM-DD'), percent from vat_period where property_id = $1 order by from_date`, prop)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []vatPeriod{}
	for rows.Next() {
		var p vatPeriod
		if err := rows.Scan(&p.From, &p.To, &p.Percent); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// putVat replaces the hotel's VAT periods. Dates are YYYY-MM-DD, so comparing them as text compares them as days.
func (h *handler) putVat(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Periods []vatPeriod `json:"periods"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	slices.SortFunc(in.Periods, func(x, y vatPeriod) int { return strings.Compare(x.From, y.From) })
	for i, p := range in.Periods {
		if len(p.From) != 10 || len(p.To) != 10 || p.From > p.To || p.Percent < 0 || p.Percent > 100 || len(in.Periods) > 20 || (i > 0 && in.Periods[i-1].To >= p.From) {
			httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the dates and rates and try again.")
			return
		}
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		if _, err := tx.Exec(ctx, `delete from vat_period where property_id = $1`, a.PropertyID); err != nil {
			return err
		}
		for _, p := range in.Periods {
			if _, err := tx.Exec(ctx, `insert into vat_period (id, organization_id, property_id, from_date, to_date, percent) values ($1, $2, $3, $4, $5, $6)`, ids.New(), a.OrgID, a.PropertyID, p.From, p.To, p.Percent); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "vat_periods.updated", TargetType: "property", TargetID: a.PropertyID})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// putContact sets the phone and email the guest pages show in the footer. Empty means not shown.
func (h *handler) putContact(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	// A field that is left out keeps its saved value, so a screen that edits only some of them cannot wipe the rest.
	var in struct {
		Address, MapLink, Phone, Email, Whatsapp, CheckIn, CheckOut, DeskHours *string
		Distances                                                              *[]distance
	}
	if !readJSON(w, r, &in) {
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var c contact
		if err := loadContact(r.Context(), tx, a.PropertyID, &c); err != nil {
			return err
		}
		for dst, src := range map[*string]*string{&c.Address: in.Address, &c.MapLink: in.MapLink, &c.Phone: in.Phone, &c.Email: in.Email, &c.Whatsapp: in.Whatsapp, &c.CheckIn: in.CheckIn, &c.CheckOut: in.CheckOut, &c.DeskHours: in.DeskHours} {
			if src != nil {
				*dst = strings.TrimSpace(*src)
			}
		}
		if in.Distances != nil {
			c.Distances = *in.Distances
		}
		if len([]rune(c.DeskHours)) > 60 || !distancesOK(c.Distances) {
			return errBadContact
		}
		dist, err := json.Marshal(c.Distances)
		if err != nil {
			return err
		}
		if m, err := netmail.ParseAddress(c.Email); (c.Email != "" && (err != nil || m.Address != c.Email)) || len(c.Email) > 200 || len(c.Phone) > 50 || len(c.Address) > 300 ||
			!whatsappOK.MatchString(c.Whatsapp) || !mapLinkOK(c.MapLink) || !checkInOK.MatchString(c.CheckIn) || !checkInOK.MatchString(c.CheckOut) {
			return errBadContact
		}
		if _, err := tx.Exec(r.Context(), `update property set address = $2, map_link = $3, contact_phone = $4, contact_email = $5, contact_whatsapp = $6, check_in_time = $7, check_out_time = $8, desk_hours = $9, distances = $10 where id = $1`,
			a.PropertyID, c.Address, c.MapLink, c.Phone, c.Email, c.Whatsapp, c.CheckIn, c.CheckOut, c.DeskHours, dist); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "public_contact.updated", TargetType: "property", TargetID: a.PropertyID})
	})
	if errors.Is(err, errBadContact) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the address, map link, phone, email, WhatsApp and times and try again.")
		return
	}
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
