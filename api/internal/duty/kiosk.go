package duty

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/password"
	"hotelpms/api/internal/session"
)

const (
	maxPinFails = 5
	pinLock     = 5 * time.Minute
)

var (
	pinForm   = regexp.MustCompile(`^[0-9]{4}$`)
	skillForm = regexp.MustCompile(`^[a-z0-9 _-]{1,30}$`)
	// languages a person can list; they feed the suggested owner of a guest chat.
	languages = []string{"ar", "bn", "de", "en", "es", "fr", "hi", "id", "ja", "ko", "pt", "ru", "th", "ur", "vi", "zh"}
)

// Staff is the phone, languages and skills of a person.
type Staff struct {
	Phone     string   `json:"phone"`
	Languages []string `json:"languages"`
	Skills    []string `json:"skills"`
}

func (s Staff) valid() bool {
	if len(s.Phone) > 30 || len(s.Languages) > 8 || len(s.Skills) > 10 {
		return false
	}
	for _, l := range s.Languages {
		if !slices.Contains(languages, l) {
			return false
		}
	}
	for _, k := range s.Skills {
		if !skillForm.MatchString(k) {
			return false
		}
	}
	return true
}

func loadStaff(ctx context.Context, tx pgx.Tx, org, user uuid.UUID) (Staff, error) {
	s := Staff{Languages: []string{}, Skills: []string{}}
	err := tx.QueryRow(ctx, `select phone, languages, skills from duty_staff where organization_id = $1 and user_id = $2`, org, user).Scan(&s.Phone, &s.Languages, &s.Skills)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return s, err
}

