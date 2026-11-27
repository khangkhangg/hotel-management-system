package yieldrules

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

// Booking is one room-night that was sold in the past, as the replay sees it.
type Booking struct {
	RoomTypeID uuid.UUID
	Date       string
	At         time.Time // when the guest booked
	Direct     bool      // the hotel's own page or desk, not a booking site
	Price      int64
}

// Stay is one stay that began on Date; the minimum stay replay looks at the short ones.
type Stay struct {
	RoomTypeID uuid.UUID
	Date       string
	Nights     int
	Price      int64 // one night
}

// Result is what a rule would have done over the replayed days. Net is in minor units.
type Result struct {
	Nights     int   `json:"nights"`     // nights the rule would have fired
	Moved      int   `json:"moved"`      // booking-site sales it would have blocked or repriced
	SoldDirect int   `json:"soldDirect"` // blocked sales that a later direct sale took the room for
	Empty      int   `json:"empty"`      // blocked sales whose room stayed empty
	Net        int64 `json:"net"`
}

// Replay runs the rule over past bookings in the order they were made. A blocked booking-site sale is
// matched with a later direct sale of the same night, which earns the price difference; an unmatched one
// is lost. A price rule is assumed to keep the guests who booked at the new price.
func Replay(r Rule, bookings []Booking, rooms map[uuid.UUID]int) Result {
	bs := append([]Booking(nil), bookings...)
	sort.SliceStable(bs, func(i, j int) bool {
		a, b := bs[i], bs[j]
		if a.RoomTypeID != b.RoomTypeID {
			return a.RoomTypeID.String() < b.RoomTypeID.String()
		}
		if a.Date != b.Date {
			return a.Date < b.Date
		}
		return a.At.Before(b.At)
	})
	var out Result
	for i := 0; i < len(bs); {
		j := i
		for j < len(bs) && bs[j].RoomTypeID == bs[i].RoomTypeID && bs[j].Date == bs[i].Date {
			j++
		}
		taken, fired := 0, false
		var pending []int64
		for _, b := range bs[i:j] {
			total := rooms[b.RoomTypeID]
			n := Night{Date: b.Date, RoomTypeID: b.RoomTypeID, Total: total, Taken: taken, Available: total - taken, Price: b.Price}
			after := Apply(n, []Rule{r})
			switch {
			case !b.Direct && n.Available > 0 && after.Available == 0:
				fired = true
				out.Moved++
				pending = append(pending, b.Price)
				continue
			case !b.Direct && after.Price != n.Price:
				fired = true
				out.Moved++
				out.Net += after.Price - n.Price
			case b.Direct && len(pending) > 0:
				out.SoldDirect++
				out.Net += b.Price - pending[0]
				pending = pending[1:]
			}
			taken++
		}
		for _, p := range pending {
			out.Empty++
			out.Net -= p
		}
		if fired {
			out.Nights++
		}
		i = j
	}
	return out
}

// ReplayMinStay counts the one-night stays a minimum stay rule would have covered. Net is what one more
// night each would earn if those guests booked the minimum anyway; the loss from guests who would not is unknown.
func ReplayMinStay(r Rule, stays []Stay) Result {
	var out Result
	for _, s := range stays {
		if s.Nights == 1 && r.covers(Night{Date: s.Date, RoomTypeID: s.RoomTypeID}) {
			out.Nights++
			out.Net += s.Price * int64(r.Value-1)
		}
	}
	return out
}

func replayAny(r Rule, bookings []Booking, rooms map[uuid.UUID]int, stays []Stay) Result {
	if r.Kind == "min_stay" {
		return ReplayMinStay(r, stays)
	}
	return Replay(r, bookings, rooms)
}

const replayDays = 90

