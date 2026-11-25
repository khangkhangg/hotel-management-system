package channels_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"hotelpms/api/internal/testkit"
)

type statusOut struct {
	Connected bool
	Provider  string
	State     string
	Message   string
	Fix       string
}

func (h *hotel) status(t *testing.T) statusOut {
	t.Helper()
	var s statusOut
	testkit.Must(t, json.Unmarshal([]byte(h.manager.Do("GET", "/api/channel/status", &h.w.A1, "").Want(t, 200).Body), &s))
	return s
}

func (h *hotel) syncLater(t *testing.T) {
	t.Helper()
	h.w.Advance(time.Minute)
	h.manager.Do("POST", "/api/channel/sync", &h.w.A1, "").Want(t, 200)
}

func TestTheChannelStatusSaysWhatFailedAndWhichFixToOffer(t *testing.T) {
	h := newHotel(t, 1)
	if s := h.status(t); s.Connected {
		t.Fatalf("no connection yet: %+v", s)
	}
	h.connect(t, "channel_manager", "fake", true)
	if s := h.status(t); !s.Connected || s.Provider != "fake" || s.State != "never" || s.Fix != "" {
		t.Fatalf("not synced yet: %+v", s)
	}
	h.syncLater(t)
	if s := h.status(t); s.State != "ok" || s.Message != "" || s.Fix != "" {
		t.Fatalf("after a good sync: %+v", s)
	}
	for _, c := range []struct{ err, fix string }{
		{"the price is below its minimum allowed", "price"},
		{"401 unauthorized", "credentials"},
		{"unknown room code R9", "mapping"},
		{"down", "retry"},
	} {
		h.fake.Fail = errors.New(c.err)
		h.syncLater(t)
		if s := h.status(t); s.State != "error" || s.Fix != c.fix || !strings.Contains(s.Message, c.err) {
			t.Fatalf("%q: %+v", c.err, s)
		}
	}
	h.fake.Fail = nil
	h.syncLater(t)
	if s := h.status(t); s.State != "ok" {
		t.Fatalf("a good sync clears the error: %+v", s)
	}
	h.connect(t, "channel_manager", "fake", false)
	if s := h.status(t); s.State != "off" {
		t.Fatalf("switched off: %+v", s)
	}
	h.desk.Do("GET", "/api/channel/status", &h.w.A1, "").Want(t, 403)
}
