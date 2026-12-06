import { locale } from './i18n.ts';

/** The one place that picks the language of dates and numbers: the staff language chosen in the menu. */
export const dateFormat = (options?: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(locale, options);
export const numberFormat = (options?: Intl.NumberFormatOptions) => new Intl.NumberFormat(locale, options);

/** A time as a short date and time, such as "Nov 22, 2026, 8:30 AM". Null reads as "Never". */
export function formatWhen(iso: string | null, timeZone?: string): string {
	if (!iso) return 'Never';
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return iso;
	return dateFormat({ dateStyle: 'medium', timeStyle: 'short', timeZone }).format(date);
}

/** The weekday and time in the hotel's own zone, such as "Mon 3:30 AM". The zone is the hotel's, never the browser's. */
export function formatClock(at: Date, timeZone?: string): string {
	return dateFormat({ weekday: 'short', hour: 'numeric', minute: '2-digit', timeZone }).format(at).replace(',', '');
}

/** A time of day in the hotel's zone, such as "3:47 AM", in the same style as the header clock. Every screen shows times through this. */
export const formatTime = (at: Date, timeZone?: string): string => dateFormat({ hour: 'numeric', minute: '2-digit', timeZone: timeZone || undefined }).format(at);
