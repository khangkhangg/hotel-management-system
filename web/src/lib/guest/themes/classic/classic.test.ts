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

test('the cover photo sits in a named region, so no content is outside a landmark', () => {
	const { container } = render(theme.Home, { b: booking() });
	const hero = container.querySelector('.hero');
	expect(hero?.tagName).toBe('SECTION');
	expect(hero?.getAttribute('aria-label')).toBeTruthy();
});

test('the hotel texts say when they are machine translated', () => {
	const b = booking();
	b.note = (field) => (field === 'description' ? 'Machine translated' : '');
	const { container } = render(theme.Home, { b });
	expect(container.querySelector('.welcome + .muted')?.textContent).toBe('Machine translated');
});

test('a tour agency link names the seller price next to the dates', async () => {
	const { page } = await import('$app/state');
	page.url = new URL('http://x/book/a1?seller=s1');
	const { container } = render(theme.Home, { b: booking({ ...full, info: { ...full.info, sellerName: 'E2E Tours' } }) });
	expect(container.querySelector('[data-part="search"]')?.textContent).toContain('E2E Tours price');
	page.url = new URL('http://x/book/a1');
});
