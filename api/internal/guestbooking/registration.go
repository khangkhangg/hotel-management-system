package guestbooking

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

const (
	maxPhoto  = 2 << 20
	maxPeople = 20 // the most people one guest link can add to a booking
)

var (
	errNoStay    = errors.New("guestbooking: no stay to register")
	errVerified  = errors.New("guestbooking: the desk already checked this registration")
	errDuplicate = errors.New("guestbooking: another person has this document number")
	errTooMany   = errors.New("guestbooking: too many people on this booking")
	photoTypes   = map[string]string{"image/png": "\x89PNG\r\n\x1a\n", "image/jpeg": "\xff\xd8\xff"}
)

// registration is the stay registration record of one guest: what the local police registration asks for.
// The room and the dates come from the stay, never from the request.
type registration struct {
	ID             string `json:"id,omitempty"` // the desk sends it to correct one person
	FullName       string `json:"fullName"`
	DateOfBirth    string `json:"dateOfBirth"`
	Sex            string `json:"sex"`
	Nationality    string `json:"nationality"`
	DocumentType   string `json:"documentType"`
	DocumentNumber string `json:"documentNumber"`
	DocumentExpiry string `json:"documentExpiry"`
	VisaType       string `json:"visaType"`
	VisaExpiry     string `json:"visaExpiry"`
	EntryDate      string `json:"entryDate"`
	PortOfEntry    string `json:"portOfEntry"`
	PurposeOfStay  string `json:"purposeOfStay"`
	ArrivalTime    string `json:"arrivalTime"`
	Requests       string `json:"requests"`
	SignedName     string `json:"signedName"`
	DocumentPhoto  string `json:"documentPhoto,omitempty"`
}

func (in registration) valid() bool {
	short := func(s string, n int) bool { return utf8.RuneCountInString(s) <= n }
	date := func(s string, required bool) bool {
		d, err := time.Parse(day, s)
		return (err == nil && d.Year() > 0) || (s == "" && !required) // PostgreSQL has no year 0
	}
	_, clock := time.Parse("15:04", in.ArrivalTime)
	return strings.TrimSpace(in.FullName) != "" && strings.TrimSpace(in.Nationality) != "" && strings.TrimSpace(in.DocumentNumber) != "" &&
		(in.Sex == "female" || in.Sex == "male" || in.Sex == "other") &&
		(in.DocumentType == "passport" || in.DocumentType == "id_card" || in.DocumentType == "other") &&
		date(in.DateOfBirth, true) && date(in.DocumentExpiry, false) && date(in.VisaExpiry, false) && date(in.EntryDate, false) &&
		(in.ArrivalTime == "" || clock == nil) &&
		short(in.FullName, 200) && short(in.Nationality, 100) && short(in.DocumentNumber, 100) && short(in.VisaType, 100) &&
		short(in.PortOfEntry, 200) && short(in.PurposeOfStay, 200) && short(in.Requests, 1000) && short(in.SignedName, 200)
}

// photo returns the image bytes of a data URL, or nothing when none was sent. It accepts only a small png or jpeg whose first bytes match.
func (in registration) photo() (data []byte, kind string, ok bool) {
	if in.DocumentPhoto == "" {
		return nil, "", true
	}
	head, body, found := strings.Cut(in.DocumentPhoto, ";base64,")
	kind = strings.TrimPrefix(head, "data:")
	magic, known := photoTypes[kind]
	if !found || !known {
		return nil, "", false
	}
	data, err := base64.StdEncoding.DecodeString(body)
	ok = err == nil && len(data) <= maxPhoto && bytes.HasPrefix(data, []byte(magic))
	if ok && kind == "image/jpeg" {
		data = stripJPEG(data) // an ID photo keeps no location data
		ok = data != nil
	}
	return data, kind, ok
}

