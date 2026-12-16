// Package workitems gives the waiting work of a hotel one ranked list (spec: team-duty-triage-rooms).
// It reads the existing queues and moves nothing; only who has an item, when it is due and its priority are stored here.
package workitems

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"hotelpms/api/internal/access"
)

// targetMinutes is the first-answer target for a guest-facing item.
const targetMinutes = 15

// Member is one person on the day's roster. The duty and schedule areas fill it in.
type Member struct {
	ID        uuid.UUID   `json:"id"`
	Name      string      `json:"name"`
	Role      access.Role `json:"role"`
	Status    string      `json:"status"` // on_shift, starts, off, office
	At        *time.Time  `json:"at,omitempty"`
	OffAt     *time.Time  `json:"-"` // set by the plan: sick from this time on
	AtLimit   bool        `json:"-"` // set by the plan: already works the weekly limit
	Languages []string    `json:"languages,omitempty"`
}

// Roster says who is working today. The default is DutyRoster; with noRoster nobody is on duty.
type Roster interface {
	Today(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, now time.Time) ([]Member, error)
}

type noRoster struct{}

func (noRoster) Today(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time) ([]Member, error) {
	return nil, nil
}

var roster Roster = DutyRoster{}

// SetRoster swaps the roster (tests, demo); nil means nobody. The default is DutyRoster.
func SetRoster(r Roster) {
	if r == nil {
		r = noRoster{}
	}
	roster = r
}

type Person struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type Suggestion struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Reasons []string  `json:"reasons"` // codes the screen turns into words
}

type Item struct {
	Kind           string         `json:"kind"`
	ID             string         `json:"id"`
	Subject        string         `json:"subject"`
	Text           string         `json:"text,omitempty"`      // an alert's sentence, with the guest in it
	CheckKind      string         `json:"checkKind,omitempty"` // with Facts, what the screen writes the sentence from in the staff language
	Facts          map[string]any `json:"facts,omitempty"`
	Detail         string         `json:"detail,omitempty"`
	Role           access.Role    `json:"role"`
	Since          time.Time      `json:"since"`
	WaitingMinutes int            `json:"waitingMinutes"`
	Due            *time.Time     `json:"due,omitempty"`
	PastTarget     bool           `json:"pastTarget"`
	Money          *int64         `json:"money"`
	Note           string         `json:"note,omitempty"`  // what the person who gave the item wrote with it
	Draft          string         `json:"draft,omitempty"` // their half-written reply
	Priority       int            `json:"-"`
	Owner          *Person        `json:"owner"`
	Suggested      *Suggestion    `json:"suggested"`
	locale         string
}

// Rank is the ruled order: items past their target first, then the least time left to the due time,
// then money at stake, then the longest wait. A claimed item keeps its place and shows its owner,
// so two people cannot answer one guest.
func Rank(items []Item) {
	money := func(i Item) int64 {
		if i.Money == nil {
			return 0
		}
		return *i.Money
	}
	sort.SliceStable(items, func(a, b int) bool {
		x, y := items[a], items[b]
		switch {
		case x.PastTarget != y.PastTarget:
			return x.PastTarget
		case (x.Due == nil) != (y.Due == nil):
			return x.Due != nil
		case x.Due != nil && !x.Due.Equal(*y.Due):
			return x.Due.Before(*y.Due)
		case money(x) != money(y):
			return money(x) > money(y)
		}
		return x.WaitingMinutes > y.WaitingMinutes
	})
}

// Kinds is the one list of work item kinds. The store, the claim call and the screens all read it.
// Only some kinds have a reader below yet; the rest are valid for claiming once their area feeds them.
var Kinds = []string{"chat", "review_reply", "date_change", "refund", "risky_booking", "cancel_call", "alert", "guest_care", "arrival", "departure", "price_exception", "housekeeping_task"}

type state struct {
	owner    *uuid.UUID
	due      *time.Time
	priority int
	level    int
	snoozed  *time.Time
	closed   *time.Time
	note     string
	draft    string
}

type loaded struct {
	hidden []string // kind/id of items snoozed or closed, so a screen that lists them itself can hide them
	items  []Item
	rooms  map[uuid.UUID]int // room priority, 1 = first
	loc    *time.Location
	today  string
	level  map[string]int // escalation level per kind/id
}

