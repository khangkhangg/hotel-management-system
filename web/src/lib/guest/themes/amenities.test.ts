// Owners store room amenities under their English name; guests read them in their own language.
import { render } from '@testing-library/svelte';
import { describe, expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from './fixtures.ts';
import { themes } from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const info = { ...full.info, roomTypes: full.info.roomTypes.map((t) => ({ ...t, amenities: ['Wi-Fi', 'Air conditioning', 'Rooftop bar'] })) };

describe('room amenity names', () => {
	test('a stored English name is read through the guest language, and a name without a translation stays as typed', () => {
		const b = createBooking(() => info, 'a1', { preview: false });
		b.locale = 'es';
		expect(b.amenity('Air conditioning')).toBe('Aire acondicionado');
		expect(b.amenity('Rooftop bar')).toBe('Rooftop bar');
	});

	describe.each(Object.values(themes))('$name', (theme) => {
		test('room chips and details print the translated names', () => {
			const b = createBooking(() => info, 'a1', { preview: false });
			b.locale = 'es';
			[b.from, b.to] = ['2026-12-02', '2026-12-04'];
			b.quotes = full.quotes;
			b.searched = true;
			b.kind = 'hotel';
			const text = render(theme.Home, { b }).container.textContent ?? '';
			expect(text).toContain('Aire acondicionado');
			expect(text).not.toContain('Air conditioning');
		});
	});
});
