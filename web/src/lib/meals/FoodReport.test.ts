import { render, screen, fireEvent } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import FoodReport from './FoodReport.svelte';

const api = vi.hoisted(() => ({ get: vi.fn() }));
const session = vi.hoisted(() => ({ role: 'owner', currency: 'USD', timeZone: 'UTC', today: '2026-12-01' }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: Error) => e.message }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const report = {
	from: '2026-11-01', to: '2026-11-30', currency: 'USD', meals: 87, closed: 72, counted: 58, asBooked: 14,
	lines: [{ name: 'Bed and breakfast', offer: true, sold: 120, sales: 96000, cost: 19600, margin: 76400, marginPct: 80 }],
	sales: 263000, soldCost: 56558, margin: 206442, marginPct: 78, included: { portions: 150, cost: 23920 }, cost: 80478,
	spend: 93000, purchases: 8, budget: 100000, budgetPeriod: 'month', previous: null as null | { sales: number; margin: number | null; spend: number }
};

beforeEach(() => {
	api.get.mockReset().mockResolvedValue(report);
});

test('shows spend against budget, closed meals and margin as an estimate', async () => {
	render(FoodReport);
	expect(await screen.findByText('93% of the $1,000.00 budget, $70.00 left.')).toBeInTheDocument();
	expect(api.get).toHaveBeenCalledWith('/api/meals/food-report?month=2026-11');
	expect(screen.getByText('72 of 87')).toBeInTheDocument();
	expect(screen.getByText('58 counted, 14 as booked. The 15 not closed use booked portions.')).toBeInTheDocument();
	expect(screen.getByText('Estimated margin')).toBeInTheDocument();
	expect(screen.getByText('78% of $2,630.00 sales. First month, so nothing to compare with.')).toBeInTheDocument();
	const table = screen.getByRole('table', { name: 'Sales and margin by package and offer' });
	expect(table).toHaveTextContent('Bed and breakfast supplement');
	expect(table).toHaveTextContent('$764.00, 80%');
	expect(screen.getByText('Included meals, inside the room price and not split: 150 portions, cost $239.20.')).toBeInTheDocument();
});

test('an unknown cost is said, never shown as 0, and last month is compared', async () => {
	api.get.mockResolvedValue({
		...report, lines: [{ ...report.lines[0], cost: null, margin: null, marginPct: null }], soldCost: null, margin: null, marginPct: null, cost: null,
		spend: 120000, previous: { sales: 100000, margin: null, spend: 90000 }
	});
	render(FoodReport);
	expect(await screen.findByText('120% of the $1,000.00 budget, $200.00 over.')).toBeInTheDocument();
	expect(screen.getByText('$2,630.00 sales. Last month: sales $1,000.00, margin unknown, spend $900.00.')).toBeInTheDocument();
	expect(screen.getByRole('table', { name: 'Sales and margin by package and offer' })).toHaveTextContent('Unknown');
	expect(screen.getByText('Some meals have no recorded cost, so the cost and margin of this month are unknown.')).toBeInTheDocument();
});

test('a month with nothing yet says when the report starts, and a change of month loads it', async () => {
	api.get.mockResolvedValue({ ...report, closed: 0, counted: 0, asBooked: 0, lines: [], included: { portions: 0, cost: 0 }, spend: 0, purchases: 0 });
	render(FoodReport);
	expect(await screen.findByText('Starts when a meal is closed')).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText('Month'), { target: { value: '2026-10' } });
	expect(api.get).toHaveBeenLastCalledWith('/api/meals/food-report?month=2026-10');
});

test('a failed load offers a retry', async () => {
	api.get.mockRejectedValue(new Error('offline'));
	render(FoodReport);
	expect(await screen.findByRole('button', { name: 'Try again' })).toBeInTheDocument();
});
