import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import ReservationPanel from './ReservationPanel.svelte';
import { ApiError } from '#lib/api.ts';
import { applyLocale, loadLocale } from '#lib/i18n.ts';
import { toasts } from '#lib/ui/toast.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post }, errorText: (e: unknown) => String(e) }));

const day = (plus: number) => new Date(Date.now() + plus * 86400000).toISOString().slice(0, 10);
const stay = (roomId: string | null, roomNumber: string | null, from = day(0), to = day(2)) => ({
	id: 'r1', code: 'ABC12345', status: 'confirmed', total: 24000, currency: 'USD', source: 'direct', createdAt: '2026-11-20T00:00:00Z',
	guest: { id: 'g1', name: 'Ben Carter', email: 'ben@example.com', phone: '+84 90 000 0000', country: 'VN' },
	rooms: [{ id: 'rr1', roomTypeId: 't1', roomTypeName: 'Deluxe', roomId, roomNumber, ratePlanId: 'p', from, to, adults: 2, children: 0, nights: [{}, {}] }]
});
const rooms = [
	{ id: 'a', number: '101', floor: 1, status: 'clean', roomTypeId: 't1', roomTypeName: 'Deluxe' },
	{ id: 'b', number: '102', floor: 1, status: 'clean', roomTypeId: 't1', roomTypeName: 'Deluxe' }
];
const folio = (balance: number) => ({ folioId: 'f1', currency: 'USD', lines: [], payments: [], total: 24000, paid: 24000 - balance, refunded: 0, balance });

function serve(res: ReturnType<typeof stay>, balance: number) {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/reservations/r1') return res;
		if (path.endsWith('/folio')) return folio(balance);
		if (path === '/api/rooms') return rooms;
		if (path.includes('/free-rooms')) return [{ id: 'b', number: '102' }]; // 101 is clean but another stay holds it
		if (path.endsWith('/cancel-risk')) return { level: 'low', reasons: [] };
		if (path.endsWith('/thread')) return { pinned: [], items: [] };
		return [];
	});
}
const calls = () => post.mock.calls.map((c) => c[0] as string);

beforeEach(() => { get.mockReset(); post.mockReset(); post.mockResolvedValue({}); });