func (h *handler) staffGet(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var out Staff
	if h.run(w, r, a, func(tx pgx.Tx, _ time.Time) (err error) {
		out, err = loadStaff(r.Context(), tx, a.OrgID, a.UserID)
		return
	}) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

func (h *handler) staffPutMe(w http.ResponseWriter, r *http.Request) {
	if a, ok := scope(w, r); ok {
		h.staffPut(w, r, a, a.UserID)
	}
}

func (h *handler) staffPutOther(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	h.staffPut(w, r, a, id)
}

func (h *handler) staffPut(w http.ResponseWriter, r *http.Request, a access.Actor, user uuid.UUID) {
	var in Staff
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Languages == nil {
		in.Languages = []string{}
	}
	if in.Skills == nil {
		in.Skills = []string{}
	}
	if !in.valid() {
		bad(w, "Check the phone number, languages and skills.")
		return
	}
	if h.run(w, r, a, func(tx pgx.Tx, _ time.Time) error {
		if err := worksHere(r.Context(), tx, a.PropertyID, user); err != nil {
			return err
		}
		before, err := loadStaff(r.Context(), tx, a.OrgID, user)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into duty_staff (organization_id, user_id, phone, languages, skills) values ($1, $2, $3, $4, $5)
			on conflict (organization_id, user_id) do update set phone = $3, languages = $4, skills = $5`, a.OrgID, user, in.Phone, in.Languages, in.Skills); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "duty.staff.changed", TargetType: "user", TargetID: user, Before: before, After: in})
	}) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// worksHere refuses a person who has no role at this property.
func worksHere(ctx context.Context, tx pgx.Tx, property, user uuid.UUID) error {
	var n int
	if err := tx.QueryRow(ctx, `select count(*) from membership where user_id = $1 and property_id = $2`, user, property).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return refuse(http.StatusNotFound, "not_found", "That person does not work at this property.")
	}
	return nil
}

func (h *handler) pinSet(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	var in struct {
		PIN string `json:"pin"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !pinForm.MatchString(in.PIN) {
		bad(w, "A PIN is 4 digits.")
		return
	}
	hash, err := password.Hash(in.PIN)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	if h.run(w, r, a, func(tx pgx.Tx, _ time.Time) error {
		if err := worksHere(r.Context(), tx, a.PropertyID, id); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `insert into duty_staff (organization_id, user_id, pin_hash) values ($1, $2, $3)
			on conflict (organization_id, user_id) do update set pin_hash = $3, pin_failed = 0, pin_locked_until = null`, a.OrgID, id, hash); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "duty.pin.set", TargetType: "user", TargetID: id})
	}) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// checkPin answers 0 for a right PIN, else the status to send. Failures are counted and a person
// is locked for 5 minutes after 5 wrong tries, so the caller must commit the transaction on a non-zero answer.
func checkPin(ctx context.Context, tx pgx.Tx, org, user uuid.UUID, pin string, now time.Time) (int, error) {
	var hash string
	var failed int
	var locked *time.Time
	err := tx.QueryRow(ctx, `select pin_hash, pin_failed, pin_locked_until from duty_staff where organization_id = $1 and user_id = $2 for update`, org, user).Scan(&hash, &failed, &locked)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	if locked != nil && locked.After(now) {
		return http.StatusTooManyRequests, nil
	}
	if hash != "" && password.Verify(hash, pin) {
		_, err = tx.Exec(ctx, `update duty_staff set pin_failed = 0, pin_locked_until = null where organization_id = $1 and user_id = $2`, org, user)
		return 0, err
	}
	if hash == "" {
		return http.StatusForbidden, nil
	}
	var until *time.Time
	if failed++; failed >= maxPinFails {
		u := now.Add(pinLock)
		until, failed = &u, 0
	}
	_, err = tx.Exec(ctx, `update duty_staff set pin_failed = $3, pin_locked_until = $4 where organization_id = $1 and user_id = $2`, org, user, failed, until)
	return http.StatusForbidden, err
}

func pinAnswer(w http.ResponseWriter, status int) {
	if status == http.StatusTooManyRequests {
		httpx.Error(w, status, "pin_locked", "Too many tries. Wait 5 minutes and try again.")
		return
	}
	httpx.Error(w, status, "bad_pin", "That PIN is not right.")
}

// KioskPerson is one name on the shared desk tablet.
type KioskPerson struct {
	UserID     uuid.UUID  `json:"userId"`
	Name       string     `json:"name"`
	Role       string     `json:"role"`
	Clocked    bool       `json:"clocked"`
	ShiftID    *uuid.UUID `json:"shiftId"`
	Since      *time.Time `json:"since"`
	PlannedEnd *time.Time `json:"plannedEnd"`
	Overdue    bool       `json:"overdue"`
	OnBreak    bool       `json:"onBreak"`
	HasPin     bool       `json:"hasPin"`
}

func (h *handler) kiosk(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := struct {
		People []KioskPerson `json:"people"`
	}{[]KioskPerson{}}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		rows, err := tx.Query(r.Context(), `select u.id, u.name, m.role, s.id, s.started_at, s.planned_end, coalesce(s.break_started_at is not null, false),
			coalesce(d.pin_hash, '') <> ''
			from membership m
			join app_user u on u.id = m.user_id and u.status = 'active'
			left join duty_shift s on s.user_id = u.id and s.ended_at is null
			left join duty_staff d on d.user_id = u.id and d.organization_id = m.organization_id
			where m.property_id = $1 order by u.name`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p KioskPerson
			if err := rows.Scan(&p.UserID, &p.Name, &p.Role, &p.ShiftID, &p.Since, &p.PlannedEnd, &p.OnBreak, &p.HasPin); err != nil {
				return err
			}
			p.Clocked = p.ShiftID != nil
			p.Since, p.PlannedEnd = utcp(p.Since), utcp(p.PlannedEnd)
			p.Overdue = p.PlannedEnd != nil && p.PlannedEnd.Before(now)
			out.People = append(out.People, p)
		}
		return rows.Err()
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// kioskClock clocks a person in or out on the shared tablet. The PIN is what says who is there.
func (h *handler) kioskClock(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		UserID uuid.UUID `json:"userId"`
		PIN    string    `json:"pin"`
		Action string    `json:"action"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Action != "in" && in.Action != "out" {
		bad(w, "Choose clock in or clock out.")
		return
	}
	status := 0
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		if err := worksHere(r.Context(), tx, a.PropertyID, in.UserID); err != nil {
			return err
		}
		var err error
		if status, err = checkPin(r.Context(), tx, a.OrgID, in.UserID, in.PIN, now); err != nil || status != 0 {
			return err
		}
		if in.Action == "in" {
			return openShift(r.Context(), tx, a.OrgID, a.PropertyID, in.UserID, now, now.Add(defaultShift))
		}
		return closeShift(r.Context(), tx, a.OrgID, in.UserID, now, "")
	}) {
		return
	}
	switch {
	case status != 0:
		pinAnswer(w, status)
	case in.Action == "in":
		httpx.JSON(w, http.StatusCreated, map[string]bool{"ok": true})
	default:
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

// kioskFix lets a manager close a forgotten shift from the tablet, with the manager's own PIN.
func (h *handler) kioskFix(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		ManagerID uuid.UUID `json:"managerId"`
		PIN       string    `json:"pin"`
		ShiftID   uuid.UUID `json:"shiftId"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	status := 0
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		var role string
		err := tx.QueryRow(r.Context(), `select role from membership where user_id = $1 and (property_id = $2 or (property_id is null and organization_id = $3))
			order by property_id nulls last limit 1`, in.ManagerID, a.PropertyID, a.OrgID).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !access.Can(access.Role(role), access.DutyManage)) {
			status = http.StatusForbidden
			return nil
		}
		if err != nil {
			return err
		}
		if status, err = checkPin(r.Context(), tx, a.OrgID, in.ManagerID, in.PIN, now); err != nil || status != 0 {
			return err
		}
		var planned time.Time
		if err := tx.QueryRow(r.Context(), `select planned_end from duty_shift where id = $1 and property_id = $2`, in.ShiftID, a.PropertyID).Scan(&planned); err != nil {
			return err
		}
		if planned.After(now) {
			planned = now
		}
		ctx := audit.WithWho(r.Context(), audit.Who{UserID: in.ManagerID, OrgID: a.OrgID, PropertyID: a.PropertyID, Role: role})
		return correctShift(ctx, tx, a.PropertyID, in.ShiftID, planned, "Fixed on the desk tablet", in.ManagerID, now)
	}) {
		return
	}
	if status != 0 {
		pinAnswer(w, status)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// Day is one published shift for the phone week. The schedule unit fills it in.
type Day struct {
	Date  string `json:"date"`
	Start string `json:"start"`
	End   string `json:"end"`
	Off   bool   `json:"off"`
}

// PublishedWeek returns the person's published shifts for the 7 days from today, and whether the next week is published.
// The schedule package sets it; it stays nil only where that package is not built in.
var PublishedWeek func(ctx context.Context, tx pgx.Tx, property, user uuid.UUID, now time.Time) (days []Day, nextPublished bool, err error)

func (h *handler) week(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := struct {
		Published     bool  `json:"published"`
		NextPublished bool  `json:"nextPublished"`
		Days          []Day `json:"days"`
	}{Days: []Day{}}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		if PublishedWeek == nil {
			return nil
		}
		days, next, err := PublishedWeek(r.Context(), tx, a.PropertyID, a.UserID, now)
		if err == nil && len(days) > 0 {
			out.Published, out.NextPublished, out.Days = true, next, days
		}
		return err
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// LeaveAsk is a request for a day off made on the phone.
type LeaveAsk struct {
	ID            uuid.UUID `json:"id"`
	Day           string    `json:"day"`
	HalfDay       bool      `json:"halfDay"`
	Reason        string    `json:"reason"`
	State         string    `json:"state"`
	DeclineReason string    `json:"declineReason"`
}

func (h *handler) leaveAsk(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Day     string `json:"day"`
		HalfDay bool   `json:"halfDay"`
		Reason  string `json:"reason"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	day, err := time.Parse("2006-01-02", in.Day)
	if err != nil || utf8.RuneCountInString(in.Reason) > 300 {
		bad(w, "Choose a day and keep the reason short.")
		return
	}
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) error {
		var today time.Time
		if err := tx.QueryRow(r.Context(), `select ($1::timestamptz at time zone time_zone)::date from property where id = $2`, now, a.PropertyID).Scan(&today); err != nil {
			return err
		}
		if day.Before(today) || day.After(today.AddDate(1, 0, 0)) {
			return refuse(http.StatusBadRequest, "bad_request", "Choose a day from today up to a year ahead.")
		}
		_, err := AskLeave(r.Context(), tx, a, in.Day, in.Day, strings.TrimSpace(in.Reason), in.HalfDay, now)
		return err
	}) {
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (h *handler) leaveList(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := []LeaveAsk{}
	if !h.run(w, r, a, func(tx pgx.Tx, _ time.Time) error {
		rows, err := tx.Query(r.Context(), `select id, first_day::text, half_day, note, case state when 'asked' then 'pending' else state end, decline_reason from schedule_leave
			where user_id = $1 order by created_at desc limit 20`, a.UserID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l LeaveAsk
			if err := rows.Scan(&l.ID, &l.Day, &l.HalfDay, &l.Reason, &l.State, &l.DeclineReason); err != nil {
				return err
			}
			out = append(out, l)
		}
		return rows.Err()
	}) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// AskLeave stores a leave request. It is the one place leave is written: the phone and the schedule both call it.
func AskLeave(ctx context.Context, tx pgx.Tx, a access.Actor, first, last, note string, half bool, now time.Time) (uuid.UUID, error) {
	id := ids.New()
	if _, err := tx.Exec(ctx, `insert into schedule_leave (id, organization_id, property_id, user_id, first_day, last_day, note, half_day, created_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, id, a.OrgID, a.PropertyID, a.UserID, first, last, note, half, now); err != nil {
		return uuid.Nil, err
	}
	return id, audit.Record(ctx, tx, audit.Entry{Action: "schedule.leave.asked", TargetType: "leave", TargetID: id, TargetLabel: first,
		After: map[string]any{"firstDay": first, "lastDay": last, "note": note, "halfDay": half}})
}

// kioskEnter holds this session on the kiosk until kioskLeave.
func (h *handler) kioskEnter(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	if h.run(w, r, a, func(tx pgx.Tx, _ time.Time) error {
		return session.SetKiosk(r.Context(), tx, httpx.SessionFrom(r.Context()).ID, true)
	}) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// kioskLeave lets the session go for the PIN of the signed-in person, or of an owner or manager of this property.
func (h *handler) kioskLeave(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		UserID uuid.UUID `json:"userId"`
		PIN    string    `json:"pin"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	status := 0
	if !h.run(w, r, a, func(tx pgx.Tx, now time.Time) (err error) {
		may := in.UserID == a.UserID
		if !may {
			if err := tx.QueryRow(r.Context(), `select exists (select 1 from membership where user_id = $1 and status = 'active' and role in ('owner', 'manager')
				and (property_id = $2 or (property_id is null and organization_id = $3)))`, in.UserID, a.PropertyID, a.OrgID).Scan(&may); err != nil {
				return err
			}
		}
		if !may {
			status = http.StatusForbidden
			return nil
		}
		if status, err = checkPin(r.Context(), tx, a.OrgID, in.UserID, in.PIN, now); err != nil || status != 0 {
			return err
		}
		return session.SetKiosk(r.Context(), tx, httpx.SessionFrom(r.Context()).ID, false)
	}) {
		return
	}
	if status != 0 {
		pinAnswer(w, status)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
