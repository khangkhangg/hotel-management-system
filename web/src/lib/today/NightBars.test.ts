import { render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import NightBars from './NightBars.svelte';

test('the bars say what occupancy counts', () => {
	render(NightBars, { nights: [{ date: '2026-12-09', booked: 1, total: 2, percent: 50 }], title: 'Next 14 nights' });
	expect(screen.getByText('Rooms held each night, checked in or booked, out of all rooms. It stops at 100%.')).toBeInTheDocument();
});
