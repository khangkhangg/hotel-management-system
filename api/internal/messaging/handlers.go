package messaging

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
	"hotelpms/api/internal/ids"
)

// errDone rolls the transaction back after the handler has already answered.
var errDone = errors.New("messaging: answered")

type handler struct{ httpx.Deps }

// Mount adds the Messages routes. Owners, managers and the front desk read them. Managers and owners change them.
func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	read := func(f http.HandlerFunc) http.HandlerFunc {
		return httpx.Wrap(access.RequireAny(d, access.ReservationsEdit)(f))
	}
	edit := func(f http.HandlerFunc) http.HandlerFunc { return httpx.Wrap(access.Require(d, access.UsersManage)(f)) }
	mux.HandleFunc("/api/messages/automatic", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: read(h.automatic)}))
	mux.HandleFunc("/api/messages/automatic/{kind}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: edit(h.setRule)}))
	mux.HandleFunc("/api/messages/templates", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: read(h.templates), http.MethodPost: edit(h.newTemplate)}))
	mux.HandleFunc("/api/messages/templates/{id}", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: read(h.template)}))
	mux.HandleFunc("/api/messages/templates/{id}/texts/{lang}", httpx.Methods(map[string]http.HandlerFunc{http.MethodPut: edit(h.saveText)}))
	mux.HandleFunc("/api/messages/templates/{id}/texts/{lang}/check", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.check)}))
	mux.HandleFunc("/api/messages/templates/{id}/whatsapp-approved", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: edit(h.approve)}))
	mux.HandleFunc("/api/reservations/{id}/send-template", httpx.Methods(map[string]http.HandlerFunc{http.MethodPost: read(h.sendTemplate)}))
	mux.HandleFunc("/api/messages/sent", httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: read(h.sent)}))
}

func (h *handler) fail(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func bad(w http.ResponseWriter, msg string) {
	httpx.Error(w, http.StatusBadRequest, "bad_request", msg)
}

func notFound(w http.ResponseWriter) {
	httpx.Error(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
}

// run does the work in one transaction for the actor's organization, after the six templates exist.
func (h *handler) run(w http.ResponseWriter, r *http.Request, f func(ctx context.Context, tx pgx.Tx, a access.Actor) error) bool {
	a := access.ActorFrom(r.Context())
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if err := ensure(r.Context(), tx, a.OrgID, a.PropertyID, h.Clock()); err != nil {
			return err
		}
		return f(r.Context(), tx, a)
	})
	if errors.Is(err, errDone) {
		return false
	}
	if err != nil {
		h.fail(w, err)
		return false
	}
	return true
}

type rule struct {
	Kind     string   `json:"kind"`
	Enabled  bool     `json:"enabled"`
	Always   bool     `json:"always"`
	Locked   bool     `json:"locked"`
	Missing  []string `json:"missing"`
	Days     int      `json:"days"`
	Timed    bool     `json:"timed"`
	Channel  string   `json:"channel"`
	WhatsApp string   `json:"whatsapp"`
	Sent     int      `json:"sent"`
	Bounced  int      `json:"bounced"`
	FilledIn int      `json:"filledIn"` // invited guests who filled in the registration
	Reviews  int      `json:"reviews"`  // reviews left by guests who were asked
	Waiting  int      `json:"waiting"`  // guests on the waiting list now
}

func (h *handler) automatic(w http.ResponseWriter, r *http.Request) {
	var out struct {
		Country   string   `json:"country"`
		Languages []string `json:"languages"`
		CanEdit   bool     `json:"canEdit"`
		Items     []rule   `json:"items"`
	}
	ok := h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		c, err := country(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		out.Country, out.Languages, out.CanEdit = c, RequiredLanguages(c), access.Can(a.Role, access.UsersManage)
		since := h.Clock().AddDate(0, 0, -30)
		for _, k := range Kinds {
			x := rule{Kind: k, Always: k == "booking_confirmation", Timed: slices.Contains(timed, k), Channel: "email"}
			if x.Enabled, err = Enabled(ctx, tx, a.PropertyID, k); err != nil {
				return err
			}
			if x.Days, err = Days(ctx, tx, a.PropertyID, k); err != nil {
				return err
			}
			if err = tx.QueryRow(ctx, `select coalesce((select channel from automation_setting where property_id = $1 and kind = $2), 'email'),
				(select whatsapp from message_template where property_id = $1 and rule_kind = $2),
				count(*) filter (where status = 'sent'), count(*) filter (where status <> 'sent')
				from message_log where property_id = $1 and kind = $2 and sent_at >= $3`, a.PropertyID, k, since).Scan(&x.Channel, &x.WhatsApp, &x.Sent, &x.Bounced); err != nil {
				return err
			}
			if err := counts(ctx, tx, a.PropertyID, k, since, &x); err != nil {
				return err
			}
			if x.Missing, err = missing(ctx, tx, a.PropertyID, k, out.Languages); err != nil {
				return err
			}
			x.Locked = !x.Enabled && !x.Always && len(x.Missing) > 0
			out.Items = append(out.Items, x)
		}
		return nil
	})
	if ok {
		httpx.JSON(w, http.StatusOK, out)
	}
}

