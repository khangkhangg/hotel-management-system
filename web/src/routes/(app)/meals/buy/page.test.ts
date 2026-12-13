import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(async () => {}) }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: unknown) => String(e) }));
const session = vi.hoisted(() => ({ currency: 'USD', today: '2026-11-30', timeZone: 'UTC', effectiveRole: 'owner' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const line = (key: string, name: string, more: object) => ({
	key, name, food: true, grade: 'A', qualityNote: '', unit: 'kg', packSize: 1000, need: 1000, onShelf: 0, buy: 1000, unitCost: 100, cost: 100, uses: [], ...more
});
const list = {
	from: '2026-11-30', to: '2026-12-03', untilMarketDay: true, costShown: true, total: 11400, missingCost: 0, portions: 50, covered: 50, needsRecipe: [], names: ['Hoa'],
	lines: [
		line('b', 'Butter', { need: 380, buy: 500, packSize: 250, cost: 600, qualityNote: 'Unsalted',
			uses: [{ date: '2026-12-01', slot: 'breakfast', dish: 'Eggs and bread', portions: 5, quantity: 20 }] }),
		line('item:flowers', 'Flowers', { food: false, grade: '', unit: 'each', cost: 800 })
	]
};
let answer: object = list;
const share = vi.fn(async () => {});

beforeEach(() => {
	answer = list;
	api.get.mockReset().mockImplementation(async (url: string) => (url === '/api/meals/dishes' ? { dishes: [] } : structuredClone(answer)));
	Object.defineProperty(navigator, 'share', { value: share, configurable: true });
	share.mockClear();
});

test('the list shows what to buy with its cost and what it covers', async () => {
	render(Page);
	expect(await screen.findByText('Nov 30 to Dec 3. Covers 50 of 50 portions.')).toBeInTheDocument();
	expect(screen.getByText('Expected total $114.00')).toBeInTheDocument();
	expect(screen.getByText('You buy whole packs, so Buy can be more than Need, and the total is the price of those packs.')).toBeInTheDocument();
	expect(screen.getByText('500 g')).toBeInTheDocument();
	expect(screen.getByText('380 g')).toBeInTheDocument();
	expect(screen.getByText('Not food')).toBeInTheDocument();
	expect(api.get).toHaveBeenCalledWith('/api/meals/buy?');
});

test('Record purchase opens with the buyers', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Record purchase' }));
	expect(screen.getByRole('button', { name: 'Hoa' })).toBeInTheDocument();
});

test('shelf stock is sent in thousandths and a line opens its dishes', async () => {
	render(Page);
	await fireEvent.change(await screen.findByLabelText('Butter on shelf, g'), { target: { value: '250' } });
	await waitFor(() => expect(api.get).toHaveBeenLastCalledWith('/api/meals/buy?shelf=b%3A250'));
	await fireEvent.click(screen.getByRole('button', { name: 'Butter' }));
	expect(screen.getByText('Eggs and bread, Dec 1 breakfast, 5 portions of 20 g')).toBeInTheDocument();
	expect(screen.getByText('Unsalted')).toBeInTheDocument();
});

test('picked dates are asked for', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Pick dates' }));
	await fireEvent.input(screen.getByLabelText('To'), { target: { value: '2026-12-05' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Show' }));
	await waitFor(() => expect(api.get).toHaveBeenLastCalledWith('/api/meals/buy?from=2026-11-30&to=2026-12-05'));
});

test('share sends what to buy with no cost', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Share' }));
	expect(share).toHaveBeenCalledWith({ title: 'Buy list, Nov 30 to Dec 3', text: 'Buy list, Nov 30 to Dec 3\nButter, grade A: 500 g\nFlowers: 1' });
});

test('hidden cost shows no money', async () => {
	answer = { ...list, costShown: false, total: undefined, lines: [line('b', 'Butter', { cost: undefined, unitCost: undefined })] };
	render(Page);
	expect(await screen.findByRole('button', { name: 'Butter' })).toBeInTheDocument();
	expect(screen.queryByText(/\$|Expected total|Cost/)).not.toBeInTheDocument();
});

test('dishes with no recipe are named, an empty list says so and a failed load offers Retry', async () => {
	api.get.mockRejectedValueOnce(new Error('offline'));
	answer = { ...list, lines: [], covered: 0, needsRecipe: ['Pho bo', 'Chicken rice'] };
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
	expect(await screen.findByText('Add ingredients to these dishes: Pho bo, Chicken rice')).toBeInTheDocument();
	expect(screen.getByText('Nothing to buy')).toBeInTheDocument();
});

const waiting = (more: object = {}) => ({
	status: 'pending', approver: 'owner', decideBy: '2026-12-01T07:10:00Z', reason: '', buyNow: 6900, wait: 4500,
	lines: [{ key: 'b', now: 250, nowCost: 300, wait: 250, waitCost: 300 }, { key: 'item:flowers', now: 1000, nowCost: 800, wait: 0 }],
	...more
});

test('a waiting list is split into Buy now and Held', async () => {
	answer = { ...list, lines: [...list.lines, line('new', 'Basil', {})], approval: waiting() };
	render(Page);
	expect(await screen.findByText('Waiting for the owner, decide by Dec 1, 7:10 AM.')).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'Buy now, $69.00' })).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'Held, $45.00' })).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'Not on the sent list' })).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Send for approval' })).toBeNull();
	expect(screen.queryByLabelText('Butter on shelf, g')).toBeNull();
});

test('a list past the budget is sent with its shelf stock', async () => {
	answer = { ...list, needsApproval: 'owner' };
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Send for approval' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/approvals/buy-list', { from: '2026-11-30', to: '2026-12-03', shelf: {} }));
});

test('a rejected list says why and can be sent again, and a lapsed order is not cooked', async () => {
	answer = { ...list, needsApproval: 'owner', approval: waiting({ status: 'rejected', reason: 'Buy for 2 days' }), orders: [{ name: 'Dinner set', portions: 24, date: '2026-12-04', room: '308', status: 'lapsed' }, { name: 'Lunch set', portions: 22, date: '2026-12-05', room: '', status: 'rejected' }] };
	render(Page);
	expect(await screen.findByText('The list was rejected: Buy for 2 days')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Change and send again' })).toBeInTheDocument();
	expect(screen.getByText('24 Dinner set, Dec 4, room 308: lapsed. Do not cook.')).toBeInTheDocument();
	expect(screen.getByText('22 Lunch set, Dec 5, room not assigned: rejected. Do not cook.')).toBeInTheDocument();
	expect(screen.getByLabelText('Butter on shelf, g')).toBeInTheDocument();
});

test('an empty buy list offers the meal orders only to roles that can open them', async () => {
	answer = { ...list, lines: [] };
	session.effectiveRole = 'kitchen';
	const kitchen = render(Page);
	await screen.findByText(/Covers 50 of 50/);
	expect(screen.queryByRole('link', { name: 'Meal orders' })).not.toBeInTheDocument();
	kitchen.unmount();
	session.effectiveRole = 'manager';
	render(Page);
	expect(await screen.findByRole('link', { name: 'Meal orders' })).toBeInTheDocument();
});
