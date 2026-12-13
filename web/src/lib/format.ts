import { locale } from './i18n.ts';
import { session } from './session.svelte.ts';

/** The one place that picks the language of dates and numbers: the staff language chosen in the menu. */
export const dateFormat = (options?: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(locale, options);
export const numberFormat = (options?: Intl.NumberFormatOptions) => new Intl.NumberFormat(locale, options);

/** A time as a short date and time, such as "Nov 22, 2026, 8:30 AM". Null reads as "Never". Without a zone it is the hotel's. */
export function formatWhen(iso: string | null, timeZone = session.timeZone || undefined): string {
	if (!iso) return 'Never';
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return iso;
	return dateFormat({ dateStyle: 'medium', timeStyle: 'short', timeZone }).format(date);
}

/** The calendar day of an instant in the hotel's zone, as "YYYY-MM-DD". An ISO string starts with the UTC day, which can be yesterday. */
export const hotelDay = (iso: string) => new Date(iso).toLocaleDateString('en-CA', { timeZone: session.timeZone || undefined });

/** A 24-hour time in the hotel's zone, such as "18:50". */
export const hotelClock = (iso: string) => new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit', timeZone: session.timeZone || undefined });

/** The weekday and time in the hotel's own zone, such as "Mon 3:30 AM". The zone is the hotel's, never the browser's. */
export function formatClock(at: Date, timeZone?: string): string {
	return dateFormat({ weekday: 'short', hour: 'numeric', minute: '2-digit', timeZone }).format(at).replace(',', '');
}

/** A time of day in the hotel's zone, such as "3:47 AM", in the same style as the header clock. Every screen shows times through this. */
export const formatTime = (at: Date, timeZone?: string): string => dateFormat({ hour: 'numeric', minute: '2-digit', timeZone: timeZone || undefined }).format(at);

/** "12" or "12,5" as basis points; null when it is not a percent from 0 to 100. */
export const toBp = (s: string): number | null => {
	const m = /^(\d{1,3})(?:[.,](\d{1,2}))?$/.exec(s.trim());
	const bp = m ? Number(m[1]) * 100 + Number((m[2] ?? '').padEnd(2, '0')) : NaN;
	return bp <= 10000 ? bp : null;
};
