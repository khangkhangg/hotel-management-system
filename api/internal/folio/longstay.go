package folio

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotelpms/api/internal/audit"
	"hotelpms/api/internal/ids"
	"hotelpms/api/internal/longstay"
)

// A long stay is billed in periods of 30 nights from arrival.
const periodNights = 30

const cleaningFee = "Cleaning fee"

const day = "2006-01-02"

// A period the desk has issued to the guest keeps its lines. Later changes go on correction lines.
const issued = `('open', 'issued')`

type stayNight struct {
	date  time.Time
	price int64
}

// segment is a run of nights that share one VAT rate and the same stopped taxes.
type segment struct {
	from, to time.Time // first and last night
	price    int64
	vat      int
	stopped  []string // names of the taxes that no longer apply
	included int64
}

type longTerms struct {
	room               string
	arrival, departure time.Time
	dueDays, vat       int
	cleaningFee        int64
	agreementOn        *time.Time
	country, region    string
	vatPeriods         []vatRate
	byLength           []longstay.TaxRule // switched on, the most specific place first
	taxes              []taxRule
}

type vatRate struct {
	from, to time.Time
	percent  int
}

// place is where the stay's tax-by-nights rules come from, with the ones switched on.
func place(ctx context.Context, tx pgx.Tx, propertyID uuid.UUID) (active []longstay.TaxRule, err error) {
	var country, region string
	if err := tx.QueryRow(ctx, `select coalesce((select country from hotel_rules where property_id = p.id), ''), p.region from property p where p.id = $1`, propertyID).Scan(&country, &region); err != nil {
		return nil, err
	}
	all, err := longstay.TaxRules(ctx, tx, country, region)
	return slices.DeleteFunc(all, func(r longstay.TaxRule) bool { return !r.Active }), err
}

// stopped tells whether the tax of that name no longer applies to a night.
func (l *longTerms) stopped(name string, night time.Time) bool {
	i := slices.IndexFunc(l.byLength, func(r longstay.TaxRule) bool { return strings.EqualFold(r.TaxName, name) })
	if i < 0 {
		return false
	}
	r := l.byLength[i]
	after := l.arrival.AddDate(0, 0, r.Threshold)
	if r.Unit == "months" {
		after = l.arrival.AddDate(0, r.Threshold, 0)
	}
	// A stay no longer than the threshold never qualifies, and nights before the rule was switched on keep the tax.
	if !l.departure.After(after) || (r.ActiveFrom != nil && night.Format(day) < *r.ActiveFrom) {
		return false
	}
	return r.Refund || !night.Before(after) || (r.Agreement && l.agreementOn != nil && !night.Before(*l.agreementOn))
}

// segments cuts nights, in date order, wherever the VAT rate or a stopped tax changes.
func (l *longTerms) segments(nights []stayNight) (out []segment) {
	for _, n := range nights {
		s := segment{from: n.date, to: n.date, price: n.price, vat: l.vat}
		for _, p := range l.vatPeriods {
			if !n.date.Before(p.from) && !n.date.After(p.to) {
				s.vat = p.percent
			}
		}
		for _, r := range l.taxes {
			if l.stopped(r.name, n.date) {
				s.stopped = append(s.stopped, r.name)
			}
		}
		if last := len(out) - 1; last >= 0 && out[last].vat == s.vat && slices.Equal(out[last].stopped, s.stopped) && out[last].to.AddDate(0, 0, 1).Equal(n.date) {
			out[last].to, out[last].price = n.date, out[last].price+n.price
			continue
		}
		out = append(out, s)
	}
	for i := range out {
		s := &out[i]
		var inclusive int64
		for _, r := range l.taxes {
			if r.inclusive && !slices.Contains(s.stopped, r.name) {
				inclusive += r.p100
			}
		}
		if inclusive > 0 {
			s.included = s.price - (s.price*10000*2+(10000+inclusive))/(2*(10000+inclusive))
		}
	}
	return out
}

