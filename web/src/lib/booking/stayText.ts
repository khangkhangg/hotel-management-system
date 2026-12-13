import { dateFormat, numberFormat } from '#lib/format.ts';
import { formatDay } from './dates.ts';
import { has, t } from '#lib/i18n.ts';
import { channelName } from '#lib/risk/risk.ts';

const day = (iso: string) => new Date(iso + 'T00:00:00Z');
const count = (key: string, n: number) => t(`${key}.${n === 1 ? 'one' : 'many'}`, { n });

/** "Dec 3 – 5 (2 nights)", with the range from the language's own date format. */
export const stayText = (from: string, to: string, nights: number) => {
	const n = nights || Math.round((day(to).getTime() - day(from).getTime()) / 864e5);
	const range = dateFormat({ month: 'short', day: 'numeric', timeZone: 'UTC' }).formatRange(day(from), day(to));
	return n > 0 ? `${range} (${count('panel.nights', n)})` : range;
};

export const guestsText = (adults: number, children: number) =>
	[count('panel.adults', adults), ...(children ? [count('panel.children', children)] : [])].join(', ');

/** How a booking arrived, in the staff language; a name with no entry (a booking site) stays as typed. */
// a channel key such as acme_travel reads as a name; a name typed by a person stays as it is
const typed = (source: string) => (/^[a-z0-9_]+$/.test(source) ? channelName(source) : source);
export const sourceName = (source = '') => {
	const key = `panel.from.${source === 'website' ? 'booking_page' : source}`; // our own page is stored as website
	return has(key) ? t(key) : typed(source);
};

// The server writes meter lines in English, so they are read apart and worded again here.
export const meterText = (description: string) =>
	description.replace(/^(Electricity|Water), ([\d.]+) (\S+), read (\d{4}-\d{2}-\d{2})$/, (_, kind: string, used, unit, date) =>
		t('meters.line', { kind: t(`meters.kind.${kind.toLowerCase()}`), used: numberFormat({ maximumFractionDigits: 3 }).format(Number(used)), unit, date: formatDay(date) }));
