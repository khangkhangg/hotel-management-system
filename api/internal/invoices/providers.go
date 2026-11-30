package invoices

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Field is one box on the admin's setup form. Secret values are never sent back to the browser.
type Field struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Help     string   `json:"help,omitempty"`
	Secret   bool     `json:"secret,omitempty"`
	Required bool     `json:"required,omitempty"`
	URL      bool     `json:"url,omitempty"`
	Options  []string `json:"options,omitempty"`
}

// Descriptor tells the admin screen what a provider is and what it needs.
type Descriptor struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Summary  string  `json:"summary"`
	VoidNote string  `json:"voidNote,omitempty"`
	Fields   []Field `json:"fields"`
}

type kind struct {
	Descriptor
	build func(v map[string]string, hc *http.Client) Provider
}

// Checker is a provider that can test its own setup without making an invoice.
type Checker interface {
	Check(ctx context.Context) error
}

var kinds = []kind{
	{Descriptor{ID: "manual", Name: "Manual", Summary: "Staff make the invoice in the provider's own portal and type its number and series here.",
		VoidNote: "Cancel it in the provider's portal too."},
		func(map[string]string, *http.Client) Provider { return Manual{} }},
	{Descriptor{ID: "sepay", Name: "SePay eInvoice", Summary: "SePay makes the legal invoice at your invoice provider and gives back its number.",
		VoidNote: "Cancel it in the SePay portal too.",
		Fields: []Field{
			{Key: "environment", Label: "Environment", Required: true, Options: []string{"sandbox", "production"}, Help: "Start with sandbox. Nothing is sent to the tax office there."},
			{Key: "client_id", Label: "Client ID", Required: true},
			{Key: "client_secret", Label: "Client secret", Secret: true, Required: true},
			{Key: "provider_account_id", Label: "Provider account ID", Required: true, Help: "From your SePay eInvoice account."},
			{Key: "template_code", Label: "Template code", Required: true, Help: "1 for a VAT invoice, 2 for a sales invoice."},
			{Key: "invoice_series", Label: "Invoice series", Required: true, Help: "For example C26TAA. It starts with C and the year."},
		}},
		func(v map[string]string, hc *http.Client) Provider {
			base := "https://einvoice-api.sepay.vn"
			if v["environment"] != "production" {
				base = "https://einvoice-api-sandbox.sepay.vn"
			}
			return NewSePay(SePayConfig{BaseURL: base, ClientID: v["client_id"], ClientSecret: v["client_secret"], AccountID: v["provider_account_id"],
				TemplateCode: v["template_code"], Series: v["invoice_series"]}, hc)
		}},
	{Descriptor{ID: "custom", Name: "Custom endpoint", Summary: "Your own system or integrator receives each invoice as signed JSON and answers with the number and series.",
		VoidNote: "Your endpoint is told to cancel it.",
		Fields: []Field{
			{Key: "url", Label: "Endpoint address", Required: true, URL: true, Help: "We send a POST with the invoice. The X-Signature header is the HMAC-SHA256 of the body, in hex."},
			{Key: "secret", Label: "Signing secret", Secret: true, Required: true},
		}},
		func(v map[string]string, hc *http.Client) Provider { return NewCustom(v["url"], v["secret"], hc) }},
}

func kindOf(id string) (kind, bool) {
	for _, k := range kinds {
		if k.ID == id {
			return k, true
		}
	}
	return kind{}, false
}

func descriptors() []Descriptor {
	out := make([]Descriptor, len(kinds))
	for i, k := range kinds {
		out[i] = k.Descriptor
		if out[i].Fields == nil {
			out[i].Fields = []Field{}
		}
	}
	return out
}

// Custom sends each invoice to the hotel's own endpoint as signed JSON.
type Custom struct {
	url, secret string
	client      *http.Client
}

func NewCustom(url, secret string, c *http.Client) *Custom { return &Custom{url, secret, c} }

