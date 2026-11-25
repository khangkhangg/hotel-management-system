import { expect, test, vi } from 'vitest';
import { createStay } from './walkin.ts';

const body = { guest: { name: 'Walk In' }, rooms: [] };
function fakeApi(free: { id: string }[]) {
	const post = vi.fn(async (path: string, _body?: unknown): Promise<{ id?: string }> => (path === '/api/reservations' ? { id: 'r1' } : {}));
	const get = vi.fn(async (_path: string) => free);
	return { post, get };
}

test('book and check in books, takes the first free room and checks in, in that order', async () => {
	const api = fakeApi([{ id: 'room-a' }, { id: 'room-b' }]);
	const r = await createStay(api as never, body, true);
	expect(r).toEqual({ id: 'r1', checkedIn: true });
	expect(api.post.mock.calls.map((c) => c[0])).toEqual(['/api/reservations', '/api/reservations/r1/assign', '/api/reservations/r1/check-in']);
	expect(api.post.mock.calls[1][1]).toEqual({ roomId: 'room-a' });
});

test('with no room ready the booking is kept and nobody is checked in, and it says so', async () => {
	const api = fakeApi([]);
	const r = await createStay(api as never, body, true);
	expect(r).toEqual({ id: 'r1', checkedIn: false, noRoom: true });
	expect(api.post.mock.calls.map((c) => c[0])).toEqual(['/api/reservations']);
});

test('a plain booking neither looks for a room nor checks in', async () => {
	const api = fakeApi([{ id: 'room-a' }]);
	expect(await createStay(api as never, body, false)).toEqual({ id: 'r1', checkedIn: false });
	expect(api.get).not.toHaveBeenCalled();
});

test('a failed check-in leaves the booking and the room, and the error reaches the person', async () => {
	const api = fakeApi([{ id: 'room-a' }]);
	api.post.mockImplementation(async (path: string, _body?: unknown) => {
		if (path.endsWith('/check-in')) throw new Error('not today');
		return path === '/api/reservations' ? { id: 'r1' } : {};
	});
	await expect(createStay(api as never, body, true)).rejects.toThrow('not today');
});
