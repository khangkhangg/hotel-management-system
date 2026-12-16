import { cleanup, render, screen, fireEvent, within, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, post, patch } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), patch: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post, patch } }));
const session = vi.hoisted(() => ({ today: '2026-11-27', effectiveRole: 'manager' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/issues') } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('empty issues invite the front desk to report a problem, and show the button', async () => {
	session.effectiveRole = 'front_desk';
	get.mockImplementation(async () => []);
	render(Page);
	expect(await screen.findByText('Use Report a problem when a room needs fixing.')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Report a problem' })).toBeInTheDocument();
	session.effectiveRole = 'manager';
});

test('a problem that clashes with a booking names the guest and offers to move them first', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/rooms') return [{ id: 'r', number: '208', roomTypeId: 't' }];
		if (path === '/api/reservations/res1') return { id: 'res1', guest: { name: 'Kim Tran' }, rooms: [{ from: '2026-11-30', to: '2026-12-02' }] };
		return [];
	});
	post.mockResolvedValue({ id: 'k', clashes: ['res1'] });
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /report a problem/i }))[0]);
	await fireEvent.input(screen.getByLabelText('Problem'), { target: { value: 'Not cooling' } });
	expect(screen.queryByText(/The problem is reported/)).toBeNull();
	await fireEvent.submit(document.getElementById('ticket-form')!);
	expect(await screen.findByText('Kim Tran, Nov 30 to Dec 2')).toBeInTheDocument();
	expect(screen.getByText(/The problem is reported and 208 is out of sale/)).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Move Kim first' })).toHaveAttribute('href', '/calendar?reservation=res1');
});

test('an escalated ticket row actions cell starts with its first button, with no stray letter', async () => {
	session.effectiveRole = 'manager';
	get.mockImplementation(async (path: string) => {
		if (path === '/api/maintenance-tickets') return [{ id: 'k1', roomId: 'r', roomNumber: '208', floor: 2, description: 'Not cooling', status: 'open', blocksFrom: null, blocksTo: null, resolution: '', hasPhoto: false, askedBy: '', stoppedBy: '', escalated: true, waitingMin: 0 }];
		return [];
	});
	render(Page);
	const row = (await screen.findByText('Not cooling')).closest('tr')!;
	const actions = row.querySelector('td:last-child')!;
	expect(actions.textContent!.trim()).toMatch(/^Stop selling tonight/);
});

test('the problem box stops at 1000 characters and counts near the end', async () => {
	get.mockImplementation(async () => []);
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /report a problem/i }))[0]);
	const box = screen.getByLabelText('Problem');
	expect(box).toHaveAttribute('maxlength', '1000');
	await fireEvent.input(box, { target: { value: 'é'.repeat(900) } });
	expect(screen.getByText('900 of 1000')).toHaveAttribute('aria-live', 'polite');
});

test('an empty report says what is missing beside the field instead of disabling Save', async () => {
	session.effectiveRole = 'manager';
	get.mockImplementation(async (path: string) => (path === '/api/rooms' ? [{ id: 'r', number: '208', roomTypeId: 't' }] : []));
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /report a problem/i }))[0]);
	const save = screen.getByRole('button', { name: 'Report problem' });
	expect(save).toBeEnabled();
	await fireEvent.click(save);
	expect(await screen.findByText('Say what is wrong.')).toBeInTheDocument();
	expect(post).not.toHaveBeenCalled();
	expect(screen.getByLabelText('Problem').tagName).toBe('TEXTAREA');
});

test('a long problem is cut with a Show more toggle', async () => {
	session.effectiveRole = 'manager';
	get.mockImplementation(async (path: string) => (path === '/api/maintenance-tickets' ? [{ id: 'k1', roomId: 'r', roomNumber: '208', floor: 2, description: 'y'.repeat(500), status: 'open', blocksFrom: null, blocksTo: null, resolution: '', hasPhoto: false, askedBy: '', stoppedBy: '', escalated: false, waitingMin: 0 }] : []));
	render(Page);
	expect((await screen.findAllByRole('button', { name: 'Show more' })).length).toBeGreaterThan(0);
});

test('Stop selling tonight asks first and names the room and the effect', async () => {
	session.effectiveRole = 'manager';
	post.mockReset();
	post.mockResolvedValue({ roomType: 'Deluxe', before: 3, after: 2 });
	get.mockImplementation(async (path: string) => (path === '/api/maintenance-tickets' ? [{ id: 'k1', roomId: 'r', roomNumber: '208', floor: 2, description: 'Leak', status: 'open', blocksFrom: null, blocksTo: null, resolution: '', hasPhoto: false, askedBy: '', stoppedBy: '', escalated: false, waitingMin: 0 }] : []));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Stop selling tonight' }));
	expect(post).not.toHaveBeenCalled();
	const dialog = screen.getByRole('dialog', { name: 'Stop selling room 208 tonight?' });
	expect(dialog).toHaveTextContent('Closing the problem gives the night back.');
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Stop selling tonight' }));
	expect(post).toHaveBeenCalledWith('/api/maintenance-tickets/k1/stop-tonight', {});
});

test('with many rooms the report panel has a Find a room box that narrows the choices', async () => {
	session.effectiveRole = 'manager';
	const rooms = Array.from({ length: 14 }, (_, i) => ({ id: `r${i}`, number: String(100 + i), typeId: 't' }));
	get.mockImplementation(async (path: string) => (path === '/api/rooms' ? rooms : path === '/api/maintenance-tickets' ? [] : []));
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /report a problem/i }))[0]);
	const select = (await screen.findByLabelText('Room')) as HTMLSelectElement;
	expect(select.options.length).toBe(14);
	await fireEvent.input(screen.getByRole('searchbox', { name: 'Find a room' }), { target: { value: '113' } });
	await waitFor(() => expect(select.options.length).toBe(1));
});