test('a stay with no room and nothing owed offers no Check in, only the room step, then Check in', async () => {
	serve(stay(null, null), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.change(await screen.findByRole('combobox', { name: 'Room' }) as HTMLSelectElement, { target: { value: 'b' } });
	expect(screen.queryByRole('button', { name: /check in/i })).toBeNull();
	expect(screen.getByRole('button', { name: 'Choose a room' })).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Assign room' }));
	await waitFor(() => expect(calls()).toEqual(['/api/reservations/r1/assign']));
});

test('the room choice for a stay with no room lists only rooms the server says are free', async () => {
	serve(stay(null, null), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	const pick = await screen.findByRole('combobox', { name: 'Room' });
	await waitFor(() => expect(pick.textContent).toContain('102'));
	expect(pick.textContent).not.toContain('101');
});

test('clean rooms come first in the room choice and a dirty one says so', async () => {
	serve(stay(null, null), 0);
	const base = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => {
		if (path === '/api/rooms') return [{ ...rooms[0], status: 'dirty' }, rooms[1]];
		if (path.includes('/free-rooms')) return [{ id: 'a', number: '101' }, { id: 'b', number: '102' }];
		return base(path);
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	const pick = await screen.findByRole('combobox', { name: 'Room' });
	await waitFor(() => expect(pick.textContent).toContain('101'));
	expect(pick.textContent).toMatch(/102 \(Clean\).*101 \(Dirty\)/);
});

test('a stay with a room and a balance takes the payment, then checks in', async () => {
	serve(stay('b', '102'), 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Take $240.00 and check in' }));
	await waitFor(() => expect(calls()).toEqual(['/api/reservations/r1/take-payment-and-check-in']));
	expect(post.mock.calls[0][1]).toMatchObject({ method: 'cash', amount: 24000 });
});

test('with no room and a balance, the footer offers no payment or Check in until a room is assigned', async () => {
	serve(stay(null, null), 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.change(await screen.findByRole('combobox', { name: 'Room' }) as HTMLSelectElement, { target: { value: 'b' } });
	expect(screen.queryByRole('button', { name: /check in/i })).toBeNull();
	expect(calls()).toEqual([]);
});

test('a payment that fails stops the chain, so the guest is not checked in', async () => {
	serve(stay('b', '102'), 24000);
	post.mockRejectedValueOnce(new Error('card declined'));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Take $240.00 and check in' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('card declined');
	expect(calls()).toEqual(['/api/reservations/r1/take-payment-and-check-in']);
});

test('a stay that is ready and paid keeps the plain Check in button', async () => {
	serve(stay('b', '102'), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Check in' }));
	await waitFor(() => expect(calls()).toEqual(['/api/reservations/r1/check-in']));
});

test('the footer lets the desk pick how the balance is paid before the chain runs', async () => {
	serve(stay('b', '102'), 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Card terminal' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Take $240.00 and check in' }));
	await waitFor(() => expect(post.mock.calls[0][1]).toMatchObject({ method: 'card_terminal', amount: 24000 }));
});

test('choosing Pay later with no room still offers no Check in', async () => {
	serve(stay(null, null), 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Pay later' }));
	expect(screen.queryByRole('button', { name: /check in/i })).toBeNull();
});

test('Pay later on a stay that already has a room offers the plain Check in', async () => {
	serve(stay('b', '102'), 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Pay later' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Check in' }));
	await waitFor(() => expect(calls()).toEqual(['/api/reservations/r1/check-in']));
});

test('a room the desk chose is not replaced when the suggestion arrives late', async () => {
	let release: (v: { id: string; number: string }[]) => void = () => {};
	const late = new Promise<{ id: string; number: string }[]>((resolve) => (release = resolve));
	serve(stay(null, null), 0);
	const base = get.getMockImplementation()!;
	get.mockImplementation((path: string) => (path.includes('/free-rooms') ? late : base(path)));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	const select = (await screen.findByRole('combobox', { name: 'Room' })) as HTMLSelectElement;
	await fireEvent.change(select, { target: { value: 'a' } });
	release([{ id: 'b', number: '102' }]);
	await new Promise((r) => setTimeout(r, 50));
	await fireEvent.click(screen.getByRole('button', { name: 'Assign room' }));
	expect(post.mock.calls[0][1]).toMatchObject({ roomId: 'a' });
});

test('cancelling and marking a no-show each leave an Undo that puts the booking back', async () => {
	for (const [button, confirm] of [['Mark as no-show', null], ['Cancel booking', 'Cancel booking']] as const) {
		toasts.clear();
		post.mockClear();
		serve(stay('b', '102'), 0);
		const view = render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
		await fireEvent.click(await screen.findByRole('button', { name: 'More actions' }));
		await fireEvent.click(screen.getByRole('menuitem', { name: button }));
		if (confirm) await fireEvent.click(await screen.findByRole('button', { name: confirm }));
		await waitFor(() => expect(toasts.items.at(-1)?.undo).toBeDefined());
		const undo = toasts.items.at(-1)!.undo!;
		expect(undo.label).toBe('Undo');
		undo.run();
		await waitFor(() => expect(calls().at(-1)).toBe('/api/reservations/r1/undo'));
		view.unmount();
	}
});

test('changing the dates of a stay leaves an Undo that sets the old dates and room back', async () => {
	toasts.clear();
	serve(stay('b', '102'), 0);
	post.mockResolvedValue({ total: 36000, previousTotal: 24000 });
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByText('Change dates or room'));
	await fireEvent.input(screen.getByLabelText('Departure'), { target: { value: day(3) } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save changes' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/reservations/r1/reschedule', { reservationRoomId: 'rr1', from: day(0), to: day(3), roomId: 'b', expected: { from: day(0), to: day(2), roomId: 'b' } }));
	await waitFor(() => expect(toasts.items.at(-1)?.undo).toBeDefined());
	toasts.items.at(-1)!.undo!.run();
	// the Undo expects the stay as the change left it
	await waitFor(() => expect(post).toHaveBeenLastCalledWith('/api/reservations/r1/reschedule', { reservationRoomId: 'rr1', from: day(0), to: day(2), roomId: 'b', expected: { from: day(0), to: day(3), roomId: 'b' } }));
});

test('a refused date change names the other editor and keeps the typed date', async () => {
	serve(stay('b', '102'), 0);
	post.mockImplementationOnce(async () => {
		serve(stay('b', '102', day(0), day(4)), 0);
		throw new ApiError(409, 'changed', 'x', undefined, { changedBy: 'Linh' });
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByText('Change dates or room'));
	await fireEvent.input(screen.getByLabelText('Departure'), { target: { value: day(3) } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save changes' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('Linh changed this just before you. What you typed is kept.');
	expect(screen.getByLabelText('Departure')).toHaveValue(day(3));
	await fireEvent.click(screen.getByRole('button', { name: 'Save changes' }));
	await waitFor(() => expect(post).toHaveBeenLastCalledWith('/api/reservations/r1/reschedule', { reservationRoomId: 'rr1', from: day(0), to: day(3), roomId: 'b', expected: { from: day(0), to: day(4), roomId: 'b' } }));
});

test('a refund that waits for a manager leaves an Undo that withdraws it, and a done refund does not', async () => {
	for (const [status, hasUndo] of [['pending', true], ['done', false]] as const) {
		toasts.clear();
		post.mockReset();
		post.mockResolvedValue({ id: 'ref1', status });
		serve(stay('b', '102'), 0);
		const withPayment = { ...folio(0), payments: [{ id: 'pay1', method: 'cash', amount: 24000, note: '', status: 'paid', createdAt: '2026-11-25T00:00:00Z', refunds: [] }] };
		get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? withPayment : path === '/api/reservations/r1' ? stay('b', '102') : path === '/api/rooms' ? rooms : path.endsWith('/cancel-risk') ? { level: 'low', reasons: [] } : path.endsWith('/thread') ? { pinned: [], items: [] } : []));
		const view = render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
		await fireEvent.click(await screen.findByRole('button', { name: /^Money/ }));
		await fireEvent.input(await screen.findByLabelText('Reason for the refund'), { target: { value: 'guest unhappy' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Refund the rest of $240.00' }));
		expect(post).not.toHaveBeenCalledWith('/api/payments/pay1/refunds', expect.anything());
		await fireEvent.click(await screen.findByRole('button', { name: 'Confirm refund' }));
		await waitFor(() => expect(post).toHaveBeenCalledWith('/api/payments/pay1/refunds', { amount: 24000, reason: 'guest unhappy' }));
		await waitFor(() => expect(toasts.items.length).toBe(1));
		expect(toasts.items[0].undo !== undefined).toBe(hasUndo);
		if (hasUndo) {
			toasts.items[0].undo!.run();
			await waitFor(() => expect(post).toHaveBeenLastCalledWith('/api/refunds/ref1/withdraw'));
		}
		view.unmount();
	}
});

test('asking to confirm a refund scrolls the confirm button into view', async () => {
	const scroll = vi.fn();
	Element.prototype.scrollIntoView = scroll;
	serve(stay('b', '102', day(0), day(2)), 0);
	const withPayment = { ...folio(0), payments: [{ id: 'pay1', method: 'cash', amount: 24000, note: '', status: 'paid', createdAt: '2026-11-25T00:00:00Z', refunds: [] }] };
	const base = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? withPayment : base(path)));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: /^Money/ }));
	await fireEvent.input(await screen.findByLabelText('Reason for the refund'), { target: { value: 'again' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Refund the rest of $240.00' }));
	await screen.findByRole('button', { name: 'Confirm refund' });
	await waitFor(() => expect(scroll).toHaveBeenCalled());
});

test('a withdrawn refund request does not use up the payment, and the list says withdrawn', async () => {
	toasts.clear();
	post.mockReset();
	post.mockResolvedValue({ id: 'ref2', status: 'pending' });
	const withdrawn = { ...folio(0), payments: [{ id: 'pay1', method: 'cash', amount: 24000, note: '', status: 'paid', createdAt: '2026-11-25T00:00:00Z', refunds: [{ id: 'ref1', amount: 24000, reason: 'x', status: 'withdrawn' }] }] };
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? withdrawn : path === '/api/reservations/r1' ? stay('b', '102') : path === '/api/rooms' ? rooms : path.endsWith('/cancel-risk') ? { level: 'low', reasons: [] } : path.endsWith('/thread') ? { pinned: [], items: [] } : []));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: /^Money/ }));
	expect(await screen.findByText('Refund $240.00')).toBeInTheDocument();
	expect(screen.getByText('Withdrawn')).toHaveClass('badge');
	await fireEvent.input(screen.getByLabelText('Reason for the refund'), { target: { value: 'again' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Refund the rest of $240.00' }));
	await fireEvent.click(await screen.findByRole('button', { name: 'Confirm refund' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/payments/pay1/refunds', { amount: 24000, reason: 'again' }));
});

test('a stay that arrives later offers to assign or take payment, never to check in, and never takes money for a check-in that will be refused', async () => {
	serve(stay(null, null, day(10), day(12)), 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.change((await screen.findByRole('combobox', { name: 'Room' })) as HTMLSelectElement, { target: { value: 'b' } });
	await fireEvent.click(await screen.findByRole('button', { name: 'Assign 102 and take $240.00' }));
	await waitFor(() => expect(calls()).toEqual(['/api/reservations/r1/assign', '/api/folios/f1/payments']));
	expect(screen.queryByRole('button', { name: /check in/i })).toBeNull();
});

test('a stay that arrives later with a room and nothing owed has no check-in button, and says when it opens', async () => {
	serve(stay('b', '102', day(10), day(12)), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByText('Change dates or room');
	expect(screen.queryByRole('button', { name: /check in/i })).toBeNull();
	expect(screen.getByText(/Check-in opens on the arrival day/)).toBeInTheDocument();
});

test('a stay that arrives later shows no-show greyed out with the reason, not as a button that fails', async () => {
	serve(stay('b', '102', day(10), day(12)), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'More actions' }));
	expect(screen.getByRole('menuitem', { name: /no-show/ })).toHaveAttribute('aria-disabled', 'true');
	expect(screen.getByText(/cannot be done before the arrival day/)).toBeInTheDocument();
});

test('the payment method is a labelled group of choices in the body, shown only while money is owed', async () => {
	serve(stay('b', '102'), 24000);
	const view = render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	const group = await screen.findByRole('group', { name: 'Take payment at check-in' });
	expect(within(group).getAllByRole('button').map((b) => b.textContent?.trim())).toEqual(['Cash', 'Card terminal', 'Bank transfer', 'Other', 'Pay later']);
	expect(screen.queryByRole('combobox', { name: 'Method' })).toBeNull();
	view.unmount();
	serve(stay('b', '102'), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByText('Change dates or room');
	expect(screen.queryByRole('group', { name: 'Take payment at check-in' })).toBeNull();
});

test('the stay and its room come before the guest contact details', async () => {
	serve(stay(null, null), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	const stayHead = await screen.findByRole('heading', { name: 'Stay' });
	const guestHead = screen.getByRole('heading', { name: 'Guest' });
	expect(stayHead.compareDocumentPosition(guestHead) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
});

test('Ctrl+Enter presses the footer button', async () => {
	serve(stay('b', '102'), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByRole('button', { name: 'Check in' });
	await fireEvent.keyDown(document.querySelector('dialog')!, { key: 'Enter', ctrlKey: true });
	await waitFor(() => expect(calls()).toEqual(['/api/reservations/r1/check-in']));
});

test('a folio line shows its date the way every other screen does', async () => {
	const lines = { ...folio(0), lines: [{ id: 'l1', kind: 'room', description: 'Deluxe, night of 2026-11-25', quantity: 1, unitPrice: 12000, amount: 12000 }] };
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? lines : path === '/api/reservations/r1' ? stay('b', '102') : path === '/api/rooms' ? rooms : path.endsWith('/cancel-risk') ? { level: 'low', reasons: [] } : path.endsWith('/thread') ? { pinned: [], items: [] } : []));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: /^Money/ }));
	expect(await screen.findByText('Deluxe, night of Nov 25')).toBeInTheDocument();
});

test('the cancel dialog names the guest', async () => {
	serve(stay('b', '102'), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'More actions' }));
	await fireEvent.click(screen.getByRole('menuitem', { name: 'Cancel booking' }));
	expect(await screen.findByRole('heading', { name: "Cancel Ben Carter's booking" })).toBeInTheDocument();
});

test('a disabled refund button says why', async () => {
	const withPayment = { ...folio(0), payments: [{ id: 'pay1', method: 'cash', amount: 24000, note: '', status: 'paid', createdAt: '2026-11-25T00:00:00Z', refunds: [] }] };
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? withPayment : path === '/api/reservations/r1' ? stay('b', '102') : path === '/api/rooms' ? rooms : path.endsWith('/cancel-risk') ? { level: 'low', reasons: [] } : path.endsWith('/thread') ? { pinned: [], items: [] } : []));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: /^Money/ }));
	expect(await screen.findByText('Write a reason to refund.')).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText('Reason for the refund'), { target: { value: 'guest unhappy' } });
	expect(screen.queryByText('Write a reason to refund.')).toBeNull();
});