func (h *handler) setRule(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	if !slices.Contains(Kinds, kind) {
		notFound(w)
		return
	}
	var in struct {
		Enabled *bool   `json:"enabled"`
		Days    *int    `json:"days"`
		Channel *string `json:"channel"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Channel != nil && *in.Channel != "email" && *in.Channel != "whatsapp" {
		bad(w, "Choose email or WhatsApp.")
		return
	}
	if in.Days != nil && (!slices.Contains(timed, kind) || *in.Days < 1 || *in.Days > 7) {
		bad(w, "This message has a fixed time, or the days are not between 1 and 7.")
		return
	}
	if in.Enabled != nil && !*in.Enabled && kind == "booking_confirmation" {
		httpx.Conflict(w, "always_on", "The booking confirmation always goes out, so it has no switch.", nil)
		return
	}
	done := h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		before, err := Enabled(ctx, tx, a.PropertyID, kind)
		if err != nil {
			return err
		}
		days, err := Days(ctx, tx, a.PropertyID, kind)
		if err != nil {
			return err
		}
		var channel string
		if err := tx.QueryRow(ctx, `select coalesce((select channel from automation_setting where property_id = $1 and kind = $2), 'email')`, a.PropertyID, kind).Scan(&channel); err != nil {
			return err
		}
		on, was := before, channel
		if in.Enabled != nil {
			on = *in.Enabled
		}
		if in.Days != nil {
			days = *in.Days
		}
		if in.Channel != nil {
			channel = *in.Channel
		}
		if on && !before {
			c, err := country(ctx, tx, a.PropertyID)
			if err != nil {
				return err
			}
			m, err := missing(ctx, tx, a.PropertyID, kind, RequiredLanguages(c))
			if err != nil {
				return err
			}
			if len(m) > 0 {
				httpx.Conflict(w, "locked", "Check the text in "+strings.Join(m, ", ")+" first.", map[string]any{"missing": m})
				return errDone
			}
		}
		if _, err := tx.Exec(ctx, `insert into automation_setting (organization_id, property_id, kind, enabled, days, channel, updated_at) values ($1, $2, $3, $4, $5, $6, $7)
			on conflict (property_id, kind) do update set enabled = excluded.enabled, days = excluded.days, channel = excluded.channel, updated_at = excluded.updated_at`,
			a.OrgID, a.PropertyID, kind, on, days, channel, h.Clock()); err != nil {
			return err
		}
		if channel != was {
			if channel == "whatsapp" {
				_, err = tx.Exec(ctx, `update message_template set whatsapp = 'pending' where property_id = $1 and rule_kind = $2 and whatsapp = 'none'`, a.PropertyID, kind)
			} else {
				_, err = tx.Exec(ctx, `update message_text x set body = coalesce(pending_body, body), pending_body = null from message_template t where t.id = x.template_id and t.property_id = $1 and t.rule_kind = $2`, a.PropertyID, kind)
				if err == nil {
					_, err = tx.Exec(ctx, `update message_template set whatsapp = 'none' where property_id = $1 and rule_kind = $2`, a.PropertyID, kind)
				}
			}
			if err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "messages.rule.changed", TargetType: "message_rule", TargetID: a.PropertyID, TargetLabel: kind,
			Before: map[string]any{"enabled": before, "channel": was}, After: map[string]any{"enabled": on, "days": days, "channel": channel}})
	})
	if done {
		w.WriteHeader(http.StatusNoContent)
	}
}

type template struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	RuleKind  *string         `json:"ruleKind"`
	WhatsApp  string          `json:"whatsapp"`
	Sent      int             `json:"sent"`
	UpdatedAt *time.Time      `json:"updatedAt"`
	UpdatedBy string          `json:"updatedBy"`
	Languages []templateLangs `json:"languages"`
}

type templateLangs struct {
	Language string `json:"language"`
	Checked  bool   `json:"checked"`
}

func (h *handler) templates(w http.ResponseWriter, r *http.Request) {
	out := []template{}
	ok := h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		rows, err := tx.Query(ctx, `select t.id, t.name, t.rule_kind, t.whatsapp,
			(select count(*) from message_log l where l.property_id = t.property_id and l.kind = t.rule_kind and l.status = 'sent' and l.sent_at >= $2),
			(select x.updated_at from message_text x where x.template_id = t.id order by x.updated_at desc limit 1),
			coalesce((select x.updated_by_name from message_text x where x.template_id = t.id order by x.updated_at desc limit 1), ''),
			coalesce((select json_agg(json_build_object('language', x.language, 'checked', x.checked_at is not null) order by x.language) from message_text x where x.template_id = t.id), '[]')
			from message_template t where t.property_id = $1 order by t.rule_kind is null, array_position($3::text[], t.rule_kind), t.name`, a.PropertyID, h.Clock().AddDate(0, 0, -30), Kinds)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t template
			if err := rows.Scan(&t.ID, &t.Name, &t.RuleKind, &t.WhatsApp, &t.Sent, &t.UpdatedAt, &t.UpdatedBy, &t.Languages); err != nil {
				return err
			}
			out = append(out, t)
		}
		return rows.Err()
	})
	if ok {
		httpx.JSON(w, http.StatusOK, out)
	}
}

func (h *handler) newTemplate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Name = strings.TrimSpace(in.Name); in.Name == "" || len(in.Name) > 80 {
		bad(w, "Give the template a name of up to 80 letters.")
		return
	}
	id := ids.New()
	if h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		if _, err := tx.Exec(ctx, `insert into message_template (id, organization_id, property_id, name, updated_at) values ($1, $2, $3, $4, $5)`, id, a.OrgID, a.PropertyID, in.Name, h.Clock()); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "messages.template.created", TargetType: "message_template", TargetID: id, TargetLabel: in.Name})
	}) {
		httpx.JSON(w, http.StatusCreated, map[string]string{"id": id.String()})
	}
}

func (h *handler) template(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	type textOut struct {
		Language    string     `json:"language"`
		Subject     string     `json:"subject"`
		Body        string     `json:"body"`
		PendingBody string     `json:"pendingBody"`
		Checked     bool       `json:"checked"`
		CheckedBy   string     `json:"checkedBy"`
		UpdatedAt   time.Time  `json:"updatedAt"`
		UpdatedBy   string     `json:"updatedBy"`
		CheckedAt   *time.Time `json:"checkedAt"`
	}
	var out struct {
		ID        string    `json:"id"`
		Name      string    `json:"name"`
		RuleKind  *string   `json:"ruleKind"`
		WhatsApp  string    `json:"whatsapp"`
		Languages []string  `json:"languages"`
		Texts     []textOut `json:"texts"`
	}
	found := false
	ok := h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		err := tx.QueryRow(ctx, `select id, name, rule_kind, whatsapp from message_template where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&out.ID, &out.Name, &out.RuleKind, &out.WhatsApp)
		if err == pgx.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		c, err := country(ctx, tx, a.PropertyID)
		if err != nil {
			return err
		}
		out.Languages = RequiredLanguages(c)
		rows, err := tx.Query(ctx, `select language, subject, body, coalesce(pending_body, ''), checked_at, coalesce(checked_by_name, ''), updated_at, updated_by_name from message_text where template_id = $1
			order by array_position($2::text[], language), language`, id, allLanguages)
		if err != nil {
			return err
		}
		defer rows.Close()
		out.Texts = []textOut{}
		for rows.Next() {
			var t textOut
			if err := rows.Scan(&t.Language, &t.Subject, &t.Body, &t.PendingBody, &t.CheckedAt, &t.CheckedBy, &t.UpdatedAt, &t.UpdatedBy); err != nil {
				return err
			}
			t.Checked = t.CheckedAt != nil
			out.Texts = append(out.Texts, t)
		}
		return rows.Err()
	})
	if !ok {
		return
	}
	if !found {
		notFound(w)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) saveText(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	lang := r.PathValue("lang")
	if err != nil || !slices.Contains(allLanguages, lang) {
		notFound(w)
		return
	}
	var in struct{ Subject, Body string }
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Body = strings.TrimSpace(in.Body); in.Body == "" || len(in.Body) > 2000 || len(in.Subject) > 200 {
		bad(w, "Write the words, up to 2000 letters, and a subject of up to 200.")
		return
	}
	if f := unknownField(in.Subject + " " + in.Body); f != "" {
		bad(w, "{"+f+"} is not a field we can fill in. Use "+strings.Join(placeholders, ", ")+".")
		return
	}
	found := true
	ok := h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		var who, whatsapp string
		if err := tx.QueryRow(ctx, `select name from app_user where id = $1`, a.UserID).Scan(&who); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `select whatsapp from message_template where id = $1 and property_id = $2`, id, a.PropertyID).Scan(&whatsapp)
		if err == pgx.ErrNoRows {
			found = false
			return nil
		}
		if err != nil {
			return err
		}
		// With WhatsApp on, the old words keep going out. The first text in a language has no old words, so it goes in directly.
		if whatsapp != "none" {
			tag, err := tx.Exec(ctx, `update message_text set pending_body = $3, subject = $4, checked_at = null, checked_by_name = null, updated_at = $5, updated_by_name = $6 where template_id = $1 and language = $2`,
				id, lang, in.Body, in.Subject, h.Clock(), who)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 1 {
				if _, err := tx.Exec(ctx, `update message_template set whatsapp = 'pending' where id = $1`, id); err != nil {
					return err
				}
				return audit.Record(ctx, tx, audit.Entry{Action: "messages.text.changed", TargetType: "message_template", TargetID: id, TargetLabel: lang})
			}
		}
		if _, err := tx.Exec(ctx, `insert into message_text (template_id, organization_id, language, subject, body, updated_at, updated_by_name) values ($1, $2, $3, $4, $5, $6, $7)
			on conflict (template_id, language) do update set subject = excluded.subject, body = excluded.body, pending_body = null, checked_at = null, checked_by_name = null, updated_at = excluded.updated_at, updated_by_name = excluded.updated_by_name`,
			id, a.OrgID, lang, in.Subject, in.Body, h.Clock(), who); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "messages.text.changed", TargetType: "message_template", TargetID: id, TargetLabel: lang})
	})
	if !ok {
		return
	}
	if !found {
		notFound(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) check(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	lang := r.PathValue("lang")
	if err != nil {
		notFound(w)
		return
	}
	var n int64
	ok := h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		tag, err := tx.Exec(ctx, `update message_text x set checked_at = $3, checked_by_name = (select name from app_user where id = $4)
			from message_template t where t.id = x.template_id and x.template_id = $1 and x.language = $2 and t.property_id = $5`, id, lang, h.Clock(), a.UserID, a.PropertyID)
		if err != nil {
			return err
		}
		if n = tag.RowsAffected(); n == 0 {
			return nil
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "messages.text.checked", TargetType: "message_template", TargetID: id, TargetLabel: lang})
	})
	if !ok {
		return
	}
	if n == 0 {
		notFound(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// approve is what WhatsApp's answer will call once the connection exists. Until then a manager records it.
func (h *handler) approve(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w)
		return
	}
	var n int64
	ok := h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		tag, err := tx.Exec(ctx, `update message_template set whatsapp = 'approved' where id = $1 and property_id = $2 and whatsapp <> 'none'`, id, a.PropertyID)
		if err != nil {
			return err
		}
		if n = tag.RowsAffected(); n == 0 {
			return nil
		}
		if _, err := tx.Exec(ctx, `update message_text set body = pending_body, pending_body = null where template_id = $1 and pending_body is not null`, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "messages.whatsapp.approved", TargetType: "message_template", TargetID: id})
	})
	if !ok {
		return
	}
	if n == 0 {
		httpx.Conflict(w, "not_pending", "This template is not waiting for WhatsApp.", nil)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) sent(w http.ResponseWriter, r *http.Request) {
	type row struct {
		ID      string    `json:"id"`
		Guest   string    `json:"guest"`
		Kind    string    `json:"kind"`
		Status  string    `json:"status"`
		SentAt  time.Time `json:"sentAt"`
		Channel string    `json:"channel"`
	}
	out := []row{}
	ok := h.run(w, r, func(ctx context.Context, tx pgx.Tx, a access.Actor) error {
		rows, err := tx.Query(ctx, `select id, guest_name, kind, status, sent_at, channel from message_log where property_id = $1 order by sent_at desc, id desc limit 100`, a.PropertyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var x row
			if err := rows.Scan(&x.ID, &x.Guest, &x.Kind, &x.Status, &x.SentAt, &x.Channel); err != nil {
				return err
			}
			out = append(out, x)
		}
		return rows.Err()
	})
	if ok {
		httpx.JSON(w, http.StatusOK, out)
	}
}
