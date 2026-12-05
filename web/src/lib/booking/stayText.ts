import { dateFormat } from '#lib/format.ts';
import { has, t } from '#lib/i18n.ts';

const day = (iso: string) => new Date(iso + 'T00:00:00Z');
const count = (key: string, n: number) => t(`${key}.${n === 1 ? 'one' : 'many'}`, { n });

/** "Dec 3 – 5 (2 nights)", with the range from the language's own date format. */
export const stayText = (from: string, to: string, nights: number) =>
	`${dateFormat({ month: 'short', day: 'numeric', timeZone: 'UTC' }).formatRange(day(from), day(to))} (${count('panel.nights', nights)})`;

export const guestsText = (adults: number, children: number) =>
	[count('panel.adults', adults), ...(children ? [count('panel.children', children)] : [])].join(', ');

/** How a booking arrived, in the staff language; a name with no entry (a booking site) stays as typed. */
// a channel key such as acme_travel reads as a name; a name typed by a person stays as it is
const typed = (source: string) => (/^[a-z0-9_]+$/.test(source) ? source.replace(/_/g, ' ').replace(/^./, (c) => c.toUpperCase()) : source);
export const sourceName = (source: string) => (has(`panel.from.${source}`) ? t(`panel.from.${source}`) : typed(source));