test('Ctrl+Enter in a text box does not press the footer button', async () => {
	serve(stay('b', '102'), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByRole('button', { name: 'Check in' });
	const box = document.createElement('textarea');
	document.querySelector('dialog')!.appendChild(box);
	await fireEvent.keyDown(box, { key: 'Enter', ctrlKey: true });
	expect(calls()).toEqual([]);
});

test('no-show and cancel live in a More menu, not in a block of buttons, and a checked-in stay has no such menu', async () => {
	serve(stay('b', '102'), 0);
	const view = render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByRole('button', { name: 'More actions' });
	expect(screen.queryByRole('heading', { name: 'Other actions' })).toBeNull();
	expect(screen.queryByRole('button', { name: 'Cancel booking' })).toBeNull();
	view.unmount();
	serve({ ...stay('b', '102'), status: 'checked_in' }, 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByRole('button', { name: 'Check out' });
	expect(screen.queryByRole('button', { name: 'More actions' })).toBeNull();
});

test('in Vietnamese the status chip, the stay summary and the source are Vietnamese', async () => {
	await loadLocale('vi');
	applyLocale('vi');
	try {
		serve({ ...stay(null, null), status: 'checked_in' }, 0);
		render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
		await screen.findByText('Đã nhận phòng');
		expect(screen.getByText('Nguồn: Trực tiếp')).toBeTruthy();
		expect(screen.getByText(/thg 12.*\(2 đêm\)/)).toBeTruthy();
		expect(screen.getByText('2 người lớn')).toBeTruthy();
		expect(document.body.textContent).not.toMatch(/adults|nights|Checked in/);
	} finally {
		applyLocale('en');
	}
});

test('a payment above the bill asks once, shows both figures, and sends nothing more until Credit to return', async () => {
	serve(stay('b', '102'), 24000);
	post.mockRejectedValueOnce(new ApiError(409, 'over_balance', 'more', undefined, { balance: 24000, amount: 30000 }));
	post.mockRejectedValueOnce(new ApiError(409, 'over_balance', 'more', undefined, { balance: 24000, amount: 30000 }));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	await fireEvent.input(await screen.findByLabelText('Amount'), { target: { value: '300' } });
	await fireEvent.submit(document.getElementById('payment-form')!);
	const dialog = await screen.findByRole('dialog', { name: 'Payment is more than the bill' });
	expect(dialog).toHaveTextContent('$240.00');
	expect(dialog).toHaveTextContent('$300.00');
	expect(dialog).toHaveTextContent('$60.00');
	expect(post).toHaveBeenCalledTimes(1);
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Change the amount' }));
	expect(post).toHaveBeenCalledTimes(1);
	await fireEvent.submit(document.getElementById('payment-form')!);
	await fireEvent.click(await screen.findByRole('button', { name: 'Credit to return' }));
	await waitFor(() => expect(post).toHaveBeenCalledTimes(3));
	expect(post.mock.calls[2][1]).toMatchObject({ amount: 30000, acceptCredit: true });
});

test('pressing Take payment twice records one payment, sent with a key', async () => {
	serve(stay('b', '102'), 24000);
	let release = () => {};
	post.mockImplementation((path: string) => (path.endsWith('/payments') ? new Promise((r) => (release = () => r({}))) : Promise.resolve({})));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	await fireEvent.input(await screen.findByLabelText('Amount'), { target: { value: '10' } });
	const take = screen.getByRole('button', { name: 'Take payment' });
	await fireEvent.click(take);
	await fireEvent.click(take);
	release();
	await waitFor(() => expect(calls().filter((c) => c.endsWith('/payments'))).toHaveLength(1));
	expect(post.mock.calls.find((c) => String(c[0]).endsWith('/payments'))?.[2]).toBeTruthy();
});

test('the Booking tab lists the extras the guest ordered', async () => {
	serve(stay(null, null), 0);
	const base = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? { ...folio(0), lines: [{ id: 'l1', kind: 'room', description: 'Deluxe, night', quantity: 1, amount: 100 }, { id: 'l2', kind: 'extra', description: 'Hoi An old town tour', quantity: 2, amount: 1800000 }] } : base(path)));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('Hoi An old town tour × 2')).toBeInTheDocument();
});

