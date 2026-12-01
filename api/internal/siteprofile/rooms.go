package siteprofile

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

const (
	maxRoomPhotos = 6
	maxRoomText   = 300
)

// RoomPhoto is one picture of a room type. The first in a list is shown first.
type RoomPhoto struct {
	ID      uuid.UUID `json:"id"`
	Caption string    `json:"caption"`
	Width   int       `json:"width"`
	Height  int       `json:"height"`
}

// RoomContent is what a hotel added to one room type.
type RoomContent struct {
	Photos       []RoomPhoto
	Descriptions map[string]string
	Auto         []string // the languages a translation service wrote
}

// LoadRooms reads the content of every room type of a property, with empty lists where there is none.
func LoadRooms(ctx context.Context, tx pgx.Tx, prop uuid.UUID) (map[uuid.UUID]*RoomContent, error) {
	out := map[uuid.UUID]*RoomContent{}
	rows, err := tx.Query(ctx, `select id from room_type where property_id = $1`, prop)
	if err != nil {
		return nil, err
	}
	var id uuid.UUID
	if _, err := pgx.ForEachRow(rows, []any{&id}, func() error {
		out[id] = &RoomContent{Photos: []RoomPhoto{}, Descriptions: map[string]string{}, Auto: []string{}}
		return nil
	}); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `select room_type_id, id, caption, width, height from property_photo where property_id = $1 and kind = 'room' order by cover desc, created_at, id`, prop)
	if err != nil {
		return nil, err
	}
	var p RoomPhoto
	if _, err := pgx.ForEachRow(rows, []any{&id, &p.ID, &p.Caption, &p.Width, &p.Height}, func() error {
		out[id].Photos = append(out[id].Photos, p)
		return nil
	}); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `select room_type_id, locale, body, auto from room_type_text where property_id = $1 order by locale`, prop)
	if err != nil {
		return nil, err
	}
	var locale, body string
	var auto bool
	_, err = pgx.ForEachRow(rows, []any{&id, &locale, &body, &auto}, func() error {
		out[id].Descriptions[locale] = body
		if auto {
			out[id].Auto = append(out[id].Auto, locale)
		}
		return nil
	})
	return out, err
}

// ownRoom is pgx.ErrNoRows unless the room type belongs to the property.
func ownRoom(ctx context.Context, tx pgx.Tx, prop, id uuid.UUID) error {
	var one int
	return tx.QueryRow(ctx, `select 1 from room_type where id = $1 and property_id = $2`, id, prop).Scan(&one)
}

func (h *handler) getRooms(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	type room struct {
		ID           uuid.UUID         `json:"id"`
		Name         string            `json:"name"`
		Beds         string            `json:"beds"`
		SizeM2       int               `json:"sizeM2"`
		Photos       []RoomPhoto       `json:"photos"`
		Descriptions map[string]string `json:"descriptions"`
		Auto         []string          `json:"auto"`
	}
	out := []room{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		content, err := LoadRooms(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select id, name, beds, size_m2 from room_type where property_id = $1 order by name`, a.PropertyID)
		if err != nil {
			return err
		}
		var t room
		_, err = pgx.ForEachRow(rows, []any{&t.ID, &t.Name, &t.Beds, &t.SizeM2}, func() error {
			if c := content[t.ID]; c != nil {
				t.Photos, t.Descriptions, t.Auto = c.Photos, c.Descriptions, c.Auto
				out = append(out, t)
			}
			return nil
		})
		return err
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// roomID reads the room type of the address. A malformed one matches no room.
func roomID(r *http.Request) uuid.UUID {
	id, _ := uuid.Parse(r.PathValue("id"))
	return id
}

func (h *handler) putRoomText(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, locale := roomID(r), r.PathValue("locale")
	if !slices.Contains(Locales, locale) {
		bad(w, "bad_request", "That language is not offered.")
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if !readBody(w, r, 4<<10, &in) {
		return
	}
	in.Body = strings.TrimSpace(in.Body)
	if utf8.RuneCountInString(in.Body) > maxRoomText {
		bad(w, "too_long", "That text is too long.")
		return
	}
	h.changed(w, r, a, "room_text_changed", map[string]any{"roomTypeId": id, "locale": locale, "removed": in.Body == ""}, func(tx pgx.Tx) error {
		if err := ownRoom(r.Context(), tx, a.PropertyID, id); err != nil {
			return err
		}
		if in.Body == "" {
			_, err := tx.Exec(r.Context(), `delete from room_type_text where room_type_id = $1 and locale = $2`, id, locale)
			return err
		}
		_, err := tx.Exec(r.Context(), `insert into room_type_text (organization_id, property_id, room_type_id, locale, body) values ($1, $2, $3, $4, $5)
			on conflict (room_type_id, locale) do update set body = excluded.body, auto = false`, a.OrgID, a.PropertyID, id, locale, in.Body)
		return err
	})
}

// translateRoom fills the empty languages of one description. A failure saves nothing.
func (h *handler) translateRoom(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	if h.tr == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "translation_off", "Automatic translation is not set up on this server.")
		return
	}
	var in struct {
		From string `json:"from"`
	}
	if !readBody(w, r, 4<<10, &in) {
		return
	}
	if !slices.Contains(Locales, in.From) {
		bad(w, "bad_request", "Choose the language to translate from.")
		return
	}
	id := roomID(r)
	var content *RoomContent
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		all, err := LoadRooms(r.Context(), tx, a.PropertyID)
		if content = all[id]; err == nil && content == nil {
			err = pgx.ErrNoRows
		}
		return err
	})
	if fail(w, err) {
		return
	}
	source := content.Descriptions[in.From]
	if source == "" {
		bad(w, "nothing_to_translate", "Write the text in this language first.")
		return
	}
	done := map[string]string{}
	for _, to := range Locales {
		if content.Descriptions[to] != "" {
			continue
		}
		text, err := h.tr.Translate(r.Context(), source, in.From, to)
		if err != nil {
			httpx.Error(w, http.StatusBadGateway, "translation_failed", "The translation service did not answer. Nothing was changed. Try again in a moment.")
			return
		}
		if utf8.RuneCountInString(text) > maxRoomText {
			text = string([]rune(text)[:maxRoomText])
		}
		done[to] = text
	}
	created := 0
	if len(done) > 0 {
		err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			for to, text := range done {
				// A person may have written the text while the service was working, and that text wins.
				tag, err := tx.Exec(r.Context(), `insert into room_type_text (organization_id, property_id, room_type_id, locale, body, auto) values ($1, $2, $3, $4, $5, true)
					on conflict (room_type_id, locale) do nothing`, a.OrgID, a.PropertyID, id, to, text)
				if err != nil {
					return err
				}
				created += int(tag.RowsAffected())
			}
			return audit.Record(r.Context(), tx, audit.Entry{Action: "site.room_texts_translated", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"roomTypeId": id, "from": in.From, "count": created}})
		})
		if fail(w, err) {
			return
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"created": created})
}
