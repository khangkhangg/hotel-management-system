package channels

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/invoices"
)

const (
	importMax     = 2 << 20 // bytes read from one calendar
	importTimeout = 20 * time.Second
	importDays    = 400 // nights ahead that are read
	ownUID        = "@hotelpms"
)

// Fetch reads one calendar address. The server uses SafeFetch, tests use a fake.
type Fetch func(ctx context.Context, address string) ([]byte, error)

// ImportFetch is what the "sync now" button uses.
var ImportFetch Fetch = SafeFetch

// checkImportURL allows only https addresses with no password, and never this system's own calendar link.
func checkImportURL(raw string) error {
	u, err := url.Parse(raw)
	switch {
	case err != nil || u.Scheme != "https" || u.Hostname() == "":
		return errors.New("Use the https address the booking site gives you.")
	case u.User != nil:
		return errors.New("The address must not contain a user name or password.")
	case strings.HasPrefix(u.Path, "/api/ical/"):
		return errors.New("That is a calendar link of this system. Paste the link from the booking site instead.")
	}
	return nil
}

// importClient only reaches public addresses (the address actually dialled is checked, so a name that points inside is refused too),
// and a redirect must stay on https, so it cannot lead to a private host either.
func importClient() *http.Client {
	c := invoices.PublicClient()
	c.Timeout = importTimeout
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("too many redirects")
		}
		return checkImportURL(req.URL.String())
	}
	return c
}

// SafeFetch reads a calendar with the size, time, address and redirect limits.
func SafeFetch(ctx context.Context, address string) ([]byte, error) {
	return fetchWith(ctx, importClient(), address)
}

func fetchWith(ctx context.Context, c *http.Client, address string) ([]byte, error) {
	if err := checkImportURL(address); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, importTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // the address holds the secret, so it stays out of the message
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the site answered %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, importMax+1))
	if err != nil {
		return nil, err
	}
	if len(b) > importMax {
		return nil, errors.New("the calendar is too large")
	}
	return b, nil
}

// parseICal returns the nights the events close, once each and in order. It keeps dates only: names, notes and phone numbers in the text are dropped. Cancelled events and events from our own calendar are skipped.
// Repeating events are expanded to the end of the import window that starts at now.
// shortcut: RRULE covers DAILY, WEEKLY, MONTHLY and YEARLY with INTERVAL, COUNT, UNTIL, BYDAY (weekly) and EXDATE; RDATE and moved single occurrences (RECURRENCE-ID) are not read, so they block more nights, not fewer. Replace when a site sends them.
func parseICal(data []byte, now time.Time) ([]time.Time, error) {
	var lines []string
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64<<10), importMax)
	for sc.Scan() {
		l := strings.TrimRight(sc.Text(), "\r")
		if strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") {
			if n := len(lines); n > 0 {
				lines[n-1] += l[1:]
			}
			continue
		}
		lines = append(lines, l)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 || !strings.EqualFold(strings.TrimSpace(lines[0]), "BEGIN:VCALENDAR") {
		return nil, errors.New("the address does not give a calendar")
	}
	horizon := now.AddDate(0, 0, importDays+1)
	seen := map[time.Time]bool{}
	var from, to time.Time
	var rule string
	var skip, in bool
	var ex map[time.Time]bool
	for _, l := range lines {
		name, val, _ := strings.Cut(l, ":")
		name, _, _ = strings.Cut(strings.ToUpper(name), ";")
		switch {
		case name == "BEGIN" && strings.EqualFold(val, "VEVENT"):
			in, skip, from, to, rule, ex = true, false, time.Time{}, time.Time{}, "", map[time.Time]bool{}
		case !in:
		case name == "DTSTART":
			from = icalDay(val)
		case name == "DTEND":
			to = icalDay(val)
		case name == "RRULE":
			rule = val
		case name == "EXDATE":
			for _, v := range strings.Split(val, ",") {
				ex[icalDay(v)] = true
			}
		case name == "STATUS" && strings.EqualFold(val, "CANCELLED"):
			skip = true
		case name == "UID" && strings.HasSuffix(strings.ToLower(val), ownUID):
			skip = true
		case name == "END" && strings.EqualFold(val, "VEVENT"):
			in = false
			if skip || from.IsZero() {
				continue
			}
			if !to.After(from) {
				to = from.AddDate(0, 0, 1)
			}
			span := to.Sub(from)
			starts := []time.Time{from}
			if rule != "" {
				starts = expandRule(from, rule, ex, horizon)
			}
			for _, s := range starts {
				for d := s; d.Before(s.Add(span)) && d.Before(s.AddDate(0, 0, 366)); d = d.AddDate(0, 0, 1) {
					seen[d] = true
				}
			}
		}
	}
	out := make([]time.Time, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out, nil
}

