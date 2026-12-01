import type { Booking } from '../../booking.svelte.ts';

const date = (iso: string) => new Date(`${iso}T00:00:00Z`);
const format = (b: Booking, options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(b.locale, { ...options, timeZone: 'UTC' });

export const day = (b: Booking, iso: string): string => (iso ? format(b, { weekday: 'short', day: 'numeric', month: 'short' }).format(date(iso)) : '');
export const range = (b: Booking): string => (b.nights > 0 ? format(b, { day: 'numeric', month: 'short' }).formatRange(date(b.from), date(b.to)) : b.t('guest.chooseDates'));
export const party = (b: Booking): string =>
	[`${b.t('guest.adults')} ${b.adults}`, +b.children > 0 ? `${b.t('guest.children')} ${b.children}` : '', `${b.t('guest.rooms')} ${b.rooms}`].filter(Boolean).join(' · ');