// onTop is each tax added to the price of these segments, in the order of the hotel's rules.
func (l *longTerms) onTop(segs []segment) []int64 {
	out := make([]int64, len(l.taxes))
	for i, r := range l.taxes {
		var net int64
		for _, s := range segs {
			if !slices.Contains(s.stopped, r.name) {
				net += s.price - s.included
			}
		}
		if !r.inclusive {
			out[i] = (net*r.p100*2 + 10000) / 20000
		}
	}
	return out
}

func loadLong(ctx context.Context, tx pgx.Tx, propertyID, reservationID uuid.UUID, taxes []taxRule) (*longTerms, []stayNight, error) {
	l := &longTerms{taxes: taxes}
	err := tx.QueryRow(ctx, `select due_days, agreement_on, cleaning_fee from long_stay where reservation_id = $1`, reservationID).Scan(&l.dueDays, &l.agreementOn, &l.cleaningFee)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	// A long stay has one room.
	if err := tx.QueryRow(ctx, `select t.name, lower(rr.stay), upper(rr.stay), p.vat_percent from reservation_room rr join room_type t on t.id = rr.room_type_id
		join property p on p.id = $2 where rr.reservation_id = $1 order by rr.active desc, rr.id limit 1`, reservationID, propertyID).Scan(&l.room, &l.arrival, &l.departure, &l.vat); err != nil {
		return nil, nil, err
	}
	if l.byLength, err = place(ctx, tx, propertyID); err != nil {
		return nil, nil, err
	}
	rows, err := tx.Query(ctx, `select from_date, to_date, percent from vat_period where property_id = $1 order by from_date`, propertyID)
	if err != nil {
		return nil, nil, err
	}
	var v vatRate
	if _, err := pgx.ForEachRow(rows, []any{&v.from, &v.to, &v.percent}, func() error {
		l.vatPeriods = append(l.vatPeriods, v)
		return nil
	}); err != nil {
		return nil, nil, err
	}
	rows, err = tx.Query(ctx, `select n.date, n.price from reservation_night n join reservation_room rr on rr.id = n.reservation_room_id where rr.reservation_id = $1 order by n.date`, reservationID)
	if err != nil {
		return nil, nil, err
	}
	var nights []stayNight
	var n stayNight
	_, err = pgx.ForEachRow(rows, []any{&n.date, &n.price}, func() error {
		nights = append(nights, n)
		return nil
	})
	// A guest who left early still pays to the last night, so the tax rules read the stay to there.
	if n := len(nights); n > 0 && nights[n-1].date.AddDate(0, 0, 1).After(l.departure) {
		l.departure = nights[n-1].date.AddDate(0, 0, 1)
	}
	return l, nights, err
}

type period struct {
	id       uuid.UUID
	seq      int
	from, to time.Time // to is the day after the last night
}

