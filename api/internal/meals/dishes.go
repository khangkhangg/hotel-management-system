package meals

import (
	"context"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// Dish responses go to the kitchen, so they carry food and cost only: no selling price and nothing about a guest.
type dishOut struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	// what guests read, by language
	Names             map[string]string `json:"names"`
	Allergens         []string          `json:"allergens"`
	AllergensRecorded bool              `json:"allergensRecorded"`
	Tags              []string          `json:"tags"`
	InUse             bool              `json:"inUse"`
	HasPhoto          bool              `json:"hasPhoto"`
	Cost              *int64            `json:"cost,omitempty"`
	Lines             []lineOut         `json:"lines"`
}

type lineOut struct {
	IngredientID uuid.UUID `json:"ingredientId"`
	Name         string    `json:"name"`
	Unit         string    `json:"unit"`
	Grade        string    `json:"grade"`
	QualityNote  string    `json:"qualityNote"`
	Quantity     int64     `json:"quantity"`
	UnitCost     *int64    `json:"unitCost,omitempty"`
}

type ingredientOut struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Kind        string    `json:"kind"`
	Unit        string    `json:"unit"`
	PackSize    int64     `json:"packSize"`
	UnitCost    *int64    `json:"unitCost,omitempty"`
	Grade       string    `json:"grade"`
	QualityNote string    `json:"qualityNote"`
}

// ErrNoPrice means an ingredient of the dish has no unit cost yet, so any total would be too low.
var ErrNoPrice = errors.New("meals: an ingredient has no price")

// DishCost is what one portion costs at today's ingredient prices.
func DishCost(ctx context.Context, tx pgx.Tx, property, dish uuid.UUID) (int64, error) {
	var sum int64
	var unpriced bool
	err := tx.QueryRow(ctx, `select coalesce(sum(i.unit_cost * l.quantity), 0)::bigint, coalesce(bool_or(i.id is not null and i.unit_cost is null), false)
		from dish d left join recipe_line l on l.dish_id = d.id left join ingredient i on i.id = l.ingredient_id
		where d.id = $1 and d.property_id = $2 group by d.id`, dish, property).Scan(&sum, &unpriced)
	if err == nil && unpriced {
		return 0, ErrNoPrice
	}
	return (sum + 500) / 1000, err
}

// showsCost keeps ingredient cost from the front desk, and from the kitchen when the hotel switches it off.
func showsCost(ctx context.Context, tx pgx.Tx, a access.Actor) (bool, error) {
	switch a.Role {
	case access.Owner, access.Manager:
		return true, nil
	case access.Kitchen:
		rules, err := Settings(ctx, tx, a.PropertyID)
		return rules.KitchenSeesCost, err
	}
	return false, nil
}

func (h *handler) mountDishes(mux *http.ServeMux) {
	view := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.DishesView)(f))
	}
	edit := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.Require(h.Deps, access.DishesEdit)(f))
	}
	mux.HandleFunc("/api/meals/dishes", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: view(h.listDishes), http.MethodPost: edit(h.saveDish),
	}))
	mux.HandleFunc("/api/meals/dishes/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPatch: edit(h.saveDish)}))
	mux.HandleFunc("/api/meals/dishes/{id}/photo", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: view(h.getPhoto("dish")), http.MethodPost: edit(h.putPhoto("dish")),
	}))
	mux.HandleFunc("/api/meals/ingredients", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: view(h.listIngredients), http.MethodPost: edit(h.saveIngredient),
	}))
	mux.HandleFunc("/api/meals/ingredients/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPatch: edit(h.saveIngredient)}))
}

// in runs f in the caller's organization and turns what it returns into the response.
func (h *handler) in(w http.ResponseWriter, r *http.Request, f func(pgx.Tx, access.Actor) error, done func()) {
	a := access.ActorFrom(r.Context())
	var refused refusal
	var pg *pgconn.PgError
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error { return f(tx, a) })
	switch {
	case errors.As(err, &refused):
		httpx.Error(w, refused.status, refused.code, refused.message)
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	case errors.As(err, &pg) && pg.Code == "23505":
		httpx.Error(w, http.StatusConflict, "already_exists", "That name is already used.")
	case err != nil:
		httpx.InternalError(w, err)
	default:
		done()
	}
}

