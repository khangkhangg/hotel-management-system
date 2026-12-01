import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { currency: 'USD', today: '2026-11-30' } }));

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
	await fireEvent.change(await screen.findByLabelText('Butter on shelf, kg'), { target: { value: '0.25' } });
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
