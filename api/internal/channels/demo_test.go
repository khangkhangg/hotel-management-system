package channels

import "testing"

func TestTheFakeProviderIsOnlyAnAdapterInDemoMode(t *testing.T) {
	c := Connection{Provider: "fake", ExternalHotelID: "DEMO"}
	if _, err := Real(func(string) string { return "" })(c); err != ErrUnavailable {
		t.Errorf("without DEMO_MODE the fake provider gave %v, want ErrUnavailable", err)
	}
	a, err := Real(func(k string) string {
		if k == "DEMO_MODE" {
			return "1"
		}
		return ""
	})(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := a.(*Fake); !ok {
		t.Errorf("DEMO_MODE=1 gave %T, want the in-memory Fake that calls nothing outside", a)
	}
}
