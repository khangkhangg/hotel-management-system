import { describe, expect, test, vi } from 'vitest';
import { demoRoles, startDemo, roleIcon } from './demo.ts';

const roles = [
	{ role: 'owner', label: 'Owner', description: 'Sees every number.' },
	{ role: 'kitchen', label: 'Kitchen', description: 'Cooks the orders.' }
];

describe('demo roles', () => {
	test('returns the roles the server lists', async () => {
		const client = { get: vi.fn().mockResolvedValue(roles), post: vi.fn() };
		expect(await demoRoles(client)).toEqual(roles);
		expect(client.get).toHaveBeenCalledWith('/api/demo/roles');
	});

	test('returns nothing when demo mode is off or the call fails', async () => {
		const off = { get: vi.fn().mockRejectedValue(new Error('404')), post: vi.fn() };
		expect(await demoRoles(off)).toEqual([]);
		const odd = { get: vi.fn().mockResolvedValue({ nope: true }), post: vi.fn() };
		expect(await demoRoles(odd)).toEqual([]);
	});

	test('starting a demo posts the role and answers with that role home', async () => {
		const client = { get: vi.fn(), post: vi.fn().mockResolvedValue({}) };
		expect(await startDemo('housekeeping', client)).toBe('/rooms');
		expect(client.post).toHaveBeenCalledWith('/api/demo/login', { role: 'housekeeping' });
	});

	test('every role has an icon', () => {
		for (const r of ['owner', 'manager', 'front_desk', 'revenue', 'housekeeping', 'kitchen']) expect(roleIcon(r)).toBeTruthy();
	});
});
