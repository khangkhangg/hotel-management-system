import { render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import { full, sparse, type Fixture } from '../fixtures.ts';
import theme from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

function booking(f: Fixture = full) {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	b.quotes = f.quotes;
	b.searched = true;
	return b;
}

test('dates are native inputs with labels, shown as large written dates, with no script calendar', () => {
	const { container } = render(theme.Home, { b: booking() });
	for (const [label, value, written] of [['Arrival', '2026-12-02', 'Dec 2'], ['Departure', '2026-12-03', 'Dec 3']]) {
		const input = screen.getByLabelText(label, { exact: false }) as HTMLInputElement;
		expect([input.type, input.value]).toEqual(['date', value]);
		expect(input.closest('label')!.textContent).toContain(written);
	}
	expect(container.querySelector('[data-part="calendar"]')).toBeNull();
});

test('Call is a tel link and is absent without a phone', () => {
	const first = render(theme.Home, { b: booking() });
	expect(within(first.container as HTMLElement).getByRole('link', { name: 'Call' }).getAttribute('href')).toBe('tel:+00000000000');
	first.unmount();
	const { container } = render(theme.Home, { b: booking(sparse) });
	expect(within(container as HTMLElement).queryByRole('link', { name: 'Call' })).toBeNull();
});


test('the logo link is a 44 px touch target', async () => {
	const { readFileSync } = await import('node:fs');
	expect(readFileSync('src/lib/guest/themes/simple/Home.svelte', 'utf8')).toMatch(/\.brand \{[^}]*min-inline-size: 44px;[^}]*min-block-size: 44px;/);
});