var weekdays = map[string]time.Weekday{"SU": 0, "MO": 1, "TU": 2, "WE": 3, "TH": 4, "FR": 5, "SA": 6}

// expandRule lists the start days of a repeating event, from its first day to the horizon.
func expandRule(from time.Time, rule string, ex map[time.Time]bool, horizon time.Time) []time.Time {
	p := map[string]string{}
	for _, kv := range strings.Split(rule, ";") {
		k, v, _ := strings.Cut(kv, "=")
		p[strings.ToUpper(k)] = strings.ToUpper(v)
	}
	step, _ := strconv.Atoi(p["INTERVAL"])
	if step < 1 {
		step = 1
	}
	count, _ := strconv.Atoi(p["COUNT"])
	until := icalDay(p["UNTIL"])
	var out []time.Time
	n := 0
	add := func(d time.Time) bool { // false when the rule has run out
		if d.Before(from) {
			return true
		}
		if d.After(horizon) || (!until.IsZero() && d.After(until)) {
			return false
		}
		if n++; count > 0 && n > count {
			return false
		}
		if !ex[d] {
			out = append(out, d)
		}
		return true
	}
	on := map[time.Weekday]bool{}
	for _, s := range strings.Split(p["BYDAY"], ",") {
		if len(s) >= 2 {
			if w, ok := weekdays[s[len(s)-2:]]; ok {
				on[w] = true
			}
		}
	}
	if len(on) == 0 {
		on[from.Weekday()] = true
	}
	for i := 0; i < 5000; i++ {
		switch p["FREQ"] {
		case "DAILY":
			if !add(from.AddDate(0, 0, i*step)) {
				return out
			}
		case "WEEKLY":
			monday := from.AddDate(0, 0, -int((from.Weekday()+6)%7)+7*step*i)
			for off := 0; off < 7; off++ {
				if d := monday.AddDate(0, 0, off); on[d.Weekday()] && !add(d) {
					return out
				}
			}
		case "MONTHLY":
			if !add(from.AddDate(0, i*step, 0)) {
				return out
			}
		case "YEARLY":
			if !add(from.AddDate(i*step, 0, 0)) {
				return out
			}
		default:
			return []time.Time{from}
		}
	}
	return out
}

// icalDay reads the date part of 20261210 or 20261210T140000Z; the zero time means it could not be read.
func icalDay(v string) time.Time {
	if len(v) < 8 {
		return time.Time{}
	}
	d, err := time.Parse("20060102", v[:8])
	if err != nil {
		return time.Time{}
	}
	return d
}

// importRef is one link as the sweeper sees it.
type importRef struct {
	id, org, prop, rt uuid.UUID
	url               string
}