test('a cancelled booking shows its fee as a fee, not as a balance due', async () => {
	serve({ ...stay(null, null), status: 'cancelled' }, 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('Cancellation fee $240.00')).toBeInTheDocument();
	expect(screen.queryByText(/Balance due/)).toBeNull();
});

test('a pinned note, such as an allergy the guest wrote, shows on the Booking tab', async () => {
	serve(stay(null, null), 0);
	const base = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => (path.endsWith('/thread') ? { pinned: [{ type: 'note', id: 'n1', at: '2026-12-07T00:00:00Z', author: 'Guest', body: 'No peanuts please, allergy', pinned: true }], items: [] } : base(path)));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('No peanuts please, allergy')).toBeInTheDocument();
});

test('a guest who is in the house can only have the departure changed, and the label says so', async () => {
	serve({ ...stay('a', '101'), status: 'checked_in' }, 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('Change departure')).toBeInTheDocument();
	expect(screen.queryByText('Change dates or room')).toBeNull();
});

test('the refund button names what is left and is gone once the payment is fully refunded', async () => {
	serve(stay('b', '102'), 0);
	const part = { ...folio(0), payments: [{ id: 'pay1', method: 'cash', amount: 24000, note: '', status: 'paid', createdAt: '2026-11-25T00:00:00Z', refunds: [{ id: 'ref1', amount: 9000, reason: 'x', status: 'done' }] }] };
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? part : path === '/api/reservations/r1' ? stay('b', '102') : path === '/api/rooms' ? rooms : path.endsWith('/cancel-risk') ? { level: 'low', reasons: [] } : path.endsWith('/thread') ? { pinned: [], items: [] } : []));
	const view = render(ReservationPanel, { props: { id: 'r1', onclose: vi.fn() } });
	await fireEvent.click(await screen.findByRole('button', { name: /^Money/ }));
	expect(await screen.findByRole('button', { name: 'Refund the rest of $150.00' })).toBeInTheDocument();
	view.unmount();
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? { ...part, payments: [{ ...part.payments[0], refunds: [{ id: 'ref1', amount: 24000, reason: 'x', status: 'done' }] }] } : path === '/api/reservations/r1' ? stay('b', '102') : path === '/api/rooms' ? rooms : path.endsWith('/cancel-risk') ? { level: 'low', reasons: [] } : path.endsWith('/thread') ? { pinned: [], items: [] } : []));
	render(ReservationPanel, { props: { id: 'r1', onclose: vi.fn() } });
	await fireEvent.click(await screen.findByRole('button', { name: /^Money/ }));
	await screen.findByText('Refund $240.00');
	expect(screen.queryByRole('button', { name: /^Refund the rest/ })).toBeNull();
});

