import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import ReservationPanel from './ReservationPanel.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, put, post }, errorText: (e: unknown) => String(e) }));

const res = {
	id: 'r1', code: 'ABC12345', status: 'confirmed', total: 350000, currency: 'USD', source: 'direct', createdAt: '2026-11-20T00:00:00Z',
	guest: { id: 'g1', name: 'Ana Reyes' },
	rooms: [{ id: 'rr1', roomTypeId: 't1', roomTypeName: 'Studio', roomId: null, roomNumber: null, ratePlanId: 'p', from: '2026-12-01', to: '2027-01-15', adults: 1, children: 0, nights: [] }]
};
const folio = (agreementNeeded: boolean) => ({
	folioId: 'f1', currency: 'USD', payments: [], total: 224000, paid: 0, refunded: 0, balance: 224000,
	lines: [
		{ id: 'l1', kind: 'room', description: 'Studio, 2026-12-01 to 2026-12-30', quantity: 1, unitPrice: 140000, amount: 140000, periodId: 'm1' },
		{ id: 'l2', kind: 'tax', description: 'City tax 10%', quantity: 1, unitPrice: 14000, amount: 14000, periodId: 'm1' },
		{ id: 'l3', kind: 'room', description: 'Studio, 2026-12-31 to 2027-01-14', quantity: 1, unitPrice: 70000, amount: 70000, periodId: 'm2' },
		{ id: 'l4', kind: 'extra', description: 'Parking', quantity: 1, unitPrice: 2000, amount: 2000 }
	],
	longStay: { otherTotal: 2000, otherOwed: 0, dueNow: 0,
		agreementNeeded, agreementOn: null, deposit: { due: 150000, held: 0, waiting: 0, applied: 0, returned: 0 },
		periods: [
			{ id: 'm1', seq: 1, from: '2026-12-01', to: '2026-12-30', dueOn: '2026-12-01', status: 'upcoming', total: 154000 },
			{ id: 'm2', seq: 2, from: '2026-12-31', to: '2027-01-14', dueOn: '2026-12-31', status: 'upcoming', total: 70000 }
		]
	}
});

function serve(agreementNeeded: boolean) {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) return folio(agreementNeeded);
		if (path.endsWith('/meals')) return { from: '2026-11-30', to: '2026-12-02', orders: [] };
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		if (path.endsWith('/thread')) return { pinned: [], items: [] };
		return [];
	});
}

beforeEach(() => {
	get.mockReset(); put.mockReset(); put.mockResolvedValue({});
	session.current = { user: { id: 'u', name: 'Lan', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'front_desk' }], viewAs: '' };
});

test('the money tab of a long stay shows one row for each month, then the other charges', async () => {
	serve(false);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	const table = await screen.findByRole('table', { name: 'Monthly bills' });
	const rows = within(table).getAllByRole('row').map((r) => r.textContent!.replace(/\s+/g, ' ').trim());
	expect(rows[0]).toBe('Month 1, Dec 1 to Dec 30 Upcoming Due Dec 1. Includes City tax 10% $140.00$1,540.00');
	expect(rows[1]).toBe('Month 2, Dec 31 to Jan 14 Upcoming Due Dec 31$700.00');
	expect(rows[2]).toBe('Parking$20.00');
	expect(screen.queryByRole('checkbox', { name: 'Written agreement on file' })).toBeNull();
});

test('the rent of the months not sent yet can be changed by the owner, manager or revenue, not the front desk', async () => {
	serve(false);
	const { unmount } = render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByText('Ana Reyes');
	expect(screen.queryByRole('heading', { name: 'Change the rent' })).toBeNull();
	unmount();
	session.current = { ...session.current!, memberships: [{ propertyId: '', propertyName: '', role: 'manager' }] };
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByRole('heading', { name: 'Change the rent' })).toBeInTheDocument();
});

