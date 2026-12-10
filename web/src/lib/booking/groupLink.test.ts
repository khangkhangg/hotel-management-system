import { expect, test, vi } from 'vitest';
import { linkToGroup } from './groupLink.ts';

test('a booking made from a group is linked to it by its code', async () => {
	const api = { get: vi.fn(async () => ({ code: 'ABC123' })), post: vi.fn(async () => ({})) };
	await linkToGroup(api as never, 'g1', 'r1');
	expect(api.get).toHaveBeenCalledWith('/api/reservations/r1');
	expect(api.post).toHaveBeenCalledWith('/api/group-bookings/g1/link', { code: 'ABC123' });
});