test('on a cancelled booking the refund offers only what the guest overpaid, and no extras can be added', async () => {
	const cancelled = { ...stay('b', '102'), status: 'cancelled' };
	// The guest paid 240.00, the cancellation fee kept is 90.00, so 150.00 is due back.
	const paid = { ...folio(-15000), total: 9000, paid: 24000, payments: [{ id: 'pay1', method: 'bank', amount: 24000, note: '', status: 'paid', createdAt: '2026-11-25T00:00:00Z', refunds: [] }] };
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? paid : path === '/api/reservations/r1' ? cancelled : path === '/api/rooms' ? rooms : path.startsWith('/api/extras') ? [{ id: 'x1', name: 'Spa', unit: 'each', price: 1000 }] : path.endsWith('/cancel-risk') ? { level: 'low', reasons: [] } : path.endsWith('/thread') ? { pinned: [], items: [] } : []));
	render(ReservationPanel, { props: { id: 'r1', onclose: vi.fn() } });
	await fireEvent.click(await screen.findByRole('button', { name: /^Money/ }));
	expect(await screen.findByRole('button', { name: 'Refund the rest of $150.00' })).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Add to the stay' })).toBeNull();
});

test('a cancelled booking that is paid shows the fee outcome, no "Paid in full" and no next step', async () => {
	serve({ ...stay('101', 'a', day(10), day(12)), status: 'cancelled' }, 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText(/Cancelled\. Fee kept/)).toBeInTheDocument();
	expect(screen.queryByText('Paid in full')).toBeNull();
	expect(screen.queryByText(/Next step/)).toBeNull();
});

