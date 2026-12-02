import { render, screen } from '@testing-library/svelte';
import { afterEach, expect, test, vi } from 'vitest';
import { applyLocale, dictionaries, locales } from '#lib/i18n.ts';
import CalendarGrid from '../booking/CalendarGrid.svelte';
import HousekeepingToday from './HousekeepingToday.svelte';
import type { Room } from '../booking/types.ts';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get } }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { current: { user: { id: 'u' } } } }));

afterEach(() => {
	locales.pop();
	delete dictionaries.xx;
	applyLocale('en');
});

const inXish = () => {
	dictionaries.xx = { 'status.dirty': 'Xdirty', 'status.out_of_order': 'Xbroken' };
	locales.push({ code: 'xx', name: 'Xish', reviewed: false });
	applyLocale('xx');
};

test('a room status badge on the housekeeping page is in the staff language', async () => {
	inXish();
	get.mockImplementation(async (path: string) => {
		if (path.startsWith('/api/housekeeping/tasks')) return [{ id: 't1', roomId: 'a', roomNumber: '101', status: 'todo', roomStatus: 'dirty', assignedTo: 'u', arrivalToday: false, departureToday: false }];
		if (path === '/api/meals/setups') return [];
		throw new Error('no plan');
	});
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(await screen.findByText('Xdirty')).toBeInTheDocument();
});

test('a room status under a room number on the calendar is in the staff language', () => {
	inXish();
	const room = { id: 'a', number: '101', status: 'out_of_order', roomTypeId: 't', roomTypeName: 'Deluxe' } as Room;
	render(CalendarGrid, { days: ['2026-11-24'], rooms: [room], stays: [], today: '2026-11-24', unread: [], onpick: () => {}, onday: () => {}, onbook: () => {}, onchange: () => {} });
	expect(screen.getByText('Xbroken')).toBeInTheDocument();
});