// history reads the last 90 days of sold nights and short stays of the property.
func history(ctx context.Context, tx pgx.Tx, prop uuid.UUID, now time.Time) ([]Booking, map[uuid.UUID]int, []Stay, error) {
	from, to := now.AddDate(0, 0, -replayDays).Format("2006-01-02"), now.Format("2006-01-02")
	rows, err := tx.Query(ctx, `select rr.room_type_id, to_char(n.date, 'YYYY-MM-DD'), r.created_at, r.source_channel in ('direct', 'website'), n.price,
			upper(rr.stay) - lower(rr.stay), lower(rr.stay) = n.date
		from reservation_night n
		join reservation_room rr on rr.id = n.reservation_room_id
		join reservation r on r.id = rr.reservation_id
		where r.property_id = $1 and n.date >= $2::date and n.date < $3::date and rr.active and r.status in ('confirmed', 'checked_in', 'checked_out')`, prop, from, to)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rows.Close()
	var bs []Booking
	var stays []Stay
	for rows.Next() {
		var b Booking
		var length int
		var first bool
		if err := rows.Scan(&b.RoomTypeID, &b.Date, &b.At, &b.Direct, &b.Price, &length, &first); err != nil {
			return nil, nil, nil, err
		}
		bs = append(bs, b)
		if first {
			stays = append(stays, Stay{RoomTypeID: b.RoomTypeID, Date: b.Date, Nights: length, Price: b.Price})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, err
	}
	rooms := map[uuid.UUID]int{}
	rr, err := tx.Query(ctx, `select room_type_id, count(*) from room where property_id = $1 and status <> 'out_of_order' group by room_type_id`, prop)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rr.Close()
	for rr.Next() {
		var id uuid.UUID
		var n int
		if err := rr.Scan(&id, &n); err != nil {
			return nil, nil, nil, err
		}
		rooms[id] = n
	}
	return bs, rooms, stays, rr.Err()
}

// backtest answers what a rule would have done over the last 90 days, before it is saved.
func (h *handler) backtest(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	in, ok := readRule(w, r)
	if !ok {
		return
	}
	var out Result
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		bs, rooms, stays, err := history(r.Context(), tx, a.PropertyID, h.Clock())
		out = replayAny(in, bs, rooms, stays)
		return err
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

type boardRule struct {
	Rule
	Result Result `json:"result"`
}

// Suggestion is a rule change that the replay says would have earned more.
type Suggestion struct {
	Kind   string     `json:"kind"` // close_earlier or min_stay
	RuleID *uuid.UUID `json:"ruleId"`
	Rule   Rule       `json:"rule"`
	From   Result     `json:"from"` // the rule as it is now (empty for a new rule)
	To     Result     `json:"to"`
	Effect int64      `json:"effect"` // net gain over the 90 days
}

// board lists the rules with what each would have done over the last 90 days, and better settings.
func (h *handler) board(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := struct {
		Rules       []boardRule  `json:"rules"`
		Suggestions []Suggestion `json:"suggestions"`
	}{[]boardRule{}, []Suggestion{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rules, err := Load(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		bs, rooms, stays, err := history(r.Context(), tx, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		hasMin := false
		for _, ru := range rules {
			res := replayAny(ru, bs, rooms, stays)
			out.Rules = append(out.Rules, boardRule{ru, res})
			hasMin = hasMin || (ru.Kind == "min_stay" && ru.Active)
			if ru.Kind == "auto_close" && ru.Active && ru.Value > 1 {
				id, lower := ru.ID, ru
				lower.Value--
				if to := Replay(lower, bs, rooms); to.Net > res.Net {
					out.Suggestions = append(out.Suggestions, Suggestion{"close_earlier", &id, lower, res, to, to.Net - res.Net})
				}
			}
		}
		if !hasMin {
			m := Rule{Kind: "min_stay", Value: 2, Weekdays: 1<<4 | 1<<5, Active: true}
			if res := ReplayMinStay(m, stays); res.Nights >= 3 {
				out.Suggestions = append(out.Suggestions, Suggestion{Kind: "min_stay", Rule: m, To: res, Effect: res.Net})
			}
		}
		return nil
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
