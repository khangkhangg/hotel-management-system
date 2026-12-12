import { render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import { loadLocale, setLocale } from '#lib/i18n.ts';
import CalendarFilters from './CalendarFilters.svelte';

const mq = { matches: false, addEventListener() {}, removeEventListener() {} };
globalThis.matchMedia = (() => mq) as never;

test('the source filter names a booking channel as a person reads it, not as a slug', () => {
	const stay = (id: string, source: string) => ({ id, source, status: 'confirmed', roomTypeId: 'a', guestName: 'x' }) as never;
	render(CalendarFilters, { filter: {}, rooms: [], stays: [stay('1', 'booking_com'), stay('2', 'acme_travel')], shown: 2 });
	expect(screen.getByText('Booking.com')).toBeTruthy();
	expect(screen.getByText('Acme travel')).toBeTruthy();
	expect(screen.queryByText('booking com')).toBeNull();
});

test('the source filter reads in the staff language', async () => {
	await loadLocale('vi');
	setLocale('vi');
	const stay = (id: string, source: string) => ({ id, source, status: 'confirmed', roomTypeId: 'a', guestName: 'x' }) as never;
	render(CalendarFilters, { filter: {}, rooms: [], stays: [stay('1', 'direct'), stay('2', 'website')], shown: 2 });
	expect(screen.getByText('Trực tiếp')).toBeTruthy();
	expect(screen.getByText('Trang đặt phòng')).toBeTruthy();
	setLocale('en');
});
