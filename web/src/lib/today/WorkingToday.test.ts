import { render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import WorkingToday from './WorkingToday.svelte';

const now = (at: string) => ({ today: [{ id: 'm1', name: 'Lan', role: 'front_desk', status: 'on_shift', at }], off: [], office: [] });

test('a shift that began on an earlier day says which day', () => {
	render(WorkingToday, { now: now('2020-03-04T18:50:00') as never });
	expect(screen.getByText(/^Since Mar 4.*18:50$/)).toBeTruthy();
});

test('a shift that began today says only the time', () => {
	const at = new Date();
	at.setHours(9, 5, 0, 0);
	render(WorkingToday, { now: now(at.toISOString()) as never });
	expect(screen.getByText('Since 09:05')).toBeTruthy();
});