// syncOne reads one link and makes its closed nights match. A failed read keeps the nights closed and records the reason.
func syncOne(ctx context.Context, pool *pgxpool.Pool, fetch Fetch, m importRef, now time.Time) error {
	var days []time.Time
	body, err := fetch(ctx, m.url)
	if err == nil {
		days, err = parseICal(body, now)
	}
	return db.WithOrg(ctx, pool, m.org, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `select 1 from ical_import where id = $1 for update`, m.id); e != nil {
			return e
		}
		if err != nil {
			_, e := tx.Exec(ctx, `update ical_import set last_sync_at = $2, last_error = $3 where id = $1`, m.id, now, err.Error())
			return e
		}
		today, _, e := booking.HotelToday(ctx, tx, m.org, m.prop, now)
		if e != nil {
			return e
		}
		want := map[time.Time]bool{}
		for _, d := range days {
			if !d.Before(today) && d.Before(today.AddDate(0, 0, importDays)) {
				want[d] = true
			}
		}
		rows, e := tx.Query(ctx, `select date, applied from ical_import_block where import_id = $1`, m.id)
		if e != nil {
			return e
		}
		have := map[time.Time]bool{}
		for rows.Next() {
			var d time.Time
			var applied bool
			if e = rows.Scan(&d, &applied); e != nil {
				rows.Close()
				return e
			}
			have[time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)] = applied
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return e
		}
		// close fits the night only if a unit is still free, so a sold night is never pushed over its total.
		closeNight := func(d time.Time) (bool, error) {
			tag, e := tx.Exec(ctx, `update inventory set blocked = blocked + 1 where room_type_id = $1 and date = $2 and sold + blocked + 1 <= total`, m.rt, d)
			return tag.RowsAffected() == 1, e
		}
		for d, applied := range have {
			if want[d] && applied {
				continue
			}
			if applied {
				if _, e = tx.Exec(ctx, `update inventory set blocked = blocked - 1 where room_type_id = $1 and date = $2 and blocked > 0`, m.rt, d); e != nil {
					return e
				}
			}
			if !want[d] {
				if _, e = tx.Exec(ctx, `delete from ical_import_block where import_id = $1 and date = $2`, m.id, d); e != nil {
					return e
				}
				continue
			}
			ok, e := closeNight(d) // it was sold when last read, so try again
			if e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `update ical_import_block set applied = $3 where import_id = $1 and date = $2`, m.id, d, ok); e != nil {
				return e
			}
		}
		for d := range want {
			if _, ok := have[d]; ok {
				continue
			}
			ok, e := closeNight(d)
			if e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `insert into ical_import_block (import_id, organization_id, room_type_id, date, applied) values ($1, $2, $3, $4, $5)`, m.id, m.org, m.rt, d, ok); e != nil {
				return e
			}
		}
		_, e = tx.Exec(ctx, `update ical_import set last_sync_at = $2, last_error = '',
			nights = (select count(*) from ical_import_block where import_id = $1 and applied),
			conflicts = (select count(*) from ical_import_block where import_id = $1 and not applied) where id = $1`, m.id, now)
		return e
	})
}

// SyncImports reads every calendar link of every hotel. It returns how many links it read.
func SyncImports(ctx context.Context, pool *pgxpool.Pool, fetch Fetch, now time.Time) (int, error) {
	rows, err := pool.Query(ctx, `select id, organization_id, property_id, room_type_id, url from ical_imports_all()`)
	if err != nil {
		return 0, err
	}
	var todo []importRef
	for rows.Next() {
		var m importRef
		if err := rows.Scan(&m.id, &m.org, &m.prop, &m.rt, &m.url); err != nil {
			rows.Close()
			return 0, err
		}
		todo = append(todo, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	done := 0
	for _, m := range todo {
		if syncOne(ctx, pool, fetch, m, now) == nil {
			done++
		}
	}
	return done, nil
}

// RunImportSweeper reads the calendar links on a timer until the context ends.
func RunImportSweeper(ctx context.Context, pool *pgxpool.Pool, fetch Fetch, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = SyncImports(ctx, pool, fetch, time.Now())
		}
	}
}

type importOut struct {
	ID         uuid.UUID  `json:"id"`
	RoomTypeID uuid.UUID  `json:"roomTypeId"`
	Name       string     `json:"name"`
	URL        string     `json:"url"`
	LastSyncAt *time.Time `json:"lastSyncAt"`
	LastError  string     `json:"lastError"`
	Nights     int        `json:"nights"`
	Conflicts  int        `json:"conflicts"`
	RoomNumber string     `json:"roomNumber"`
}

