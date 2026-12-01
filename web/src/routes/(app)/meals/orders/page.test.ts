import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn() }));
const session = vi.hoisted(() => ({ currency: 'USD', today: '2026-11-30' }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const row = (over: object) => ({
	date: '2026-11-30', slot: 'breakfast', reservationId: 'r1', room: '102', guest: 'Priya Nair', status: 'ordered', notAsked: 0, included: [], ordered: true, amount: 800,
	enteredBy: 'Lan', enteredAt: '2026-11-29T09:00:00Z', late: false,
	dishes: [{ name: 'Pho bo', portions: 1, orderId: 'o1', canCancel: true, choices: [{ id: 'd2', name: 'Eggs and bread' }] }],
	...over
});
const need = (over: object) => ({ reservationId: 'r1', room: '102', guest: 'Priya Nair', date: '2026-11-30', slot: 'breakfast', ...over });
let list: Record<string, unknown>;

beforeEach(() => {
	list = {
		slots: [{ slot: 'breakfast', from: '06:30', to: '10:00' }], needsYou: [], total: 1, pageSize: 50,
		totals: [{ date: '2026-11-30', slot: 'breakfast', portions: 1 }], rows: [row({})]
	};
	api.get.mockReset().mockImplementation(async () => structuredClone(list));
	api.post.mockReset().mockResolvedValue(undefined);
	api.put.mockReset().mockResolvedValue(undefined);
});

const asked = () => api.get.mock.calls.at(-1)![0] as string;

test('opens on today, by meal time, with what the guest pays and who entered it', async () => {
	render(Page);
	expect(await screen.findByRole('heading', { name: 'Breakfast, 06:30 to 10:00' })).toBeInTheDocument();
	expect(asked()).toBe('/api/meals/orders?from=2026-11-30&to=2026-11-30&page=1');
	const cells = screen.getByRole('button', { name: '102' }).closest('tr')!;
	for (const text of ['Priya Nair', 'Pho bo 1', 'Ordered, $8.00', 'Lan, Nov 29']) expect(cells).toHaveTextContent(text);
	expect(screen.getByText('1 portion')).toBeInTheDocument();
	expect(screen.queryByRole('heading', { name: /Needs you/ })).toBeNull();
});

test('7 days and a filter ask the server again', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: '7 days' }));
	await waitFor(() => expect(asked()).toContain('from=2026-11-30&to=2026-12-06'));
	await fireEvent.change(screen.getByLabelText('Status'), { target: { value: 'conflict' } });
	await waitFor(() => expect(asked()).toContain('status=conflict'));
});

test('Needs you names what to fix and counts the guests not asked', async () => {
	list.needsYou = [
		need({ kind: 'allergy', room: '205', person: 2, dish: 'Eggs and bread', allergens: ['gluten'] }),
		need({ kind: 'not_asked', room: '103', guest: 'Nina Berg', count: 2 }),
		need({ kind: 'not_asked', room: '302', guest: 'Aiko Tan', count: 1, reservationId: 'r3' }),
		need({ kind: 'no_plan', room: '', guest: 'Ben Carter' })
	];
	render(Page);
	expect(await screen.findByRole('heading', { name: 'Needs you (3)' })).toBeInTheDocument();
	expect(screen.getByText('205, guest 2: Eggs and bread contains Gluten')).toBeInTheDocument();
	expect(screen.getByText('3 guests not asked about allergies')).toBeInTheDocument();
	expect(screen.getByText('No room, Ben Carter has no meal plan')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Open stay 302' })).toHaveAttribute('href', '/calendar?reservation=r3');
});

test('a row opens its dishes, where one is replaced or cancelled after asking', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: '102' }));
	const panel = screen.getByRole('dialog', { name: '102, Priya Nair' });
	expect(within(panel).getByRole('link', { name: 'Open stay' })).toHaveAttribute('href', '/calendar?reservation=r1');
	await fireEvent.change(within(panel).getByLabelText('Replace Pho bo with'), { target: { value: 'd2' } });
	await waitFor(() => expect(api.put).toHaveBeenCalledWith('/api/meals/orders/o1/dish', { dishId: 'd2' }));
	await fireEvent.click(await screen.findByRole('button', { name: '102' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Cancel Pho bo' }));
	expect(api.post).not.toHaveBeenCalled();
	await fireEvent.click(screen.getByRole('button', { name: 'Cancel order' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/orders/o1/cancel'));
});

test('a dish of a room offer says why it cannot be cancelled', async () => {
	list.rows = [row({ dishes: [{ name: 'Pho bo', portions: 1, orderId: 'o1', canCancel: false }] })];
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: '102' }));
	expect(screen.queryByRole('button', { name: 'Cancel Pho bo' })).toBeNull();
	expect(screen.getByText('Part of a room offer, so it cannot be cancelled on its own.')).toBeInTheDocument();
});

test('no orders, a failed load and a second page', async () => {
	list = { ...list, rows: [], totals: [], total: 0 };
	const first = render(Page);
	expect(await screen.findByText('No orders yet')).toBeInTheDocument();
	first.unmount();

	api.get.mockRejectedValueOnce('offline');
	const second = render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
	expect(await screen.findByText('No orders yet')).toBeInTheDocument();
	second.unmount();

	list = { ...list, rows: [row({})], total: 56 };
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Next page' }));
	await waitFor(() => expect(asked()).toContain('page=2'));
});

test('a meal of today is marked served or no-show from its row, and can be undone', async () => {
	render(Page);
	const key = { date: '2026-11-30', slot: 'breakfast', stay: 'r1' };
	await fireEvent.click(await screen.findByRole('button', { name: '102' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Mark served' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/serve', key));
	await fireEvent.click(await screen.findByRole('button', { name: '102' }));
	list.rows = [row({ status: 'served' })];
	await fireEvent.click(screen.getByRole('button', { name: 'No-show' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/no-show', key));
	await waitFor(() => expect(screen.getByRole('button', { name: '102' }).closest('tr')).toHaveTextContent('Served'));
	await fireEvent.click(screen.getByRole('button', { name: '102' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Undo served or no-show' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/undo', key));
});

test('a later day cannot be marked served yet', async () => {
	list.rows = [row({ date: '2026-12-01' })];
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: '102' }));
	expect(screen.queryByRole('button', { name: 'Mark served' })).toBeNull();
});

test('cancelling after the cut-off asks for a reason and sends it', async () => {
	api.post.mockRejectedValueOnce(Object.assign(new Error('Ordering has closed for this meal.'), { code: 'late' }));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: '102' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Cancel Pho bo' }));
	expect(screen.queryByLabelText('Reason for cancelling late')).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Cancel order' }));
	await fireEvent.input(await screen.findByLabelText('Reason for cancelling late'), { target: { value: 'Guest left early' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Cancel order' }));
	await waitFor(() => expect(api.post).toHaveBeenLastCalledWith('/api/meals/orders/o1/cancel', { reason: 'Guest left early' }));
});

test('a package that no longer fits the room is in Needs you', async () => {
	list.needsYou = [need({ kind: 'room', dish: 'Deluxe breakfast' })];
	render(Page);
	expect(await screen.findByText('102, Deluxe breakfast is not sold for this room')).toBeInTheDocument();
});

test('a rejected large order stays until the desk records that the guest was told', async () => {
	list.needsYou = [need({ kind: 'rejected', room: '308', guest: 'Selin Arda', dish: 'Dinner set', reason: 'Too many', approvalId: 'q1' })];
	render(Page);
	expect(await screen.findByText('308, Dinner set was rejected. Tell the guest.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Guest told, 308' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/approvals/q1/told'));
});
