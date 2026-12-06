import { render } from '@testing-library/svelte';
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

test('dates are two buttons that open the date sheet, not native inputs', async () => {
	const { container } = render(theme.Home, { b: booking() });
	expect(container.querySelector('input[type="date"]')).toBeNull();
	const buttons = container.querySelectorAll('[data-part="search"] > button:not(.change)');
	expect(buttons).toHaveLength(2);
	await userEvent.click(buttons[0]);
	expect(document.querySelector('dialog')).not.toBeNull();
});

test('every plate folds its rates and keeps the rows in the page', () => {
	const { container } = render(theme.Home, { b: booking() });
	const folds = container.querySelectorAll('[data-part="room"] details[data-part="rates-fold"]');
	expect(folds.length).toBe(container.querySelectorAll('[data-part="room"]').length);
	expect(container.querySelectorAll('[data-part="room"] [data-part="rate"]').length).toBeGreaterThan(0);
});

test('a name band follows the header and a hotel with no photo has no img', () => {
	const { container } = render(theme.Home, { b: booking(sparse) });
	expect(container.querySelector('[data-part="name-band"] h2, [data-part="name-band"] p')).not.toBeNull();
	expect(container.querySelector('.hero')).toBeNull();
	expect(container.querySelector('img')).toBeNull();
});
