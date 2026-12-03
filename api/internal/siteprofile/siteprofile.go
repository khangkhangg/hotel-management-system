// Package siteprofile holds what a hotel shows on its guest site besides rooms: text in each language, amenities,
// photos and the brand colour (specs 05 and 08). Only the owner changes it.
package siteprofile

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/translate"
)

// Locales are the eleven languages of the guest site.
var Locales = []string{"en", "vi", "zh-Hans", "hi", "es", "fr", "ar", "bn", "pt", "ru", "ur"}

// fields are the texts a hotel writes, with the most characters each may have.
var fields = map[string]int{"tagline": 120, "description": 2000, "policies": 2000,
	"checkIn": 2000, "checkOut": 2000, "children": 2000, "pets": 2000, "smoking": 2000, "houseRules": 2000, "paymentDeposit": 2000}

// Catalog is the list of amenities a hotel picks from. The guest site names each one in the guest's language.
var Catalog = []string{"wifi", "pool", "parking", "breakfast", "air_conditioning", "gym", "spa", "restaurant", "bar", "airport_shuttle", "pet_friendly", "front_desk_24h", "laundry", "family_rooms", "accessible"}

// Themes are the looks a hotel can pick for its guest booking page.
var Themes = []string{"classic", "elegant", "modern", "retreat", "simple", "busy", "tech"}

const (
	maxPhotoBytes = 2 << 20
	maxGallery    = 12
	maxCaption    = 120
)

var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// Photo is one picture of the hotel.
type Photo struct {
	ID      uuid.UUID `json:"id"`
	Caption string    `json:"caption"`
	Cover   bool      `json:"cover"`
	Width   int       `json:"width"`
	Height  int       `json:"height"`
}

// Public is what the guest site shows.
type Public struct {
	Color     string `json:"color"`
	Theme     string `json:"theme"`
	Logo      string `json:"logo"`
	PolicyAck bool   `json:"policyAck"` // a guest must tick that they read the hotel policies
	Indexable bool   `json:"indexable"` // search engines may index the booking page
	// PolicyVersion names the policy words now; the booking carries it back as the guest's tick.
	PolicyVersion string                       `json:"policyVersion"`
	Texts         map[string]map[string]string `json:"texts"`
	Auto          map[string][]string          `json:"auto"` // the fields a translation service wrote, by language
	Amenities     []string                     `json:"amenities"`
	Photos        []Photo                      `json:"photos"`
}

// PolicyVersion says whether a guest must tick the hotel policies, and names the policy words as they are now:
// the name changes when any policy text in any language changes, so a guest's tick counts only for the words they saw.
func PolicyVersion(ctx context.Context, tx pgx.Tx, prop uuid.UUID) (required bool, version string, err error) {
	err = tx.QueryRow(ctx, `select coalesce((select require_policy_ack from property_brand where property_id = $1), true),
		coalesce((select left(encode(sha256(convert_to(coalesce(string_agg(locale || '/' || field || '/' || body, E'\n' order by locale, field), ''), 'UTF8')), 'hex'), 16)
			from property_text where property_id = $1 and field in ('policies', 'checkIn', 'checkOut', 'children', 'pets', 'smoking', 'houseRules', 'paymentDeposit')), '')`, prop).Scan(&required, &version)
	return
}

