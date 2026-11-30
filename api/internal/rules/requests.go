package rules

import (
	"errors"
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

type request struct {
	ID         uuid.UUID  `json:"id"`
	Note       string     `json:"note"`
	Status     string     `json:"status"`
	AskedBy    string     `json:"askedBy"`
	CreatedAt  time.Time  `json:"createdAt"`
	AnsweredAt *time.Time `json:"answeredAt"`
}

var errAnswered = errors.New("rules: request already answered")

// listRequests returns the newest asks for this property, so the manager sees what was asked and the owner what to answer.
func (h *handler) listRequests(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	out := []request{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select q.id, q.note, q.status, u.name, q.created_at, q.answered_at
			from rule_request q join app_user u on u.id = q.requested_by
			where q.property_id = $1 order by q.created_at desc limit 20`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var q request
			if err := rows.Scan(&q.ID, &q.Note, &q.Status, &q.AskedBy, &q.CreatedAt, &q.AnsweredAt); err != nil {
				return err
			}
			out = append(out, q)
		}
		return rows.Err()
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) ask(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in struct {
		Note string `json:"note"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if in.Note == "" || utf8.RuneCountInString(in.Note) > 500 {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Write what you want changed, in up to 500 characters.")
		return
	}
	id := ids.New()
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into rule_request (id, organization_id, property_id, requested_by, note) values ($1, $2, $3, $4, $5)`,
			id, a.OrgID, a.PropertyID, a.UserID, in.Note); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "rules.requested", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"requestId": id}})
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *handler) answer(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	var in struct {
		Status string `json:"status"`
	}
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Status != "done" && in.Status != "declined" {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Mark the ask done or declined.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update rule_request set status = $3, answered_at = now() where id = $1 and property_id = $2 and status = 'open'`, id, a.PropertyID, in.Status)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var one int
			if err := tx.QueryRow(r.Context(), `select 1 from rule_request where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&one); err != nil {
				return err
			}
			return errAnswered
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "rules.request_" + in.Status, TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"requestId": id}})
	})
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.Is(err, errAnswered):
		httpx.Error(w, http.StatusConflict, "already_answered", "This ask has already been answered.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
}
