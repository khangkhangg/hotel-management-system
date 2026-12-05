import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api: { get, post }, errorText: (e: unknown) => String(e) }));

const day = { date: '2026-11-23', provider: 'stripe', currency: 'USD', payments: 1, gross: 20000, refunds: 3000, net: 17000 };
const settled = { ...day, imported: true, fees: 1000, stillToCome: 16000, late: 16000 };
const plain = { ...day, imported: false, fees: 0, stillToCome: 0, late: 0 };
const bill = { provider: 'booking.com', currency: 'USD', reference: 'inv_oct', amount: 45000, dueOn: '2026-11-15', paidOn: null, late: true };

function feed(rows: unknown[], bills: unknown[] = []) {
	get.mockImplementation((path: string) => Promise.resolve(path.startsWith('/api/payouts/bills') ? bills : rows));
}

test('imported days show fees, what is still to come and what is late', async () => {
	feed([settled]);
	render(Page);
	const table = await screen.findByRole('table', { name: 'Payouts' });
	for (const head of ['Fees', 'Still to come', 'Late']) expect(within(table).getByRole('columnheader', { name: head })).toBeInTheDocument();
	expect(screen.getByText('$10.00')).toBeInTheDocument();
	expect(screen.getAllByText('$160.00').length).toBe(2);
	expect(screen.getByText('Late: $160.00 was due and has not reached the bank.')).toBeInTheDocument();
});

test('a day with no report shows a dash and one line saying how to fill it in', async () => {
	feed([plain]);
	render(Page);
	expect(await screen.findByText(/No settlement report imported/)).toBeInTheDocument();
	expect(screen.getAllByText('—').length).toBe(3);
	expect(screen.queryByText(/was due and has not reached/)).toBeNull();
});

test('commission bills list the channel, the amount and whether it is late', async () => {
	feed([settled], [bill]);
	render(Page);
	const bills = within(await screen.findByRole('table', { name: 'Commission bills' }));
	expect(bills.getByText('booking.com')).toBeInTheDocument();
	expect(bills.getByText('$450.00')).toBeInTheDocument();
	expect(bills.getByText('Late')).toBeInTheDocument();
});

test('export downloads every row, not only the ones showing', async () => {
	feed([settled]);
	const make = vi.fn((_blob: Blob) => 'blob:x');
	vi.stubGlobal('URL', Object.assign(URL, { createObjectURL: make, revokeObjectURL: vi.fn() }));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Export' }));
	const blob = make.mock.calls[0][0];
	expect(await blob.text()).toContain('2026-11-23,stripe,USD,200.00,30.00,170.00,10.00,160.00,160.00');
});

test('export is not offered with no rows', async () => {
	feed([]);
	render(Page);
	await screen.findByText('No online payments');
	expect(screen.queryByRole('button', { name: 'Export' })).toBeNull();
});

test('a manager imports a settlement report from a file', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'manager' }], viewAs: '' };
	session.activeProperty = 'p';
	feed([]);
	post.mockResolvedValue(undefined);
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Import report' }));
	await fireEvent.input(screen.getByLabelText('Provider'), { target: { value: 'stripe' } });
	const file = new File(['reference,forDate,expectedOn,amount,fee\npo_1,2026-11-23,2026-11-25,170.00,10'], 'r.csv');
	await fireEvent.change(screen.getByLabelText('Report file'), { target: { files: [file] } });
	await screen.findByText('1 lines read from the file.');
	await fireEvent.submit(document.getElementById('import-form')!);
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/payouts/import', { provider: 'stripe', currency: 'USD', lines: [{ reference: 'po_1', kind: '', forDate: '2026-11-23', expectedOn: '2026-11-25', paidOn: null, amount: 17000, fee: 1000 }] }));
});

test('days are written as dates the person reads, and the import button says what it waits for', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'manager' }], viewAs: '' };
	session.activeProperty = 'p';
	feed([settled]);
	render(Page);
	expect(await screen.findByText('Nov 23')).toBeInTheDocument();
	expect(screen.queryByText('2026-11-23')).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Import report' }));
	expect(await screen.findByText('Type the provider and choose a file to import.')).toBeInTheDocument();
});
