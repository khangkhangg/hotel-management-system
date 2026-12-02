import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from '../themes/fixtures.ts';
import Calendar from './Calendar.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));

test('each month heading sits between the arrows: previous on the first month, next on the last', () => {
	const b = createBooking(() => ({ ...full.info, today: '2026-12-01' }), 'a1', { preview: false });
	const { container } = render(Calendar, { b, months: 2 });
	const heads = [...container.querySelectorAll('.month .head')];
	expect(heads).toHaveLength(2);
	expect(heads[0].querySelector('.name')!.textContent).toBe('December 2026');
	expect(heads[0].contains(screen.getByRole('button', { name: 'Previous month' }))).toBe(true);
	expect(heads[1].contains(screen.getByRole('button', { name: 'Next month' }))).toBe(true);
	expect(container.querySelector('.turn')).toBeNull();
});
