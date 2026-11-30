import { render, screen, fireEvent } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import OfflineChip from './OfflineChip.svelte';
import { connection } from './connection.svelte.ts';
import { ApiError } from '#lib/api.ts';

const change = { id: '1', kind: 'task' as const, method: 'PATCH' as const, path: '/api/x', body: {}, room: '205', label: 'Mark clean' };
const send = vi.hoisted(() => vi.fn());
vi.mock('../housekeeping/queue.ts', async (real) => ({ ...(await real<typeof import('../housekeeping/queue.ts')>()), sendChange: send }));

beforeEach(() => { localStorage.clear(); send.mockReset(); connection.refused = []; });

test('the sheet sends kept changes now and keeps what the server refused as a row', async () => {
	localStorage.setItem('hotel.offline.queue.u1', JSON.stringify([change]));
	const stop = connection.start('u1');
	connection.online = false;
	render(OfflineChip);
	await fireEvent.click(await screen.findByRole('button', { name: 'Offline, 1 kept' }));
	send.mockRejectedValue(new ApiError(409, 'conflict', 'Room 205 was already marked clean.'));
	await fireEvent.click(screen.getByRole('button', { name: 'Send now' }));
	expect(await screen.findByText('Not sent: Room 205 was already marked clean.')).toBeInTheDocument();
	connection.online = true;
	expect(await screen.findByRole('button', { name: '1 not sent' })).toBeInTheDocument();
	stop();
});
