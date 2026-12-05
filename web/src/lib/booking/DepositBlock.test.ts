import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import DepositBlock from './DepositBlock.svelte';
import { session } from '#lib/session.svelte.ts';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { post }, errorText: (e: unknown) => String(e) }));

const none = { due: 150000, held: 0, waiting: 0, applied: 0, returned: 0 };
const props = (over: object = {}) => ({ id: 'r1', deposit: none, balance: 8280, currency: 'USD', status: 'checked_in', onchange: vi.fn(), ...over });
const as = (role: string) => {
	session.current = { user: { id: 'u', name: 'Lan', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role }], viewAs: '' } as never;
};

beforeEach(() => {
	post.mockReset();
	post.mockResolvedValue({ status: 'done' });
	as('front_desk');
});

test('the desk takes the deposit that is still due', async () => {
	render(DepositBlock, props());
	expect(screen.getByText('Deposit to take $1,500.00')).toBeTruthy();
	await fireEvent.click(screen.getByRole('button', { name: 'Take deposit' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/deposit', { method: 'cash', amount: 150000, note: '' }));
});

test('a held deposit is not rent, someone with no use cannot apply it and it is not returned before move out', () => {
	render(DepositBlock, props({ deposit: { ...none, held: 150000 } }));
	expect(screen.getByText('Deposit held $1,500.00, not rent')).toBeTruthy();
	expect(screen.getByText('Returned after move out, once the room is checked.')).toBeTruthy();
	expect(screen.queryByRole('button', { name: 'Take deposit' })).toBeNull();
	expect(screen.queryByRole('button', { name: 'Apply deposit' })).toBeNull();
	expect(screen.queryByRole('button', { name: /^Refund/ })).toBeNull();
});

test('the desk applies it to rent and charges, with no damage choice', async () => {
	render(DepositBlock, props({ deposit: { ...none, held: 150000, uses: ['bill'] } }));
	expect(screen.queryByText('Damage')).toBeNull();
	await fireEvent.input(screen.getByLabelText('What it pays for'), { target: { value: 'Rent' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Apply deposit' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/deposit/apply', { amount: 8280, use: 'bill', reason: 'Rent' }));
});

test('a manager picks damage', async () => {
	as('manager');
	render(DepositBlock, props({ deposit: { ...none, held: 150000, uses: ['bill', 'damage'] } }));
	await fireEvent.click(screen.getByText('Damage'));
	await fireEvent.input(screen.getByLabelText('What it pays for'), { target: { value: 'Lamp' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Apply deposit' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/deposit/apply', { amount: 8280, use: 'damage', reason: 'Lamp' }));
});

test('a manager applies no more than the bill, with a reason', async () => {
	as('manager');
	render(DepositBlock, props({ deposit: { ...none, held: 150000, uses: ['bill', 'damage'] } }));
	const apply = screen.getByRole('button', { name: 'Apply deposit' }) as HTMLButtonElement;
	expect(apply.disabled).toBe(true);
	await fireEvent.input(screen.getByLabelText('What it pays for'), { target: { value: 'Final bill' } });
	await fireEvent.click(apply);
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/deposit/apply', { amount: 8280, use: 'bill', reason: 'Final bill' }));
});

test('deposit money the bill no longer needs can be refunded', () => {
	render(DepositBlock, props({ deposit: { ...none, applied: 100000, back: 100000 }, status: 'cancelled' }));
	expect(screen.getByText('$1,000.00 used on the bill is no longer needed and can be returned.')).toBeTruthy();
	expect(screen.getByRole('button', { name: 'Refund $1,000.00' })).toBeTruthy();
});

test('after move out the desk returns what is free, and a waiting return is named', async () => {
	render(DepositBlock, props({ status: 'checked_out', balance: 0, deposit: { ...none, held: 150000, waiting: 8280 } }));
	expect(screen.getByText('A return of $82.80 waits for approval.')).toBeTruthy();
	await fireEvent.click(screen.getByRole('button', { name: 'Refund $1,417.20' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/deposit/refund', { amount: 141720, reason: 'Deposit return' }));
});

test('the amount is typed and shown with thousands marks and a currency sign', async () => {
	render(DepositBlock, props());
	const box = screen.getByLabelText('Amount') as HTMLInputElement;
	expect(box.value).toBe('1,500.00');
	await fireEvent.input(box, { target: { value: '1234567' } });
	expect(box.value).toBe('1,234,567');
	expect(screen.getByText('$')).toBeTruthy();
});
