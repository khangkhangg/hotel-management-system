import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import MeterPrices from './MeterPrices.svelte';
import { formatUnitPrice, parseUnitPrice } from '#lib/booking/money.ts';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

const price = (kind: string, from: string, priceMilli: number) => ({ kind, from, priceMilli });
let tariffs: unknown[] = [];

beforeEach(() => {
	tariffs = [price('electricity', '2026-10-01', 15000)];
	put.mockReset().mockResolvedValue({});
	get.mockImplementation(async () => ({ currency: 'USD', today: '2026-11-25', tariffs }));
});

test('a unit price keeps the decimals that a charge needs', () => {
	expect(formatUnitPrice(15000, 'USD')).toBe('$0.15');
	expect(formatUnitPrice(15250, 'USD')).toBe('$0.1525');
	expect(formatUnitPrice(3500000, 'VND')).toBe('₫3,500');
	expect(parseUnitPrice('0.15', 'USD')).toBe(15000);
	expect(parseUnitPrice('0,1525', 'USD')).toBe(15250);
	expect(parseUnitPrice('3500', 'VND')).toBe(3500000);
	for (const bad of ['', '0', '1,500', '1,500.5', '0.123456', '-1']) expect(parseUnitPrice(bad, 'USD')).toBeNull();
});

test('each meter shows today\'s price, and one without a price says so', async () => {
	tariffs = [price('electricity', '2027-01-01', 20000), price('electricity', '2026-10-01', 15000)];
	render(MeterPrices);
	const row = (await screen.findByText('Electricity', { selector: 'td' })).closest('tr')!;
	// The price that has not started yet is not today's.
	expect(row).toHaveTextContent('$0.15 per kWh');
	expect(row).toHaveTextContent('Oct 1');
	expect(row).toHaveTextContent('From Jan 1: $0.20');
	expect(screen.getByText('Water', { selector: 'td' }).closest('tr')!).toHaveTextContent('No price yet');
});

test('a new price shows its effect and is saved with its start day', async () => {
	render(MeterPrices);
	await fireEvent.click(await screen.findByRole('button', { name: 'Change price Electricity' }));
	const panel = screen.getByRole('dialog');
	expect(within(panel).getByRole('button', { name: 'Save price' })).toBeDisabled();
	await fireEvent.input(within(panel).getByLabelText('Price per kWh, USD'), { target: { value: '0.18' } });
	await fireEvent.input(within(panel).getByLabelText('Starts on'), { target: { value: '2026-12-01' } });
	expect(within(panel).getByText('From Dec 1, electricity costs $0.18 per kWh.')).toBeInTheDocument();
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save price' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/tariffs', { kind: 'electricity', from: '2026-12-01', priceMilli: 18000 }));
});

test('earlier prices stay under the row, and from the fourth they fold', async () => {
	tariffs = [1, 2, 3, 4, 5, 6].reverse().map((m) => price('electricity', `2026-0${m}-01`, m * 1000));
	render(MeterPrices);
	const row = (await screen.findByText('Electricity', { selector: 'td' })).closest('tr')!;
	expect(within(row).getAllByText(/^Until /)).toHaveLength(3);
	await fireEvent.click(within(row).getByRole('button', { name: '2 more' }));
	expect(within(row).getAllByText(/^Until /)).toHaveLength(5);
});
