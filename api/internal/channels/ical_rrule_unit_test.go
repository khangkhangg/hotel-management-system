package channels

import (
	"strings"
	"testing"
	"time"
)

var rruleNow = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// event is a two night stay that starts on Monday 7 December 2026.
func event(extra string) []byte {
	return []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nDTSTART;VALUE=DATE:20261207\r\nDTEND;VALUE=DATE:20261209\r\nUID:r1@airbnb.com\r\n" + extra + "END:VEVENT\r\nEND:VCALENDAR\r\n")
}

func TestRepeatingEventsAreExpanded(t *testing.T) {
	for name, c := range map[string]struct{ rule, want string }{
		"no rule":     {"", "1207 1208"},
		"daily":       {"RRULE:FREQ=DAILY;COUNT=2\r\n", "1207 1208 1209"},
		"weekly":      {"RRULE:FREQ=WEEKLY;COUNT=3\r\n", "1207 1208 1214 1215 1221 1222"},
		"every other": {"RRULE:FREQ=WEEKLY;INTERVAL=2;UNTIL=20261231\r\n", "1207 1208 1221 1222"},
		"by weekday":  {"RRULE:FREQ=WEEKLY;BYDAY=MO,WE;COUNT=3\r\n", "1207 1208 1209 1210 1214 1215"},
		"monthly":     {"RRULE:FREQ=MONTHLY;COUNT=2\r\n", "1207 1208 0107 0108"},
		"one skipped": {"RRULE:FREQ=WEEKLY;COUNT=3\r\nEXDATE;VALUE=DATE:20261214\r\n", "1207 1208 1221 1222"},
	} {
		got, err := parseICal(event(c.rule), rruleNow)
		if err != nil {
			t.Fatal(err)
		}
		var days []string
		for _, d := range got {
			days = append(days, d.Format("0102"))
		}
		if s := strings.Join(days, " "); s != c.want {
			t.Errorf("%s: got %q, want %q", name, s, c.want)
		}
	}
}

func TestAnEndlessRuleStopsAtTheImportWindow(t *testing.T) {
	got, err := parseICal(event("RRULE:FREQ=DAILY\r\n"), rruleNow)
	if err != nil {
		t.Fatal(err)
	}
	if last := got[len(got)-1]; last.After(rruleNow.AddDate(0, 0, importDays+3)) || len(got) < importDays-10 {
		t.Fatalf("%d nights, last %v", len(got), last)
	}
}
