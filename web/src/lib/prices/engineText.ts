import { dateFormat } from '#lib/format.ts';
import { t } from '#lib/i18n.ts';

// The price engines store English sentences, so the screens translate the known ones; season names pass through.
const known: [RegExp, string][] = [
	[/^Occupancy is (?<occ>\d+) percent, so the price goes up (?<pct>\d+) percent\.$/, 'occupancyUp'],
	[/^Occupancy is (?<occ>\d+) percent, so the price goes down (?<pct>\d+) percent\.$/, 'occupancyDown'],
	[/^The competitors you entered charge about (?<price>.+), so the price moves 30 percent of the way there\.$/, 'competitors'],
	[/^The ceiling you set is (?<price>.+), so the price stops there\.$/, 'ceilingStop'],
	[/^The floor you set is (?<price>.+), so the price stops there\.$/, 'floorStop'],
	[/^Season$/, 'season'],
	[/^Recent bookings$/, 'recent'],
	[/^Same weekday$/, 'weekday'],
	[/^Lead time$/, 'leadTime'],
	[/^Rivals$/, 'rivals'],
	[/^Limit$/, 'limit'],
	[/^Last-minute gap$/, 'gap'],
	[/^Sold-out (?<day>\w+day)s$/, 'soldOutPart'],
	[/^(?<n>\d+) in the last 7 days$/, 'inWeek'],
	[/^usually (?<n>\d+)$/, 'usually'],
	[/^(?<n>\d+) of the last 4 (?<day>\w+day)s sold out$/, 'soldOut'],
	[/^tonight$/, 'tonight'],
	[/^1 day out$/, 'oneDay'],
	[/^(?<n>\d+) days out$/, 'days'],
	[/^(?<free>\d+) of (?<total>\d+) rooms still free$/, 'free'],
	[/^charge (?<price>.+)$/, 'charge'],
	[/^your rule adds (?<pct>-?\d+) percent$/, 'rule'],
	[/^wanted (?<price>.+)$/, 'wanted'],
	[/^Above ceiling (?<price>.+)$/, 'aboveCeiling'],
	[/^Below floor (?<price>.+)$/, 'belowFloor'],
	[/^No ceiling set$/, 'noCeiling'],
	[/^No floor or ceiling set$/, 'noLimits'],
	[/^More than (?<pct>\d+) percent in one night$/, 'bigStep']
];

// 2026-01-04 is a Sunday.
const days = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
const dayName = (english: string) => dateFormat({ weekday: 'long', timeZone: 'UTC' }).format(new Date(Date.UTC(2026, 0, 4 + days.indexOf(english))));

export function engineText(text: string): string {
	for (const [pattern, key] of known) {
		const m = pattern.exec(text);
		if (m) return t(`why.${key}`, { ...m.groups, ...(m.groups?.day ? { day: dayName(m.groups.day) } : {}) });
	}
	return text;
}