type refusal struct {
	status        int
	code, message string
}

func (r refusal) Error() string { return r.message }

func bad(message string) error { return refusal{http.StatusBadRequest, "bad_request", message} }

func (h *handler) listDishes(w http.ResponseWriter, r *http.Request) {
	var res struct {
		Dishes    []*dishOut `json:"dishes"`
		Allergens []string   `json:"allergens"`
		CostShown bool       `json:"costShown"`
	}
	res.Dishes = []*dishOut{}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		rules, err := Settings(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		res.Allergens = rules.Allergens
		if res.CostShown, err = showsCost(ctx, tx, a); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `select id, name, names, allergens, allergens_recorded, tags, in_use, photo is not null
			from dish where property_id = $1 order by lower(name)`, a.PropertyID)
		if err != nil {
			return err
		}
		byID := map[uuid.UUID]*dishOut{}
		var d dishOut
		if _, err = pgx.ForEachRow(rows, []any{&d.ID, &d.Name, &d.Names, &d.Allergens, &d.AllergensRecorded, &d.Tags, &d.InUse, &d.HasPhoto}, func() error {
			row := d
			row.Lines = []lineOut{}
			byID[row.ID], res.Dishes = &row, append(res.Dishes, &row)
			return nil
		}); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `select l.dish_id, i.id, i.name, i.unit, i.grade, i.quality_note, l.quantity, i.unit_cost
			from recipe_line l join ingredient i on i.id = l.ingredient_id join dish d on d.id = l.dish_id
			where d.property_id = $1 order by l.position`, a.PropertyID)
		if err != nil {
			return err
		}
		var dish uuid.UUID
		var l lineOut
		if _, err = pgx.ForEachRow(rows, []any{&dish, &l.IngredientID, &l.Name, &l.Unit, &l.Grade, &l.QualityNote, &l.Quantity, &l.UnitCost}, func() error {
			row := l
			if !res.CostShown {
				row.UnitCost = nil
			}
			byID[dish].Lines = append(byID[dish].Lines, row)
			return nil
		}); err != nil {
			return err
		}
		if !res.CostShown {
			return nil
		}
		for _, d := range res.Dishes {
			cost, err := DishCost(ctx, tx, a.PropertyID, d.ID)
			if errors.Is(err, ErrNoPrice) {
				continue
			}
			if err != nil {
				return err
			}
			d.Cost = &cost
		}
		return nil
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

var code = regexp.MustCompile(`^[a-z_]{1,30}$`)

var language = regexp.MustCompile(`^[a-z]{2}(-[A-Za-z]{2,4})?$`)