// LoadPublic reads the site profile of a property. Call it inside the organization's transaction.
func LoadPublic(ctx context.Context, tx pgx.Tx, prop uuid.UUID) (Public, error) {
	out := Public{PolicyAck: true, Theme: "classic", Texts: map[string]map[string]string{}, Auto: map[string][]string{}, Amenities: []string{}, Photos: []Photo{}}
	err := tx.QueryRow(ctx, `select color, theme, require_policy_ack, site_indexable from property_brand where property_id = $1`, prop).Scan(&out.Color, &out.Theme, &out.PolicyAck, &out.Indexable)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	var logo uuid.UUID
	if err := tx.QueryRow(ctx, `select id from property_photo where property_id = $1 and kind = 'logo'`, prop).Scan(&logo); err == nil {
		out.Logo = logo.String()
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	if _, out.PolicyVersion, err = PolicyVersion(ctx, tx, prop); err != nil {
		return out, err
	}
	rows, err := tx.Query(ctx, `select locale, field, body, auto from property_text where property_id = $1 order by locale, field`, prop)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var l, f, b string
		var au bool
		if err := rows.Scan(&l, &f, &b, &au); err != nil {
			rows.Close()
			return out, err
		}
		if out.Texts[l] == nil {
			out.Texts[l] = map[string]string{}
		}
		out.Texts[l][f] = b
		if au {
			out.Auto[l] = append(out.Auto[l], f)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	am, err := tx.Query(ctx, `select code from property_amenity where property_id = $1 order by code`, prop)
	if err != nil {
		return out, err
	}
	for am.Next() {
		var c string
		if err := am.Scan(&c); err != nil {
			am.Close()
			return out, err
		}
		out.Amenities = append(out.Amenities, c)
	}
	am.Close()
	if err := am.Err(); err != nil {
		return out, err
	}
	ph, err := tx.Query(ctx, `select id, caption, cover, width, height from property_photo where property_id = $1 and kind = 'gallery' order by cover desc, created_at, id`, prop)
	if err != nil {
		return out, err
	}
	defer ph.Close()
	for ph.Next() {
		var p Photo
		if err := ph.Scan(&p.ID, &p.Caption, &p.Cover, &p.Width, &p.Height); err != nil {
			return out, err
		}
		out.Photos = append(out.Photos, p)
	}
	return out, ph.Err()
}

// one decode at a time, so many first requests cannot use up the server's memory
var resizing sync.Mutex

// PhotoData returns one picture of the property, or pgx.ErrNoRows. A width of 400, 800, 1600 or 2400 gives
// a copy that wide, made and saved on first use. Any other width, a logo, a narrower picture and a
// file that cannot be decoded give the original.
func PhotoData(ctx context.Context, pool *pgxpool.Pool, org, prop, id uuid.UUID, width int) (contentType string, data []byte, err error) {
	sized := slices.Contains([]int{400, 800, 1600, 2400}, width)
	saved := func() error {
		return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select s.content_type, s.data from property_photo_size s join property_photo p on p.id = s.photo_id
				where p.id = $1 and p.property_id = $2 and s.width = $3`, id, prop, width).Scan(&contentType, &data)
		})
	}
	if sized {
		if err = saved(); !errors.Is(err, pgx.ErrNoRows) {
			return
		}
		resizing.Lock()
		defer resizing.Unlock()
		if err = saved(); !errors.Is(err, pgx.ErrNoRows) {
			return
		}
	}
	var kind string
	err = db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select kind, content_type, data from property_photo where id = $1 and property_id = $2`, id, prop).Scan(&kind, &contentType, &data)
	})
	if err != nil || !sized || kind == "logo" {
		return
	}
	fullW, fullH, bad := Dimensions(data)
	if bad != nil {
		return
	}
	small, smallType, _, _, bad := Resize(data, width)
	if bad != nil {
		return
	}
	err = db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		// photos stored before sizes were kept learn theirs here
		if _, err := tx.Exec(ctx, `update property_photo set width = $2, height = $3 where id = $1 and width = 0`, id, fullW, fullH); err != nil {
			return err
		}
		if fullW <= width {
			return nil
		}
		_, err := tx.Exec(ctx, `insert into property_photo_size (photo_id, organization_id, width, content_type, data) values ($1, $2, $3, $4, $5) on conflict do nothing`, id, org, width, smallType, small)
		return err
	})
	return smallType, small, err
}

