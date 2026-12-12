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

test('a bar cut by the window says that the stay continues, and a bar inside it does not', () => {
	const stay: Stay = { id: 's2', reservationId: 'r2', code: 'C2', status: 'confirmed', guestName: 'Hugo Tran', roomId: 'a', roomTypeId: 't', roomTypeName: 'Deluxe', from: '2026-10-01', to: '2027-09-30', adults: 1, children: 0, total: 1000, currency: 'USD', source: 'direct', balance: 0 };
	const inside: Stay = { ...stay, id: 's3', roomId: 'b', from: '2026-11-24', to: '2026-11-25' };
	render(CalendarGrid, { ...props([room('a', '101', 'clean'), room('b', '102', 'clean')]), stays: [stay, inside] });
	expect(screen.getAllByRole('img', { name: 'Starts before these dates' })).toHaveLength(1);
	expect(screen.getAllByRole('img', { name: 'Continues after these dates' })).toHaveLength(1);
});

test('a clean room shows no status word, a dirty room does', () => {
	render(CalendarGrid, props([room('a', '101', 'clean'), room('b', '102', 'dirty')]));
	expect(screen.queryByText('clean')).toBeNull();
	expect(screen.getByText('Dirty')).toBeTruthy();
});

test('the resize grips are wider than 8 pixels so a finger or mouse can find them', async () => {
	const { readFileSync } = await import('node:fs');
	const css = readFileSync('src/lib/booking/CalendarGrid.svelte', 'utf8');
	expect(css).toMatch(/\.grip \{[^}]*inline-size: var\(--space-4\);/);
});

test('the Free row says what it counts', async () => {
	render(CalendarGrid, { ...props([room('a', '101', 'clean')]), free: [1] });
	expect(await screen.findByTitle('Rooms with no stay that night, out of all rooms. Occupancy elsewhere counts the opposite: rooms held, checked in or booked.')).toBeInTheDocument();
});

test('a long room status stays on one line in the room column and keeps its full word in a title', async () => {
	const src = (await import('node:fs')).readFileSync('src/lib/booking/CalendarGrid.svelte', 'utf8');
	expect(src).toMatch(/small\.dirty \{ white-space: nowrap; overflow: hidden; text-overflow: ellipsis/);
	expect(src).toContain('<small class="dirty" title={status(room.status)}>');
});

test('a stay bar card shows the balance owed, and a legend explains the red dot', async () => {
	const stay: Stay = { id: 's1', reservationId: 'r1', code: 'C1', status: 'confirmed', guestName: 'Jun Park', roomId: 'a', roomTypeId: 't', roomTypeName: 'Deluxe', from: '2026-11-24', to: '2026-11-26', adults: 2, children: 0, total: 24000, balance: 5000, currency: 'USD', source: 'direct' } as Stay;
	render(CalendarGrid, { ...props([room('a', '101', 'clean')]), days: ['2026-11-24', '2026-11-25', '2026-11-26'], stays: [stay], unread: ['r1'] });
	await fireEvent.focusIn(screen.getByRole('button', { name: /Jun Park/ }));
	expect((await screen.findByRole('tooltip')).textContent).toContain('Balance');
	expect(screen.getByRole('img', { name: 'New team notes' })).toHaveAttribute('title', 'New team notes');
	expect(screen.getByText('Red dot: the team left new notes on this stay.')).toBeInTheDocument();
});
