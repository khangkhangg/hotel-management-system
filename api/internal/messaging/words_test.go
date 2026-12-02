package messaging

import (
	"reflect"
	"slices"
	"testing"
)

func TestEveryLanguageHasTheMailWordsAndTheTwoBuiltInTexts(t *testing.T) {
	for _, l := range allLanguages {
		w := reflect.ValueOf(WordsFor(l))
		for i := 0; i < w.NumField(); i++ {
			if w.Field(i).String() == "" {
				t.Errorf("%s: the mail word %s is empty", l, w.Type().Field(i).Name)
			}
		}
		if OnPage(l) == "" {
			t.Errorf("%s: no words for where the door code is", l)
		}
		if l == "en" {
			continue
		}
		for _, kind := range []string{"booking_confirmation", "arrival_info"} {
			got, ok := translated[l][kind]
			if !ok {
				t.Errorf("%s: no built-in %s text", l, kind)
				continue
			}
			// a translation fills in the same booking words as the English text, or a guest would read a bare {word}
			for _, pair := range [][2]string{{got.subject, defaults[kind].subject}, {got.body, defaults[kind].body}} {
				a, b := fieldRe.FindAllString(pair[0], -1), fieldRe.FindAllString(pair[1], -1)
				slices.Sort(a)
				slices.Sort(b)
				for _, x := range a {
					if !slices.Contains(b, x) {
						t.Errorf("%s %s: %s is not a word of the English text", l, kind, x)
					}
				}
			}
		}
	}
}