test('a stay with no room asks to choose a room first, and a later stay says when check-in opens', async () => {
	serve(stay(null, null, day(10), day(12)), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('Next step: choose a room.')).toBeInTheDocument();
	expect(screen.getByRole('combobox', { name: 'Room' })).toHaveValue('');
});

test('a deposit already paid never reads as money not taken', async () => {
	serve(stay('101', 'a', day(0), day(2)), 12000);
	const base = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => path.endsWith('/folio') ? { ...folio(12000), payments: [{ method: 'deposit', amount: 12000, status: 'done' }] } : base(path));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect(await screen.findByText('Room assigned. Next step: take the rest of the payment.')).toBeInTheDocument();
});

test('checking out with money still owed asks first and names the amount', async () => {
	serve({ ...stay('101', 'a', day(-1), day(1)), status: 'checked_in' }, 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Check out' }));
	expect(await screen.findByText('The guest still owes $240.00. Check out anyway?')).toBeInTheDocument();
	expect(post.mock.calls.filter((c) => !(c[1] as { preview?: boolean })?.preview)).toEqual([]);
});

test('checking out before the last night first shows the new total and the credit', async () => {
	serve({ ...stay('101', 'a', day(-1), day(2)), status: 'checked_in' }, 0);
	post.mockResolvedValue({ early: false, rentTo: '', total: 8000, previousTotal: 24000, balance: -16000, currency: 'USD' });
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Check out' }));
	expect(await screen.findByText('The stay ends today. New total $80.00 instead of $240.00.')).toBeInTheDocument();
	expect(screen.getByText('Credit to return $160.00.')).toBeInTheDocument();
	expect(post.mock.calls).toEqual([['/api/reservations/r1/check-out', { preview: true }]]);
});

test('an empty preview answer still goes on to the owed-money question', async () => {
	serve({ ...stay('101', 'a', day(-1), day(2)), status: 'checked_in' }, 24000);
	post.mockResolvedValue(undefined);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Check out' }));
	expect(await screen.findByText('The guest still owes $240.00. Check out anyway?')).toBeInTheDocument();
});

test('a rejected refund shows the reason the manager gave', async () => {
	serve(stay('b', '102'), 0);
	const base = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => {
		const v = await base(path);
		return path.endsWith('/folio') ? { ...v, payments: [{ id: 'p1', method: 'cash', amount: 9000, note: '', status: 'paid', createdAt: '', refunds: [{ id: 'rf', amount: 9000, reason: 'unhappy', decidedReason: 'Guest agreed to wait', status: 'rejected' }] }] } : v;
	});
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await fireEvent.click(await screen.findByText(/^Money/)); expect(await screen.findByText(/Guest agreed to wait/)).toBeInTheDocument();
});