func (h *handler) importList(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []importOut{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select i.id, i.room_type_id, i.name, i.url, i.last_sync_at, i.last_error, i.nights, i.conflicts, coalesce(m.number, '') from ical_import i left join room m on m.id = i.room_id where i.property_id = $1 order by i.created_at, i.id`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var i importOut
			if err := rows.Scan(&i.ID, &i.RoomTypeID, &i.Name, &i.URL, &i.LastSyncAt, &i.LastError, &i.Nights, &i.Conflicts, &i.RoomNumber); err != nil {
				return err
			}
			out = append(out, i)
		}
		return rows.Err()
	})
	if err != nil {
		internal(w)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) importAdd(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		RoomTypeID uuid.UUID `json:"roomTypeId"`
		RoomID     uuid.UUID `json:"roomId"`
		Name, URL  string
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Name, in.URL = strings.TrimSpace(in.Name), strings.TrimSpace(in.URL)
	if in.Name == "" {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Give the calendar a name, for example Airbnb.")
		return
	}
	if err := checkImportURL(in.URL); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	id := ids.New()
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if in.RoomID != uuid.Nil { // a room link takes the room type of its room
			if err := tx.QueryRow(r.Context(), `select room_type_id from room where id = $1 and property_id = $2`, in.RoomID, a.PropertyID).Scan(&in.RoomTypeID); err != nil {
				return pgx.ErrNoRows
			}
		}
		tag, err := tx.Exec(r.Context(), `insert into ical_import (id, organization_id, property_id, room_type_id, name, url, created_at)
			select $1, t.organization_id, t.property_id, t.id, $4, $5, $6 from room_type t where t.id = $2 and t.property_id = $3`,
			id, in.RoomTypeID, a.PropertyID, in.Name, in.URL, h.Clock())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		if in.RoomID != uuid.Nil {
			if _, err := tx.Exec(r.Context(), `update ical_import set room_id = $2 where id = $1`, id, in.RoomID); err != nil {
				return err
			}
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "channel.ical_import_add", TargetType: "room_type", TargetID: in.RoomTypeID})
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "Choose one of this hotel's room types.")
	case err != nil:
		internal(w)
	default:
		httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

// importRefOf finds one link of the chosen hotel.
func (h *handler) importRefOf(w http.ResponseWriter, r *http.Request) (m importRef, ok bool) {
	a, ok := scope(w, r)
	if !ok {
		return m, false
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err == nil {
		err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `select id, organization_id, property_id, room_type_id, url from ical_import where id = $1 and property_id = $2`, id, a.PropertyID).
				Scan(&m.id, &m.org, &m.prop, &m.rt, &m.url)
		})
	}
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is no such calendar.")
		return m, false
	}
	return m, true
}

func (h *handler) importSync(w http.ResponseWriter, r *http.Request) {
	m, ok := h.importRefOf(w, r)
	if !ok {
		return
	}
	if err := syncOne(r.Context(), h.Pool, ImportFetch, m, h.Clock()); err != nil {
		internal(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// importDelete removes a link and opens its nights again.
func (h *handler) importDelete(w http.ResponseWriter, r *http.Request) {
	m, ok := h.importRefOf(w, r)
	if !ok {
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, m.org, func(tx pgx.Tx) error {
		if _, e := tx.Exec(r.Context(), `update inventory i set blocked = blocked - 1 from ical_import_block b
			where b.import_id = $1 and b.applied and i.room_type_id = b.room_type_id and i.date = b.date and i.blocked > 0`, m.id); e != nil {
			return e
		}
		if _, e := tx.Exec(r.Context(), `delete from ical_import where id = $1`, m.id); e != nil {
			return e
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "channel.ical_import_delete", TargetType: "room_type", TargetID: m.rt})
	})
	if err != nil {
		internal(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
