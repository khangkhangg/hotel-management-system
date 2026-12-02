// Package messaging holds what the hotel sends by itself and the words it uses: six automatic messages,
// their texts in each language, and a log of what went out. Switches live in automation_setting.
package messaging

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/ids"
)

// Kinds lists the automatic messages in the order the screen shows them.
var Kinds = []string{"booking_confirmation", "checkin_invite", "reconfirm", "room_ready", "review_request", "waiting_list", "arrival_info"}

// Reconfirm and the waiting list keep sending until a manager switches them off, as they did before this screen existed.
var onByDefault = []string{"booking_confirmation", "reconfirm", "waiting_list"}

var names = map[string]string{
	"booking_confirmation": "Booking confirmation", "checkin_invite": "Online check-in invite", "reconfirm": "Reconfirm",
	"room_ready": "Room ready", "review_request": "Review request", "waiting_list": "Waiting list", "arrival_info": "Arrival information",
}

var defaultDays = map[string]int{"checkin_invite": 2, "reconfirm": 3, "review_request": 1}

// Only reconfirm reads its timing today, so only it may change.
var timed = []string{"reconfirm"}

// These are posted in the booking page chat, in English. The others are emailed.
var byChat = []string{"room_ready", "review_request"}

// Languages the hotel's guests need besides English, by country. A new market is one more line here.
var countryLanguages = map[string][]string{"VN": {"vi", "ru"}, "BR": {"pt"}}

var allLanguages = []string{"en", "vi", "ru", "pt", "es", "fr", "zh-Hans", "hi", "ar", "bn", "ur"}

var placeholders = []string{"guest name", "booking code", "arrival date", "hotel"}

var fieldRe = regexp.MustCompile(`\{([^{}]*)\}`)

type text struct{ subject, body string }

// Built-in English words. They are not checked until a person checks them.
var defaults = map[string]text{
	"booking_confirmation": {"Your booking {booking code}", "Hello {guest name},\nYour booking {booking code} at {hotel} is confirmed. We look forward to welcoming you on {arrival date}."},
	"checkin_invite":       {"Check in online before you arrive", "Hello {guest name},\nYou can fill in your registration online before you arrive, so check-in at {hotel} takes a minute."},
	"reconfirm":            {"Please confirm your stay, booking {booking code}", "Hello {guest name},\nWe look forward to your stay from {arrival date}. Please confirm that you are coming."},
	"room_ready":           {"Your room is ready", "Your room is ready. You can come to the front desk any time to get your key."},
	"review_request":       {"How was your stay?", "Thank you for staying with us. We would be glad to hear how it went: you can leave a short review from your booking page."},
	"arrival_info":         {"Your arrival at {hotel}", "Hello {guest name},\nWelcome to {hotel}. Your room, door code and wifi are on your booking page. The link below is only for you."},
	"waiting_list":         {"A room is free for your dates", "Hello {guest name},\nA room is free for the dates you asked for. Rooms go to the first guest who books, so please book soon."},
}

// RequiredLanguages are the languages every automatic message needs a checked text in.
func RequiredLanguages(country string) []string {
	return append([]string{"en"}, countryLanguages[strings.ToUpper(country)]...)
}

var ErrBadField = errors.New("messaging: unknown field")

// arrivalFields are filled in the arrival information message only. The door code field never holds the code itself.
var arrivalFields = []string{"door code", "wifi name", "wifi password", "room", "instructions"}

// fieldsFor lists the {fields} a message of this kind can use.
func fieldsFor(kind string) []string {
	if kind == "arrival_info" {
		return append(slices.Clone(placeholders), arrivalFields...)
	}
	return placeholders
}

// unknownField returns the first {field} in body that the hotel cannot fill in.
func unknownField(kind, body string) string {
	for _, m := range fieldRe.FindAllStringSubmatch(body, -1) {
		if !slices.Contains(fieldsFor(kind), m[1]) {
			return m[1]
		}
	}
	return ""
}