const inHouse = (to: number, balance: number) => {
	serve({ ...stay('101', 'a', day(-1), day(to)), status: 'checked_in' }, balance);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
};

test('a paid guest leaving on a later day has Check out, but not as the main action', async () => {
	inHouse(3, 0);
	expect((await screen.findByRole('button', { name: 'Check out' })).classList).toContain('secondary');
});

test('Check out is the main action on the departure day', async () => {
	inHouse(0, 0);
	expect((await screen.findByRole('button', { name: 'Check out' })).classList).toContain('primary');
});

test('while money is owed, Take payment is the main action and opens the money tab', async () => {
	inHouse(0, 24000);
	const take = await screen.findByRole('button', { name: 'Take payment' });
	expect(take.classList).toContain('primary');
	expect(screen.getByRole('button', { name: 'Check out' }).classList).toContain('secondary');
	await fireEvent.click(take);
	await waitFor(() => expect(document.getElementById('payment-form')).not.toBeNull());
});

test('the long stay note lines up with the rest of the panel', async () => {
	serve(stay('101', 'a'), 0);
	const base = get.getMockImplementation()!;
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? { ...folio(0), longStay: { otherTotal: 0, otherOwed: 0, periods: [], agreementNeeded: false, agreementOn: null, deposit: { due: 0, held: 0, waiting: 0, applied: 0, returned: 0 } } } : base(path)));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	expect((await screen.findByText('This is a long stay, billed month by month.')).classList).not.toContain('notice');
});

test('a stay with no room is told to choose one once, plus the button', async () => {
	serve(stay(null, null), 0);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
	await screen.findByRole('button', { name: 'Choose a room' });
	expect(screen.queryByText('Assign a room before checking in.')).toBeNull();
	expect(document.body.textContent!.match(/choose a room/gi)).toHaveLength(1); // the footer button says it once
	expect(screen.queryByText('Next step: choose a room.')).toBeNull();
	expect(screen.getByRole('option', { name: 'No room yet' })).toBeInTheDocument();
});

