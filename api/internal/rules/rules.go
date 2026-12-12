// Package rules holds the hotel rules that depend on the country: which country pack the hotel follows and its VAT.
// Cutoff and late fee stay in the folio package's check-out rules.
package rules

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/access"
	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/db"
	"hotelpms/api/internal/httpx"
)

type pack struct {
	Country  string `json:"country"`
	Verified bool   `json:"verified"`
}

// Checked says whether the country's legal rules were checked. Features that enforce law apply only then.
// shortcut: Vietnam is the only checked pack, add a country here when its rules are checked.
func Checked(country string) bool { return country == "VN" }

func isCountry(code string) bool {
	return len(code) == 2 && strings.Contains(iso3166, code)
}

// iso3166 is the ISO 3166-1 alpha-2 list (249 entries); CLDR also has codes such as EU, UN or AC that are not countries.
const iso3166 = "AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ " +
	"CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR " +
	"GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP " +
	"KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ " +
	"NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW " +
	"SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ " +
	"UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW"

// packs lists every country, because a hotel can be in any of them.
var packs = func() (all []pack) {
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			if c := string([]rune{a, b}); isCountry(c) {
				all = append(all, pack{c, Checked(c)})
			}
		}
	}
	return all
}()

type out struct {
	Country    string `json:"country"`
	VATPercent int    `json:"vatPercent"`
	Region     string `json:"region"`
	Packs      []pack `json:"packs"`
}

type handler struct{ httpx.Deps }

func Mount(mux *http.ServeMux, d httpx.Deps) {
	h := &handler{d}
	mux.HandleFunc("/api/rules", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet: httpx.Wrap(access.Require(d, access.UsersManage)(http.HandlerFunc(h.get))), // a manager reads the rules and asks the owner
		http.MethodPut: httpx.Wrap(access.Require(d, access.PaymentsConfigure)(http.HandlerFunc(h.put))),
	}))
	mux.HandleFunc("/api/rules/requests", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodGet:  httpx.Wrap(access.Require(d, access.UsersManage)(http.HandlerFunc(h.listRequests))),
		http.MethodPost: httpx.Wrap(access.Require(d, access.UsersManage)(http.HandlerFunc(h.ask))),
	}))
	mux.HandleFunc("/api/rules/requests/{id}", httpx.Methods(map[string]http.HandlerFunc{
		http.MethodPut: httpx.Wrap(access.Require(d, access.PaymentsConfigure)(http.HandlerFunc(h.answer))),
	}))
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	res := out{Packs: packs}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select coalesce(h.country, ''), p.vat_percent, p.region from property p
			left join hotel_rules h on h.property_id = p.id where p.id = $1`, a.PropertyID).Scan(&res.Country, &res.VATPercent, &res.Region)
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	a := access.ActorFrom(r.Context())
	var in struct {
		Country    string  `json:"country"`
		VATPercent int     `json:"vatPercent"`
		Region     *string `json:"region"` // left out keeps the region
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	switch {
	case in.Region != nil && len(strings.TrimSpace(*in.Region)) > 80:
		httpx.Error(w, http.StatusBadRequest, "bad_request", "A region is 80 characters or fewer.")
		return
	case !isCountry(in.Country) || in.VATPercent < 0 || in.VATPercent > 100:
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Choose a country from the list and a VAT between 0 and 100.")
		return
	}
	err := db.WithOrg(r.Context(), h.Pool, a.OrgID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into hotel_rules (property_id, organization_id, country, vat_percent) values ($1, $2, $3, $4)
			on conflict (property_id) do update set country = excluded.country, vat_percent = excluded.vat_percent`, a.PropertyID, a.OrgID, in.Country, in.VATPercent); err != nil {
			return err
		}
		// Bills and the guest site charge the property's rate, so this is the one the rules screen edits.
		if _, err := tx.Exec(r.Context(), `update property set vat_percent = $2 where id = $1`, a.PropertyID, in.VATPercent); err != nil {
			return err
		}
		if in.Region != nil {
			if _, err := tx.Exec(r.Context(), `update property set region = $2 where id = $1`, a.PropertyID, strings.TrimSpace(*in.Region)); err != nil {
				return err
			}
		}
		return audit.Record(r.Context(), tx, audit.Entry{Action: "rules.changed", TargetType: "property", TargetID: a.PropertyID, After: map[string]any{"country": in.Country, "vatPercent": in.VATPercent}})
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Something went wrong.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
