package messaging

import "testing"

func TestEveryGuestMailHasWordsInEveryLanguage(t *testing.T) {
	for locale := range words {
		if locale == "en" {
			continue
		}
		for kind := range defaults {
			if translated[locale][kind].body == "" {
				t.Errorf("%s has no %s mail", locale, kind)
			}
		}
		for key, en := range notes["en"] {
			if _, body := Note(locale, key, nil); body == en.body {
				t.Errorf("%s has no %s note", locale, key)
			}
		}
	}
}

func TestANoteFillsInTheBookingWords(t *testing.T) {
	if _, body := Note("xx", "request_declined", map[string]string{"hotel": "Lotus", "name": "Tour", "reason": "Rain."}); body != "Lotus: we cannot do Tour this time. Rain." {
		t.Fatal(body)
	}
}