// contrastWithWhite is the WCAG contrast of a #RRGGBB colour against white. Text on the brand colour is white.
func contrastWithWhite(hex string) float64 {
	lin := func(s string) float64 {
		var v int
		for _, c := range strings.ToLower(s) {
			v = v*16 + strings.IndexRune("0123456789abcdef", c)
		}
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	l := 0.2126*lin(hex[1:3]) + 0.7152*lin(hex[3:5]) + 0.0722*lin(hex[5:7])
	return 1.05 / (l + 0.05)
}

type handler struct {
	httpx.Deps
	tr translate.Translator // nil when no translation service is set up
}

// Mount adds the staff routes. They need the branding permission, which only owners have.
func Mount(mux *http.ServeMux, d httpx.Deps) { MountWith(nil)(mux, d) }

// MountWith adds the staff routes for a server that has a translation service, which can fill in the other languages.
func MountWith(tr translate.Translator) httpx.Mount {
	return func(mux *http.ServeMux, d httpx.Deps) { mount(mux, d, tr) }
}

func mount(mux *http.ServeMux, d httpx.Deps, tr translate.Translator) {
	h := &handler{d, tr}
	one := func(method string, f http.HandlerFunc) http.HandlerFunc {
		return httpx.Methods(map[string]http.HandlerFunc{method: httpx.Wrap(access.Require(d, access.BrandingConfigure)(f))})
	}
	mux.HandleFunc("/api/site", one(http.MethodGet, h.get))
	mux.HandleFunc("/api/site/brand", one(http.MethodPut, h.putBrand))
	mux.HandleFunc("/api/site/theme", one(http.MethodPut, h.putTheme))
	mux.HandleFunc("/api/site/name", one(http.MethodPut, h.putName))
	mux.HandleFunc("/api/site/policy-ack", one(http.MethodPut, h.putPolicyAck))
	mux.HandleFunc("/api/site/indexable", one(http.MethodPut, h.putIndexable))
	mux.HandleFunc("/api/site/texts/{locale}/{field}", one(http.MethodPut, h.putText))
	mux.HandleFunc("/api/site/translate", one(http.MethodPost, h.translateTexts))
	mux.HandleFunc("/api/site/amenities", one(http.MethodPut, h.putAmenities))
	mux.HandleFunc("/api/site/rooms", one(http.MethodGet, h.getRooms))
	mux.HandleFunc("/api/site/rooms/{id}/texts/{locale}", one(http.MethodPut, h.putRoomText))
	mux.HandleFunc("/api/site/rooms/{id}/translate", one(http.MethodPost, h.translateRoom))
	mux.HandleFunc("/api/site/photos", one(http.MethodPost, h.postPhoto))
	guard := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(d, access.BrandingConfigure)(f))
	}
	mux.HandleFunc("/api/site/photos/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodDelete: guard(h.deletePhoto), http.MethodPut: guard(h.putCaption)}))
	mux.HandleFunc("/api/site/photos/{id}/cover", one(http.MethodPut, h.putCover))
}

func scope(w http.ResponseWriter, r *http.Request) (access.Actor, bool) {
	a := access.ActorFrom(r.Context())
	if a.PropertyID == uuid.Nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a property first.")
		return a, false
	}
	return a, true
}

func fail(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
	return true
}

func bad(w http.ResponseWriter, code, msg string) { httpx.Error(w, http.StatusBadRequest, code, msg) }

