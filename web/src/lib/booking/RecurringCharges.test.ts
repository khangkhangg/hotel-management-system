import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import RecurringCharges from './RecurringCharges.svelte';

const get = vi.hoisted(() => vi.fn());
const remove = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, delete: remove } }));

const charges = [
	{ id: 'c1', description: 'Internet', quantity: 1, price: 1500, to: null },
	{ id: 'c2', description: 'Parking', quantity: 2, price: 3000, to: '2026-12-03' }
];
beforeEach(() => {
	get.mockReset().mockResolvedValue(charges);
	remove.mockReset().mockResolvedValue(undefined);
});

test('lists the monthly charges and ends one only after the effect is confirmed', async () => {
	const onchange = vi.fn();
	render(RecurringCharges, { id: 'r1', currency: 'USD', canEnd: true, onchange });
	expect(await screen.findByText('Internet', { selector: 'li > span' })).toBeInTheDocument();
	expect(screen.getByText('$15.00 a month')).toBeInTheDocument();
	expect(screen.getByText('Parking × 2')).toBeInTheDocument();
	expect(screen.getByText('Ended Dec 3')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: /End Parking/ })).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'End Internet' }));
	const dialog = within(screen.getByRole('dialog', { name: 'End Internet?' }));
	expect(remove).not.toHaveBeenCalled();
	await fireEvent.click(dialog.getByRole('button', { name: 'End charge' }));
	await waitFor(() => expect(onchange).toHaveBeenCalled());
	expect(remove).toHaveBeenCalledWith('/api/reservations/r1/recurring-charges/c1');
});

test('a stay that is over keeps the list with nothing to end', async () => {
	render(RecurringCharges, { id: 'r1', currency: 'USD', canEnd: false });
	expect(await screen.findByText('Internet', { selector: 'li > span' })).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: /^End/ })).toBeNull();
});
