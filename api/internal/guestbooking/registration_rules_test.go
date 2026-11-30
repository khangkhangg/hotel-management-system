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

func TestRegistrationFormFollowsTheHotelCountry(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	keeper := h.w.Member(h.w.OrgA, h.prop, "housekeeping")
	keeper.Do("GET", "/api/registration/form", h.prop, "").Want(t, 403)

	got := desk.Do("GET", "/api/registration/form", h.prop, "").Want(t, 200, `"country":""`, `"visaType"`, `"other"`).Body
	if strings.Contains(got, `"required":["entryDate"`) {
		t.Fatalf("a hotel without a country pack needs no entry date: %s", got)
	}

	setCountry(t, h, "BR")
	got = desk.Do("GET", "/api/registration/form", h.prop, "").Want(t, 200, `"country":"BR"`, `"purposeOfStay"`).Body
	if strings.Contains(got, `"visaType"`) {
		t.Fatalf("the Brazil form has no visa fields: %s", got)
	}

	setCountry(t, h, "XX")
	desk.Do("GET", "/api/registration/form", h.prop, "").Want(t, 200, `"country":""`, `"visaType"`)
}

func TestRegistrationRefusesAFieldTheCountryRequires(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := stayID(t, h, h.book(t, "hotel", "2026-12-10", "2026-12-12").Code)
	// VN needs the entry date and the port; IN needs the visa as well; SA the same as IN.
	for country, drop := range map[string]string{
		"VN": `"entryDate":"2026-12-09",`, "IN": `"visaType":"DN",`, "SA": `"portOfEntry":"Noi Bai",`,
	} {
		setCountry(t, h, country)
		desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, strings.Replace(reg(""), drop, "", 1)).Want(t, 400, "missing_field")
		desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, reg("")).Want(t, 200)
	}
	// A document the country does not take is refused.
	setCountry(t, h, "MX")
	desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, strings.Replace(reg(""), `"passport"`, `"id_card"`, 1)).Want(t, 400, "missing_field")
}

func TestOnlineRegistrationAnswersWithTheCountryForm(t *testing.T) {
	h := newHotel(t, 1)
	setCountry(t, h, "IN")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	tok := h.link(t, m.Code, "mai@hotel.com")
	h.w.Anon("GET", "/api/manage/"+tok+"/registration", "").Want(t, 200, `"country":"IN"`, `"visaExpiry"`)
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", strings.Replace(reg(""), `"visaExpiry":"2027-01-01",`, "", 1)).Want(t, 400, "missing_field")
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", reg("")).Want(t, 200)
}
