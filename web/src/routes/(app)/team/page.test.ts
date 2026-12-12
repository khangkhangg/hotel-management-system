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

test('an alert row says who and what, in the sentence the server stored', async () => {
	const alert = { ...task('x'), kind: 'alert', id: 'a1', subject: 'unassigned_arrival', text: 'Gina Grant arrives today and has no room number.', role: 'front_desk' };
	get.mockResolvedValue({ ...now, groups: [{ role: 'front_desk', nobodyOnDuty: false, items: [alert] }] });
	render(Page);
	expect(await screen.findByText('Gina Grant arrives today and has no room number.')).toBeTruthy();
});

test('the Someone else panel reads well for an alert whose name is a sentence', async () => {
	const alert = { ...task('x'), kind: 'alert', id: 'a1', subject: 'unassigned_arrival', text: 'Gina Grant arrives today and has no room number.', role: 'front_desk', waitingMinutes: 7 };
	get.mockResolvedValue({ ...now, onShift: 2, groups: [{ role: 'front_desk', nobodyOnDuty: false, items: [alert] }], today: [{ id: 'b', name: 'Bao Tran', role: 'front_desk', status: 'on_shift' }] });
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /More for/ }));
	await fireEvent.click(await screen.findByRole('menuitem', { name: 'Someone else' }));
	expect(await screen.findByText('Gina Grant arrives today and has no room number. Waiting 7 min.')).toBeTruthy();
});

test('Money at stake is a column only for a group where something has money', async () => {
	const refund = { ...task('x'), kind: 'refund', id: 'f1', role: 'manager', money: 4100 };
	get.mockResolvedValue({ ...now, groups: [{ role: 'front_desk', nobodyOnDuty: false, items: [{ ...task('y'), kind: 'chat', id: 'c1', role: 'front_desk' }] }, { role: 'manager', nobodyOnDuty: false, items: [refund] }] });
	render(Page);
	await screen.findAllByRole('table');
	expect(screen.getAllByRole('columnheader', { name: 'Money at stake' }).length).toBe(1);
});

test('the Suggested column is left out of a group where nobody has a suggestion', async () => {
	get.mockResolvedValue({ ...now, onShift: 0, groups: [{ role: 'front_desk', nobodyOnDuty: true, items: [{ ...task('y'), kind: 'chat', id: 'c1', role: 'front_desk', suggested: null }] }] });
	render(Page);
	await screen.findAllByRole('table');
	expect(screen.queryByRole('columnheader', { name: 'Suggested' })).toBeNull();
});

test('the count in a group title is the rows that match the search', async () => {
	get.mockResolvedValue({ ...now, groups: [{ role: 'housekeeping', nobodyOnDuty: false, items: [task('102'), { ...task('x'), subject: 'x', kind: 'chat', id: 'c9' }] }] });
	render(Page);
	await screen.findAllByRole('table');
	expect(screen.getByRole('heading', { name: /\(2\)/ })).toBeInTheDocument();
	await fireEvent.input(screen.getByRole('searchbox'), { target: { value: '102' } });
	await waitFor(() => expect(screen.getByRole('heading', { name: /\(1\)/ })).toBeInTheDocument());
});

test('a shift that started on an earlier day says the day, not a bare time', async () => {
	get.mockResolvedValue({ ...now, onShift: 1, groups: [], today: [{ id: 'b', name: 'Bao Tran', role: 'front_desk', status: 'on_shift', at: new Date(2026, 11, 4, 18, 50).toISOString() }] });
	render(Page);
	expect(await screen.findByText(/Dec 4 18:50/)).toBeInTheDocument();
});

test('an empty team today says what to do instead of showing an empty card', async () => {
	get.mockResolvedValue({ ...now, today: [], off: [], office: [] });
	render(Page);
	expect(await screen.findByText(/Nobody is on the schedule today/)).toBeInTheDocument();
});

test('an overdue row still says how long it has waited', async () => {
	get.mockResolvedValue({ ...now, groups: [{ ...now.groups[0], items: [{ ...task('102'), pastTarget: true, waitingMinutes: 135 }] }] });
	render(Page);
	const row = (await screen.findByText('Past target')).closest('tr')!;
	expect(row).toHaveTextContent('2 h 15 min');
});