func readBody(w http.ResponseWriter, r *http.Request, limit int64, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpx.Error(w, http.StatusRequestEntityTooLarge, "too_large", "That file is too large. Photos can be up to 2 MB.")
		} else {
			bad(w, "bad_request", "Check the details and try again.")
		}
		return false
	}
	return true
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	out := struct {
		Slug        string              `json:"slug"`
		Name        string              `json:"name"`        // the hotel name, kept on the organization
		DisplayName string              `json:"displayName"` // what the guest site shows, empty for the property name
		Catalog     []string            `json:"catalog"`
		Locales     []string            `json:"locales"`
		Auto        map[string][]string `json:"auto"` // the texts a translation service wrote, by language
		Public
	}{Catalog: Catalog, Locales: Locales, Auto: map[string][]string{}}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `select p.slug, o.name, p.display_name from property p join organization o on o.id = p.organization_id where p.id = $1`, a.PropertyID).Scan(&out.Slug, &out.Name, &out.DisplayName); err != nil {
			return err
		}
		var err error
		out.Public, err = LoadPublic(r.Context(), tx, a.PropertyID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select locale, field from property_text where property_id = $1 and auto order by locale, field`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l, f string
			if err := rows.Scan(&l, &f); err != nil {
				return err
			}
			out.Auto[l] = append(out.Auto[l], f)
		}
		return rows.Err()
	})
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) changed(w http.ResponseWriter, r *http.Request, a access.Actor, what string, after any, f func(tx pgx.Tx) error) {
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := f(tx); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "site." + what, TargetType: "property", TargetID: a.PropertyID, After: after})
	})
	if fail(w, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) putBrand(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Color string `json:"color"`
	}
	if !readBody(w, r, 4<<10, &in) {
		return
	}
	if !hexColor.MatchString(in.Color) {
		bad(w, "bad_request", "Give the colour as six hex digits, like #1F5F4F.")
		return
	}
	if contrastWithWhite(in.Color) < 4.5 {
		bad(w, "color_too_light", "This colour is too light for white text. Pick a darker one.")
		return
	}
	h.changed(w, r, a, "brand_changed", in, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `insert into property_brand (organization_id, property_id, color) values ($1, $2, $3)
			on conflict (property_id) do update set color = excluded.color`, a.OrgID, a.PropertyID, strings.ToUpper(in.Color))
		return err
	})
}

func (h *handler) putName(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct{ Name, DisplayName string }
	if !readBody(w, r, 4<<10, &in) {
		return
	}
	in.Name, in.DisplayName = strings.TrimSpace(in.Name), strings.TrimSpace(in.DisplayName)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 100 || utf8.RuneCountInString(in.DisplayName) > 100 {
		bad(w, "bad_request", "Give the hotel a name of up to 100 characters.")
		return
	}
	h.changed(w, r, a, "name_changed", in, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `update organization set name = $2 where id = $1`, a.OrgID, in.Name); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `update property set display_name = $2 where id = $1`, a.PropertyID, in.DisplayName)
		return err
	})
}

func (h *handler) putIndexable(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct{ On bool }
	if !readBody(w, r, 1<<10, &in) {
		return
	}
	h.changed(w, r, a, "indexable_changed", in, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `insert into property_brand (organization_id, property_id, site_indexable) values ($1, $2, $3)
			on conflict (property_id) do update set site_indexable = excluded.site_indexable`, a.OrgID, a.PropertyID, in.On)
		return err
	})
}

func (h *handler) putPolicyAck(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct{ Required bool }
	if !readBody(w, r, 1<<10, &in) {
		return
	}
	h.changed(w, r, a, "policy_ack_changed", in, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `insert into property_brand (organization_id, property_id, require_policy_ack) values ($1, $2, $3)
			on conflict (property_id) do update set require_policy_ack = excluded.require_policy_ack`, a.OrgID, a.PropertyID, in.Required)
		return err
	})
}

func (h *handler) putTheme(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Theme string `json:"theme"`
	}
	if !readBody(w, r, 4<<10, &in) {
		return
	}
	if !slices.Contains(Themes, in.Theme) {
		bad(w, "bad_request", "That theme is not offered.")
		return
	}
	change := map[string]any{"from": "classic", "to": in.Theme}
	h.changed(w, r, a, "theme_changed", change, func(tx pgx.Tx) error {
		var from string
		err := tx.QueryRow(r.Context(), `select theme from property_brand where property_id = $1 for update`, a.PropertyID).Scan(&from)
		if err == nil {
			change["from"] = from
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		_, err = tx.Exec(r.Context(), `insert into property_brand (organization_id, property_id, theme) values ($1, $2, $3)
			on conflict (property_id) do update set theme = excluded.theme`, a.OrgID, a.PropertyID, in.Theme)
		return err
	})
}

func (h *handler) putText(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	locale, field := r.PathValue("locale"), r.PathValue("field")
	limit, known := fields[field]
	if !known || !slices.Contains(Locales, locale) {
		bad(w, "bad_request", "That language or field is not offered.")
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if !readBody(w, r, 16<<10, &in) {
		return
	}
	in.Body = strings.TrimSpace(in.Body)
	if utf8.RuneCountInString(in.Body) > limit {
		bad(w, "too_long", "That text is too long.")
		return
	}
	h.changed(w, r, a, "text_changed", map[string]any{"locale": locale, "field": field, "removed": in.Body == ""}, func(tx pgx.Tx) error {
		if in.Body == "" {
			_, err := tx.Exec(r.Context(), `delete from property_text where property_id = $1 and locale = $2 and field = $3`, a.PropertyID, locale, field)
			return err
		}
		_, err := tx.Exec(r.Context(), `insert into property_text (organization_id, property_id, locale, field, body) values ($1, $2, $3, $4, $5)
			on conflict (property_id, locale, field) do update set body = excluded.body, auto = false`, a.OrgID, a.PropertyID, locale, field, in.Body)
		return err
	})
}

func (h *handler) putAmenities(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Codes []string `json:"codes"`
	}
	if !readBody(w, r, 8<<10, &in) {
		return
	}
	var codes []string
	for _, c := range in.Codes {
		if !slices.Contains(Catalog, c) {
			bad(w, "bad_request", "That amenity is not in the list.")
			return
		}
		if !slices.Contains(codes, c) {
			codes = append(codes, c)
		}
	}
	h.changed(w, r, a, "amenities_changed", map[string]any{"codes": codes}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `delete from property_amenity where property_id = $1`, a.PropertyID); err != nil {
			return err
		}
		for _, c := range codes {
			if _, err := tx.Exec(r.Context(), `insert into property_amenity (organization_id, property_id, code) values ($1, $2, $3)`, a.OrgID, a.PropertyID, c); err != nil {
				return err
			}
		}
		return nil
	})
}

var (
	errTooMany     = errors.New("siteprofile: the gallery is full")
	errTooManyRoom = errors.New("siteprofile: the room has all its photos")
)

func (h *handler) postPhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Kind       string    `json:"kind"`
		RoomTypeID uuid.UUID `json:"roomTypeId"`
		Caption    string    `json:"caption"`
		Data       string    `json:"data"`
	}
	if !readBody(w, r, int64(base64.StdEncoding.EncodedLen(maxPhotoBytes))+8<<10, &in) {
		return
	}
	room := in.Kind == "room"
	if (in.Kind != "gallery" && in.Kind != "logo" && !room) || room == (in.RoomTypeID == uuid.Nil) || utf8.RuneCountInString(in.Caption) > maxCaption {
		bad(w, "bad_request", "Check the details and try again.")
		return
	}
	if len(in.Data) > base64.StdEncoding.EncodedLen(maxPhotoBytes) {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "too_large", "That file is too large. Photos can be up to 2 MB.")
		return
	}
	raw, err := base64.StdEncoding.DecodeString(in.Data)
	if err != nil {
		bad(w, "bad_request", "Check the details and try again.")
		return
	}
	// The type comes from the bytes, never from what the sender says. SVG and other text files are refused.
	ctype := http.DetectContentType(raw)
	if ctype != "image/png" && ctype != "image/jpeg" && ctype != "image/webp" {
		bad(w, "not_an_image", "Use a JPEG, PNG or WebP picture.")
		return
	}
	// A header that cannot be read stores no size, and the picture is then served as it is.
	width, height, err := Dimensions(raw)
	if errors.Is(err, ErrTooBig) {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "too_large", "That picture has too many pixels. Use one under 40 megapixels.")
		return
	}
	if in.Kind == "logo" { // a logo is kept small, with its aspect ratio and transparency
		if raw, width, height, err = ShrinkLogo(raw); errors.Is(err, ErrLogoTooSmall) {
			bad(w, "logo_too_small", "That logo is too small. Use a picture at least 64 pixels on its longer side.")
			return
		} else if err != nil {
			bad(w, "not_an_image", "Use a JPEG, PNG or WebP picture.")
			return
		}
		ctype = http.DetectContentType(raw)
	}
	id := ids.New()
	var roomType *uuid.UUID
	added := map[string]any{"photoId": id, "kind": in.Kind}
	if room {
		roomType, added["roomTypeId"] = &in.RoomTypeID, in.RoomTypeID
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if in.Kind == "logo" {
			if _, err := tx.Exec(r.Context(), `delete from property_photo where property_id = $1 and kind = 'logo'`, a.PropertyID); err != nil {
				return err
			}
		} else if room {
			if err := ownRoom(r.Context(), tx, a.PropertyID, in.RoomTypeID); err != nil {
				return err
			}
			var n int
			if err := tx.QueryRow(r.Context(), `select count(*) from property_photo where room_type_id = $1`, in.RoomTypeID).Scan(&n); err != nil {
				return err
			}
			if n >= maxRoomPhotos {
				return errTooManyRoom
			}
		} else {
			var n int
			if err := tx.QueryRow(r.Context(), `select count(*) from property_photo where property_id = $1 and kind = 'gallery'`, a.PropertyID).Scan(&n); err != nil {
				return err
			}
			if n >= maxGallery {
				return errTooMany
			}
		}
		if _, err := tx.Exec(r.Context(), `insert into property_photo (id, organization_id, property_id, kind, content_type, caption, data, room_type_id, width, height) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			id, a.OrgID, a.PropertyID, in.Kind, ctype, strings.TrimSpace(in.Caption), raw, roomType, width, height); err != nil {
			return err
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "site.photo_added", TargetType: "property", TargetID: a.PropertyID, After: added})
	})
	if errors.Is(err, errTooMany) {
		httpx.Error(w, http.StatusConflict, "too_many_photos", "The gallery holds up to 12 photos. Remove one first.")
		return
	}
	if errors.Is(err, errTooManyRoom) {
		httpx.Error(w, http.StatusConflict, "too_many_room_photos", "A room holds up to 6 photos. Remove one first.")
		return
	}
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *handler) deletePhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `delete from property_photo where id = $1 and property_id = $2`, id, a.PropertyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "site.photo_removed", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"photoId": id}})
	})
	if fail(w, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// putCaption changes the text a screen reader reads for one photo.
func (h *handler) putCaption(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	var in struct {
		Caption string `json:"caption"`
	}
	if err != nil || !readBody(w, r, 4<<10, &in) {
		if err != nil {
			httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		}
		return
	}
	in.Caption = strings.TrimSpace(in.Caption)
	if utf8.RuneCountInString(in.Caption) > maxCaption {
		bad(w, "bad_request", "Check the details and try again.")
		return
	}
	h.changed(w, r, a, "photo_caption_changed", map[string]any{"photoId": id}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update property_photo set caption = $3 where id = $1 and property_id = $2`, id, a.PropertyID, in.Caption)
		if err == nil && tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return err
	})
}

// putCover makes one photo the first of the gallery, or of its room type.
func (h *handler) putCover(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
		return
	}
	h.changed(w, r, a, "photo_cover_changed", map[string]any{"photoId": id}, func(tx pgx.Tx) error {
		var roomType *uuid.UUID
		if err := tx.QueryRow(r.Context(), `select room_type_id from property_photo where id = $1 and property_id = $2 and kind in ('gallery', 'room')`, id, a.PropertyID).Scan(&roomType); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `update property_photo set cover = false where property_id = $1 and room_type_id is not distinct from $2 and cover`, a.PropertyID, roomType); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `update property_photo set cover = true where id = $1`, id)
		return err
	})
}

// translateTexts fills the other languages from one. It never replaces a text a person wrote, and it asks the service for
// everything before it saves anything, so a failure leaves the hotel's texts as they were.
func (h *handler) translateTexts(w http.ResponseWriter, r *http.Request) {
	a, ok := scope(w, r)
	if !ok {
		return
	}
	if h.tr == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "translation_off", "Automatic translation is not set up on this server.")
		return
	}
	var in struct {
		From    string `json:"from"`
		Refresh bool   `json:"refresh"` // translate again the drafts that a service wrote before
	}
	if !readBody(w, r, 4<<10, &in) {
		return
	}
	if !slices.Contains(Locales, in.From) {
		bad(w, "bad_request", "Choose the language to translate from.")
		return
	}
	type key struct{ locale, field string }
	have := map[key]string{}
	auto := map[key]bool{}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select locale, field, body, auto from property_text where property_id = $1`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l, f, b string
			var au bool
			if err := rows.Scan(&l, &f, &b, &au); err != nil {
				return err
			}
			have[key{l, f}], auto[key{l, f}] = b, au
		}
		return rows.Err()
	})
	if fail(w, err) {
		return
	}
	type job struct{ to, field, text string }
	var jobs []job
	sources := 0
	for _, field := range []string{"tagline", "description", "policies"} {
		src, there := have[key{in.From, field}]
		if !there {
			continue
		}
		sources++
		for _, to := range Locales {
			k := key{to, field}
			if to == in.From {
				continue
			}
			if _, exists := have[k]; exists && (!auto[k] || !in.Refresh) {
				continue
			}
			jobs = append(jobs, job{to, field, src})
		}
	}
	if sources == 0 {
		bad(w, "nothing_to_translate", "Write the text in this language first.")
		return
	}
	done := make([]string, len(jobs))
	for i, j := range jobs {
		text, err := h.tr.Translate(r.Context(), j.text, in.From, j.to)
		if err != nil {
			httpx.Error(w, http.StatusBadGateway, "translation_failed", "The translation service did not answer. Nothing was changed. Try again in a moment.")
			return
		}
		if utf8.RuneCountInString(text) > fields[j.field] {
			text = string([]rune(text)[:fields[j.field]])
		}
		done[i] = text
	}
	if len(jobs) > 0 {
		err = db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
			for i, j := range jobs {
				// A person may have written the text while the service was working, and that text wins.
				if _, err := tx.Exec(r.Context(), `insert into property_text (organization_id, property_id, locale, field, body, auto) values ($1, $2, $3, $4, $5, true)
					on conflict (property_id, locale, field) do update set body = excluded.body where property_text.auto`, a.OrgID, a.PropertyID, j.to, j.field, done[i]); err != nil {
					return err
				}
			}
			return audit.Record(r.Context(), tx, audit.Entry{Action: "site.texts_translated", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"from": in.From, "count": len(jobs)}})
		})
		if fail(w, err) {
			return
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"created": len(jobs)})
}
