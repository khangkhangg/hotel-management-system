import { expect, test, vi } from 'vitest';
import { denies, deniedStatus } from './denied.ts';

const me = (roles: string[], viewAs = '') => ({ viewAs, memberships: roles.map((role) => ({ role })) });

test('a role is denied a screen its menu does not lead to', () => {
	expect(denies(me(['front_desk']), '/setup/branding')).toBe(true);
	expect(denies(me(['manager']), '/setup/branding')).toBe(true);
	expect(denies(me(['owner']), '/setup/branding')).toBe(false);
	expect(denies(me(['front_desk']), '/calendar')).toBe(false);
	expect(denies(me(['front_desk']), '/')).toBe(false);
});

test('viewing as another role counts, and any one allowed membership is enough', () => {
	expect(denies(me(['owner'], 'housekeeping'), '/guests')).toBe(true);
	expect(denies(me(['housekeeping', 'front_desk']), '/guests')).toBe(false);
});

test('the status is 403 for a denied screen and 200 otherwise, and never fails on a bad answer', async () => {
	const api = (status: number, body: unknown = {}) => vi.fn(async () => new Response(JSON.stringify(body), { status }));
	const url = (p: string) => new URL(`http://x${p}`);
	expect(await deniedStatus(url('/setup/branding'), api(200, me(['manager'])), 'sid=1')).toBe(403);
	expect(await deniedStatus(url('/calendar'), api(200, me(['manager'])), 'sid=1')).toBe(200);
	expect(await deniedStatus(url('/setup/branding'), api(401), 'sid=1')).toBe(200);
	expect(await deniedStatus(url('/setup/branding'), vi.fn(async () => Promise.reject(new Error('down'))), 'sid=1')).toBe(200);
	expect(await deniedStatus(url('/setup/branding'), api(200, me(['manager'])), '')).toBe(200);
});
