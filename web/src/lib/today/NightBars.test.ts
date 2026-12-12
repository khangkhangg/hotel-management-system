import { render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import NightBars from './NightBars.svelte';

test('the bars say what occupancy counts', () => {
	render(NightBars, { nights: [{ date: '2026-12-09', booked: 1, total: 2, percent: 50 }], title: 'Next 14 nights' });
	expect(screen.getByText('Rooms held each night, checked in or booked, out of all rooms. It stops at 100%.')).toBeInTheDocument();
});

test('the bars have a short scale and a tooltip for each night', () => {
	const { container } = render(NightBars, { nights: [{ date: '2026-12-09', booked: 1, total: 2, percent: 50 }], title: 'Next 14 nights' });
	expect(container.querySelector('[data-part="scale"]')?.textContent).toBe('100%0');
	expect(container.querySelector('li')).toHaveAttribute('title', 'Wed Dec 9: 1 of 2');
});

test('below 1024px every night count is the short one, so no count wraps and pushes its day down', async () => {
	const css = (await import('node:fs')).readFileSync('src/lib/today/NightBars.svelte', 'utf8');
	expect(css).toMatch(/@media \(width < 1024px\) \{[^@]*\.short \{ display: block/);
});