// load reads every waiting item of the property, with its stored state, for someone allowed to see all of it.
func load(ctx context.Context, tx pgx.Tx, property uuid.UUID, now time.Time) (*loaded, error) {
	var zone string
	if err := tx.QueryRow(ctx, `select time_zone from property where id = $1`, property).Scan(&zone); err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	out := &loaded{loc: loc, today: now.In(loc).Format("2006-01-02"), rooms: map[uuid.UUID]int{}, level: map[string]int{}}

	prows, err := tx.Query(ctx, `select room_id from room_order where property_id = $1 and first`, property)
	if err != nil {
		return nil, err
	}
	for prows.Next() {
		var id uuid.UUID
		if err := prows.Scan(&id); err != nil {
			prows.Close()
			return nil, err
		}
		out.rooms[id] = 1
	}
	prows.Close()

	states := map[string]state{}
	rows, err := tx.Query(ctx, `select kind, subject_id, owner_id, due_at, priority, escalated, snoozed_until, closed_at, give_note, draft from work_item_state where property_id = $1`, property)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var k string
		var id uuid.UUID
		var s state
		if err := rows.Scan(&k, &id, &s.owner, &s.due, &s.priority, &s.level, &s.snoozed, &s.closed, &s.note, &s.draft); err != nil {
			rows.Close()
			return nil, err
		}
		if k == "room" {
			out.rooms[id] = s.priority
		}
		states[k+"/"+id.String()] = s
	}
	rows.Close()

	sources := []struct{ kind, sql string }{
		{"chat", `select m.reservation_id, g.name, g.locale, 0::bigint, m.created_at, 'front_desk', '' from (
			select distinct on (reservation_id) reservation_id, sender, created_at from guest_message where property_id = $1
			order by reservation_id, created_at desc) m
			join reservation r on r.id = m.reservation_id join guest g on g.id = r.guest_id where m.sender = 'guest'`},
		{"review_reply", `select id, name, '', 0::bigint, created_at, 'manager', '' from review where property_id = $1 and status = 'published' and reply = ''`},
		{"alert", `select id, check_kind, '', 0::bigint, opened_at, case when target_role in ('owner', 'manager') then 'manager' else target_role end, target_role
			from alert where property_id = $1 and status = 'open' and check_kind <> 'refund_waiting'`},
		{"date_change", `select d.id, g.name, '', 0::bigint, d.created_at, 'front_desk', '' from date_change_request d
			join reservation r on r.id = d.reservation_id join guest g on g.id = r.guest_id where d.property_id = $1 and d.status = 'pending'`},
		{"refund", `select f2.id, g.name, '', f2.amount, f2.created_at, 'manager', f2.reason from refund f2
			join payment p on p.id = f2.payment_id join folio f on f.id = p.folio_id join reservation r on r.id = f.reservation_id join guest g on g.id = r.guest_id
			where f.property_id = $1 and f2.status = 'pending'`},
		{"housekeeping_task", `select t.id, rm.number, '', 0::bigint, t.created_at, 'housekeeping', '' from housekeeping_task t
			join room rm on rm.id = t.room_id where t.property_id = $1 and t.status = 'todo' and t.assigned_to is null and t.kind <> 'meter_read' and t.date = $2::date and not exists (select 1 from maintenance_ticket mt where mt.room_id = rm.id and mt.status <> 'done' and mt.blocks_from <= $2::date and mt.blocks_to > $2::date)`},
		{"risky_booking", `select b.reservation_id, g.name, '', r.total, b.created_at, 'manager', '' from booking_risk b
			join reservation r on r.id = b.reservation_id join guest g on g.id = r.guest_id where b.property_id = $1 and b.status = 'review'`},
	}
	for _, src := range sources {
		rows, err := tx.Query(ctx, src.sql, append([]any{property}, extra(src.kind, out.today)...)...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id uuid.UUID
			var it Item
			var money int64
			var role, detail string
			if err := rows.Scan(&id, &it.Subject, &it.locale, &money, &it.Since, &role, &detail); err != nil {
				rows.Close()
				return nil, err
			}
			it.Kind, it.ID, it.Role, it.Detail = src.kind, id.String(), access.Role(role), detail
			if money > 0 {
				it.Money = &money
			}
			it.WaitingMinutes = int(now.Sub(it.Since) / time.Minute)
			if src.kind != "review_reply" && src.kind != "alert" {
				d := it.Since.Add(targetMinutes * time.Minute)
				it.Due = &d
			}
			if s, ok := states[it.Kind+"/"+it.ID]; ok {
				if s.snoozed != nil && s.snoozed.After(now) || s.closed != nil && !s.closed.Before(it.Since) {
					out.hidden = append(out.hidden, it.Kind+"/"+it.ID)
					continue // snoozed until its time, or closed until something newer arrives
				}
				it.Priority = s.priority
				it.Note, it.Draft = s.note, s.draft
				out.level[it.Kind+"/"+it.ID] = s.level
				if s.due != nil {
					it.Due = s.due
				}
				if s.owner != nil {
					it.Owner = &Person{ID: *s.owner}
				}
			}
			it.PastTarget = it.Owner == nil && it.Due != nil && now.After(*it.Due)
			out.items = append(out.items, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	if err := alertTexts(ctx, tx, out.items); err != nil {
		return nil, err
	}
	names, err := userNames(ctx, tx, out.items)
	if err != nil {
		return nil, err
	}
	for i := range out.items {
		if o := out.items[i].Owner; o != nil {
			o.Name = names[o.ID]
		}
	}
	Rank(out.items)
	return out, nil
}

func userNames(ctx context.Context, tx pgx.Tx, items []Item) (map[uuid.UUID]string, error) {
	var ids []uuid.UUID
	for _, i := range items {
		if i.Owner != nil {
			ids = append(ids, i.Owner.ID)
		}
	}
	names := map[uuid.UUID]string{}
	if len(ids) == 0 {
		return names, nil
	}
	rows, err := tx.Query(ctx, `select id, name from app_user where id = any($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var n string
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		names[id] = n
	}
	return names, rows.Err()
}

// covers lists, in order, the roles that can take an item meant for a role.
func covers(role access.Role) []access.Role {
	switch role {
	case access.Manager:
		return []access.Role{access.Manager, access.Owner}
	case access.Owner:
		return []access.Role{access.Owner}
	}
	return []access.Role{role, access.Manager}
}

// suggest picks who should take an item: on shift, the right role, the item's language, the lightest load.
func suggest(it Item, team []Member, load map[uuid.UUID]int) *Suggestion {
	var pool []Member
	covering := false
	for n, role := range covers(it.Role) {
		for _, m := range team {
			if m.Status == "on_shift" && m.Role == role {
				pool = append(pool, m)
			}
		}
		if len(pool) > 0 {
			covering = n > 0 && it.Role != access.Manager
			break
		}
	}
	if len(pool) == 0 {
		return nil
	}
	speaks := func(m Member) bool { return it.locale != "" && slices.Contains(m.Languages, it.locale) }
	sort.SliceStable(pool, func(a, b int) bool {
		x, y := pool[a], pool[b]
		if speaks(x) != speaks(y) {
			return speaks(x)
		}
		if load[x.ID] != load[y.ID] {
			return load[x.ID] < load[y.ID]
		}
		return x.Name < y.Name
	})
	best := pool[0]
	s := &Suggestion{ID: best.ID, Name: best.Name}
	switch {
	case covering:
		s.Reasons = append(s.Reasons, "can_cover")
	case best.Role == access.FrontDesk:
		s.Reasons = append(s.Reasons, "on_desk")
	case best.Role == access.Manager:
		s.Reasons = append(s.Reasons, "manager_on_shift")
	default:
		s.Reasons = append(s.Reasons, "on_shift")
	}
	if speaks(best) {
		s.Reasons = append(s.Reasons, "speaks:"+it.locale)
	}
	heaviest := 0
	for _, m := range pool {
		heaviest = max(heaviest, load[m.ID])
	}
	if len(pool) > 1 && load[best.ID] < heaviest {
		s.Reasons = append(s.Reasons, "lightest_load")
	}
	return s
}

func openLoad(items []Item) map[uuid.UUID]int {
	l := map[uuid.UUID]int{}
	for _, i := range items {
		if i.Owner != nil {
			l[i.Owner.ID]++
		}
	}
	return l
}

// extra gives the one source that needs more than the property its second argument.
func extra(kind, today string) []any {
	if kind == "housekeeping_task" {
		return []any{today}
	}
	return nil
}

// alertTexts puts the stored sentence on each alert row, so a row says who and what, not only the check.
func alertTexts(ctx context.Context, tx pgx.Tx, items []Item) error {
	var ids []uuid.UUID
	at := map[uuid.UUID][]int{}
	for i, it := range items {
		if it.Kind == "alert" {
			if id, err := uuid.Parse(it.ID); err == nil {
				ids, at[id] = append(ids, id), append(at[id], i)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `select id, coalesce(reason->>'text', ''), check_kind, coalesce(reason->'facts', '{}'::jsonb) from alert where id = any($1)`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var text, kind string
		var facts map[string]any
		if err := rows.Scan(&id, &text, &kind, &facts); err != nil {
			return err
		}
		for _, i := range at[id] {
			items[i].Text, items[i].CheckKind, items[i].Facts = text, kind, facts
		}
	}
	return rows.Err()
}