func (h *handler) mountRegistration(mux *http.ServeMux) {
	desk := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.ReservationsEdit)(f))
	}
	mux.HandleFunc("/api/reservations/{id}/registration", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: desk(h.registrationOf), http.MethodPut: desk(h.deskRegisters), http.MethodDelete: desk(h.deskRemoves),
	}))
	mux.HandleFunc("/api/registration/form", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: desk(h.registrationForm)}))
	mux.HandleFunc("/api/registration/settings", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: desk(h.getPhotoDays),
		http.MethodPut: httpx.Wrap(access.Require(h.Deps, access.PaymentsConfigure)(http.HandlerFunc(h.putPhotoDays))), // owner only, like the other hotel choices
	}))
	mux.HandleFunc("/api/registrations/export", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: desk(h.exportRegistrations)}))
	mux.HandleFunc("/api/manage/{token}/registration", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: h.withToken(h.guestStatus), http.MethodPut: h.withToken(h.guestRegisters),
	}))
}

// readRegistration reads and checks the body. A photo makes the body larger than other forms, so it has its own limit.
func readRegistration(w http.ResponseWriter, r *http.Request) (in registration, photo []byte, kind string, ok bool) {
	dec := json.NewDecoder(io.LimitReader(r.Body, 3<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err == nil && in.valid() {
		if photo, kind, ok = in.photo(); ok {
			return
		}
	}
	httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the details. A photo must be a png or jpeg under 2 MB.")
	return in, nil, "", false
}

// save writes the record of one person of the stay. A record the desk has verified is not changed by the guest.
func save(ctx context.Context, tx pgx.Tx, org, prop, res uuid.UUID, in registration, photo []byte, kind, status string, by *uuid.UUID, now time.Time) error {
	if f, err := missingField(ctx, tx, prop, in); err != nil || f != "" {
		if err != nil {
			return err
		}
		return errMissing(f)
	}
	var room, from, to string
	err := tx.QueryRow(ctx, `select coalesce((select string_agg(distinct rm.number, ', ') from reservation_room x join room rm on rm.id = x.room_id where x.reservation_id = r.id and x.active), ''),
		coalesce((select to_char(min(lower(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id and active), ''),
		coalesce((select to_char(max(upper(stay)), 'YYYY-MM-DD') from reservation_room where reservation_id = r.id and active), '')
		from reservation r where r.id = $1 and r.property_id = $2 for update`, res, prop).Scan(&room, &from, &to)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && from == "") {
		return errNoStay
	}
	if err != nil {
		return err
	}
	number := strings.TrimSpace(in.DocumentNumber)
	if in.ID != "" {
		// The row takes the corrected number first, so the upsert below finds it.
		tag, err := tx.Exec(ctx, `update stay_registration set document_number = $1 where id::text = $2 and reservation_id = $3 and property_id = $4`, number, in.ID, res, prop)
		var pg *pgconn.PgError
		switch {
		case errors.As(err, &pg) && pg.Code == "23505":
			return errDuplicate
		case err != nil:
			return err
		case tag.RowsAffected() == 0:
			return errNoStay
		}
	}
	if status == "received" {
		var others int
		if err := tx.QueryRow(ctx, `select count(*) from stay_registration where reservation_id = $1 and upper(document_number) <> upper($2)`, res, number).Scan(&others); err != nil {
			return err
		}
		if others >= maxPeople {
			return errTooMany
		}
	}
	tag, err := tx.Exec(ctx, `insert into stay_registration (id, organization_id, property_id, reservation_id, full_name, date_of_birth, sex, nationality,
		document_type, document_number, document_expiry, visa_type, visa_expiry, entry_date, port_of_entry, purpose_of_stay, room, arrival_date, departure_date,
		arrival_time, requests, signed_name, document_photo, document_photo_type, status, created_by, created_at, updated_at)
		values ($1, $2, $3, $4, $5, $6::date, $7, $8, $9, $10, nullif($11, '')::date, $12, nullif($13, '')::date, nullif($14, '')::date, $15, $16, $17, $18::date, $19::date,
		$20, $21, $22, $23, $24, $25, $26, $27, $27)
		on conflict (property_id, reservation_id, upper(document_number)) do update set full_name = excluded.full_name, date_of_birth = excluded.date_of_birth, sex = excluded.sex,
		nationality = excluded.nationality, document_type = excluded.document_type, document_number = excluded.document_number, document_expiry = excluded.document_expiry,
		visa_type = excluded.visa_type, visa_expiry = excluded.visa_expiry, entry_date = excluded.entry_date, port_of_entry = excluded.port_of_entry,
		purpose_of_stay = excluded.purpose_of_stay, room = excluded.room, arrival_date = excluded.arrival_date, departure_date = excluded.departure_date,
		arrival_time = excluded.arrival_time, requests = excluded.requests, signed_name = excluded.signed_name,
		document_photo = coalesce(excluded.document_photo, stay_registration.document_photo),
		document_photo_type = case when excluded.document_photo is null then stay_registration.document_photo_type else excluded.document_photo_type end,
		status = excluded.status, updated_at = excluded.updated_at
		where stay_registration.status = 'received' or excluded.status = 'verified'`,
		ids.New(), org, prop, res, strings.TrimSpace(in.FullName), in.DateOfBirth, in.Sex, strings.TrimSpace(in.Nationality), in.DocumentType, number,
		in.DocumentExpiry, in.VisaType, in.VisaExpiry, in.EntryDate, in.PortOfEntry, in.PurposeOfStay, room, from, to,
		in.ArrivalTime, in.Requests, in.SignedName, photo, kind, status, by, now)
	if err == nil && tag.RowsAffected() == 0 {
		return errVerified
	}
	return err
}

func (h *handler) deskRegisters(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	id, err := uuid.Parse(r.PathValue("id"))
	if !ok || err != nil {
		if ok {
			httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		}
		return
	}
	in, photo, kind, ok := readRegistration(w, r)
	if !ok {
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := save(r.Context(), tx, a.OrgID, a.PropertyID, id, in, photo, kind, "verified", &a.UserID, h.Clock()); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "registration.saved", TargetType: "reservation", TargetID: id, TargetLabel: in.FullName})
	})
	if errors.Is(err, errNoStay) {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	} else if errors.Is(err, errDuplicate) {
		httpx.Error(w, http.StatusConflict, "duplicate", "Another person on this booking has this document number.")
	} else if errors.As(err, new(errMissing)) {
		httpx.Error(w, http.StatusBadRequest, "missing_field", "Fill in the fields marked required.")
	} else if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
	} else {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "verified"})
	}
}

