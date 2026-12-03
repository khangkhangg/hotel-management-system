package channels

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const airbnb = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
	"BEGIN:VEVENT\r\nDTSTART;VALUE=DATE:20261210\r\nDTEND;VALUE=DATE:20261213\r\nUID:a1@airbnb.com\r\nSUMMARY:Reserved\r\nDESCRIPTION:Guest Jane Doe\r\n phone 0901234567\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nDTSTART:20261220T140000Z\r\nDTEND:20261220T110000Z\r\nUID:b2@booking.com\r\nSUMMARY:CLOSED - Not available\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nDTSTART;VALUE=DATE:20261230\r\nUID:c3@airbnb.com\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nDTSTART;VALUE=DATE:20261201\r\nDTEND;VALUE=DATE:20261203\r\nUID:d4@airbnb.com\r\nSTATUS:CANCELLED\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nDTSTART;VALUE=DATE:20261215\r\nDTEND;VALUE=DATE:20261217\r\nUID:0191-abc@hotelpms\r\nSUMMARY:Not available\r\nEND:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

func TestParseICalGivesOneNightPerBlockedDateAndNothingElse(t *testing.T) {
	got, err := parseICal([]byte(airbnb), rruleNow)
	if err != nil {
		t.Fatal(err)
	}
	var days []string
	for _, d := range got {
		days = append(days, d.Format("0102"))
	}
	// 10, 11, 12 (end day is free), the same-day timed event counts as one night, a missing end is one night.
	// The cancelled event and the event from our own export feed are skipped.
	if want := "1210 1211 1212 1220 1230"; strings.Join(days, " ") != want {
		t.Fatalf("nights %v, want %s", days, want)
	}
	if _, err := parseICal([]byte("<html>sign in</html>"), rruleNow); err == nil {
		t.Fatal("a page that is not a calendar must be an error")
	}
}

func TestImportAddressRules(t *testing.T) {
	for _, bad := range []string{"http://x.com/a.ics", "ftp://x.com/a.ics", "https://user:pw@x.com/a.ics", "https:///a.ics", "https://hotel.example/api/ical/abc.ics", "not a url", ""} {
		if checkImportURL(bad) == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
	if err := checkImportURL("https://www.airbnb.com/calendar/ical/123.ics?s=abc"); err != nil {
		t.Fatal(err)
	}
}

func TestTheImportClientNeverReachesAPrivateAddressOrFollowsAnUnsafeRedirect(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("secret")) }))
	defer srv.Close()
	for _, u := range []string{srv.URL, "https://10.1.2.3/a.ics", "https://169.254.169.254/latest", "https://[::1]/a.ics", "https://100.100.1.1/a.ics"} {
		if _, err := SafeFetch(context.Background(), u); err == nil {
			t.Errorf("%s was fetched", u)
		}
	}
	c := importClient()
	req := httptest.NewRequest("GET", "http://example.com/x", nil)
	if c.CheckRedirect(req, nil) == nil {
		t.Error("a redirect to plain http was followed")
	}
	if c.CheckRedirect(httptest.NewRequest("GET", "https://example.com/x", nil), make([]*http.Request, 3)) == nil {
		t.Error("a long redirect chain was followed")
	}
}

func TestFetchStopsOnBadStatusAndOnTooMuchData(t *testing.T) {
	big := strings.Repeat("X", importMax+10)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte(airbnb))
		case "/big":
			_, _ = w.Write([]byte(big))
		default:
			http.Error(w, "no", 403)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	if b, err := fetchWith(ctx, srv.Client(), srv.URL+"/ok"); err != nil || string(b) != airbnb {
		t.Fatalf("ok feed: %v", err)
	}
	if _, err := fetchWith(ctx, srv.Client(), srv.URL+"/big"); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("big feed: %v", err)
	}
	if _, err := fetchWith(ctx, srv.Client(), srv.URL+"/nope"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("403 feed: %v", err)
	}
}
