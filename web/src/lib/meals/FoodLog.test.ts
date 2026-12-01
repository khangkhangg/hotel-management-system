import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import FoodLog from './FoodLog.svelte';
import Reports from '../../routes/(app)/money/reports/+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn() }));
const session = vi.hoisted(() => ({ role: 'owner', currency: 'USD', timeZone: 'UTC', today: '2026-11-30' }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: Error) => e.message }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const log = {
	currency: 'USD', meals: 87, closed: 72, counted: 58, asBooked: 14,
	booked: [{ date: '2026-12-01', slot: 'breakfast', dish: 'Pho bo', portions: 7 }],
	purchases: [{ paidOn: '2026-11-20', buyer: 'Hoa', total: 93000, lines: 8, reason: '' }],
	approvals: [{
		kind: 'large_order', status: 'pending', approver: 'manager', standIn: '', askedBy: 'Lan',
		askedAt: '2026-11-30T09:40:00Z', decideBy: '2026-12-01T09:40:00Z', decidedBy: '', reason: '',
		figures: { name: 'Dinner set', portions: 24, sales: 43200, cost: 10704 }
	}]
};

beforeEach(() => {
	session.role = 'owner';
	api.get.mockReset().mockImplementation(async (url: string) => (url.startsWith('/api/meals/history') ? { closes: [] } : url.includes('.csv') ? 'a,b' : log));
});

const open = async (name: string) => fireEvent.click(screen.getByRole('button', { name }));

test('the food view opens on the summary report', () => {
	api.get.mockReturnValue(new Promise(() => {}));
	render(FoodLog);
	expect(screen.getByRole('button', { name: 'Summary' })).toHaveAttribute('aria-pressed', 'true');
	expect(screen.getByLabelText('Month')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Export CSV' })).toBeNull();
});

test('closed meals are counted apart from as booked, with booked portions', async () => {
	render(FoodLog);
	await open('Meals');
	expect(await screen.findByText('72 of 87 meals closed, 58 counted, 14 as booked (estimate)')).toBeInTheDocument();
	expect(screen.getByRole('table', { name: 'Booked portions' })).toHaveTextContent('Pho bo');
	expect(api.get).toHaveBeenCalledWith('/api/meals/reports?from=2026-11-24&to=2026-12-07');
	expect(api.get).toHaveBeenCalledWith('/api/meals/history?from=2026-11-24&to=2026-12-07');
});

test('spending lists purchases and requests, calls margin an estimate and exports the view', async () => {
	URL.createObjectURL = vi.fn(() => 'blob:x');
	URL.revokeObjectURL = vi.fn();
	vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
	render(FoodLog);
	await open('Spending');
	expect(await screen.findByRole('table', { name: 'Approval requests' })).toHaveTextContent('Sales $432.00, cost $107.04, margin (estimate) $324.96');
	expect(screen.getByRole('table', { name: 'Purchases' })).toHaveTextContent('$930.00');
	await fireEvent.click(screen.getByRole('button', { name: 'Export CSV' }));
	await waitFor(() => expect(api.get).toHaveBeenCalledWith('/api/meals/reports.csv?from=2026-11-24&to=2026-12-07&view=spending'));
});

test('a failed load offers a retry', async () => {
	api.get.mockRejectedValue(new Error('offline'));
	render(FoodLog);
	await open('Meals');
	expect(await screen.findByRole('button', { name: 'Try again' })).toBeInTheDocument();
});

test('only the owner and manager are offered the food logs', async () => {
	api.get.mockReturnValue(new Promise(() => {}));
	session.role = 'revenue';
	const first = render(Reports);
	expect(screen.queryByRole('button', { name: 'Food' })).toBeNull();
	first.unmount();
	session.role = 'manager';
	render(Reports);
	await open('Food');
	await open('Meals');
	expect(screen.getByRole('button', { name: 'Export CSV' })).toBeInTheDocument();
});
