package longstay

import (
	"context"
	"errors"
	"math"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/housekeeping"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// The meters an itemized room has. Prices are per unit of these.
var meterKinds = []struct{ kind, unit string }{{"electricity", "kWh"}, {"water", "m3"}}

func unitOf(kind string) string {
	for _, k := range meterKinds {
		if k.kind == kind {
			return k.unit
		}
	}
	return ""
}

// MeterCharge is the price of the units, in the smallest currency unit. Units have two decimals.
func MeterCharge(units float64, priceMilli int64) int64 {
	return int64(math.Round(math.Round(units*100) * float64(priceMilli) / 100_000))
}

// MeterLine is one meter on one bill. A line with Missing set has no amount.
type MeterLine struct {
	Kind, Unit         string
	Units              float64
	PriceMilli, Amount int64
	ReadingID          uuid.UUID // the reading that ends the line: one bill line per reading
	ReadOn             string
	Missing            string // "reading" or "price"
}

// itemizedRoom is the room whose meters a stay pays for. An all-in stay, or one with no room, has none.
func itemizedRoom(ctx context.Context, tx pgx.Tx, reservationID uuid.UUID) (property, room uuid.UUID, status string, err error) {
	err = tx.QueryRow(ctx, `select r.property_id, rr.room_id, r.status from long_stay l join reservation r on r.id = l.reservation_id
		join reservation_room rr on rr.reservation_id = r.id and rr.active and rr.room_id is not null
		where l.reservation_id = $1 and l.model = 'mini_apartment' order by lower(rr.stay) desc limit 1`, reservationID).Scan(&property, &room, &status)
	return
}

// MeterCharges prices what the stay's meters counted between the readings taken around from and to.
// from is the arrival date, or the last night of the month before. to is the last night billed.
// It posts nothing. A stay without meters returns no lines.
func MeterCharges(ctx context.Context, tx pgx.Tx, reservationID uuid.UUID, from, to time.Time) ([]MeterLine, error) {
	property, room, _, err := itemizedRoom(ctx, tx, reservationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	// shortcut: a reading counts from 2 days before to 14 days after its date, widen when staff can date a reading themselves.
	near := func(kind string, on time.Time) (meter, id uuid.UUID, day time.Time, err error) {
		err = tx.QueryRow(ctx, `select m.id, r.id, r.read_on from meter m join meter_reading r on r.meter_id = m.id
			where m.room_id = $1 and m.kind = $2 and r.read_on between $3::date - 2 and $3::date + 14 order by r.read_on limit 1`, room, kind, on).Scan(&meter, &id, &day)
		return
	}
	out := []MeterLine{}
	for _, k := range meterKinds {
		line := MeterLine{Kind: k.kind, Unit: k.unit, Missing: "reading"}
		_, _, first, err := near(k.kind, from)
		var meter, id uuid.UUID
		var last time.Time
		if err == nil {
			meter, id, last, err = near(k.kind, to)
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if err == nil && last.After(first) {
			line.ReadingID, line.ReadOn, line.Missing = id, last.Format("2006-01-02"), ""
			if err := tx.QueryRow(ctx, `select sum(case when replaced then old_final else value end - prev)::float8
				from (select read_on, value, replaced, old_final, lag(value) over (order by read_on) as prev
				      from meter_reading where meter_id = $1 and read_on between $2 and $3) x where read_on > $2`, meter, first, last).Scan(&line.Units); err != nil {
				return nil, err
			}
			err := tx.QueryRow(ctx, `select price_milli from tariff where property_id = $1 and meter_kind = $2 and effective_from <= $3
				order by effective_from desc limit 1`, property, k.kind, last).Scan(&line.PriceMilli)
			if errors.Is(err, pgx.ErrNoRows) {
				line.Missing = "price"
			} else if err != nil {
				return nil, err
			}
			line.Amount = MeterCharge(line.Units, line.PriceMilli)
		}
		out = append(out, line)
	}
	return out, nil
}

// ErrNoMeters means the stay is not an itemized long stay with a room, or it is over.
var ErrNoMeters = errors.New("longstay: no meters to read")

func hotelToday(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID, now time.Time) (today time.Time, err error) {
	err = tx.QueryRow(ctx, `select ($2::timestamptz at time zone time_zone)::date from property where id = $1`, propertyID, now).Scan(&today)
	return
}

// AskReading puts the stay's room on housekeeping's reading list for today. Asking again changes nothing.
func AskReading(ctx context.Context, tx pgx.Tx, orgID, reservationID uuid.UUID, now time.Time) error {
	property, room, status, err := itemizedRoom(ctx, tx, reservationID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !slices.Contains([]string{"pending", "confirmed", "checked_in"}, status)) {
		return ErrNoMeters
	} else if err != nil {
		return err
	}
	for _, k := range meterKinds {
		if _, err := tx.Exec(ctx, `insert into meter (id, organization_id, room_id, kind) values ($1, $2, $3, $4) on conflict (room_id, kind) do nothing`, ids.New(), orgID, room, k.kind); err != nil {
			return err
		}
	}
	today, err := hotelToday(ctx, tx, property, now)
	if err != nil {
		return err
	}
	var open bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from housekeeping_task where room_id = $1 and kind = 'meter_read' and status <> 'done')`, room).Scan(&open); err != nil || open {
		return err
	}
	return housekeeping.EnsureMeterReadTask(ctx, tx, orgID, property, room, today, now)
}

func (h *handler) mountMeters(mux *http.ServeMux) {
	on := func(p access.Permission, fn http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, p)(fn))
	}
	one := func(path, method string, p access.Permission, fn http.HandlerFunc) {
		mux.HandleFunc(path, httpx.Methods(map[string]http.HandlerFunc{method: on(p, fn)}))
	}
	mux.HandleFunc("/api/tariffs", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: on(access.UsersManage, h.getTariffs), http.MethodPut: on(access.UsersManage, h.putTariff)}))
	one("/api/meter-reads", http.MethodGet, access.HousekeepingView, h.listReads)
	one("/api/meters/{id}/readings", http.MethodPost, access.HousekeepingUpdate, h.record)
	one("/api/reservations/{id}/meters", http.MethodGet, access.ReservationsView, h.stayMeters)
	one("/api/reservations/{id}/meters/ask", http.MethodPost, access.ReservationsEdit, h.ask)
}

type tariff struct {
	Kind       string `json:"kind"`
	From       string `json:"from"`
	PriceMilli int64  `json:"priceMilli"`
}

func (h *handler) getTariffs(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var res struct {
		Currency string   `json:"currency"`
		Today    string   `json:"today"`
		Tariffs  []tariff `json:"tariffs"`
	}
	res.Tariffs = []tariff{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `select currency, ($2::timestamptz at time zone time_zone)::date::text from property where id = $1`, a.PropertyID, h.Clock()).Scan(&res.Currency, &res.Today); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select meter_kind, effective_from::text, price_milli from tariff where property_id = $1 order by meter_kind, effective_from desc`, a.PropertyID)
		if err != nil {
			return err
		}
		res.Tariffs, err = pgx.AppendRows(res.Tariffs, rows, pgx.RowToStructByPos[tariff])
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *handler) putTariff(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in tariff
	if !httpx.Decode(w, r, &in) {
		return
	}
	if _, err := time.Parse("2006-01-02", in.From); err != nil || unitOf(in.Kind) == "" || in.PriceMilli < 1 || in.PriceMilli > maxMoney {
		fail(w, bad("Choose the meter, a price above zero and the day it starts."))
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		// A new price changes a sent bill when it starts by that bill's reading and after the price it used.
		var billed bool
		if err := tx.QueryRow(r.Context(), `select exists (select 1 from folio_line l join meter_reading x on x.id = l.meter_reading_id join meter m on m.id = x.meter_id
			join room rm on rm.id = m.room_id left join billing_period p on p.id = l.billing_period_id
			where rm.property_id = $1 and m.kind = $2 and x.read_on >= $3::date and p.status is distinct from 'draft'
			and not exists (select 1 from tariff t where t.property_id = $1 and t.meter_kind = $2 and t.effective_from > $3::date and t.effective_from <= x.read_on))`,
			a.PropertyID, in.Kind, in.From).Scan(&billed); err != nil {
			return err
		}
		if billed {
			return refusal{http.StatusConflict, "billed", "A bill the guest has used the price for that day. Pick a later day."}
		}
		if _, err := tx.Exec(r.Context(), `insert into tariff (id, organization_id, property_id, meter_kind, effective_from, price_milli) values ($1, $2, $3, $4, $5, $6)`,
			ids.New(), a.OrgID, a.PropertyID, in.Kind, in.From, in.PriceMilli); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "tariff.added", TargetType: "property", TargetID: a.PropertyID, After: in})
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		err = refusal{http.StatusConflict, "price_exists", "A price already starts on that day. Pick another day."}
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type meterView struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Unit   string `json:"unit"`
	Last   string `json:"value"`
	LastOn string `json:"readOn"`
	Today  bool   `json:"today"`
}

