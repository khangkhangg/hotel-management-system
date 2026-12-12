import { render } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import OccupancyBars from './OccupancyBars.svelte';
import { setLocale } from '#lib/i18n.ts';

test('in Vietnamese each night has its own day name, and Friday and Saturday are marked', () => {
	setLocale('vi');
	// 2026-12-07 is a Monday
	const nights = [7, 8, 9, 10, 11, 12, 13].map((d) => ({ date: `2026-12-${String(d).padStart(2, '0')}`, booked: 1, total: 4, percent: 25 }));
	const { container } = render(OccupancyBars, { nights, label: 'x' });
	const days = [...container.querySelectorAll('.day')].map((e) => e.textContent);
	expect(new Set(days).size).toBe(7);
	expect([...container.querySelectorAll('li')].map((e) => e.dataset.weekend === 'true')).toEqual([false, false, false, false, true, true, false]);
	setLocale('en');
});