// saveDish adds a dish (POST) or changes the fields given (PATCH).
func (h *handler) saveDish(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name              *string            `json:"name"`
		Names             *map[string]string `json:"names"`
		Allergens         *[]string          `json:"allergens"`
		AllergensRecorded *bool              `json:"allergensRecorded"`
		Tags              *[]string          `json:"tags"`
		InUse             *bool              `json:"inUse"`
		Lines             *[]struct {
			IngredientID uuid.UUID `json:"ingredientId"`
			Quantity     int64     `json:"quantity"`
		} `json:"lines"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	adding := r.Method == http.MethodPost
	id := ids.New()
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		if in.Name != nil {
			*in.Name = strings.TrimSpace(*in.Name)
		}
		if (adding && in.Name == nil) || (in.Name != nil && (*in.Name == "" || len(*in.Name) > 200)) {
			return bad("Give the dish a name.")
		}
		if in.Allergens != nil && slices.ContainsFunc(*in.Allergens, func(s string) bool { return !code.MatchString(s) }) {
			return bad("Choose allergens from the list.")
		}
		var err error
		var names map[string]string
		if in.Names != nil {
			names = map[string]string{}
			for lang, name := range *in.Names {
				if !language.MatchString(lang) || len(name) > 200 || len(*in.Names) > 30 {
					return bad("Give each name a language and up to 200 characters.")
				}
				if name = strings.TrimSpace(name); name != "" {
					names[lang] = name
				}
			}
		}
		var before map[uuid.UUID]int64
		if adding {
			_, err = tx.Exec(ctx, `insert into dish (id, organization_id, property_id, name) values ($1, $2, $3, $4)`, id, a.OrgID, a.PropertyID, *in.Name)
		} else if id, err = uuid.Parse(r.PathValue("id")); err != nil {
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		// A dish with allergens has them recorded, whatever the flag says.
		err = tx.QueryRow(ctx, `update dish set name = coalesce($3, name), allergens = coalesce($4, allergens),
				allergens_recorded = coalesce($5, allergens_recorded) or cardinality(coalesce($4, allergens)) > 0,
				tags = coalesce($6, tags), in_use = coalesce($7, in_use), names = coalesce($8, names)
			where id = $1 and property_id = $2 returning id`, id, a.PropertyID, in.Name, in.Allergens, in.AllergensRecorded, in.Tags, in.InUse, names).Scan(&id)
		if err != nil {
			return err
		}
		if in.Lines != nil {
			if !adding {
				if before, err = dishCosts(ctx, tx, a.PropertyID, []uuid.UUID{id}); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `delete from recipe_line where dish_id = $1`, id); err != nil {
				return err
			}
			seen := map[uuid.UUID]bool{}
			for i, l := range *in.Lines {
				if l.Quantity < 1 || l.Quantity > 100_000_000 || seen[l.IngredientID] {
					return bad("Give each ingredient once, with an amount above 0.")
				}
				seen[l.IngredientID] = true
				tag, err := tx.Exec(ctx, `insert into recipe_line (organization_id, dish_id, ingredient_id, quantity, position)
					select $1, $2, id, $4, $5 from ingredient where id = $3 and property_id = $6`, a.OrgID, id, l.IngredientID, l.Quantity, i, a.PropertyID)
				if err != nil {
					return err
				}
				if tag.RowsAffected() == 0 {
					return bad("That ingredient is not in this hotel.")
				}
			}
		}
		if err := askDishCosts(ctx, tx, a, before, h.Clock()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "dish.saved", TargetType: "dish", TargetID: id, After: in})
	}, func() {
		if adding {
			httpx.JSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (h *handler) listIngredients(w http.ResponseWriter, r *http.Request) {
	res := []ingredientOut{}
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		show, err := showsCost(r.Context(), tx, a)
		if err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select id, name, kind, unit, pack_size, unit_cost, grade, quality_note
			from ingredient where property_id = $1 order by lower(name)`, a.PropertyID)
		if err != nil {
			return err
		}
		var i ingredientOut
		_, err = pgx.ForEachRow(rows, []any{&i.ID, &i.Name, &i.Kind, &i.Unit, &i.PackSize, &i.UnitCost, &i.Grade, &i.QualityNote}, func() error {
			row := i
			if !show {
				row.UnitCost = nil
			}
			res = append(res, row)
			return nil
		})
		return err
	}, func() { httpx.JSON(w, http.StatusOK, res) })
}

