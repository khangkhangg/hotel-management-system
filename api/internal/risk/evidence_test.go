package risk_test

import (
	"encoding/json"
	"strings"
	"testing"

	"hotelpms/api/internal/testkit"
)

func TestAskingTheGuestToConfirmCanAlsoGoByEmail(t *testing.T) {
	h := newHotel(t)
	res := h.flagged(t, "high")
	h.mgr.Do("POST", "/api/risk/"+res+"/ask", &h.prop, `{"text":"Please reply and show your card"}`).Want(t, 204)
	if n := len(h.w.Mail.Sent()); n != 0 {
		t.Fatalf("%d mails without the email choice", n)
	}
	h.mgr.Do("POST", "/api/risk/"+res+"/ask", &h.prop, `{"text":"Please reply and show your card","email":true}`).Want(t, 204)
	sent := h.w.Mail.Sent()
	if len(sent) != 1 || sent[0].To != "mai@hotel.com" || !strings.Contains(sent[0].Text, "show your card") {
		t.Fatalf("wrong mail: %+v", sent)
	}
}

func TestTheQueueShowsTheChannelAndAmountOfEachBooking(t *testing.T) {
	h := newHotel(t)
	h.flagged(t, "high")
	var q []struct {
		Channel  string `json:"channel"`
		Total    int64  `json:"total"`
		Currency string `json:"currency"`
	}
	testkit.Must(t, json.Unmarshal([]byte(h.mgr.Do("GET", "/api/risk", &h.prop, "").Want(t, 200).Body), &q))
	if len(q) != 1 || q[0].Channel != "direct" || q[0].Total <= 0 || len(q[0].Currency) != 3 {
		t.Fatalf("no evidence on the booking: %+v", q)
	}
}