test('a sent month that is paid is invoiced on its own', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) {
			const f = folio(false);
			return { ...f, longStay: { ...f.longStay, otherTotal: 2000, otherOwed: 2000, dueNow: 2000, periods: [{ ...f.longStay.periods[0], status: 'open', owed: 0 }, f.longStay.periods[1]] } };
		}
		if (path.includes('/invoice-settings')) return { vatPercent: 8, provider: 'sepay' };
		if (path.includes('/invoice')) return { invoice: null };
		if (path.endsWith('/meals')) return { from: '2026-11-30', to: '2026-12-02', orders: [] };
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		if (path.endsWith('/thread')) return { pinned: [], items: [] };
		return [];
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	expect(await screen.findByRole('button', { name: 'Month 1' })).toBeTruthy();
	expect(screen.getByRole('button', { name: 'Other charges' })).toBeTruthy();
	await fireEvent.click(await screen.findByRole('button', { name: 'Issue invoice' }));
	const form = (await screen.findByLabelText('Buyer address')).closest('form')!;
	await fireEvent.input(screen.getByLabelText('Buyer address'), { target: { value: '9 Hai Ba Trung' } });
	await fireEvent.submit(form);
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/folios/f1/invoice', expect.objectContaining({ billingPeriodId: 'm1' })));
	expect(get).toHaveBeenCalledWith('/api/folios/f1/invoice?billingPeriodId=m1');
});

test('the money tab has the deposit, and a bill paid from it offers no refund', async () => {
	serve(false);
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) return { ...folio(false), payments: [{ id: 'p1', method: 'deposit', amount: 8280, note: 'Final bill', status: 'paid', createdAt: '', refunds: [] }] };
		if (path.endsWith('/meals')) return { from: '2026-11-30', to: '2026-12-02', orders: [] };
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		if (path.endsWith('/thread')) return { pinned: [], items: [] };
		return [];
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	expect(await screen.findByText('Deposit to take $1,500.00')).toBeTruthy();
	expect(screen.getByText('Deposit $82.80, Final bill')).toBeTruthy();
	expect(screen.queryByRole('button', { name: /Refund the rest/ })).toBeNull();
});

test('a tax rule that reads a written agreement adds the box to the booking tab, and the date is saved', async () => {
	serve(true);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	const box = await screen.findByRole('checkbox', { name: 'Written agreement on file' });
	expect(box).not.toBeChecked();
	await fireEvent.click(box);
	// Ticking proposes today, which the desk can change.
	const date = screen.getByLabelText('Filed on') as HTMLInputElement;
	await fireEvent.input(date, { target: { value: '2026-11-28' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save agreement' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/reservations/r1/written-agreement', { on: '2026-11-28' }));
});

test('the booking tab reads the meters only while the stay is still on', async () => {
	serve(false);
	const { unmount } = render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await waitFor(() => expect(get).toHaveBeenCalledWith('/api/reservations/r1/meters'));
	unmount();
	get.mockClear();
	res.status = 'checked_out';
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByText('Checked out');
	expect(get).not.toHaveBeenCalledWith('/api/reservations/r1/meters');
	res.status = 'confirmed';
});

test('checking out a long stay early shows the rent that still runs before anything happens', async () => {
	serve(false);
	const served = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => (path === '/api/reservations/r1' ? { ...res, status: 'checked_in' } : served(path)));
	post.mockReset().mockResolvedValue({ early: true, rentTo: '2026-12-29', total: 168000, previousTotal: 280000, balance: 168000, currency: 'USD' });
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Check out' }));
	await fireEvent.click(await screen.findByRole('button', { name: 'Check out anyway' }));
	expect(await screen.findByRole('dialog', { name: 'Check out early' })).toBeTruthy();
	expect(post).toHaveBeenCalledTimes(1);
	expect(post).toHaveBeenCalledWith('/api/reservations/r1/check-out', { preview: true });
});

const paymentInput = async () => {
	await screen.findAllByRole('button', { name: 'Take payment' });
	return document.querySelector('#payment-form input[inputmode="decimal"]')!;
};

test('a long stay payment box does not start with the whole stay', async () => {
	serve(false);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	const amount = (await paymentInput()) as HTMLInputElement;
	expect(amount.value).toBe('');
});

