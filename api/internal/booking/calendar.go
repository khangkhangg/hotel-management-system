package booking

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/rooms"
)

// calendar returns what the calendar screen draws: the property's rooms, and every active stay that touches the range,
// with the room it holds (or none, for a booking that still needs a room number).
func (h *handler) calendar(w http.ResponseWriter, r *http.Request) {
	a, ok := property(w, r)
	if !ok {
		return
	}
	from, e1 := time.Parse(day, r.URL.Query().Get("from"))
	to, e2 := time.Parse(day, r.URL.Query().Get("to"))
	if e1 != nil || e2 != nil || !to.After(from) || to.Sub(from) > 62*24*time.Hour {
		bad(w, "bad_request", "Give a first date and a later last date within 62 days.")
		return
	}
	type roomRow struct {
		ID           uuid.UUID `json:"id"`
		Number       string    `json:"number"`
		Floor        int       `json:"floor"`
		Status       string    `json:"status"`
		RoomTypeID   uuid.UUID `json:"roomTypeId"`
		RoomTypeName string    `json:"roomTypeName"`
	}
	// block is an open maintenance ticket with dates: the room cannot be sold on those nights.
	type block struct {
		ID     uuid.UUID `json:"id"`
		RoomID uuid.UUID `json:"roomId"`
		From   string    `json:"from"`
		To     string    `json:"to"`
		Reason string    `json:"reason"`
	}

	// hold is a group booking that still keeps rooms back: rooms not yet linked to a stay.
	type hold struct {
		ID        uuid.UUID `json:"id"`
		Name      string    `json:"name"`
		From      string    `json:"from"`
		To        string    `json:"to"`
		Rooms     int       `json:"rooms"`
		Unlinked  int       `json:"unlinked"`
		ReleaseOn string    `json:"releaseOn"`
	}

	// stopSell is a run of nights when every rate plan of a room type is closed.
	type stopSell struct {
		RoomTypeID uuid.UUID `json:"roomTypeId"`
		From       string    `json:"from"`
		To         string    `json:"to"`
	}

	type stay struct {
		ID            uuid.UUID  `json:"id"`
		ReservationID uuid.UUID  `json:"reservationId"`
		Code          string     `json:"code"`
		Status        string     `json:"status"`
		GuestName     string     `json:"guestName"`
		RoomID        *uuid.UUID `json:"roomId"`
		RoomTypeID    uuid.UUID  `json:"roomTypeId"`
		RoomTypeName  string     `json:"roomTypeName"`
		From          string     `json:"from"`
		To            string     `json:"to"`
		Adults        int        `json:"adults"`
		Children      int        `json:"children"`
		Total         int64      `json:"total"`
		Currency      string     `json:"currency"`
		Source        string     `json:"source"`
		Balance       *int64     `json:"balance,omitempty"`
		FullBalance   *int64     `json:"fullBalance,omitempty"` // the whole stay, when a long stay owes only part of it today
		LeftEarlier   bool       `json:"leftEarlier,omitempty"` // checked out on a day before today, so not one of today's departures
		LeftToday     bool       `json:"leftToday,omitempty"`   // checked out today, so one of today's departures whatever end date was booked
		// NeedsRegistration is true for a foreign guest with a live stay and no stay registration yet.
		NeedsRegistration bool `json:"needsRegistration,omitempty"`
	}
	out := struct {
		Rooms     []roomRow  `json:"rooms"`
		Stays     []stay     `json:"stays"`
		Holds     []hold     `json:"holds"`
		StopSells []stopSell `json:"stopSells"`
		// The front desk may not read the check-out rules, and Today needs the time to list who is leaving.
		CheckoutCutoff string  `json:"checkoutCutoff"`
		Blocks         []block `json:"blocks"`
	}{Rooms: []roomRow{}, Stays: []stay{}, Blocks: []block{}, Holds: []hold{}, StopSells: []stopSell{}}
	var today time.Time
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `select to_char(checkout_cutoff, 'HH24:MI') from property where id = $1`, a.PropertyID).Scan(&out.CheckoutCutoff); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(),
			`select rm.id, rm.number, rm.floor, rm.status, t.id, t.name from room rm join room_type t on t.id = rm.room_type_id where rm.property_id = $1 order by t.name, rm.number`, a.PropertyID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var x roomRow
			if err := rows.Scan(&x.ID, &x.Number, &x.Floor, &x.Status, &x.RoomTypeID, &x.RoomTypeName); err != nil {
				rows.Close()
				return err
			}
			out.Rooms = append(out.Rooms, x)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		st, err := tx.Query(r.Context(),
			`select rr.id, r.id, r.code, r.status, g.name, rr.room_id, t.id, t.name, to_char(lower(rr.stay), 'YYYY-MM-DD'), to_char(upper(rr.stay), 'YYYY-MM-DD'),
			        rr.adults, rr.children, r.total, r.currency, r.source_channel,
			        g.country <> '' and lower(g.country) not in ('vn', 'vietnam', 'viet nam') and coalesce((select h.country from hotel_rules h where h.property_id = r.property_id), 'VN') = 'VN' and r.status in ('pending', 'confirmed', 'checked_in')
			          and not exists (select 1 from stay_registration sr where sr.reservation_id = r.id),
				coalesce((r.checked_out_at at time zone (select time_zone from property p where p.id = r.property_id))::date < (($4::timestamptz) at time zone (select time_zone from property p where p.id = r.property_id))::date, false),
				coalesce((r.checked_out_at at time zone (select time_zone from property p where p.id = r.property_id))::date = ($4::timestamptz at time zone (select time_zone from property p where p.id = r.property_id))::date, false)
			 from reservation_room rr join reservation r on r.id = rr.reservation_id join guest g on g.id = r.guest_id join room_type t on t.id = rr.room_type_id
			 where r.property_id = $1 and rr.active and rr.stay && daterange($2, $3, '[)') order by lower(rr.stay), r.code`, a.PropertyID, from, to, h.Clock())
		if err != nil {
			return err
		}
		defer st.Close()
		for st.Next() {
			var s stay
			if err := st.Scan(&s.ID, &s.ReservationID, &s.Code, &s.Status, &s.GuestName, &s.RoomID, &s.RoomTypeID, &s.RoomTypeName, &s.From, &s.To, &s.Adults, &s.Children, &s.Total, &s.Currency, &s.Source, &s.NeedsRegistration, &s.LeftEarlier, &s.LeftToday); err != nil {
				return err
			}
			out.Stays = append(out.Stays, s)
		}
		if err := st.Err(); err != nil {
			return err
		}
		bl, err := tx.Query(r.Context(), `select id, room_id, to_char(blocks_from, 'YYYY-MM-DD'), to_char(blocks_to, 'YYYY-MM-DD'), description
			from maintenance_ticket where property_id = $1 and status <> 'done' and blocks_from is not null and blocks_from < $3 and blocks_to > $2 order by blocks_from`, a.PropertyID, from, to)
		if err != nil {
			return err
		}
		defer bl.Close()
		for bl.Next() {
			var b block
			if err := bl.Scan(&b.ID, &b.RoomID, &b.From, &b.To, &b.Reason); err != nil {
				return err
			}
			out.Blocks = append(out.Blocks, b)
		}
		if err := bl.Err(); err != nil {
			return err
		}

		gToday, _, err := HotelToday(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock()) // a hold past its release date is as good as released
	if err != nil {
		return err
	}
	gb, err := tx.Query(r.Context(), `select g.id, g.name, to_char(g.arrival, 'YYYY-MM-DD'), to_char(g.departure, 'YYYY-MM-DD'), g.rooms, g.rooms - (select count(*) from group_booking_stay s where s.group_id = g.id)::int, coalesce(to_char(g.release_on, 'YYYY-MM-DD'), '')
			from group_booking g where g.property_id = $1 and g.status = 'open' and g.arrival < $3 and g.departure > $2 and coalesce(g.release_on, g.arrival) > $4 order by g.arrival, g.name`, a.PropertyID, from, to, gToday)
		if err != nil {
			return err
		}
		for gb.Next() {
			var x hold
			if err := gb.Scan(&x.ID, &x.Name, &x.From, &x.To, &x.Rooms, &x.Unlinked, &x.ReleaseOn); err != nil {
				gb.Close()
				return err
			}
			if x.Unlinked > 0 {
				out.Holds = append(out.Holds, x)
			}
		}
		gb.Close()
		if err := gb.Err(); err != nil {
			return err
		}
		// Gaps and islands: dates minus their row number stay equal inside one unbroken run.
		ss, err := tx.Query(r.Context(), `select room_type_id, to_char(min(d), 'YYYY-MM-DD'), to_char(max(d) + 1, 'YYYY-MM-DD') from (
				select room_type_id, d, d - (row_number() over (partition by room_type_id order by d))::int g from (
					select p.room_type_id, r.date d from rate r join rate_plan p on p.id = r.rate_plan_id
					where p.property_id = $1 and r.date >= $2 and r.date < $3 group by p.room_type_id, r.date having bool_and(r.closed)) c) x
			group by room_type_id, g order by 2, 1`, a.PropertyID, from, to)
		if err != nil {
			return err
		}
		for ss.Next() {
			var x stopSell
			if err := ss.Scan(&x.RoomTypeID, &x.From, &x.To); err != nil {
				ss.Close()
				return err
			}
			out.StopSells = append(out.StopSells, x)
		}
		ss.Close()
		if err := ss.Err(); err != nil {
			return err
		}

		today, _, err = HotelToday(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock())
		return err
	})
	// The desk settles today's arrivals and the guests in the house, so those carry what is still owed.
	// One transaction per bill, because two bills locked at once deadlock with the alert checks.
	for i, s := range out.Stays {
		if err != nil {
			break
		}
		if s.Status == "checked_in" || ((s.Status == "confirmed" || s.Status == "pending") && s.From == today.Format(day)) {
			err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
				b, due, _, err := folio.DueNow(r.Context(), tx, a.OrgID, a.PropertyID, s.ReservationID, h.Clock())
				out.Stays[i].Balance = &due
				if due != b {
					out.Stays[i].FullBalance = &b
				}
				return err
			})
		}
	}
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

