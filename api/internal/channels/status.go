package channels

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// fixFor reads the failure text of the other side and names the screen where staff can mend it.
// shortcut: keyword match on English text, replace when adapters return coded errors.
func fixFor(msg string) string {
	m := strings.ToLower(msg)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(m, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("unauthor", "forbidden", "401", "403", "credential", "password", "token", "secret"):
		return "credentials"
	case has("minimum", "maximum", "below", "above", "too low", "too high"):
		return "price"
	case has("unknown room", "unknown rate", "not mapped", "room code", "rate code", "no such room", "no such rate"):
		return "mapping"
	}
	return "retry"
}

// status is the channel row: whether the last run went well, and if not, why and what to do about it.
func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := struct {
		Connected bool       `json:"connected"`
		Provider  string     `json:"provider"`
		State     string     `json:"state"` // never, ok, error or off
		At        *time.Time `json:"at"`
		Message   string     `json:"message"`
		Fix       string     `json:"fix"`
	}{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var enabled bool
		if err := tx.QueryRow(r.Context(), `select provider, enabled from channel_connection where property_id = $1`, a.PropertyID).Scan(&out.Provider, &enabled); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		out.Connected, out.State = true, "never"
		if !enabled {
			out.State = "off"
			return nil
		}
		// Every run writes a push line, but a pull with nothing to say writes none, so the run is what shares the newest push time.
		rows, err := tx.Query(r.Context(), `select status, message, created_at from sync_log
			where property_id = $1 and direction in ('push', 'pull')
			and created_at >= (select max(created_at) from sync_log where property_id = $1 and direction = 'push')
			order by direction desc`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var st, msg string
			var at time.Time
			if err := rows.Scan(&st, &msg, &at); err != nil {
				return err
			}
			if out.At == nil || at.After(*out.At) {
				out.At = &at
			}
			if out.State != "error" {
				out.State = "ok"
			}
			if st == "error" && out.Message == "" {
				out.State, out.Message, out.Fix = "error", msg, fixFor(msg)
			}
		}
		return rows.Err()
	})
	if err != nil {
		internal(w)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
