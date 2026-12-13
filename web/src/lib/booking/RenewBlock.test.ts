import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import RenewBlock from './RenewBlock.svelte';
import type { BillingPeriod } from './types.ts';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { post } }));

const month = (seq: number, from: string, status: BillingPeriod['status']): BillingPeriod => ({ id: `m${seq}`, seq, from, to: from, dueOn: from, status, total: 140000, owed: 0 });
const periods = [month(1, '2026-11-23', 'open'), month(2, '2026-12-23', 'upcoming'), month(3, '2027-01-22', 'upcoming')];
const cost = { from: '2027-01-22', monthlyRent: 200000, total: 740000, previousTotal: 560000, balance: 740000, currency: 'USD' };

beforeEach(() => post.mockReset().mockResolvedValue(cost));

test('only months not sent yet can take the new rent, and the cost is shown before the change', async () => {
	const onchange = vi.fn();
	render(RenewBlock, { id: 'r1', periods, currency: 'USD', onchange });
	const from = screen.getByLabelText('From month') as HTMLSelectElement;
	expect([...from.options].map((o) => o.value)).toEqual(['2026-12-23', '2027-01-22']);
	await fireEvent.change(from, { target: { value: '2027-01-22' } });
	await fireEvent.input(screen.getByLabelText('New rent per month'), { target: { value: '2000' } });
	await fireEvent.click(screen.getByRole('button', { name: 'See the cost' }));
	expect(post).toHaveBeenLastCalledWith('/api/reservations/r1/long-stay/renew', { from: '2027-01-22', monthlyRent: 200000, preview: true });
	expect(await screen.findByText(/Stay total \$7,400\.00 instead of \$5,600\.00/)).toBeTruthy();
	await fireEvent.click(screen.getByRole('button', { name: 'Change rent' }));
	const dialog = screen.getByRole('dialog', { name: /Change the rent from/ });
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Change rent' }));
	await waitFor(() => expect(onchange).toHaveBeenCalled());
	expect(post).toHaveBeenLastCalledWith('/api/reservations/r1/long-stay/renew', { from: '2027-01-22', monthlyRent: 200000, preview: false });
});

test('a stay with no month left to change shows nothing', () => {
	render(RenewBlock, { id: 'r1', periods: [periods[0]], currency: 'USD', onchange: vi.fn() });
	expect(screen.queryByLabelText('New rent per month')).toBeNull();
});

test('the first month that can change is already picked, and its rent now is shown', () => {
	const rented = [periods[0], { ...periods[1], rent: 140000 }];
	render(RenewBlock, { id: 'r1', periods: rented, currency: 'USD', onchange: vi.fn() });
	expect(screen.getByLabelText('From month')).toHaveValue('2026-12-23');
	expect(screen.getByText('Rent now: $1,400.00 a month')).toBeInTheDocument();
});

test('a rent that cannot be read is named at the field and keeps See the cost off', async () => {
	render(RenewBlock, { id: 'r1', periods, currency: 'VND', onchange: vi.fn() });
	const field = screen.getByLabelText('New rent per month');
	const cost = screen.getByRole('button', { name: 'See the cost' });
	expect(cost).toBeDisabled();
	for (const typed of ['1,5', '-1', 'abc']) {
		await fireEvent.input(field, { target: { value: typed } });
		expect(cost, typed).toBeDisabled();
		expect(screen.queryAllByText(/plain number/).length, typed).toBeGreaterThan(0);
	}
	await fireEvent.input(field, { target: { value: '2300000' } });
	expect(cost).toBeEnabled();
});
