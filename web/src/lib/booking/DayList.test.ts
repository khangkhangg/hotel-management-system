import { fireEvent, render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import DayList from './DayList.svelte';
import type { Room, Stay } from './types.ts';

const room = (number: string) => ({ id: 'r' + number, number, status: 'clean', roomTypeId: 't', roomTypeName: 'Deluxe' }) as Room;
const stay = { id: 's', reservationId: 'x', status: 'confirmed', guestName: 'Ana Reyes', roomId: 'r101', from: '2026-11-25', to: '2026-11-27', currency: 'USD', balance: 24000 } as Stay;
const props = (over = {}) => ({
	day: '2026-11-25',
	today: '2026-11-25',
	rooms: [room('101'), room('102')],
	stays: [stay],
	loaded: true,
	onpick: () => {},
	onday: () => {},
	...over
});

test('a row shows the room, guest, state and what is owed, and a tap opens the stay', async () => {
	const onpick = vi.fn();
	render(DayList, props({ onpick }));
	const row = screen.getByRole('button', { name: /Ana Reyes/ });
	expect(row.textContent).toMatch(/101/);
	expect(row.textContent).toMatch(/Arriving/);
	expect(row.textContent).toMatch(/Confirmed/);
	expect(row.textContent).toMatch(/\$240\.00/);
	await fireEvent.click(row);
	expect(onpick).toHaveBeenCalledWith(stay);
	expect(screen.getByText(/Free tonight/).textContent).toMatch(/102/);
});

test('next, previous and Today ask for another day', async () => {
	const onday = vi.fn();
	render(DayList, props({ onday }));
	await fireEvent.click(screen.getByRole('button', { name: 'Next day' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Previous day' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Today' }));
	expect(onday.mock.calls.map((c) => c[0])).toEqual(['2026-11-26', '2026-11-24', '2026-11-25']);
});

test('a blocked room is named, not silently left out', () => {
	render(DayList, props({ blocks: [{ id: 'b', roomId: 'r102', from: '2026-11-25', to: '2026-11-26', reason: 'leak' }] }));
	expect(screen.getByText(/Blocked tonight/).textContent).toMatch(/102/);
	expect(screen.queryByText(/Free tonight/)).toBeNull();
});

test('a day with nothing says so', () => {
	render(DayList, props({ stays: [] }));
	expect(screen.getByText(/Nothing is arriving/)).toBeTruthy();
});