test('in Vietnamese the methods, the night on the bill and the system note are Vietnamese', async () => {
	await loadLocale('vi');
	applyLocale('vi');
	try {
		serve(stay('101', 'a'), 24000);
		const base = get.getMockImplementation()!;
		get.mockImplementation(async (path: string) => {
			if (path.endsWith('/folio')) return { ...folio(24000), lines: [{ id: 'l', kind: 'room', description: 'Deluxe, night of 2026-12-13', quantity: 1, unitPrice: 24000, amount: 24000 }] };
			if (path.endsWith('/thread')) return { pinned: [], items: [{ type: 'event', at: '2026-12-01T00:00:00Z', author: 'The system', action: 'reservation.created' }] };
			return base(path);
		});
		render(ReservationPanel, { id: 'r1', onclose: vi.fn() });
		await fireEvent.click(await screen.findByRole('button', { name: /^Tiền/ }));
		expect(await screen.findByText(/^Deluxe, đêm /)).toBeInTheDocument();
		expect(screen.getAllByText('Tiền mặt').length).toBeGreaterThan(0);
		expect(document.body.textContent).not.toMatch(/night of|Card terminal/);
		await fireEvent.click(screen.getByRole('button', { name: /^Ghi chú/ }));
		expect(await screen.findByText('Hệ thống đã tạo đặt phòng')).toBeInTheDocument();
	} finally {
		applyLocale('en');
	}
});

test('an unreadable amount shows an error and blocks Take payment, and a grouped one is taken', async () => {
	serve(stay('b', '102'), 24000);
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	const amount = await screen.findByLabelText('Amount');
	const take = () => screen.getByRole('button', { name: 'Take payment' }); // the button is drawn again when it gets a reason
	await fireEvent.input(amount, { target: { value: '-1' } });
	expect(amount).toBeInvalid();
	expect(take()).toBeDisabled();
	expect(screen.getAllByText(/plain number/)).toHaveLength(1);
	await fireEvent.input(amount, { target: { value: '' } });
	expect(take()).toBeDisabled();
	expect(screen.getByText('Enter an amount to take a payment.')).toBeInTheDocument();
	expect(screen.queryByText(/plain number/)).toBeNull();
	await fireEvent.input(amount, { target: { value: '1200' } });
	expect(amount).not.toBeInvalid();
	await fireEvent.click(take());
	await waitFor(() => expect(post.mock.calls.find((c) => String(c[0]).endsWith('/payments'))?.[1]).toMatchObject({ amount: 120000 }));
});

test('the success toast waits for the panel to reload, so it never sits over the old balance', async () => {
	serve(stay('b', '102'), 24000);
	toasts.clear();
	let reload = () => {};
	const base = get.getMockImplementation()!;
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	await fireEvent.input(await screen.findByLabelText('Amount'), { target: { value: '10' } });
	get.mockImplementation((path: string) => (path.endsWith('/folio') ? new Promise((r) => (reload = () => r(folio(23000)))) : base(path)));
	await fireEvent.click(screen.getByRole('button', { name: 'Take payment' }));
	await waitFor(() => expect(calls().some((c) => c.endsWith('/payments'))).toBe(true));
	await new Promise((r) => setTimeout(r, 20));
	expect(toasts.items).toHaveLength(0);
	reload();
	await waitFor(() => expect(toasts.items.at(-1)?.message).toBe('Payment recorded.'));
});

async function addExtraWhenBalanceIs(first: number, next: number, typed?: string) {
	serve(stay(null, null), first);
	const base = get.getMockImplementation()!;
	let bal = first;
	get.mockImplementation(async (path: string) => (path.endsWith('/folio') ? folio(bal) : path.startsWith('/api/extras') ? [{ id: 'x1', name: 'Spa', unit: 'each', price: 1000 }] : base(path)));
	render(ReservationPanel, { id: 'r1', onclose: vi.fn(), startTab: 'money' });
	const amount = (await screen.findByLabelText('Amount')) as HTMLInputElement;
	if (typed) await fireEvent.input(amount, { target: { value: typed } });
	const before = amount.value;
	bal = next;
	await fireEvent.click(await screen.findByRole('button', { name: 'Add to the stay' }));
	await waitFor(() => expect(calls().filter((c) => c.endsWith('/extras'))).toHaveLength(1));
	return { amount, before };
}

test('the payment amount follows the balance when an extra is added', async () => {
	const { amount, before } = await addExtraWhenBalanceIs(115000, 155000);
	await waitFor(() => expect(amount.value).not.toBe(before));
	expect(amount.value).toContain('1,550');
});

test('an amount the person typed is kept when an extra is added', async () => {
	const { amount, before } = await addExtraWhenBalanceIs(115000, 155000, '300');
	await new Promise((r) => setTimeout(r, 50));
	expect(amount.value).toBe(before);
});
