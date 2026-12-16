package booking

import (
	"unicode/utf8"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
)

// Leaving is what the desk says at a long stay's early check-out.
type Leaving struct {
	Preview bool   `json:"preview"` // only show what it would cost
	Confirm bool   `json:"confirm"` // the cost was seen
	Reason  string `json:"reason"`  // ends the rent on the day the guest leaves
}

// rentRuns is the refusal of a check-out whose cost has not been seen.
type rentRuns struct{ to time.Time }

func (e rentRuns) Error() string { return "booking: rent runs to " + e.to.Format(day) }

// longLeaving says whether this check-out leaves a long stay early, and the day its rent ends: the notice date when
// notice was given, else the end of a notice counted from today, never short of the minimum nights.
// A reason ends the rent on the day the guest leaves.
func longLeaving(ctx context.Context, tx pgx.Tx, id uuid.UUID, today time.Time, reason string) (early bool, arrival, departure, leave, rentTo time.Time, err error) {
	var noticeDays, minNights int
	var given bool
	if err = tx.QueryRow(ctx, `select l.notice_days, l.min_nights, l.ends_on is not null, lower(rr.stay), upper(rr.stay) from long_stay l
		join reservation_room rr on rr.reservation_id = l.reservation_id and rr.active where l.reservation_id = $1`, id).
		Scan(&noticeDays, &minNights, &given, &arrival, &departure); errors.Is(err, pgx.ErrNoRows) {
		err = nil
		return
	} else if err != nil {
		return
	}
	later := func(a, b time.Time) time.Time {
		if b.After(a) {
			return b
		}
		return a
	}
	leave = later(today, arrival.AddDate(0, 0, 1))
	early, rentTo = departure.After(leave), leave
	if !early || reason != "" {
		return
	}
	if given {
		rentTo = departure
		return
	}
	if noticeDays > 0 {
		rentTo = later(rentTo, today.AddDate(0, 0, noticeDays+1))
	}
	if rentTo = later(rentTo, arrival.AddDate(0, 0, minNights)); rentTo.After(departure) {
		rentTo = departure
	}
	return
}

// checkOut answers 204. A preview answers what the check-out would cost and changes nothing.
func (h *handler) checkOut(w http.ResponseWriter, r *http.Request) {
	a, ok := property(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var in Leaving
	if r.ContentLength != 0 && !httpx.Decode(w, r, &in) {
		return
	}
	if in.Reason = strings.TrimSpace(in.Reason); utf8.RuneCountInString(in.Reason) > 500 {
		fail(w, ErrBad)
		return
	}
	if in.Reason != "" && a.Role != access.Owner && a.Role != access.Manager {
		httpx.Error(w, http.StatusForbidden, "forbidden", "Only a manager or the owner can end the rent sooner.")
		return
	}
	var out struct {
		Early         bool   `json:"early"`
		RentTo        string `json:"rentTo"`
		Total         int64  `json:"total"`
		PreviousTotal int64  `json:"previousTotal"`
		Balance       int64  `json:"balance"`
		Currency      string `json:"currency"`
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx, now := r.Context(), h.Clock()
		total := func(into *int64) error {
			return tx.QueryRow(ctx, `select total from reservation where id = $1 and property_id = $2`, id, a.PropertyID).Scan(into)
		}
		if err := total(&out.PreviousTotal); errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		how := in
		how.Confirm = in.Confirm || in.Preview
		early, rentTo, err := CheckOut(ctx, tx, a.OrgID, a.PropertyID, id, how, now)
		if err != nil || !in.Preview {
			return err
		}
		out.Early = early
		if early {
			out.RentTo = rentTo.Format(day)
		}
		if err := total(&out.Total); err != nil {
			return err
		}
		if out.Balance, out.Currency, err = folio.Balance(ctx, tx, a.OrgID, a.PropertyID, id, now); err != nil {
			return err
		}
		// The reservation total is the rooms only. Meals and extras on the bill count in both totals, so they match the balance.
		var billed int64
		if err := tx.QueryRow(ctx, `select coalesce(sum(l.quantity * l.unit_price), 0) from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = $1`, id).Scan(&billed); err != nil {
			return err
		}
		if billed > out.Total {
			out.Total, out.PreviousTotal = billed, out.PreviousTotal+billed-out.Total
		}
		return errPreview
	})
	var runs rentRuns
	switch {
	case errors.As(err, &runs):
		httpx.Error(w, http.StatusConflict, "confirm_rent", "Rent runs to "+runs.to.Format(day)+". Open the stay, see the cost and confirm the check-out.")
	case errors.Is(err, errPreview):
		httpx.JSON(w, http.StatusOK, out)
	case !fail(w, err):
		w.WriteHeader(http.StatusNoContent)
	}
}

// endedEarly records why a long stay's rent stopped short of the notice period.
func endedEarly(ctx context.Context, tx pgx.Tx, orgID, id uuid.UUID, code, reason string) error {
	return record(ctx, tx, orgID, audit.Entry{Action: "long_stay.ended_early", TargetType: "reservation", TargetID: id, TargetLabel: code, Reason: reason})
}
