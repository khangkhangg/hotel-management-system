import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

const bill = { reservationId: 'r1', folioId: 'f1', room: '210', seq: 2, from: '2026-11-01', dueOn: '2026-11-01', daysLate: 0, total: 160540, owed: 160540, metersMissing: false, reference: 'LS-7K2M4Q', lines: [{ description: 'Studio, November', amount: 160540 }] };
const late = { ...bill, id: 'b1', guest: 'Hugo Tran', status: 'late', daysLate: 24 };
const draft = { ...bill, id: 'b2', guest: 'Ana Reyes', status: 'draft', metersMissing: true };

function show(role: 'front_desk' | 'manager', deposits: number | null, rows: object[] = [late, draft], currency = 'USD') {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role }], viewAs: '' };
	session.activeProperty = 'p';
	get.mockResolvedValue({ currency, rows, billed: { amount: 729000, count: 5 }, late: 160540, deposits });
	post.mockReset().mockResolvedValue({});
	render(Page);
}
afterEach(() => vi.clearAllMocks());

test('the desk takes what a late bill still owes, with its reference', async () => {
	show('front_desk', null);
	await fireEvent.click(await screen.findByRole('button', { name: 'Take payment from Hugo Tran' }));
	expect(screen.getByText('Late, 24 days')).toBeInTheDocument();
	expect(screen.getByText('1 late bill')).toBeInTheDocument();
	expect(screen.queryByText('Deposits held')).not.toBeInTheDocument();
	const dialog = within(screen.getByRole('dialog', { name: 'Take payment' }));
	await fireEvent.click(dialog.getByRole('button', { name: 'Take payment' }));
	expect(post).toHaveBeenCalledWith('/api/folios/f1/payments', { method: 'cash', amount: 160540, note: 'LS-7K2M4Q' }, expect.any(String));
});

test('a draft with a missing reading is sent without it only by a manager', async () => {
	show('manager', 550000);
	expect(await screen.findByText('Deposits held')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Check bill for Ana Reyes' }));
	expect(screen.getByText('Studio, November')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Issue without this reading' }));
	expect(post).toHaveBeenCalledWith('/api/billing-periods/b2/statement', { withoutReading: true }, expect.any(String));
});

test('the desk cannot send a bill with a missing reading, and the filter narrows the list', async () => {
	show('front_desk', null);
	await fireEvent.click(await screen.findByRole('button', { name: 'Check bill for Ana Reyes' }));
	expect(screen.queryByRole('button', { name: /^Issue/ })).not.toBeInTheDocument();
	expect(screen.getByText('A meter reading is missing. A manager can issue the bill without it.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Draft' }));
	expect(screen.queryByText('Hugo Tran')).not.toBeInTheDocument();
});

test('what a cancelled stay owes has no month or due day, and can be taken', async () => {
	show('front_desk', null, [{ ...bill, id: 'f1', guest: 'Marta Ruiz', status: 'open', from: '', dueOn: '', lines: [], cancelled: true }]);
	expect(await screen.findByText('Cancel fee')).toBeInTheDocument();
	expect(screen.getByText('Cancelled')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Take payment from Marta Ruiz' }));
	const dialog = within(screen.getByRole('dialog', { name: 'Take payment' }));
	expect(dialog.getByText('Marta Ruiz, cancelled stay')).toBeInTheDocument();
});

test('the desk asks the owner to waive a late fee, with a reason', async () => {
	show('front_desk', null, [{ ...late, lateFee: 2500, waiver: '' }]);
	await fireEvent.click(await screen.findByRole('button', { name: /Ask the owner.*Hugo Tran/ }));
	expect(screen.getByText('includes $25.00 late fee')).toBeInTheDocument();
	const dialog = within(screen.getByRole('dialog', { name: 'Ask the owner to waive $25.00' }));
	await fireEvent.input(dialog.getByLabelText('Reason'), { target: { value: 'Bank was closed' } });
	await fireEvent.click(dialog.getByRole('button', { name: 'Send request' }));
	expect(post).toHaveBeenCalledWith('/api/billing-periods/b1/late-fee/waiver', { reason: 'Bank was closed' }, expect.any(String));
});

test('the amount shows grouped thousands with the currency sign and a decimal keypad', async () => {
	show('front_desk', null);
	await fireEvent.click(await screen.findByRole('button', { name: 'Take payment from Hugo Tran' }));
	const field = within(screen.getByRole('dialog', { name: 'Take payment' })).getByLabelText('Amount') as HTMLInputElement;
	expect(field.value).toBe('1,605.40');
	expect(field.inputMode).toBe('decimal');
	await fireEvent.input(field, { target: { value: '1234567' } });
	expect(field.value).toBe('1,234,567');
});

test('the month of a bill stays visible on a tablet, so three Paid rows for one guest can be told apart', async () => {
	const { readFileSync } = await import('node:fs');
	expect(readFileSync('src/routes/(app)/money/statements/+page.svelte', 'utf8')).toMatch(/id: 'bill'[^\n]*priority: 'detail'/);
});

test('Take payment refuses an empty or unreadable amount', async () => {
	show('front_desk', null, [late], 'VND');
	await fireEvent.click(await screen.findByRole('button', { name: 'Take payment from Hugo Tran' }));
	const dialog = within(screen.getByRole('dialog', { name: 'Take payment' }));
	const field = dialog.getByLabelText('Amount');
	const button = () => dialog.getByRole('button', { name: 'Take payment' }); // a disabled button with a reason is drawn anew
	for (const typed of ['1,5', '-1', 'abc', '']) {
		await fireEvent.input(field, { target: { value: '' } }); // typed into an emptied field, not over the old amount
		await fireEvent.input(field, { target: { value: typed } });
		expect(button(), typed).toBeDisabled();
		expect(dialog.queryAllByText(/plain number/).length, typed).toBeGreaterThan(0);
	}
});