test('a long stay payment above what is due now asks first', async () => {
	serve(false);
	post.mockRejectedValue(new Error('stop here'));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	const amount = await paymentInput();
	await fireEvent.input(amount, { target: { value: '300' } });
	await fireEvent.submit(document.getElementById('payment-form')!);
	expect(await screen.findByRole('dialog', { name: 'Payment is more than is due now' })).toBeTruthy();
	expect(post).not.toHaveBeenCalledWith('/api/folios/f1/payments', expect.anything(), expect.anything());
	await fireEvent.click(screen.getByRole('button', { name: /Take .* now/ }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/folios/f1/payments', expect.objectContaining({ amount: 30000 }), expect.anything()));
});

test('a month paid in advance reads Paid, and the cancel dialog names the held deposit', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) {
			const f = folio(false);
			return { ...f, longStay: { ...f.longStay, deposit: { ...f.longStay.deposit, held: 150000 }, periods: [{ ...f.longStay.periods[0], owed: 0 }, f.longStay.periods[1]] } };
		}
		if (path.endsWith('/cancel-preview')) return { free: true, what: '', fee: 0, paid: 0, owed: 0, refund: 0 };
		if (path.endsWith('/meals')) return { from: '2026-11-30', to: '2026-12-02', orders: [] };
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		if (path.endsWith('/thread')) return { pinned: [], items: [] };
		return [];
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	const table = await screen.findByRole('table', { name: 'Monthly bills' });
	expect(within(table).getAllByRole('row')[0].textContent).toContain('Paid');
	await fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
	await fireEvent.click(await screen.findByRole('menuitem', { name: 'Cancel booking' }));
	expect(await screen.findByText(/held deposit of .* stays held/)).toBeTruthy();
});

test('the booking tab shows the meals of the stay to the desk', async () => {
	serve(false);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('No meals ordered.')).toBeInTheDocument();
});

// otherOwed already counts every open or issued month, so a sent month must not be added a second time.
test('the amount to take is the sent month once, not the month plus the owed total', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) {
			const f = folio(false);
			return { ...f, balance: 3000, longStay: { ...f.longStay, otherOwed: 1000, dueNow: 1000, periods: [{ ...f.longStay.periods[0], status: 'open', owed: 1000 }, f.longStay.periods[1]] } };
		}
		if (path.includes('/invoice-settings')) return { vatPercent: 8, provider: 'sepay' };
		if (path.includes('/invoice')) return { invoice: null };
		if (path.endsWith('/meals')) return { from: '2026-11-30', to: '2026-12-02', orders: [] };
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		return [];
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	expect(await screen.findByDisplayValue('10.00')).toBeTruthy();
});

test('a sent month that is not due yet is not asked for', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) {
			const f = folio(false);
			return { ...f, balance: 3000, longStay: { ...f.longStay, otherOwed: 1000, dueNow: 400 } };
		}
		if (path.includes('/invoice-settings')) return { vatPercent: 8, provider: 'sepay' };
		if (path.includes('/invoice')) return { invoice: null };
		if (path.endsWith('/meals')) return { from: '2026-11-30', to: '2026-12-02', orders: [] };
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		return [];
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	expect(await screen.findByDisplayValue('4.00')).toBeTruthy();
});

test('a month paid ahead of its bill reads Paid, and so does a sent one paid over', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) {
			const f = folio(false);
			return { ...f, longStay: { ...f.longStay, periods: [{ ...f.longStay.periods[0], status: 'open', owed: -100 }, { ...f.longStay.periods[1], owed: 70000 }] } };
		}
		if (path.endsWith('/meals')) return { from: '2026-11-30', to: '2026-12-02', orders: [] };
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		if (path.endsWith('/thread')) return { pinned: [], items: [] };
		return [];
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	const rows = within(await screen.findByRole('table', { name: 'Monthly bills' })).getAllByRole('row');
	expect(rows[0].textContent).toContain('Paid');
	expect(rows[1].textContent).not.toContain('Paid');
});