// syncLong brings the periods and their lines up to date with the stay. Issued periods stay as they are.
func syncLong(ctx context.Context, tx pgx.Tx, orgID, folioID, reservationID uuid.UUID, l *longTerms, nights []stayNight, now time.Time) error {
	if _, err := tx.Exec(ctx, `delete from folio_line where folio_id = $1 and auto
		and (billing_period_id is null or billing_period_id not in (select id from billing_period where reservation_id = $2 and status in `+issued+`))`, folioID, reservationID); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `select id, seq, lower(period), upper(period) from billing_period where reservation_id = $1 and status in `+issued+` order by period`, reservationID)
	if err != nil {
		return err
	}
	var frozen []period
	var p period
	if _, err := pgx.ForEachRow(rows, []any{&p.id, &p.seq, &p.from, &p.to}, func() error {
		frozen = append(frozen, p)
		return nil
	}); err != nil {
		return err
	}

	// The nights no issued period covers, grouped by their 30 night period.
	var groups [][]stayNight
	last := -1
	for _, n := range nights {
		if slices.ContainsFunc(frozen, func(p period) bool { return !n.date.Before(p.from) && n.date.Before(p.to) }) {
			last = -1
			continue
		}
		k := int(n.date.Sub(l.arrival).Hours()/24) / periodNights
		if k != last {
			groups, last = append(groups, nil), k
		}
		groups[len(groups)-1] = append(groups[len(groups)-1], n)
	}

	line := func(periodID *uuid.UUID, kind, text string, price, included int64, first, lastNight *time.Time) error {
		_, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, billing_period_id, kind, description, unit_price, tax_included, auto, night, period_to, created_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8, true, $9, $10, $11)`, ids.New(), orgID, folioID, periodID, kind, text, price, included, first, lastNight, now)
		return err
	}
	span := func(from, to time.Time) string { return from.Format(day) + " to " + to.Format(day) }

	used := []int{}
	for _, p := range frozen {
		used = append(used, p.seq)
	}
	seq := 0
	for _, g := range groups {
		for seq++; slices.ContainsFunc(frozen, func(p period) bool { return p.seq == seq }); seq++ {
		}
		used = append(used, seq)
		first, lastNight := g[0].date, g[len(g)-1].date
		var rent int64
		for _, n := range g {
			rent += n.price
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `insert into billing_period (id, organization_id, reservation_id, folio_id, seq, period, due_on, rent)
			values ($1, $2, $3, $4, $5, daterange($6, $7), $8, $9)
			on conflict (reservation_id, seq) do update set period = excluded.period, due_on = excluded.due_on, rent = excluded.rent,
				status = case when billing_period.status = 'void' then 'upcoming' else billing_period.status end
			returning id`, ids.New(), orgID, reservationID, folioID, seq, first, lastNight.AddDate(0, 0, 1), first.AddDate(0, 0, l.dueDays), rent).Scan(&id); err != nil {
			return err
		}
		// Once only: a sent first month keeps its line, and an unsent one is rebuilt.
		if l.cleaningFee > 0 && first.Equal(l.arrival) {
			if err := line(&id, "adjustment", cleaningFee, l.cleaningFee, 0, nil, nil); err != nil {
				return err
			}
		}
		segs := l.segments(g)
		for _, s := range segs {
			if err := line(&id, "room", l.room+", "+span(s.from, s.to), s.price, s.included, &s.from, &s.to); err != nil {
				return err
			}
		}
		for i, amount := range l.onTop(segs) {
			if amount == 0 {
				continue
			}
			if err := line(&id, "tax", fmt.Sprintf("%s %s%%", l.taxes[i].name, trimPercent(l.taxes[i].p100)), amount, 0, nil, nil); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `update billing_period set status = 'void' where reservation_id = $1 and status in ('upcoming', 'draft') and seq <> all($2)`, reservationID, used); err != nil {
		return err
	}
	// A dropped month gives its meter and monthly lines back, so the bill that now covers them can take them.
	if _, err := tx.Exec(ctx, `delete from folio_line where (meter_reading_id is not null or recurring_charge_id is not null) and billing_period_id in (select id from billing_period where reservation_id = $1 and status = 'void')`, reservationID); err != nil {
		return err
	}

	// What an issued period should cost now, less what its lines already say.
	for _, p := range frozen {
		var inside []stayNight
		for _, n := range nights {
			if !n.date.Before(p.from) && n.date.Before(p.to) {
				inside = append(inside, n)
			}
		}
		segs := l.segments(inside)
		var room, included, tax int64
		for _, s := range segs {
			room, included = room+s.price, included+s.included
		}
		for _, amount := range l.onTop(segs) {
			tax += amount
		}
		var wasRoom, wasIncluded, wasTax int64
		if err := tx.QueryRow(ctx, `select coalesce(sum(unit_price) filter (where kind = 'room'), 0)::bigint, coalesce(sum(tax_included), 0)::bigint,
			coalesce(sum(unit_price) filter (where kind = 'tax'), 0)::bigint from folio_line where billing_period_id = $1`, p.id).Scan(&wasRoom, &wasIncluded, &wasTax); err != nil {
			return err
		}
		text := span(p.from, p.to.AddDate(0, 0, -1))
		if room != wasRoom || included != wasIncluded {
			if err := line(nil, "adjustment", "Correction, "+text, room-wasRoom, included-wasIncluded, &p.from, nil); err != nil {
				return err
			}
		}
		if tax != wasTax {
			if err := line(nil, "tax", "Tax correction, "+text, tax-wasTax, 0, nil, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

// cancelLong keeps the bills already sent and takes what they charged off again on later lines.
// Months not yet sent are voided with their lines.
func cancelLong(ctx context.Context, tx pgx.Tx, orgID, propertyID, folioID, reservationID uuid.UUID, l *longTerms, now time.Time) error {
	if err := syncLong(ctx, tx, orgID, folioID, reservationID, l, nil, now); err != nil {
		return err
	}
	var extras int64
	if err := tx.QueryRow(ctx, `select coalesce(sum(quantity * unit_price), 0)::bigint from folio_line where folio_id = $1 and recurring_charge_id is not null`, folioID).Scan(&extras); err != nil {
		return err
	}
	if extras != 0 {
		if _, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, kind, description, unit_price, auto, created_at)
			values ($1, $2, $3, 'extra', 'Correction, monthly extras', $4, true, $5)`, ids.New(), orgID, folioID, -extras, now); err != nil {
			return err
		}
	}
	// A stay called off gets its cleaning fee back.
	if _, err := tx.Exec(ctx, `insert into folio_line (id, organization_id, folio_id, kind, description, unit_price, auto, created_at)
		select $1, organization_id, folio_id, 'adjustment', 'Correction, cleaning fee', -unit_price, true, $4 from folio_line where folio_id = $2 and auto and description = $3`,
		ids.New(), folioID, cleaningFee, now); err != nil {
		return err
	}
	return syncExtraTax(ctx, tx, orgID, propertyID, folioID, reservationID, now)
}

