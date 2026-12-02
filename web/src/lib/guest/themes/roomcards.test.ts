// Every theme shows a room the same way: a photo strip, fact chips and a per-night price breakdown.
import { render } from '@testing-library/svelte';
import { describe, expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from './fixtures.ts';
import { themes } from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const photos = [1, 2, 3].map((n) => ({ id: `p${n}`, caption: `View ${n}`, width: 1600, height: 1066 }));
const night = (d: string, amount: number) => ({ description: d, amount });
const f = {
	...full,
	info: { ...full.info, roomTypes: full.info.roomTypes.map((t) => (t.id === 'deluxe' ? { ...t, photos } : t)) },
	quotes: { ...full.quotes, p1: { ...full.quotes.p1, lines: [night('Night one', 6000), night('Night two', 6000)] } }
};

describe.each(Object.values(themes))('$name room card', (theme) => {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-04'];
	b.quotes = f.quotes;
	b.searched = true;
	b.kind = 'hotel';
	const room = () => render(theme.Home, { b }).container.querySelector('[data-part="room"]')!;

	test('shows every photo in a swipe strip', () => {
		expect(room().querySelectorAll('[data-part="room-photos"] img')).toHaveLength(3);
	});

	test('shows bed, size and amenities as chips', () => {
		const chips = [...room().querySelectorAll('[data-part="room-facts"] li')].map((li) => li.textContent);
		expect(chips).toContain('1 king bed');
		expect(chips).toContain('24 m²');
		expect(chips).toContain('Wi-Fi');
	});

	test('lists the price of each night', () => {
		const rows = [...room().querySelectorAll('[data-part="breakdown"] li')].map((li) => li.textContent);
		expect(rows).toHaveLength(2);
		expect(rows[0]).toContain('Night one');
	});
});