// saveIngredient adds an ingredient (POST) or changes the fields given (PATCH). The unit is fixed once added,
// because recipes count in it.
func (h *handler) saveIngredient(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name        *string `json:"name"`
		Kind        *string `json:"kind"`
		Unit        *string `json:"unit"`
		PackSize    *int64  `json:"packSize"`
		UnitCost    *int64  `json:"unitCost"`
		Grade       *string `json:"grade"`
		QualityNote *string `json:"qualityNote"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	adding := r.Method == http.MethodPost
	id := ids.New()
	h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
		ctx := r.Context()
		show, err := showsCost(ctx, tx, a)
		if err != nil {
			return err
		}
		if !show && in.UnitCost != nil {
			return refusal{http.StatusForbidden, "forbidden", "A manager enters prices here."}
		}
		if in.Name != nil {
			*in.Name = strings.TrimSpace(*in.Name)
		}
		kind := "food"
		if in.Kind != nil {
			kind = *in.Kind
		}
		switch {
		case adding && (in.Name == nil || in.Unit == nil || in.PackSize == nil || (show && in.UnitCost == nil)):
			return bad("Give the name, unit, pack size and unit cost.")
		case in.Name != nil && (*in.Name == "" || len(*in.Name) > 200),
			!slices.Contains([]string{"food", "other"}, kind),
			in.Unit != nil && (!adding || !slices.Contains([]string{"kg", "l", "each"}, *in.Unit)),
			in.PackSize != nil && (*in.PackSize < 1 || *in.PackSize > 1_000_000_000),
			in.UnitCost != nil && (*in.UnitCost < 0 || *in.UnitCost > 1_000_000_000),
			in.Grade != nil && !slices.Contains([]string{"", "A", "B"}, *in.Grade),
			in.QualityNote != nil && len(*in.QualityNote) > 500:
			return bad("One of the values cannot be used.")
		}
		var before map[uuid.UUID]int64
		if adding {
			_, err = tx.Exec(ctx, `insert into ingredient (id, organization_id, property_id, name, kind, unit, pack_size, unit_cost, grade, quality_note)
				values ($1, $2, $3, $4, $5, $6, $7, $8, coalesce($9, ''), coalesce($10, ''))`,
				id, a.OrgID, a.PropertyID, in.Name, kind, in.Unit, in.PackSize, in.UnitCost, in.Grade, in.QualityNote)
		} else {
			if id, err = uuid.Parse(r.PathValue("id")); err != nil {
				return pgx.ErrNoRows
			}
			if in.UnitCost != nil {
				dishes, err := dishesUsing(ctx, tx, id)
				if err != nil {
					return err
				}
				if before, err = dishCosts(ctx, tx, a.PropertyID, dishes); err != nil {
					return err
				}
			}
			err = tx.QueryRow(ctx, `update ingredient set name = coalesce($3, name), kind = coalesce($4, kind), pack_size = coalesce($5, pack_size),
					unit_cost = coalesce($6, unit_cost), grade = coalesce($7, grade), quality_note = coalesce($8, quality_note)
				where id = $1 and property_id = $2 returning id`,
				id, a.PropertyID, in.Name, in.Kind, in.PackSize, in.UnitCost, in.Grade, in.QualityNote).Scan(&id)
		}
		if err != nil {
			return err
		}
		if err := askDishCosts(ctx, tx, a, before, h.Clock()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "ingredient.saved", TargetType: "ingredient", TargetID: id, After: in})
	}, func() {
		if adding {
			httpx.JSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

const maxPhoto = 2 << 20

// putPhoto stores the body as the photo of a dish or a package. The type comes from the bytes, not from the request.
func (h *handler) putPhoto(table string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxPhoto+1))
		h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
			if err != nil {
				return bad("The photo could not be read.")
			}
			if len(body) > maxPhoto {
				return refusal{http.StatusRequestEntityTooLarge, "photo_too_big", "The photo is over 2 MB. Take it again at a lower size."}
			}
			kind := http.DetectContentType(body)
			if !slices.Contains([]string{"image/png", "image/jpeg", "image/webp"}, kind) {
				return refusal{http.StatusBadRequest, "bad_photo", "Use a PNG, JPEG or WebP photo."}
			}
			id, err := uuid.Parse(r.PathValue("id"))
			if err != nil {
				return pgx.ErrNoRows
			}
			return tx.QueryRow(r.Context(), `update `+table+` set photo = $3, photo_type = $4 where id = $1 and property_id = $2 returning id`,
				id, a.PropertyID, body, kind).Scan(&id)
		}, func() { w.WriteHeader(http.StatusNoContent) })
	}
}

func (h *handler) getPhoto(table string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		var kind string
		h.in(w, r, func(tx pgx.Tx, a access.Actor) error {
			id, err := uuid.Parse(r.PathValue("id"))
			if err != nil {
				return pgx.ErrNoRows
			}
			return tx.QueryRow(r.Context(), `select photo, photo_type from `+table+` where id = $1 and property_id = $2 and photo is not null`,
				id, a.PropertyID).Scan(&body, &kind)
		}, func() {
			w.Header().Set("Content-Type", kind)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			_, _ = w.Write(body)
		})
	}
}
