package invoices

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// SePayConfig is how a hotel is set up at SePay eInvoice (developer.sepay.vn). Poll and Wait
// are how often and how long Issue asks whether the invoice is made; zero means 2s and 40s.
type SePayConfig struct {
	BaseURL, ClientID, ClientSecret, AccountID, TemplateCode, Series string
	Poll, Wait                                                       time.Duration
}

// SePay issues the legal invoice through SePay, which makes it at the hotel's own invoice provider.
// SePay makes invoices in the background, so Issue waits for the number. SePay has no cancel call,
// so Void only records the cancel here; staff cancel it in the SePay portal.
type SePay struct {
	c      SePayConfig
	client *http.Client
	mu     sync.Mutex
	token  string
	until  time.Time
}

func NewSePay(c SePayConfig, client *http.Client) *SePay {
	if c.Poll == 0 {
		c.Poll = 2 * time.Second
	}
	if c.Wait == 0 {
		c.Wait = 40 * time.Second
	}
	return &SePay{c: c, client: client}
}

var ict = time.FixedZone("ICT", 7*3600)

func (s *SePay) call(ctx context.Context, method, path string, body any, out any) error {
	tok, err := s.bearer(ctx)
	if err != nil {
		return err
	}
	return s.do(ctx, method, path, "Bearer "+tok, body, out)
}

func (s *SePay) do(ctx context.Context, method, path, auth string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(s.c.BaseURL, "/")+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode/100 != 2 {
		var e struct {
			Error struct{ Code, Message string }
		}
		_ = json.Unmarshal(raw, &e)
		if e.Error.Message == "" {
			e.Error.Message = res.Status
		}
		return fmt.Errorf("SePay: %s (%s)", e.Error.Message, e.Error.Code)
	}
	return json.Unmarshal(raw, out)
}

func (s *SePay) bearer(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" && time.Now().Before(s.until) {
		return s.token, nil
	}
	var out struct {
		Data struct {
			AccessToken string `json:"access_token"`
			ExpiresIn   int    `json:"expires_in"`
		}
	}
	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte(s.c.ClientID+":"+s.c.ClientSecret))
	if err := s.do(ctx, http.MethodPost, "/v1/token", basic, nil, &out); err != nil {
		return "", err
	}
	s.token, s.until = out.Data.AccessToken, time.Now().Add(time.Duration(out.Data.ExpiresIn-60)*time.Second)
	return s.token, nil
}

// Check gets a token and looks for the configured provider account in the list.
func (s *SePay) Check(ctx context.Context) error {
	var out struct {
		Data struct {
			Items []struct {
				ID     string
				Active bool
			}
		}
	}
	if err := s.call(ctx, http.MethodGet, "/v1/provider-accounts?page=1&per_page=100", nil, &out); err != nil {
		return errors.Join(ErrProvider, err)
	}
	for _, it := range out.Data.Items {
		if it.ID == s.c.AccountID && it.Active {
			return nil
		}
	}
	return errors.Join(ErrProvider, errors.New("SePay: the provider account ID is not in your active accounts"))
}

func (s *SePay) Issue(ctx context.Context, inv Invoice) (Receipt, error) {
	if inv.Currency != "VND" {
		return Receipt{}, errors.Join(ErrProvider, fmt.Errorf("SePay: invoices are sent in VND only, this hotel uses %s", inv.Currency))
	}
	items := make([]map[string]any, len(inv.Lines))
	for i, l := range inv.Lines {
		items[i] = map[string]any{"line_number": i + 1, "line_type": 1, "item_name": l.Description, "unit": "Lần", "quantity": 1,
			"unit_price": l.Net, "tax_rate": inv.VATPercent, "tax_amount": l.VAT}
	}
	buyer := map[string]any{"name": inv.BuyerName, "legal_name": inv.BuyerName, "address": inv.BuyerAddress}
	if inv.BuyerTaxCode != "" {
		buyer["tax_code"] = inv.BuyerTaxCode
	}
	// The provider takes a repeated reference for a retry, so every month needs its own.
	ref := inv.FolioID
	if inv.BillingPeriodID != nil {
		ref = *inv.BillingPeriodID
	}
	var made struct {
		Data struct {
			TrackingCode string `json:"tracking_code"`
		}
	}
	err := s.call(ctx, http.MethodPost, "/v1/invoices/create", map[string]any{
		"template_code": s.c.TemplateCode, "invoice_series": s.c.Series, "issued_date": inv.IssuedAt.In(ict).Format("2006-01-02 15:04:05"),
		"currency": "VND", "provider_account_id": s.c.AccountID, "is_draft": false, "reference_code": "hotel-" + ref.String(),
		"buyer": buyer, "items": items,
	}, &made)
	if err != nil {
		return Receipt{}, errors.Join(ErrProvider, err)
	}
	deadline := time.Now().Add(s.c.Wait)
	for {
		var st struct {
			Data struct {
				Status, Message string
				Invoice         struct {
					InvoiceNumber string `json:"invoice_number"`
				}
			}
		}
		if err := s.call(ctx, http.MethodGet, "/v1/invoices/create/check/"+made.Data.TrackingCode, nil, &st); err != nil {
			return Receipt{}, errors.Join(ErrProvider, err)
		}
		switch st.Data.Status {
		case "Success":
			if n := st.Data.Invoice.InvoiceNumber; n != "" && n != "0" {
				return Receipt{n, s.c.Series}, nil
			}
		case "Failed":
			return Receipt{}, errors.Join(ErrProvider, fmt.Errorf("SePay: %s", st.Data.Message))
		}
		if time.Now().After(deadline) {
			return Receipt{}, ErrPending
		}
		select {
		case <-ctx.Done():
			return Receipt{}, ctx.Err()
		case <-time.After(s.c.Poll):
		}
	}
}

func (s *SePay) Void(context.Context, Invoice, string) error { return nil }
