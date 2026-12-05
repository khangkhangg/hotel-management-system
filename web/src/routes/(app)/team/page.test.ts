import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
const session = vi.hoisted(() => ({ today: '2026-12-05', effectiveRole: 'manager', currency: 'VND', current: { user: { id: 'm', name: 'Mai' } }, activeProperty: 'p' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const bao = { id: 'b', name: 'Bao Tran', reasons: ['on_shift'] };
const task = (n: string) => ({ kind: 'housekeeping_task', id: 't' + n, subject: n, role: 'housekeeping', waitingMinutes: 0, pastTarget: false, money: null, owner: null, suggested: bao });
const now = { asOf: '', waiting: 3, pastTarget: 0, onShift: 2, scheduled: 2, groups: [{ role: 'housekeeping', nobodyOnDuty: false, items: [task('102'), task('103'), task('104')] }], rooms: [], housekeepers: ['Bao Tran'], today: [], off: [], office: [], roles: {} };

test('three cleaning tasks for the same cleaner can be given out with one button', async () => {
	get.mockResolvedValue(now);
	post.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Assign all 3 to Bao' }));
	await waitFor(() => expect(post).toHaveBeenCalledTimes(3));
	expect(post).toHaveBeenCalledWith('/api/team/items/housekeeping_task/t102/assign', { userId: 'b' });
});

test('two tasks do not get the bulk button', async () => {
	get.mockResolvedValue({ ...now, groups: [{ ...now.groups[0], items: now.groups[0].items.slice(0, 2) }] });
	render(Page);
	await screen.findAllByRole('button', { name: 'Assign to Bao' });
	expect(screen.queryByRole('button', { name: /Assign all/ })).toBeNull();
});

test('the Mine view does not offer to give out the whole list', async () => {
	get.mockResolvedValue(now);
	render(Page);
	await screen.findByRole('button', { name: 'Assign all 3 to Bao' });
	await fireEvent.click(screen.getByRole('button', { name: 'Mine' }));
	expect(screen.queryByRole('button', { name: /Assign all/ })).toBeNull();
});
