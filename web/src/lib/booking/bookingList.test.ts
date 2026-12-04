import { expect, test } from 'vitest';
import { bookingsPath } from './bookingList.ts';

const base = { q: '', from: '', to: '', offset: 0 };

test('each status chip asks the API for exactly one status, and All asks for none', () => {
	const asked = (status: 'all' | 'confirmed' | 'checked_in' | 'checked_out' | 'cancelled') => new URLSearchParams(bookingsPath({ ...base, status }).split('?')[1]).get('status');
	expect(asked('all')).toBeNull();
	expect(asked('confirmed')).toBe('confirmed');
	expect(asked('checked_in')).toBe('checked_in');
	expect(asked('checked_out')).toBe('checked_out');
	expect(asked('cancelled')).toBe('cancelled');
});

test('a page asks for 25 bookings from the offset, with the search and dates', () => {
	expect(bookingsPath({ q: 'Ana & co', status: 'all', from: '2026-12-01', to: '2026-12-31', offset: 25 })).toBe('/api/reservations?limit=25&offset=25&q=Ana+%26+co&from=2026-12-01&to=2026-12-31');
});
