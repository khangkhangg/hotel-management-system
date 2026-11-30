// Package lostfound keeps what guests leave behind until it is returned or thrown away. Housekeeping logs and updates items,
// and the front desk looks them up when a guest calls.
package lostfound

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

type item struct {
	ID           uuid.UUID `json:"id"`
	Description  string    `json:"description"`
	Location     string    `json:"location"`
	FoundOn      string    `json:"foundOn"`
	Status       string    `json:"status"` // stored, returned or discarded
	OwnerName    string    `json:"ownerName"`
	OwnerContact string    `json:"ownerContact"`
	Note         string    `json:"note"`
	Valuable     bool      `json:"valuable"`
	KeepUntil    string    `json:"keepUntil"`           // empty means 30 days after it was found, 90 for a valuable
	PoliceRecord string    `json:"policeRecord"`        // the receipt number when the item goes to the police or commune
	IDChecked    bool      `json:"idChecked,omitempty"` // sent when a valuable is given back, never stored
	ReceivedBy   string    `json:"receivedBy"`          // the staff member who took it in
	FoundIn      string    `json:"foundIn"`
	LastGuest    string    `json:"lastGuest"` // who had the room; the desk and managers only
	HasPhoto     bool      `json:"hasPhoto"`
}

func (i item) valid() bool {
	_, err := time.Parse("2006-01-02", i.FoundOn)
	_, kerr := time.Parse("2006-01-02", i.KeepUntil)
	return strings.TrimSpace(i.Description) != "" && utf8.RuneCountInString(i.Description) <= 300 && err == nil &&
		(i.KeepUntil == "" || kerr == nil) && utf8.RuneCountInString(i.PoliceRecord) <= 100 && utf8.RuneCountInString(i.Location) <= 200 && utf8.RuneCountInString(i.FoundIn) <= 200 &&
		utf8.RuneCountInString(i.OwnerName) <= 200 && utf8.RuneCountInString(i.OwnerContact) <= 200 && utf8.RuneCountInString(i.Note) <= 1000 &&
		(i.Status == "" || i.Status == "stored" || i.Status == "returned" || i.Status == "discarded" || i.Status == "handed")
}

type handler struct{ httpx.Deps }

// Mount adds the routes. Housekeeping, managers and owners change items, and the front desk may look.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	view := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(d, access.HousekeepingView)(f))
	}
	edit := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(d, access.HousekeepingUpdate)(f))
	}
	mux.HandleFunc("/api/lost-items", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: view(h.list), http.MethodPost: edit(h.create)}))
	mux.HandleFunc("/api/lost-items/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: edit(h.put)}))
	mux.HandleFunc("/api/lost-items/{id}/photo", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: view(h.getPhoto), http.MethodPost: edit(h.putPhoto)}))
}

func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

