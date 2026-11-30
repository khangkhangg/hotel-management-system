import { expect, test, vi } from 'vitest';
import { menuCounts } from './counts.ts';

const get = vi.fn(async (path: string): Promise<unknown> => {
	if (path === '/api/messages') return [{ reservationId: 'r1', lastSender: 'guest', lastAt: '1' }, { reservationId: 'r2', lastSender: 'guest', lastAt: '2' }];
	if (path === '/api/suggestions') return [{ risk: 'safe' }, { risk: 'check' }];
	if (path === '/api/team/now') return { groups: [{ items: [{ kind: 'chat', id: 'r2', owner: { id: 'u', name: 'Mai' } }] }], rooms: [{ lateMinutes: 5 }, { lateMinutes: 0 }] };
	return [];
}) as <T>(path: string) => Promise<T>;

test('the manager menu counts what waits in the inbox, prices that need a person and late rooms', async () => {
	expect(await menuCounts('manager', get)).toEqual({ inbox: { text: '1' }, prices: { text: '1' }, team: { text: '1 room late', danger: true } });
});

test('the owner gets no inbox count, and a source that fails leaves its count out', async () => {
	expect(await menuCounts('owner', get)).not.toHaveProperty('inbox');
	expect(await menuCounts('housekeeping', get)).toEqual({});
	expect(await menuCounts('revenue', async () => { throw new Error('no'); })).toEqual({});
});

test('the kitchen menu reads nothing, because every count comes from guest or price data', async () => {
	const spy = vi.fn(async () => []);
	expect(await menuCounts('kitchen', spy as never)).toEqual({});
	expect(spy).not.toHaveBeenCalled();
});