// Fill puts the booking's own words in place of each {field}.
func Fill(body string, v map[string]string) string {
	return fieldRe.ReplaceAllStringFunc(body, func(m string) string {
		if s, ok := v[m[1:len(m)-1]]; ok {
			return s
		}
		return m
	})
}

// ensure gives the hotel its six automatic templates, each with the built-in English text.
func ensure(ctx context.Context, tx pgx.Tx, org, property uuid.UUID, now time.Time) error {
	for _, k := range Kinds {
		if _, err := tx.Exec(ctx, `insert into message_template (id, organization_id, property_id, name, rule_kind, updated_at) values ($1, $2, $3, $4, $5, $6)
			on conflict (property_id, rule_kind) do nothing`, ids.New(), org, property, names[k], k, now); err != nil {
			return err
		}
		d := defaults[k]
		if _, err := tx.Exec(ctx, `insert into message_text (template_id, organization_id, language, subject, body, updated_at)
			select id, organization_id, 'en', $3, $4, $5 from message_template where property_id = $1 and rule_kind = $2
			on conflict do nothing`, property, k, d.subject, d.body, now); err != nil {
			return err
		}
	}
	return nil
}

func country(ctx context.Context, tx pgx.Tx, property uuid.UUID) (c string, err error) {
	err = tx.QueryRow(ctx, `select coalesce((select country from hotel_rules where property_id = $1),
		(select country from duty_labour_rule where property_id = $1), 'VN')`, property).Scan(&c)
	return
}

// missing lists the required languages that have no text or no check yet.
func missing(ctx context.Context, tx pgx.Tx, property uuid.UUID, kind string, langs []string) ([]string, error) {
	rows, err := tx.Query(ctx, `select x.language from message_text x join message_template t on t.id = x.template_id
		where t.property_id = $1 and t.rule_kind = $2 and x.checked_at is not null and x.pending_body is null`, property, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	checked := map[string]bool{}
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			return nil, err
		}
		checked[l] = true
	}
	out := []string{}
	for _, l := range langs {
		if !checked[l] {
			out = append(out, l)
		}
	}
	return out, rows.Err()
}

// Enabled says whether an automatic message is switched on for the property.
func Enabled(ctx context.Context, tx pgx.Tx, property uuid.UUID, kind string) (bool, error) {
	var on bool
	err := tx.QueryRow(ctx, `select enabled from automation_setting where property_id = $1 and kind = $2`, property, kind).Scan(&on)
	if errors.Is(err, pgx.ErrNoRows) {
		return slices.Contains(onByDefault, kind), nil
	}
	return on, err
}

// Days is the timing of a message, as the hotel set it or the default.
func Days(ctx context.Context, tx pgx.Tx, property uuid.UUID, kind string) (int, error) {
	var d int
	err := tx.QueryRow(ctx, `select days from automation_setting where property_id = $1 and kind = $2`, property, kind).Scan(&d)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultDays[kind], nil
	}
	return d, err
}

// Text returns the English words the hotel set for a message, or fallback when it has none.
// New words that wait for a check are not used: the old words keep going out.
func Text(ctx context.Context, tx pgx.Tx, property uuid.UUID, kind, fallback string) string {
	var body string
	if err := tx.QueryRow(ctx, `select x.body from message_text x join message_template t on t.id = x.template_id
		where t.property_id = $1 and t.rule_kind = $2 and x.language = 'en'`, property, kind).Scan(&body); err != nil {
		return fallback
	}
	return body
}

// Log writes one row for the Sent tab.
func Log(ctx context.Context, tx pgx.Tx, org, property, reservation uuid.UUID, guest, kind, channel, status string, at time.Time) error {
	var res *uuid.UUID
	if reservation != uuid.Nil {
		res = &reservation
	}
	_, err := tx.Exec(ctx, `insert into message_log (id, organization_id, property_id, reservation_id, guest_name, kind, channel, status, sent_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, ids.New(), org, property, res, guest, kind, channel, status, at)
	return err
}