func read(w http.ResponseWriter, r *http.Request) (item, bool) {
	var in item
	d := json.NewDecoder(io.LimitReader(r.Body, 16<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(&in); err != nil || !in.valid() {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Check the item and try again.")
		return in, false
	}
	in.Description = strings.TrimSpace(in.Description)
	if in.Status == "" {
		in.Status = "stored"
	}
	return in, true
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	status := r.URL.Query().Get("status")
	out := []item{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select id, description, location, to_char(found_on, 'YYYY-MM-DD'), status, owner_name, owner_contact, note, valuable, to_char(keep_until, 'YYYY-MM-DD'), police_record,
				coalesce((select name from app_user u where u.id = received_by), ''), found_in,
				exists (select 1 from lost_item_photo p where p.item_id = lost_item.id),
				coalesce((select g.name from reservation rs join reservation_room rr on rr.reservation_id = rs.id join room rm on rm.id = rr.room_id join guest g on g.id = rs.guest_id
					where rm.property_id = lost_item.property_id and rm.number = lost_item.found_in and rr.active and rs.status in ('checked_in', 'checked_out') and lower(rr.stay) <= lost_item.found_on
					order by upper(rr.stay) desc limit 1), '') from lost_item
			where property_id = $1 and ($2 = '' or status = $2) order by (status = 'stored') desc, found_on desc, created_at desc limit 500`, a.PropertyID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x item
			if err := rows.Scan(&x.ID, &x.Description, &x.Location, &x.FoundOn, &x.Status, &x.OwnerName, &x.OwnerContact, &x.Note, &x.Valuable, &x.KeepUntil, &x.PoliceRecord, &x.ReceivedBy, &x.FoundIn, &x.HasPhoto, &x.LastGuest); err != nil {
				return err
			}
			// Housekeeping logs what it finds; who the guest is stays with the desk and the managers.
			if a.Role == access.Housekeeping {
				x.OwnerName, x.OwnerContact, x.LastGuest = "", "", ""
			}
			out = append(out, x)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	in, ok := read(w, r)
	if !ok {
		return
	}
	if in.Valuable && strings.TrimSpace(in.Location) == "" {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Say which safe the valuable is in.")
		return
	}
	in.ID, in.Status = ids.New(), "stored"
	if in.KeepUntil == "" {
		days := 30
		if in.Valuable {
			days = 90
		}
		found, _ := time.Parse("2006-01-02", in.FoundOn)
		in.KeepUntil = found.AddDate(0, 0, days).Format("2006-01-02")
	}
	now := h.Clock()
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into lost_item (id, organization_id, property_id, description, location, found_on, note, valuable, keep_until, received_by, found_in, created_at, updated_at) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12)`,
			in.ID, a.OrgID, a.PropertyID, in.Description, in.Location, in.FoundOn, in.Note, in.Valuable, in.KeepUntil, a.UserID, in.FoundIn, now); err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `select coalesce(name, '') from app_user where id = $1`, a.UserID).Scan(&in.ReceivedBy); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "lost_item.logged", TargetType: "lost_item", TargetID: in.ID, TargetLabel: in.Description})
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, in)
}

var errProof = errors.New("lostfound: proof missing")

var errGone = errors.New("lostfound: the item left the shelf")

// gone is errGone plus who took the item off the shelf.
type gone struct {
	who, status string
	at          time.Time
}

func (*gone) Error() string { return errGone.Error() }

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	in, ok := read(w, r)
	if !ok {
		return
	}
	in.ID = id
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var status string
		var valuable bool
		if err := tx.QueryRow(r.Context(), `select status, valuable from lost_item where id = $1 and property_id = $2 for update`, id, a.PropertyID).Scan(&status, &valuable); err != nil {
			return err
		}
		if status != "stored" && in.Status == "stored" {
			who, at := audit.LastChange(r.Context(), tx, a.OrgID, "lost_item", id, "lost_item.")
			return &gone{who: who, status: status, at: at}
		}
		// A record number is the proof for the police, an ID check the proof for a valuable.
		if (in.Status == "handed" && strings.TrimSpace(in.PoliceRecord) == "") || (in.Status == "returned" && valuable && !in.IDChecked) {
			return errProof
		}
		if _, err := tx.Exec(r.Context(), `update lost_item set description = $3, location = $4, found_on = $5, status = $6, owner_name = $7, owner_contact = $8, note = $9, updated_at = $10, valuable = $11, police_record = $12, keep_until = coalesce(nullif($13, '')::date, keep_until), found_in = $14 where id = $1 and property_id = $2`,
			id, a.PropertyID, in.Description, in.Location, in.FoundOn, in.Status, in.OwnerName, in.OwnerContact, in.Note, h.Clock(), in.Valuable, in.PoliceRecord, in.KeepUntil, in.FoundIn); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "lost_item." + in.Status, TargetType: "lost_item", TargetID: id, TargetLabel: in.Description})
	})
	var g *gone
	switch {
	case errors.Is(err, errProof):
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Enter the police record number, or confirm the ID check for a valuable.")
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.As(err, &g):
		httpx.Conflict(w, "already_closed", "This item was already returned or thrown away.", map[string]any{"changedBy": g.who, "at": g.at, "current": g.status})
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, in)
	}
}