// SetAgreement records the day a long stay's written agreement was filed, or clears it with nil.
func SetAgreement(ctx context.Context, tx pgx.Tx, orgID, propertyID, reservationID uuid.UUID, on *time.Time, now time.Time) error {
	tag, err := tx.Exec(ctx, `update long_stay l set agreement_on = $3 from reservation r where r.id = l.reservation_id and r.id = $1 and r.property_id = $2`, reservationID, propertyID, on)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, _, err := Ensure(ctx, tx, orgID, propertyID, reservationID, now); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{Action: "long_stay.agreement_saved", TargetType: "reservation", TargetID: reservationID, After: map[string]any{"on": on}})
}

type periodOut struct {
	ID         uuid.UUID  `json:"id"`
	Seq        int        `json:"seq"`
	From       string     `json:"from"`
	To         string     `json:"to"` // the last night
	DueOn      string     `json:"dueOn"`
	Status     string     `json:"status"`
	Total      int64      `json:"total"`    // its lines, tax included
	Rent       int64      `json:"rent"`     // a month, from the night prices
	Owed       int64      `json:"owed"`     // still to pay on this month and those before it
	LateFee    int64      `json:"lateFee"`  // zero once waived
	WaiverID   *uuid.UUID `json:"waiverId"` // the request that waits
	WaiverMine bool       `json:"waiverMine"`
	waiverBy   *uuid.UUID
}

type longOut struct {
	Periods         []periodOut `json:"periods"`
	CanWaive        bool        `json:"canWaive"`        // this role takes a late fee off without asking
	AgreementNeeded bool        `json:"agreementNeeded"` // a tax rule of this place reads a written agreement
	AgreementOn     *string     `json:"agreementOn"`
	Deposit         depositOut  `json:"deposit"`
	// The charges outside the monthly bills, which have an invoice of their own.
	OtherTotal int64 `json:"otherTotal"`
	OtherOwed  int64 `json:"otherOwed"`
	DueNow     int64 `json:"dueNow"` // what the guest owes today
}

