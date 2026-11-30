package guestbooking_test

import (
	"strings"
	"testing"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"

	"github.com/jackc/pgx/v5"
)

func setCountry(t *testing.T, h *hotel, country string) {
	t.Helper()
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `insert into hotel_rules (property_id, organization_id, country, vat_percent) values ($1, $2, $3, 10)
			on conflict (property_id) do update set country = excluded.country`, *h.prop, h.w.OrgA, country)
		return err
	}))
}

// A country without a checked pack gets the generic form, so unchecked field lists never refuse a guest.
func TestRegistrationFormFollowsTheCheckedCountry(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	keeper := h.w.Member(h.w.OrgA, h.prop, "housekeeping")
	keeper.Do("GET", "/api/registration/form", h.prop, "").Want(t, 403)

	for _, c := range []string{"", "IN", "BR", "MX", "SA", "US"} {
		if c != "" {
			setCountry(t, h, c)
		}
		got := desk.Do("GET", "/api/registration/form", h.prop, "").Want(t, 200, `"country":""`, `"visaType"`, `"id_card"`).Body
		if strings.Contains(got, `"documentNumber","entryDate"],"documents"`) {
			t.Fatalf("%q has no checked pack, so it needs no entry date: %s", c, got)
		}
	}
	setCountry(t, h, "VN")
	desk.Do("GET", "/api/registration/form", h.prop, "").Want(t, 200, `"country":"VN"`, `"documentNumber","entryDate","portOfEntry"]`)
}

func TestRegistrationRefusesAFieldVietnamRequires(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := stayID(t, h, h.book(t, "hotel", "2026-12-10", "2026-12-12").Code)
	noDate := strings.Replace(reg(""), `"entryDate":"2026-12-09",`, "", 1)
	setCountry(t, h, "VN")
	desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, noDate).Want(t, 400, "missing_field")
	setCountry(t, h, "IN")
	desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, noDate).Want(t, 200)
}

func TestOnlineRegistrationAnswersWithTheCountryForm(t *testing.T) {
	h := newHotel(t, 1)
	setCountry(t, h, "VN")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	tok := h.link(t, m.Code, "mai@hotel.com")
	h.w.Anon("GET", "/api/manage/"+tok+"/registration", "").Want(t, 200, `"country":"VN"`, `"portOfEntry"`)
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", strings.Replace(reg(""), `"portOfEntry":"Noi Bai",`, "", 1)).Want(t, 400, "missing_field")
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", reg("")).Want(t, 200)
}