// quote prices a stay and says whether every night still has a room, so the booking form can show it before saving.
func (h *handler) quote(w http.ResponseWriter, r *http.Request) {
	a, ok := property(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	roomType, e1 := uuid.Parse(q.Get("roomTypeId"))
	plan, e2 := uuid.Parse(q.Get("ratePlanId"))
	from, e3 := time.Parse(day, q.Get("from"))
	to, e4 := time.Parse(day, q.Get("to"))
	adults, children := atoi(q.Get("adults")), atoi(q.Get("children"))
	nights := int(to.Sub(from).Hours() / 24)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || nights < 1 || nights > MaxNights {
		bad(w, "bad_request", fmt.Sprintf("Give a room type, a rate plan and dates of 1 to %d nights.", MaxNights))
		return
	}
	out := map[string]any{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		var one int
		if err := tx.QueryRow(r.Context(), `select 1 from rate_plan where id = $1 and room_type_id = $2 and property_id = $3`, plan, roomType, a.PropertyID).Scan(&one); err != nil {
			return ErrNotFound
		}
		today, currency, err := HotelToday(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		if tooFar(to, today) {
			return ErrTooFar
		}
		list, total, err := rooms.Price(r.Context(), tx, plan, from, to, adults, children)
		if err != nil {
			return err
		}
		var free int
		if err := tx.QueryRow(r.Context(), `select count(*) from inventory where room_type_id = $1 and date >= $2 and date < $3 and sold + blocked < total`, roomType, from, to).Scan(&free); err != nil {
			return err
		}
		prices := make([]int64, len(list))
		for i, n := range list {
			prices[i] = n.Price
		}
		out = map[string]any{"nights": len(list), "total": total, "currency": currency, "prices": prices, "available": free == nights}
		return nil
	})
	if !fail(w, err) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' || n > 1000 {
			return -1
		}
		n = n*10 + int(c-'0')
	}
	return n
}