test('the out of sale dates show on a phone too, not only on wide screens', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/maintenance-tickets' ? [{ id: 'k1', roomId: 'r', roomNumber: '101', floor: 1, description: 'Drain', status: 'open', blocksFrom: '2026-12-07', blocksTo: '2026-12-09', resolution: '', hasPhoto: false, askedBy: '', stoppedBy: '', escalated: false, waitingMin: 0 }] : []));
	render(Page);
	const cell = (await screen.findByText('Out of sale Dec 7 to Dec 9')).closest('td')!;
	expect(cell.getAttribute('data-priority')).toBe('detail');
});

test('an open problem can be started, and its row opens the details', async () => {
	session.effectiveRole = 'manager';
	get.mockImplementation(async (path: string) => {
		if (path === '/api/maintenance-tickets') return [{ id: 'k1', roomId: 'r', roomNumber: '208', floor: 2, description: 'Not cooling', status: 'open', blocksFrom: null, blocksTo: null, resolution: '', hasPhoto: false, askedBy: 'Tuan', stoppedBy: '', escalated: false, waitingMin: 0 }];
		return [];
	});
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /Start work/ }))[0]);
	expect(patch).toHaveBeenCalledWith('/api/maintenance-tickets/k1', { status: 'in_progress', expected: 'open' });
	await fireEvent.click((await screen.findAllByText('208'))[0]);
	expect(await screen.findByText(/^Reported by Tuan, /)).toBeInTheDocument();
});

test('a room that is already out of order is not offered to stop selling again, and the stop button is a real button', async () => {
	session.effectiveRole = 'manager';
	const ticket = { id: 'k1', roomId: 'r', roomNumber: '202', floor: 2, description: 'Leak', status: 'open', blocksFrom: null, blocksTo: null, resolution: '', hasPhoto: false, askedBy: '', stoppedBy: '', escalated: false, waitingMin: 0 };
	get.mockImplementation(async (path: string) => (path === '/api/maintenance-tickets' ? [ticket] : path === '/api/rooms' ? [{ id: 'r', number: '202', status: 'out_of_order' }] : []));
	render(Page);
	await screen.findByText('Leak');
	expect(screen.queryByRole('button', { name: 'Stop selling tonight' })).toBeNull();
	cleanup();
	get.mockImplementation(async (path: string) => (path === '/api/maintenance-tickets' ? [ticket] : path === '/api/rooms' ? [{ id: 'r', number: '202', status: 'clean' }] : []));
	render(Page);
	expect((await screen.findByRole('button', { name: 'Stop selling tonight' })).className).toMatch(/secondary/);
	session.effectiveRole = 'manager';
});

const leak = { id: 'k2', roomId: 'r2', roomNumber: '202', floor: 2, description: 'Water leaking', status: 'open', blocksFrom: null, blocksTo: null, resolution: '', hasPhoto: false, askedBy: 'Linh', stoppedBy: '', escalated: true, waitingMin: 90, createdAt: '2026-11-26T03:00:00Z' };
const serveLeak = () => get.mockImplementation(async (path: string) => (path === '/api/maintenance-tickets' ? [leak] : path === '/api/rooms' ? [{ id: 'r2', number: '202', roomTypeId: 't', status: 'out_of_order' }] : []));

test('a room that is out of order says so in the list, and empty cells have a dash', async () => {
	cleanup();
	session.effectiveRole = 'manager';
	serveLeak();
	render(Page);
	const row = (await screen.findByText('Water leaking')).closest('tr')!;
	await waitFor(() => expect(row).toHaveTextContent('Out of order'));
	expect(row.querySelector('.no-value')).toHaveTextContent('—');
});

test('the problem panel shows the escalation, the date, the room state and the actions', async () => {
	cleanup();
	session.effectiveRole = 'manager';
	serveLeak();
	render(Page);
	await fireEvent.click(await screen.findByText('Water leaking'));
	const panel = await screen.findByRole('dialog', { name: 'Problem in room 202' });
	for (const words of ['Asked the owner', 'Out of order']) expect(panel).toHaveTextContent(words);
	expect(panel).toHaveTextContent(/Reported .*Nov 26/);
	expect(within(panel).getByRole('button', { name: /Start/ })).toBeInTheDocument();
	expect(within(panel).getByRole('button', { name: /Close|Done/ })).toBeInTheDocument();
});

test('a day-long wait reads in hours, not 1440 minutes', async () => {
	cleanup();
	session.effectiveRole = 'owner';
	get.mockImplementation(async (path: string) => (path === '/api/maintenance-tickets' ? [{ ...leak, waitingMin: 1440 }] : []));
	render(Page);
	expect(await screen.findByText(/Asked by Linh, waiting 24 h\./)).toBeInTheDocument();
});

test('the out-of-sale dates are day, month and year selects, not a native mm/dd/yyyy box', async () => {
	session.current = { user: { id: 'u', name: 'Lan', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'manager' }], viewAs: undefined } as never;
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /report a problem/i }))[0]);
	expect(document.querySelector('input[type="date"]')).toBeNull();
	expect(screen.getAllByRole('combobox', { name: 'Month' }).length).toBeGreaterThan(0);
});
