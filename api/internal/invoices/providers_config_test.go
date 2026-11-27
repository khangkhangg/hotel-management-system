package invoices_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hotelpms/api/internal/invoices"
)

type endpoint struct {
	*httptest.Server
	got []string
}

// a custom endpoint that accepts any signature and numbers the invoices 900, 901...
func newEndpoint(t *testing.T) *endpoint {
	e := &endpoint{}
	e.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var in struct{ Action string }
		_ = json.Unmarshal(b, &in)
		e.got = append(e.got, in.Action+":"+r.Header.Get("X-Signature")[:8])
		_, _ = w.Write([]byte(`{"number":"900","series":"C26TZZ"}`))
	}))
	t.Cleanup(e.Close)
	return e
}

func configured(t *testing.T) *hotel {
	h := newHotelMount(t, invoices.MountConfigured(testKey))
	h.setSeller(t)
	return h
}

func TestTheAdminSeesTheOptionsAndNoSecrets(t *testing.T) {
	h := configured(t)
	var out struct {
		Provider  string
		Providers []struct {
			ID     string
			Fields []struct{ Key string }
		}
	}
	must(t, json.Unmarshal([]byte(h.owner.Do("GET", "/api/invoice-provider", &h.prop, "").Want(t, 200).Body), &out))
	ids := map[string]bool{}
	for _, p := range out.Providers {
		ids[p.ID] = true
	}
	if raw := h.owner.Do("GET", "/api/invoice-provider", &h.prop, "").Want(t, 200).Body; strings.Contains(raw, `"fields":null`) {
		t.Fatal("a provider with no fields must give an empty list, not null")
	}
	if out.Provider != "manual" || !ids["manual"] || !ids["sepay"] || !ids["custom"] {
		t.Fatalf("%+v", out)
	}
	e := newEndpoint(t)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"custom","values":{"url":"`+e.URL+`","secret":"top-secret-value"}}`).Want(t, 204)
	body := h.owner.Do("GET", "/api/invoice-provider", &h.prop, "").Want(t, 200).Body
	if strings.Contains(body, "top-secret-value") || !strings.Contains(body, `"provider":"custom"`) || !strings.Contains(body, e.URL) || !strings.Contains(body, `"secret":true`) {
		t.Fatal(body)
	}
}

func TestOnlyWhoConfiguresPaymentsCanChooseAProvider(t *testing.T) {
	h := configured(t)
	h.desk.Do("GET", "/api/invoice-provider", &h.prop, "").Want(t, 403)
	h.desk.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"manual","values":{}}`).Want(t, 403)
}

func TestTheChoiceIsCheckedBeforeItIsSaved(t *testing.T) {
	h := configured(t)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"nope","values":{}}`).Want(t, 400)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"custom","values":{"url":"https://x.test"}}`).Want(t, 400)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"custom","values":{"url":"ftp://x.test","secret":"s"}}`).Want(t, 400)
}

func TestIssueUsesTheChosenProviderAndAKeptSecretStillSigns(t *testing.T) {
	h := configured(t)
	e := newEndpoint(t)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"custom","values":{"url":"`+e.URL+`","secret":"s1"}}`).Want(t, 204)
	// saving again with the secret left blank keeps the one that is stored
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"custom","values":{"url":"`+e.URL+`","secret":""}}`).Want(t, 204)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	inv := h.issue(t, f)
	if inv.ExternalNumber != "900" || inv.ExternalSeries != "C26TZZ" || len(e.got) != 1 || !strings.HasPrefix(e.got[0], "issue:") {
		t.Fatalf("%+v %v", inv, e.got)
	}
	h.mgr.Do("POST", "/api/invoices/"+inv.ID+"/void", &h.prop, `{"reason":"wrong buyer"}`).Want(t, 204)
	if len(e.got) != 2 || !strings.HasPrefix(e.got[1], "void:") {
		t.Fatal(e.got)
	}
}

func TestTestConnectionSaysWhetherItWorksAndRemembersIt(t *testing.T) {
	h := configured(t)
	e := newEndpoint(t)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"custom","values":{"url":"`+e.URL+`","secret":"s1"}}`).Want(t, 204)
	if r := h.owner.Do("POST", "/api/invoice-provider/test", &h.prop, "").Want(t, 200).Body; !strings.Contains(r, `"ok":true`) {
		t.Fatal(r)
	}
	if b := h.owner.Do("GET", "/api/invoice-provider", &h.prop, "").Want(t, 200).Body; !strings.Contains(b, `"ok":true`) {
		t.Fatal(b)
	}
	e.Close()
	if r := h.owner.Do("POST", "/api/invoice-provider/test", &h.prop, "").Want(t, 200).Body; !strings.Contains(r, `"ok":false`) || strings.Contains(r, "invoices:") {
		t.Fatal(r)
	}
}

func TestTheDeskCanSeeWhichProviderIsUsedButNotHowItIsSetUp(t *testing.T) {
	h := configured(t)
	if b := h.desk.Do("GET", "/api/invoice-settings", &h.prop, "").Want(t, 200).Body; !strings.Contains(b, `"provider":"manual"`) || !strings.Contains(b, `"providerName":"Manual"`) {
		t.Fatal(b)
	}
	e := newEndpoint(t)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"custom","values":{"url":"`+e.URL+`","secret":"s1"}}`).Want(t, 204)
	if b := h.desk.Do("GET", "/api/invoice-settings", &h.prop, "").Want(t, 200).Body; !strings.Contains(b, `"provider":"custom"`) || !strings.Contains(b, `"providerName":"Custom endpoint"`) || strings.Contains(b, e.URL) {
		t.Fatal(b)
	}
}

func TestTheAdminCanGoBackToManualAndTheOldSecretIsGone(t *testing.T) {
	h := configured(t)
	e := newEndpoint(t)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"custom","values":{"url":"`+e.URL+`","secret":"s1"}}`).Want(t, 204)
	h.owner.Do("PUT", "/api/invoice-provider", &h.prop, `{"provider":"manual","values":{}}`).Want(t, 204)
	f := h.folioOf(t, "Mai Pham")
	h.pay(t, f, 20000)
	h.desk.Do("POST", "/api/folios/"+f+"/invoice", &h.prop, buyer).Want(t, 201)
	if len(e.got) != 0 {
		t.Fatal("the old endpoint must not be called any more", e.got)
	}
}