// longView is the long stay part of a folio, or nil for a nightly stay.
func longView(ctx context.Context, tx pgx.Tx, propertyID, reservationID, folioID uuid.UUID) (*longOut, error) {
	out := &longOut{Periods: []periodOut{}}
	err := tx.QueryRow(ctx, `select agreement_on::text from long_stay where reservation_id = $1`, reservationID).Scan(&out.AgreementOn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if out.Deposit, err = depositView(ctx, tx, reservationID); err != nil {
		return nil, err
	}
	rules, err := place(ctx, tx, propertyID)
	if err != nil {
		return nil, err
	}
	out.AgreementNeeded = slices.ContainsFunc(rules, func(r longstay.TaxRule) bool { return r.Agreement })
	rows, err := tx.Query(ctx, `select p.id, p.seq, lower(p.period)::text, (upper(p.period) - 1)::text, p.due_on::text, p.status,
		coalesce((select (sum(n.price)::bigint * 30 + count(*) / 2) / count(*) from (select rn.price from reservation_night rn join reservation_room rr on rr.id = rn.reservation_room_id
				where rr.reservation_id = $1 and rr.active and rn.date >= lower(p.period) order by rn.date limit 30) n), 0)::bigint,
		coalesce((select sum(quantity * unit_price) from folio_line where billing_period_id = p.id), 0)::bigint,
			case when w.status = 'approved' then 0 else coalesce((select unit_price from folio_line where id = p.late_fee_line_id), 0) end,
			case when w.status = 'pending' then w.id end, case when w.status = 'pending' then w.requested_by end
		from billing_period p left join late_fee_waiver w on w.billing_period_id = p.id and w.status in ('pending', 'approved')
		where p.reservation_id = $1 and p.status <> 'void' order by p.period`, reservationID)
	if err != nil {
		return nil, err
	}
	var p periodOut
	_, err = pgx.ForEachRow(rows, []any{&p.ID, &p.Seq, &p.From, &p.To, &p.DueOn, &p.Status, &p.Rent, &p.Total, &p.LateFee, &p.WaiverID, &p.waiverBy}, func() error {
		out.Periods = append(out.Periods, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for i, m := range out.Periods {
		if m.Status == "open" || m.Status == "issued" {
			out.Periods[i].Owed, err = Owed(ctx, tx, folioID, &m.ID)
		} else {
			out.Periods[i].Owed, err = owedAhead(ctx, tx, folioID, m.ID)
		}
		if err != nil {
			return nil, err
		}
	}
	if err := tx.QueryRow(ctx, `select coalesce(sum(quantity * unit_price), 0)::bigint from folio_line where folio_id = $1 and billing_period_id is null`, folioID).Scan(&out.OtherTotal); err != nil {
		return nil, err
	}
	out.OtherOwed, err = Owed(ctx, tx, folioID, nil)
	return out, err
}

// Owed is what must still be paid before a month, or the other charges, can be invoiced.
func Owed(ctx context.Context, tx pgx.Tx, folioID uuid.UUID, month *uuid.UUID) (int64, error) {
	return longstay.Owed(ctx, tx, folioID, month)
}

// owedAhead is Owed for a month not sent yet: it reads paid only when money also covers it and every bill before it.
func owedAhead(ctx context.Context, tx pgx.Tx, folioID, month uuid.UUID) (owed int64, err error) {
	err = tx.QueryRow(ctx, `select
		coalesce((select sum(l.quantity * l.unit_price) from folio_line l left join billing_period b on b.id = l.billing_period_id
		          where l.folio_id = $1 and (l.billing_period_id is null or b.status in ('open', 'issued')
		          or (b.status <> 'void' and (b.due_on, b.seq) <= (select due_on, seq from billing_period where id = $2)))), 0)
		- coalesce((select sum(amount) from payment where folio_id = $1 and purpose = 'stay'), 0)
		+ coalesce((select sum(r.amount) from refund r join payment p on p.id = r.payment_id where p.folio_id = $1 and p.purpose = 'stay' and r.status = 'done'), 0)`,
		folioID, month).Scan(&owed)
	return owed, err
}
