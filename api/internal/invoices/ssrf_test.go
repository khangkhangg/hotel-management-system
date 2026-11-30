package invoices

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicClientRefusesPrivateAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer srv.Close()
	if _, err := publicClient().Get(srv.URL); err == nil {
		t.Fatal("a loopback address was reached")
	}
	for _, a := range []string{"10.0.0.5", "172.16.1.1", "192.168.1.1", "169.254.169.254", "127.0.0.1", "::1", "fd00::1", "100.64.0.1"} {
		if !privateIP(a) {
			t.Errorf("%s should be private", a)
		}
	}
	if privateIP("8.8.8.8") {
		t.Error("8.8.8.8 is public")
	}
}