func (h *handler) registrationOf(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	type person struct {
		registration
		Room          string  `json:"room"`
		ArrivalDate   string  `json:"arrivalDate"`
		DepartureDate string  `json:"departureDate"`
		Status        string  `json:"status"`
		CreatedBy     *string `json:"createdBy,omitempty"`
	}
	people := []person{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select id::text, full_name, to_char(date_of_birth, 'YYYY-MM-DD'), sex, nationality, document_type, document_number,
			coalesce(to_char(document_expiry, 'YYYY-MM-DD'), ''), visa_type, coalesce(to_char(visa_expiry, 'YYYY-MM-DD'), ''), coalesce(to_char(entry_date, 'YYYY-MM-DD'), ''),
			port_of_entry, purpose_of_stay, arrival_time, requests, signed_name, room, to_char(arrival_date, 'YYYY-MM-DD'), to_char(departure_date, 'YYYY-MM-DD'),
			status, created_by::text, document_photo, document_photo_type
			from stay_registration where reservation_id::text = $1 and property_id = $2 order by created_at, id`, r.PathValue("id"), a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p person
			var photo []byte
			var kind string
			if err := rows.Scan(&p.ID, &p.FullName, &p.DateOfBirth, &p.Sex, &p.Nationality, &p.DocumentType, &p.DocumentNumber, &p.DocumentExpiry, &p.VisaType, &p.VisaExpiry,
				&p.EntryDate, &p.PortOfEntry, &p.PurposeOfStay, &p.ArrivalTime, &p.Requests, &p.SignedName, &p.Room, &p.ArrivalDate, &p.DepartureDate,
				&p.Status, &p.CreatedBy, &photo, &kind); err != nil {
				return err
			}
			if photo != nil {
				p.DocumentPhoto = "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(photo)
			}
			people = append(people, p)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"people": people})
}

func (h *handler) deskRemoves(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(r.Context(), `delete from stay_registration where id::text = $1 and reservation_id = $2 and property_id = $3 returning full_name`,
			r.URL.Query().Get("person"), id, a.PropertyID).Scan(&name); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "registration.removed", TargetType: "reservation", TargetID: id, TargetLabel: name})
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// guestStatus gives the guest only a status and a count, so a forwarded link never shows a passport.
func (h *handler) guestStatus(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	var status string
	var people int
	if err := tx.QueryRow(r.Context(), `select case when count(*) = 0 then '' when bool_and(status = 'verified') then 'verified' else 'received' end, count(*)
		from stay_registration where reservation_id = $1`, a.res).Scan(&status, &people); err != nil {
		return err
	}
	form, err := hotelForm(r.Context(), tx, a.prop)
	if err != nil {
		return err
	}
	days, err := photoDays(r.Context(), tx, a.prop)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"status": status, "people": people, "photoDays": days, "form": form})
	return nil
}

func (h *handler) guestRegisters(w http.ResponseWriter, r *http.Request, tx pgx.Tx, a booked) error {
	in, photo, kind, ok := readRegistration(w, r)
	if !ok {
		return errRollbackPreview
	}
	if in.ID != "" {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "The request could not be read.")
		return errRollbackPreview
	}
	switch err := save(r.Context(), tx, a.org, a.prop, a.res, in, photo, kind, "received", nil, h.Clock()); {
	case errors.As(err, new(errMissing)):
		httpx.Error(w, http.StatusBadRequest, "missing_field", "Fill in the fields marked required.")
		return errRollbackPreview
	case errors.Is(err, errVerified):
		httpx.Error(w, http.StatusConflict, "already_verified", "The hotel has already checked this registration. Tell the front desk if something changed.")
		return errRollbackPreview
	case errors.Is(err, errTooMany):
		httpx.Error(w, http.StatusConflict, "too_many", "This booking has the most people the link can add. Tell the front desk.")
		return errRollbackPreview
	case err != nil:
		return err
	}
	if err := audit.RecordSystem(r.Context(), tx, a.org, "guest-site", audit.Entry{Action: "registration.received", TargetType: "reservation", TargetID: a.res, TargetLabel: a.code}); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "received"})
	return nil
}

var registrationColumns = []string{"full name", "date of birth", "sex", "nationality", "document type", "document number", "document expiry", "visa type", "visa expiry",
	"entry date", "port of entry", "purpose of stay", "room", "arrival date", "departure date"}

// safe stops a spreadsheet from running a guest's text as a formula: a cell that starts with one of these characters gets a leading quote.
func safe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// exportRegistrations lists the stays that arrive in the period as the file for the local police registration.
func (h *handler) exportRegistrations(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	from, e1 := time.Parse(day, r.URL.Query().Get("from"))
	to, e2 := time.Parse(day, r.URL.Query().Get("to"))
	if e1 != nil || e2 != nil || to.Before(from) || to.Sub(from) > 366*24*time.Hour {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a first and a last day, up to a year apart, as from and to.")
		return
	}
	var out [][]string
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select full_name, to_char(date_of_birth, 'YYYY-MM-DD'), sex, nationality, document_type, document_number,
			coalesce(to_char(document_expiry, 'YYYY-MM-DD'), ''), visa_type, coalesce(to_char(visa_expiry, 'YYYY-MM-DD'), ''), coalesce(to_char(entry_date, 'YYYY-MM-DD'), ''),
			port_of_entry, purpose_of_stay, room, to_char(arrival_date, 'YYYY-MM-DD'), to_char(departure_date, 'YYYY-MM-DD')
			from stay_registration where property_id = $1 and arrival_date between $2::date and $3::date order by arrival_date, full_name`, a.PropertyID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			cells := make([]string, len(registrationColumns))
			ptrs := make([]any, len(cells))
			for i := range cells {
				ptrs[i] = &cells[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return err
			}
			for i, c := range cells {
				cells[i] = safe(c)
			}
			out = append(out, cells)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something failed on our side. Try again.")
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="registrations-`+from.Format(day)+`-to-`+to.Format(day)+`.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write(registrationColumns)
	_ = cw.WriteAll(out)
}
