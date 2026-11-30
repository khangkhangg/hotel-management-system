package invoices_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"hotelpms/api/internal/invoices"
)

var testKey = []byte("0123456789abcdef0123456789abcdef")

func TestSealedSecretsRoundTripAndHideTheText(t *testing.T) {
	a, err := invoices.Seal(testKey, []byte("hunter2"))
	must(t, err)
	b, _ := invoices.Seal(testKey, []byte("hunter2"))
	if strings.Contains(string(a), "hunter2") || string(a) == string(b) {
		t.Fatal("sealed text must not show the secret and must differ each time")
	}
	got, err := invoices.Open(testKey, a)
	if err != nil || string(got) != "hunter2" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := invoices.Open([]byte("ffffffffffffffffffffffffffffffff"), a); err == nil {
		t.Fatal("another key must not open it")
	}
}

func sample() invoices.Invoice {
	return invoices.Invoice{
		ID: [16]byte{1}, Number: 7, BuyerName: "Acme Travel Ltd", BuyerTaxCode: "0101234567", BuyerAddress: "9 Hai Ba Trung, Hanoi",
		VATPercent: 8, Currency: "VND", Net: 18518, VAT: 1482, Total: 20000, IssuedAt: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC),
		Lines: []invoices.Line{{Description: "Deluxe, 2 nights", Quantity: 2, Amount: 20000, Net: 18518, VAT: 1482}},
	}
}

func TestCustomEndpointGetsASignedInvoiceAndGivesBackTheNumber(t *testing.T) {
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		m := hmac.New(sha256.New, []byte("s3cret"))
		m.Write(body)
		if r.Header.Get("X-Signature") != hex.EncodeToString(m.Sum(nil)) {
			http.Error(w, "bad signature", 401)
			return
		}
		var in struct{ Action string }
		_ = json.Unmarshal(body, &in)
		seen = in.Action
		_, _ = w.Write([]byte(`{"number":"00000042","series":"C26TAA"}`))
	}))
	defer srv.Close()
	p := invoices.NewCustom(srv.URL, "s3cret", srv.Client())
	r, err := p.Issue(context.Background(), sample())
	if err != nil || r.Number != "00000042" || r.Series != "C26TAA" || seen != "issue" {
		t.Fatalf("%+v %v %q", r, err, seen)
	}
	if err := p.Check(context.Background()); err != nil || seen != "ping" {
		t.Fatalf("%v %q", err, seen)
	}
	if err := invoices.NewCustom(srv.URL, "wrong", srv.Client()).Check(context.Background()); !errors.Is(err, invoices.ErrProvider) {
		t.Fatalf("a wrong secret must be refused: %v", err)
	}
}

type sepayServer struct {
	*httptest.Server
	checks int32
	create map[string]any
}

func newSePayServer(t *testing.T, final string) *sepayServer {
	s := &sepayServer{}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/token", func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if r.Method != "POST" || !ok || u != "cid" || p != "csecret" {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":"BAD_REQUEST","message":"no"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"tok","token_type":"Bearer","expires_in":86400}}`))
	})
	mux.HandleFunc("/v1/provider-accounts", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"items":[{"id":"acc-1","provider":"x","active":true}]}}`))
	})
	mux.HandleFunc("/v1/invoices/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&s.create)
		_, _ = w.Write([]byte(`{"success":true,"data":{"tracking_code":"trk-1"}}`))
	})
	mux.HandleFunc("/v1/invoices/create/check/trk-1", func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&s.checks, 1) == 1 {
			_, _ = w.Write([]byte(`{"success":true,"data":{"status":"Pending"}}`))
			return
		}
		_, _ = w.Write([]byte(final))
	})
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func sepayFor(s *sepayServer, wait time.Duration) *invoices.SePay {
	return invoices.NewSePay(invoices.SePayConfig{BaseURL: s.URL, ClientID: "cid", ClientSecret: "csecret", AccountID: "acc-1",
		TemplateCode: "1", Series: "C26TAA", Poll: time.Millisecond, Wait: wait}, s.Client())
}