func (c *Custom) post(ctx context.Context, payload any) (Receipt, error) {
	body, _ := json.Marshal(payload)
	m := hmac.New(sha256.New, []byte(c.secret))
	m.Write(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return Receipt{}, errors.Join(ErrProvider, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", hex.EncodeToString(m.Sum(nil)))
	res, err := c.client.Do(req)
	if err != nil {
		return Receipt{}, errors.Join(ErrProvider, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode/100 != 2 {
		return Receipt{}, errors.Join(ErrProvider, fmt.Errorf("the endpoint answered %s", res.Status))
	}
	var out struct{ Number, Series string }
	_ = json.Unmarshal(raw, &out)
	return Receipt{out.Number, out.Series}, nil
}

func (c *Custom) Issue(ctx context.Context, inv Invoice) (Receipt, error) {
	r, err := c.post(ctx, map[string]any{"action": "issue", "invoice": inv})
	if err == nil && r.Number == "" {
		err = errors.Join(ErrProvider, errors.New("the endpoint gave no invoice number"))
	}
	return r, err
}

func (c *Custom) Void(ctx context.Context, inv Invoice, reason string) error {
	_, err := c.post(ctx, map[string]any{"action": "void", "invoice": inv, "reason": reason})
	return err
}

func (c *Custom) Check(ctx context.Context) error {
	_, err := c.post(ctx, map[string]any{"action": "ping"})
	return err
}

// stored is one property's saved choice.
type stored struct {
	Provider string
	Values   map[string]string // plain settings and, once opened, secrets
	Secrets  map[string]bool   // which secret fields hold a value
	TestedAt *time.Time
	TestedOK bool
	Message  string
}

func load(ctx context.Context, tx pgx.Tx, key []byte, propertyID uuid.UUID) (stored, error) {
	s := stored{Provider: "manual", Values: map[string]string{}, Secrets: map[string]bool{}}
	var plain, sealed []byte
	err := tx.QueryRow(ctx, `select provider, settings, secrets, tested_at, tested_ok, tested_message from invoice_provider where property_id = $1`, propertyID).
		Scan(&s.Provider, &plain, &sealed, &s.TestedAt, &s.TestedOK, &s.Message)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	_ = json.Unmarshal(plain, &s.Values)
	if len(sealed) > 0 {
		open, err := Open(key, sealed)
		if err != nil {
			return s, errors.New("invoices: the saved secrets cannot be opened with this key")
		}
		secrets := map[string]string{}
		_ = json.Unmarshal(open, &secrets)
		for k, v := range secrets {
			s.Values[k], s.Secrets[k] = v, v != ""
		}
	}
	return s, nil
}

// build makes the provider a property chose; no choice means Manual.
func build(s stored, hc *http.Client) (Provider, error) {
	k, ok := kindOf(s.Provider)
	if !ok {
		return nil, fmt.Errorf("invoices: unknown provider %q", s.Provider)
	}
	return k.build(s.Values, hc), nil
}

var errBadChoice = errors.New("invoices: the choice is not complete")

// validate checks a new choice against what the provider asks for and fills blank secrets from the saved ones.
func validate(provider string, in map[string]string, old stored) (map[string]string, map[string]string, error) {
	k, ok := kindOf(provider)
	if !ok {
		return nil, nil, fmt.Errorf("%w: choose one of the providers in the list", errBadChoice)
	}
	plain, secret := map[string]string{}, map[string]string{}
	for _, f := range k.Fields {
		v := strings.TrimSpace(in[f.Key])
		switch {
		case f.Secret:
			if v == "" && old.Provider == provider {
				v = old.Values[f.Key]
			}
			if v == "" && f.Required {
				return nil, nil, fmt.Errorf("%w: fill in %s", errBadChoice, f.Label)
			}
			secret[f.Key] = v
			continue
		case v == "" && f.Required:
			return nil, nil, fmt.Errorf("%w: fill in %s", errBadChoice, f.Label)
		case len(f.Options) > 0 && v != "" && !contains(f.Options, v):
			return nil, nil, fmt.Errorf("%w: %s must be %s", errBadChoice, f.Label, strings.Join(f.Options, " or "))
		case f.URL && v != "":
			if u, err := url.Parse(v); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				return nil, nil, fmt.Errorf("%w: %s must start with https://", errBadChoice, f.Label)
			}
		}
		if len(v) > 300 {
			return nil, nil, fmt.Errorf("%w: %s is too long", errBadChoice, f.Label)
		}
		plain[f.Key] = v
	}
	return plain, secret, nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
