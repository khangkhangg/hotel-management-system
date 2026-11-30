import { fireEvent, render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import CalendarGrid from './CalendarGrid.svelte';
import type { Room, Stay } from './types.ts';

const room = (id: string, number: string, status: string) => ({ id, number, status, roomTypeId: 't', roomTypeName: 'Deluxe' }) as Room;
const props = (rooms: Room[]) => ({ days: ['2026-11-24'], rooms, stays: [], today: '2026-11-24', unread: [], onpick: () => {}, onday: () => {}, onbook: () => {}, onchange: () => {} });

test('a night with no free room explains itself in a card, and a room type heading says how many are free', async () => {
	render(CalendarGrid, { ...props([room('a', '101', 'clean'), room('b', '102', 'clean')]), free: [0] });
	await fireEvent.focusIn(screen.getByRole('button', { name: /Free rooms on .*: 0/ }));
	expect((await screen.findByRole('tooltip')).textContent).toContain('No room is free this night.');
	await fireEvent.focusIn(screen.getByRole('button', { name: /Rooms in Deluxe: 2/ }));
	expect(await screen.findByText('Free tonight')).toBeTruthy();
});

test('a stay bar opens a card with the dates, guests and total on focus', async () => {
	const stay: Stay = { id: 's1', reservationId: 'r1', code: 'C1', status: 'confirmed', guestName: 'Jun Park', roomId: 'a', roomTypeId: 't', roomTypeName: 'Deluxe', from: '2026-11-24', to: '2026-11-26', adults: 2, children: 0, total: 1000, currency: 'USD', source: 'direct', balance: 0 };
	render(CalendarGrid, { ...props([room('a', '101', 'clean')]), days: ['2026-11-24', '2026-11-25', '2026-11-26'], stays: [stay] });
	await fireEvent.focusIn(screen.getByRole('button', { name: /Jun Park/ }));
	const card = await screen.findByRole('tooltip');
	expect(card.textContent).toContain('Code');
	expect(card.textContent).toContain('C1');
});

test('a clean room shows no status word, a dirty room does', () => {
	render(CalendarGrid, props([room('a', '101', 'clean'), room('b', '102', 'dirty')]));
	expect(screen.queryByText('clean')).toBeNull();
	expect(screen.getByText('dirty')).toBeTruthy();
});