func TestSePayGetsATokenCreatesTheInvoiceAndWaitsForItsNumber(t *testing.T) {
	s := newSePayServer(t, `{"success":true,"data":{"status":"Success","invoice":{"invoice_number":"00000042"}}}`)
	r, err := sepayFor(s, time.Second).Issue(context.Background(), sample())
	if err != nil || r.Number != "00000042" || r.Series != "C26TAA" {
		t.Fatalf("%+v %v", r, err)
	}
	c := s.create
	items, _ := c["items"].([]any)
	buyer, _ := c["buyer"].(map[string]any)
	if c["template_code"] != "1" || c["invoice_series"] != "C26TAA" || c["provider_account_id"] != "acc-1" || c["currency"] != "VND" ||
		c["is_draft"] != false || c["issued_date"] != "2026-11-27 16:00:00" || c["reference_code"] == "" || len(items) != 1 || buyer["name"] != "Acme Travel Ltd" || buyer["tax_code"] != "0101234567" {
		t.Fatalf("%+v", c)
	}
	it := items[0].(map[string]any)
	if it["item_name"] != "Deluxe, 2 nights" || it["unit_price"] != float64(18518) || it["tax_rate"] != float64(8) || it["tax_amount"] != float64(1482) {
		t.Fatalf("%+v", it)
	}
}

func TestSePayReportsAFailureAndAnInvoiceStillBeingMade(t *testing.T) {
	s := newSePayServer(t, `{"success":true,"data":{"status":"Failed","message":"Tax code is wrong"}}`)
	_, err := sepayFor(s, time.Second).Issue(context.Background(), sample())
	if !errors.Is(err, invoices.ErrProvider) || !strings.Contains(err.Error(), "Tax code is wrong") {
		t.Fatalf("%v", err)
	}
	s = newSePayServer(t, `{"success":true,"data":{"status":"Pending"}}`)
	if _, err := sepayFor(s, 20*time.Millisecond).Issue(context.Background(), sample()); !errors.Is(err, invoices.ErrPending) {
		t.Fatalf("%v", err)
	}
	usd := sample()
	usd.Currency = "USD"
	if _, err := sepayFor(s, time.Second).Issue(context.Background(), usd); !errors.Is(err, invoices.ErrProvider) {
		t.Fatalf("only VND is sent: %v", err)
	}
}

func TestSePayCheckFindsTheAccountAndRefusesBadKeys(t *testing.T) {
	s := newSePayServer(t, `{}`)
	if err := sepayFor(s, time.Second).Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	bad := invoices.NewSePay(invoices.SePayConfig{BaseURL: s.URL, ClientID: "cid", ClientSecret: "nope", AccountID: "acc-1"}, s.Client())
	if err := bad.Check(context.Background()); !errors.Is(err, invoices.ErrProvider) {
		t.Fatalf("%v", err)
	}
	other := invoices.NewSePay(invoices.SePayConfig{BaseURL: s.URL, ClientID: "cid", ClientSecret: "csecret", AccountID: "acc-9"}, s.Client())
	if err := other.Check(context.Background()); !errors.Is(err, invoices.ErrProvider) {
		t.Fatalf("an account that is not in the list: %v", err)
	}
}

func TestSePayReferenceStaysTheSameWhenTheSameFolioIsTriedAgain(t *testing.T) {
	s := newSePayServer(t, `{"success":true,"data":{"status":"Success","invoice":{"invoice_number":"1"}}}`)
	first, second := sample(), sample()
	second.ID = uuid.New()
	var refs []any
	for _, inv := range []invoices.Invoice{first, second} {
		if _, err := sepayFor(s, time.Second).Issue(context.Background(), inv); err != nil {
			t.Fatal(err)
		}
		refs = append(refs, s.create["reference_code"])
	}
	if refs[0] != refs[1] {
		t.Fatalf("a retry made a second invoice at the provider: %v then %v", refs[0], refs[1])
	}
}

func TestSePayGivesEveryMonthItsOwnReference(t *testing.T) {
	s := newSePayServer(t, `{"success":true,"data":{"status":"Success","invoice":{"invoice_number":"1"}}}`)
	one, two := uuid.New(), uuid.New()
	first, second := sample(), sample()
	first.BillingPeriodID, second.BillingPeriodID = &one, &two
	var refs []any
	for _, inv := range []invoices.Invoice{first, second} {
		if _, err := sepayFor(s, time.Second).Issue(context.Background(), inv); err != nil {
			t.Fatal(err)
		}
		refs = append(refs, s.create["reference_code"])
	}
	if refs[0] == refs[1] {
		t.Fatalf("the provider would take month 2 for month 1: %v", refs)
	}
}
