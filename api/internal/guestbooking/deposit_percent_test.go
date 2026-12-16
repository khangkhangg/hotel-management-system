package guestbooking_test

import (
	"fmt"
	"strings"
	"testing"

	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/testkit"
)

func TestDepositShareRoundsToTheSmallestUnit(t *testing.T) {
	for _, c := range []struct {
		total   int64
		percent int
		want    int64
	}{{20000, 0, 0}, {20000, 30, 6000}, {1001, 50, 501}, {1000, 100, 1000}, {333, 33, 110}} {
		if got := folio.DepositShare(c.total, c.percent); got != c.want {
			t.Errorf("%d at %d%%: got %d, want %d", c.total, c.percent, got, c.want)
		}
	}
}

func TestTheDepositPercentIsKeptAndChecked(t *testing.T) {
	h := newHotel(t, 1)
	put := func(body string) testkit.Reply {
		return h.owner.Do("PUT", "/api/payment-types/bank_transfer", h.prop, body)
	}
	put(`{"enabled":true,"holdHours":24,"depositPercent":101}`).Want(t, 400)
	put(`{"enabled":true,"holdHours":24,"depositPercent":-1}`).Want(t, 400)
	put(`{"enabled":true,"holdHours":24,"depositPercent":30}`).Want(t, 204)
	put(`{"enabled":true,"holdHours":12}`).Want(t, 204) // the welcome step does not send the percent, so it stays
	h.owner.Do("GET", "/api/payment-types", h.prop, "").Want(t, 200, `"depositPercent":30`)
}

func TestAGuestSendsOnlyTheDepositByBankTransfer(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("PUT", "/api/payment-types/bank_transfer", h.prop, `{"enabled":true,"holdHours":24,"bankDetails":"IBAN 123","depositPercent":30}`).Want(t, 204)
	b := h.book(t, "bank_transfer", "2026-12-10", "2026-12-12")
	want := fmt.Sprintf(`"depositNow":%d`, (b.Total*30+50)/100)
	if b.DepositNow != (b.Total*30+50)/100 || b.DepositNow == 0 {
		t.Fatalf("booking says %d of %d", b.DepositNow, b.Total)
	}
	h.seen(t, "/api/public/a1/bookings/"+b.Code).Want(t, 200, want)
	h.deskConfirm(t, b.Code, 204)
	if got := h.row(t, `select amount::text from payment where method = 'bank_transfer' and folio_id = (select id from folio where reservation_id = (select id from reservation where code = $1))`, b.Code); got != fmt.Sprint(b.DepositNow) {
		t.Fatalf("the desk recorded %s, the guest sent %d", got, b.DepositNow)
	}
}

func TestWithoutADepositPercentTheGuestSendsTheWholeBill(t *testing.T) {
	h := newHotel(t, 1)
	b := h.book(t, "bank_transfer", "2026-12-10", "2026-12-12")
	r := h.seen(t, "/api/public/a1/bookings/"+b.Code).Want(t, 200)
	if b.DepositNow != 0 || strings.Contains(r.Body, "depositNow") {
		t.Fatalf("%d, %s", b.DepositNow, r.Body)
	}
}

func TestThePublicPageGivesTheBankDepositPercentForTheForm(t *testing.T) {
	h := newHotel(t, 1)
	h.owner.Do("PUT", "/api/payment-types/bank_transfer", h.prop, `{"enabled":true,"holdHours":24,"bankDetails":"IBAN 123","depositPercent":50}`).Want(t, 204)
	h.w.Anon("GET", "/api/public/a1", "").Want(t, 200, `"bankDeposit":50`)
}