// roomMeters lists both meters of a room with their latest reading. A meter nobody read has no value.
func roomMeters(ctx context.Context, tx pgx.Tx, room uuid.UUID, today time.Time) ([]meterView, error) {
	out := []meterView{}
	for _, k := range meterKinds {
		v := meterView{Kind: k.kind, Unit: k.unit}
		err := tx.QueryRow(ctx, `select m.id::text, coalesce(r.value::text, ''), coalesce(r.read_on::text, ''), coalesce(r.read_on = $3, false)
			from (select 1) one left join meter m on m.room_id = $1 and m.kind = $2
			left join lateral (select value, read_on from meter_reading where meter_id = m.id order by read_on desc limit 1) r on true
			where m.id is not null`, room, k.kind, today).Scan(&v.ID, &v.Last, &v.LastOn, &v.Today)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

type roomRead struct {
	RoomID     uuid.UUID   `json:"roomId"`
	RoomNumber string      `json:"roomNumber"`
	Meters     []meterView `json:"meters"`
}

// listReads is housekeeping's reading list: rooms and meters only, never a guest or a price.
func (h *handler) listReads(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	res := struct {
		CanRecord bool       `json:"canRecord"`
		Rooms     []roomRead `json:"rooms"`
	}{Rooms: []roomRead{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		today, err := hotelToday(ctx, tx, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		rules, err := Rules(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		res.CanRecord = access.Can(a.Role, access.HousekeepingUpdate) && slices.Contains(rules.ReadingRoles, a.Role)
		rows, err := tx.Query(ctx, `select rm.id, rm.number from housekeeping_task t join room rm on rm.id = t.room_id
			where t.property_id = $1 and t.kind = 'meter_read' and t.status <> 'done' and t.date <= $2 order by rm.floor, rm.number`, a.PropertyID, today)
		if err != nil {
			return err
		}
		var one roomRead
		if _, err := pgx.ForEachRow(rows, []any{&one.RoomID, &one.RoomNumber}, func() error {
			res.Rooms = append(res.Rooms, one)
			return nil
		}); err != nil {
			return err
		}
		for i := range res.Rooms {
			if res.Rooms[i].Meters, err = roomMeters(ctx, tx, res.Rooms[i].RoomID, today); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

var readingValue = regexp.MustCompile(`^\d{1,9}(\.\d{1,2})?$`)

func (h *handler) record(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in struct {
		Value    string `json:"value"`
		Replaced bool   `json:"replaced"`
		OldFinal string `json:"oldFinal"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !readingValue.MatchString(in.Value) || (in.OldFinal != "" && !readingValue.MatchString(in.OldFinal)) {
		fail(w, bad("Type the reading as a number with at most 2 decimals."))
		return
	}
	missing := refusal{http.StatusNotFound, "not_found", "There is no such meter."}
	meter, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, missing)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		ctx := r.Context()
		var room uuid.UUID
		var number string
		err := tx.QueryRow(ctx, `select rm.id, rm.number from meter m join room rm on rm.id = m.room_id where m.id = $1 and rm.property_id = $2 for update of m`, meter, a.PropertyID).Scan(&room, &number)
		if errors.Is(err, pgx.ErrNoRows) {
			return missing
		} else if err != nil {
			return err
		}
		rules, err := Rules(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		if !slices.Contains(rules.ReadingRoles, a.Role) {
			return refusal{http.StatusForbidden, "forbidden", "This hotel does not let your role record readings."}
		}
		if in.Replaced && a.Role != access.Owner && a.Role != access.Manager {
			return refusal{http.StatusForbidden, "forbidden", "Only a manager or the owner can say a meter was replaced."}
		}
		today, err := hotelToday(ctx, tx, a.PropertyID, h.Clock())
		if err != nil {
			return err
		}
		// Today's own reading is not compared, so a typo can be typed again.
		var previous string
		var lower, oldLower bool
		err = tx.QueryRow(ctx, `select value::text, $3::numeric < value, coalesce(nullif($4, '')::numeric < value, false)
			from meter_reading where meter_id = $1 and read_on < $2 order by read_on desc limit 1`, meter, today, in.Value, in.OldFinal).Scan(&previous, &lower, &oldLower)
		first := errors.Is(err, pgx.ErrNoRows)
		if err != nil && !first {
			return err
		}
		var oldFinal *string
		switch {
		case in.Replaced && !first:
			if oldLower {
				return bad("The old meter's final reading cannot be lower than " + previous + ".")
			}
			if in.OldFinal != "" {
				previous = in.OldFinal
			}
			oldFinal = &previous
		case lower:
			return refusal{http.StatusConflict, "lower_reading", "Lower than " + previous + ". Check the meter, or ask the manager if it was replaced."}
		}
		var billed bool
		if err := tx.QueryRow(ctx, `select exists (select 1 from meter_reading x join folio_line l on l.meter_reading_id = x.id
			left join billing_period p on p.id = l.billing_period_id where x.meter_id = $1 and x.read_on = $2 and p.status is distinct from 'draft')`, meter, today).Scan(&billed); err != nil {
			return err
		}
		if billed {
			return refusal{http.StatusConflict, "billed", "Today's reading is already on a bill the guest has. Record a new reading tomorrow."}
		}
		if _, err := tx.Exec(ctx, `insert into meter_reading (id, organization_id, meter_id, read_on, value, replaced, old_final, taken_by, taken_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9) on conflict (meter_id, read_on) do update
			set value = excluded.value, replaced = excluded.replaced, old_final = excluded.old_final, taken_by = excluded.taken_by, taken_at = excluded.taken_at`,
			ids.New(), a.OrgID, meter, today, in.Value, oldFinal != nil, oldFinal, a.UserID, h.Clock()); err != nil {
			return err
		}
		// The task is done when every meter of the room has been read since it was asked.
		if _, err := tx.Exec(ctx, `update housekeeping_task t set status = 'done', done_at = $2 where t.room_id = $1 and t.kind = 'meter_read' and t.status <> 'done'
			and not exists (select 1 from meter m where m.room_id = t.room_id and not exists (select 1 from meter_reading x where x.meter_id = m.id and x.read_on >= t.date))`, room, h.Clock()); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `select p.id from billing_period p join reservation_room rr on rr.reservation_id = p.reservation_id
			where rr.room_id = $1 and rr.active and p.status = 'draft'`, room)
		if err != nil {
			return err
		}
		drafts, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, id := range drafts {
			if _, err := PostMeterLines(ctx, tx, a.OrgID, id, h.Clock()); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "meter_reading.recorded", TargetType: "room", TargetID: room, TargetLabel: number, After: in})
	})
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// stayMeters is what the stay panel shows: the room's readings and whether housekeeping was asked.
func (h *handler) stayMeters(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	res := struct {
		Asked  bool        `json:"asked"`
		Meters []meterView `json:"meters"`
	}{Meters: []meterView{}}
	id, err := uuid.Parse(r.PathValue("id"))
	if err == nil {
		err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			ctx := r.Context()
			property, room, _, err := itemizedRoom(ctx, tx, id)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && property != a.PropertyID) {
				return nil
			} else if err != nil {
				return err
			}
			today, err := hotelToday(ctx, tx, property, h.Clock())
			if err != nil {
				return err
			}
			if res.Meters, err = roomMeters(ctx, tx, room, today); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `select exists (select 1 from housekeeping_task where room_id = $1 and kind = 'meter_read' and status <> 'done')`, room).Scan(&res.Asked)
		})
	}
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *handler) ask(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	none := refusal{http.StatusConflict, "no_meters", "Meters are read for an itemized long stay once it has a room."}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, none)
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		property, _, _, err := itemizedRoom(r.Context(), tx, id)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && property != a.PropertyID) {
			return none
		} else if err != nil {
			return err
		}
		if err := AskReading(r.Context(), tx, a.OrgID, id, h.Clock()); errors.Is(err, ErrNoMeters) {
			return none
		} else if err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "meter_reading.asked", TargetType: "reservation", TargetID: id})
	})
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
