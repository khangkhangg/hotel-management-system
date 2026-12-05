// The staff schedule's numbers and times. Times are minutes from midnight; the day track runs 06 to 22.
import { addDays } from './booking/dates.ts';
import { locale, t } from './i18n.ts';

const DAY_START = 360;
const DAY_END = 1320;

export const hours = (minutes: number) => `${Math.round((minutes / 60) * 10) / 10} h`;

const two = (n: number) => String(n).padStart(2, '0');

export const clock = (minute: number) => two(Math.floor(minute / 60)) + (minute % 60 ? `:${two(minute % 60)}` : '');

const clockFull = (minute: number) => `${two(Math.floor(minute / 60))}:${two(minute % 60)}`;
export const span = (start: number, end: number) => t('schedule.span', { from: clockFull(start), to: clockFull(end) });

/** Where a stretch sits on the 06 to 22 track, in percent. */
export function place(start: number, end: number) {
	const from = Math.max(start, DAY_START);
	const to = Math.min(end, DAY_END);
	const width = DAY_END - DAY_START;
	return { start: ((from - DAY_START) / width) * 100, size: (Math.max(0, to - from) / width) * 100 };
}

const weekdayIndex = (date: string) => (new Date(date + 'T00:00:00Z').getUTCDay() + 6) % 7;

export const mondayOf = (date: string) => addDays(date, -weekdayIndex(date));

export const nextMonday = (date: string) => addDays(mondayOf(date), 7);

// Weekday and date in the staff language: "Mon 30 Nov" in English.
const dayFormat = () => new Intl.DateTimeFormat(locale === 'en' ? 'en-GB' : locale === 'zh-Hans' ? 'zh-CN' : locale, { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' });
export const dayParts = (date: string) => {
	const parts = dayFormat().formatToParts(new Date(date + 'T00:00:00Z'));
	const of = (type: string) => parts.find((x) => x.type === type)?.value ?? '';
	return { weekday: of('weekday'), number: of('day') };
};
export const weekDay = (date: string) => dayFormat().format(new Date(date + 'T00:00:00Z')).replace(',', '');
