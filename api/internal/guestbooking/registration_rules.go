package guestbooking

import (
	"context"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/rules"
)

// formRules is the registration form of one country: the fields it shows, the ones it needs and the documents it takes.
type formRules struct {
	Country   string   `json:"country"`
	Fields    []string `json:"fields"`
	Required  []string `json:"required"`
	Documents []string `json:"documents"`
}

var (
	allFields  = []string{"fullName", "dateOfBirth", "sex", "nationality", "documentType", "documentNumber", "documentExpiry", "visaType", "visaExpiry", "entryDate", "portOfEntry", "purposeOfStay", "arrivalTime", "requests", "signedName", "documentPhoto"}
	baseNeeded = []string{"fullName", "dateOfBirth", "sex", "nationality", "documentType", "documentNumber"}
	visaFields = map[string]bool{"visaType": true, "visaExpiry": true, "entryDate": true, "portOfEntry": true}
	anyDoc     = []string{"passport", "id_card", "other"}
)

// countryForms lists what each country's local registration asks beyond the base. A hotel whose country is not listed
// here, or not checked, gets the generic form. shortcut: the field lists are the desk's reading of each country's form, ask a local owner to confirm, then edit this table.
var countryForms = map[string]struct {
	hideVisa bool
	need     []string
	docs     []string
}{
	"VN": {need: []string{"entryDate", "portOfEntry"}, docs: anyDoc},
	"IN": {need: []string{"visaType", "visaExpiry", "entryDate", "portOfEntry", "purposeOfStay"}, docs: []string{"passport", "other"}},
	"BR": {hideVisa: true, need: []string{"purposeOfStay"}, docs: anyDoc},
	"MX": {hideVisa: true, docs: []string{"passport", "other"}},
	"SA": {need: []string{"visaType", "visaExpiry", "entryDate", "portOfEntry"}, docs: anyDoc},
}

// rulesFor builds the form of a country code; an unknown or empty code gives the generic form.
func rulesFor(country string) formRules {
	c, ok := countryForms[country]
	if !ok {
		return formRules{Fields: allFields, Required: baseNeeded, Documents: anyDoc}
	}
	out := formRules{Country: country, Required: append(append([]string{}, baseNeeded...), c.need...), Documents: c.docs}
	for _, f := range allFields {
		if !(c.hideVisa && visaFields[f]) {
			out.Fields = append(out.Fields, f)
		}
	}
	return out
}

func hotelForm(ctx context.Context, tx pgx.Tx, prop any) (formRules, error) {
	var country string
	err := tx.QueryRow(ctx, `select coalesce((select country from hotel_rules where property_id = $1), '')`, prop).Scan(&country)
	// An unchecked field list must never refuse a guest.
	if !rules.Checked(country) {
		country = ""
	}
	return rulesFor(country), err
}

// errMissing names the field a registration lacks under the hotel's country form.
type errMissing string

func (e errMissing) Error() string { return "guestbooking: registration needs " + string(e) }

func missingField(ctx context.Context, tx pgx.Tx, prop any, in registration) (string, error) {
	f, err := hotelForm(ctx, tx, prop)
	if err != nil {
		return "", err
	}
	values := map[string]string{"entryDate": in.EntryDate, "portOfEntry": in.PortOfEntry, "visaType": in.VisaType, "visaExpiry": in.VisaExpiry, "purposeOfStay": in.PurposeOfStay}
	for _, k := range f.Required {
		// shortcut: only Vietnam has this exception, add a per-country table when a second country needs one
		if f.Country == "VN" && in.DocumentType == "id_card" && (k == "entryDate" || k == "portOfEntry") {
			continue
		}
		if v, ok := values[k]; ok && strings.TrimSpace(v) == "" {
			return k, nil
		}
	}
	for _, d := range f.Documents {
		if d == in.DocumentType {
			return "", nil
		}
	}
	return "documentType", nil
}

// registrationForm answers the desk with the form of the hotel's country.
func (h *handler) registrationForm(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var f formRules
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) (e error) {
		f, e = hotelForm(r.Context(), tx, a.PropertyID)
		return
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
		return
	}
	httpx.JSON(w, http.StatusOK, f)
}
