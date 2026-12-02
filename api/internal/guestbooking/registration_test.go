package guestbooking_test

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/testkit"

	"github.com/jackc/pgx/v5"
)

func reg(extra string) string {
	return `{"fullName":"Anna Meyer","dateOfBirth":"1990-04-02","sex":"female","nationality":"DE","documentType":"passport","documentNumber":"C01X00T47","documentExpiry":"2031-01-01","visaType":"DN","visaExpiry":"2027-01-01","entryDate":"2026-12-09","portOfEntry":"Noi Bai","purposeOfStay":"tourism","arrivalTime":"15:30","requests":"Quiet room","signedName":"Anna Meyer"` + extra + `}`
}

func stayID(t *testing.T, h *hotel, code string) string {
	return h.row(t, `select id::text from reservation where code = $1`, code)
}

func TestTheDeskRegistersAForeignGuestAndOnlyTheDeskReadsIt(t *testing.T) {
	h := newHotel(t, 2)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	keeper := h.w.Member(h.w.OrgA, h.prop, "housekeeping")
	rev := h.w.Member(h.w.OrgA, h.prop, "revenue")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	id := stayID(t, h, m.Code)
	room := h.row(t, `select id::text from room where number = '101'`)
	desk.Do("POST", "/api/reservations/"+id+"/assign", h.prop, `{"roomId":"`+room+`"}`).Want(t, 204)

	desk.Do("GET", "/api/reservations/"+id+"/registration", h.prop, "").Want(t, 200, `{"people":[]}`)
	desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, reg("")).Want(t, 200, `"status":"verified"`)
	got := desk.Do("GET", "/api/reservations/"+id+"/registration", h.prop, "").Want(t, 200, `"documentNumber":"C01X00T47"`, `"room":"101"`, `"arrivalDate":"2026-12-10"`, `"departureDate":"2026-12-12"`)
	if strings.Contains(got.Body, "documentPhoto") {
		t.Fatal("no photo was sent")
	}
	for _, p := range []*testkit.Person{keeper, rev} {
		p.Do("GET", "/api/reservations/"+id+"/registration", h.prop, "").Want(t, 403)
		p.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, reg("")).Want(t, 403)
		p.Do("GET", "/api/registrations/export?from=2026-12-01&to=2026-12-31", h.prop, "").Want(t, 403)
	}
	desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, reg(`,"documentPhoto":"data:image/png;base64,`+tinyPNG+`"`)).Want(t, 200)
	desk.Do("GET", "/api/reservations/"+id+"/registration", h.prop, "").Want(t, 200, `"documentPhoto":"data:image/png;base64,`)
}

func TestARegistrationWithBadFieldsOrAPhotoThatIsNotASmallImageIsRefused(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	id := stayID(t, h, h.book(t, "hotel", "2026-12-10", "2026-12-12").Code)
	big := "data:image/png;base64," + base64.StdEncoding.EncodeToString(append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 2<<20)...))
	gif := "data:image/gif;base64," + base64.StdEncoding.EncodeToString([]byte("GIF89a......"))
	fake := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("not an image"))
	for _, bad := range []string{
		strings.Replace(reg(""), `"Anna Meyer","dateOfBirth"`, `"","dateOfBirth"`, 1),
		strings.Replace(reg(""), `"female"`, `"robot"`, 1),
		strings.Replace(reg(""), `1990-04-02`, `yesterday`, 1),
		strings.Replace(reg(""), `C01X00T47`, ``, 1),
		strings.Replace(reg(""), `15:30`, `late`, 1),
		reg(`,"documentPhoto":"` + big + `"`),
		reg(`,"documentPhoto":"` + gif + `"`),
		reg(`,"documentPhoto":"` + fake + `"`),
		reg(`,"unknown":1`),
	} {
		desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, bad).Want(t, 400)
	}
	desk.Do("GET", "/api/reservations/"+id+"/registration", h.prop, "").Want(t, 200, `{"people":[]}`)
}

func TestAGuestRegistersOnlineFromTheManageLinkAndTheDeskVerifiesIt(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	id := stayID(t, h, m.Code)
	tok := h.link(t, m.Code, "mai@hotel.com")

	h.w.Anon("GET", "/api/manage/"+tok+"/registration", "").Want(t, 200, `"status":""`)
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", reg("")).Want(t, 200, `"status":"received"`)
	h.w.Anon("GET", "/api/manage/"+tok+"/registration", "").Want(t, 200, `"status":"received"`)
	h.w.Anon("PUT", "/api/manage/nope/registration", reg("")).Want(t, 404)
	got := desk.Do("GET", "/api/reservations/"+id+"/registration", h.prop, "").Want(t, 200, `"status":"received"`, `"arrivalTime":"15:30"`)
	if strings.Contains(got.Body, "createdBy\":\"") {
		t.Fatalf("a guest is not a staff member: %s", got.Body)
	}
	// The link never returns the passport back.
	if r := h.w.Anon("GET", "/api/manage/"+tok+"/registration", ""); strings.Contains(r.Body, "C01X00T47") {
		t.Fatal("the link showed the document number")
	}

	desk.Do("PUT", "/api/reservations/"+id+"/registration", h.prop, reg("")).Want(t, 200, `"status":"verified"`)
	// Once the desk has checked it, the guest cannot change it.
	h.w.Anon("PUT", "/api/manage/"+tok+"/registration", reg("")).Want(t, 409, "already_verified")
}

