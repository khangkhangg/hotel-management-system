// A sold-out search shows the waitlist form in every theme, and it sits inside the notices block that each theme aligns to its search bar.
import { render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from './fixtures.ts';
import { themes } from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const sold = Object.fromEntries(Object.entries(full.quotes).map(([k, q]) => [k, { ...q, soldOut: true, free: 0 }]));

test.each(Object.values(themes))('$name shows the waitlist when every room is sold out', (theme) => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	b.quotes = sold;
	b.searched = true;
	b.kind = 'hotel';
	const box = render(theme.Home, { b }).container.querySelector('[data-part="notices"] section[aria-label="Sold out for these dates?"]');
	expect(box).not.toBeNull();
	expect(box!.querySelector('form')).not.toBeNull();
});

// A closed details hides its list, so the words must stand outside it.
test.each(Object.values(themes))('$name says a sold-out room is sold out without opening anything', (theme) => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	b.quotes = sold;
	b.searched = true;
	const root = render(theme.Home, { b }).container;
	const shown = [...root.querySelectorAll('[data-part="rooms"] *')].filter((e) => !e.children.length && /sold out/i.test(e.textContent ?? '') && !e.closest('details:not([open]) > :not(summary)'));
	expect(shown.length).toBeGreaterThan(0);
});
