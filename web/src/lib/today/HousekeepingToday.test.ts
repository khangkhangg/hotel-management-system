import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import HousekeepingToday from './HousekeepingToday.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get } }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { current: { user: { id: 'u' } } } }));

test("today's occasion set-ups show even for a room that is not mine", async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/meals/setups') return [{ room: '202', time: '19:00', note: 'Anniversary, set up before 18:00.' }];
		if (path.startsWith('/api/housekeeping/tasks')) return [];
		throw new Error('no plan');
	});
	render(HousekeepingToday, { today: '2026-12-01' });
	expect(await screen.findByText('Room 202: Set up for 19:00. Anniversary, set up before 18:00.')).toBeInTheDocument();
});