func TestTheExportListsTheArrivalsOfThePeriodAsSafeCsvForOneProperty(t *testing.T) {
	h := newHotel(t, 2)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	mgr := h.w.Member(h.w.OrgA, h.prop, "manager")
	a := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	b := h.book(t, "hotel", "2026-12-28", "2026-12-30")
	desk.Do("PUT", "/api/reservations/"+stayID(t, h, a.Code)+"/registration", h.prop, strings.Replace(reg(""), `"Anna Meyer","dateOfBirth"`, `"=HYPERLINK(1)","dateOfBirth"`, 1)).Want(t, 200)
	desk.Do("PUT", "/api/reservations/"+stayID(t, h, b.Code)+"/registration", h.prop, reg("")).Want(t, 200)

	r := mgr.Do("GET", "/api/registrations/export?from=2026-12-01&to=2026-12-20", h.prop, "").Want(t, 200)
	lines := strings.Split(strings.TrimSpace(r.Body), "\n")
	if len(lines) != 2 {
		t.Fatalf("want a header and one stay, got %q", r.Body)
	}
	if want := "full name,date of birth,sex,nationality,document type,document number,document expiry,visa type,visa expiry,entry date,port of entry,purpose of stay,room,arrival date,departure date"; strings.TrimSpace(lines[0]) != want {
		t.Fatalf("columns: %q", lines[0])
	}
	if want := `'=HYPERLINK(1),1990-04-02,female,DE,passport,C01X00T47,2031-01-01,DN,2027-01-01,2026-12-09,Noi Bai,tourism,,2026-12-10,2026-12-12`; strings.TrimSpace(lines[1]) != want {
		t.Fatalf("row: %q", lines[1])
	}
	mgr.Do("GET", "/api/registrations/export?from=2026-12-01", h.prop, "").Want(t, 400)
	mgr.Do("GET", "/api/registrations/export?from=2026-12-31&to=2026-12-01", h.prop, "").Want(t, 400)
	other := h.w.Member(h.w.OrgA, nil, "owner").Do("GET", "/api/registrations/export?from=2026-12-01&to=2027-01-01", &h.w.A2, "").Want(t, 200)
	if strings.Count(other.Body, "\n") != 1 {
		t.Fatalf("another property's export holds only the header: %q", other.Body)
	}
}

func TestTheCalendarFlagsAForeignGuestWhoHasNotRegistered(t *testing.T) {
	h := newHotel(t, 2)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	other := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update guest set country = 'DE' where id = (select guest_id from reservation where code = $1)`, m.Code)
		return err
	}))
	cal := func() (flagged map[string]bool) {
		var out struct {
			Stays []struct {
				Code              string `json:"code"`
				NeedsRegistration bool   `json:"needsRegistration"`
			} `json:"stays"`
		}
		testkit.Must(t, json.Unmarshal([]byte(desk.Do("GET", "/api/calendar?from=2026-12-09&to=2026-12-13", h.prop, "").Want(t, 200).Body), &out))
		flagged = map[string]bool{}
		for _, s := range out.Stays {
			flagged[s.Code] = s.NeedsRegistration
		}
		return
	}
	// Both stays belong to one guest from Germany; a guest with no country is not flagged.
	if f := cal(); !f[m.Code] || !f[other.Code] {
		t.Fatalf("want both flagged, got %v", f)
	}
	desk.Do("PUT", "/api/reservations/"+stayID(t, h, m.Code)+"/registration", h.prop, reg("")).Want(t, 200)
	if f := cal(); f[m.Code] || !f[other.Code] {
		t.Fatalf("only the registered stay is cleared, got %v", f)
	}
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update guest set country = 'Vietnam'`)
		return err
	}))
	if f := cal(); f[other.Code] {
		t.Fatal("a Vietnamese guest needs no registration")
	}
	// The flag is Vietnam's rule, so a hotel in another country shows none.
	testkit.Must(t, db.WithOrg(testkit.Ctx, h.w.Pool, h.w.OrgA, func(tx pgx.Tx) error {
		_, err := tx.Exec(testkit.Ctx, `update guest set country = 'DE'`)
		return err
	}))
	setCountry(t, h, "US")
	if f := cal(); f[other.Code] {
		t.Fatal("a US hotel must not apply the Vietnam registration flag")
	}
	setCountry(t, h, "VN")
	if f := cal(); !f[other.Code] {
		t.Fatal("a Vietnam hotel still flags a foreign guest")
	}
}

func TestAVietnameseIdCardNeedsNoEntryDate(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	setCountry(t, h, "VN")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	url := "/api/reservations/" + stayID(t, h, m.Code) + "/registration"
	card := strings.NewReplacer(`"documentType":"passport"`, `"documentType":"id_card"`, `"entryDate":"2026-12-09","portOfEntry":"Noi Bai",`, "").Replace(reg(""))
	desk.Do("PUT", url, h.prop, card).Want(t, 200)
}

func TestAPassportInVietnamStillNeedsIt(t *testing.T) {
	h := newHotel(t, 1)
	desk := h.w.Member(h.w.OrgA, h.prop, "front_desk")
	setCountry(t, h, "VN")
	m := h.book(t, "hotel", "2026-12-10", "2026-12-12")
	url := "/api/reservations/" + stayID(t, h, m.Code) + "/registration"
	passport := strings.Replace(reg(""), `"entryDate":"2026-12-09","portOfEntry":"Noi Bai",`, "", 1)
	desk.Do("PUT", url, h.prop, passport).Want(t, 400, "missing_field")
}
