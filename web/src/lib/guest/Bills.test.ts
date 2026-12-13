import { fireEvent, render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, test, vi } from 'vitest';
import { translate } from './locale.ts';
import Bills from './Bills.svelte';
import type { Bills as Data } from './monthly.ts';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { post }, ApiError: class extends Error { code = '' } }));

const t = (key: string, p: Record<string, string | number> = {}) => translate('en', key, p);
const bill: Data['bills'][number] = { id: 'b1', from: '2026-12-01', to: '2026-12-30', dueOn: '2026-12-01', status: 'open', daysLate: 0, total: 140000, owed: 140000, reference: 'LS-7K2M4A', metersMissing: false, lines: [{ description: 'Studio, Dec 1 to Dec 30', amount: 140000 }] };
const data: Data = { currency: 'USD', bankDetails: 'Bank: Example\nAccount: 123', bills: [bill], upcoming: 2, deposit: { held: 50000, taken: 50000, applied: 0, returned: 0, returnDays: 7 }, notice: { days: 30 } };
const show = (over: object = {}) => render(Bills, { token: 'tok', locale: 'en', t, data: { ...data, ...over }, onchange: vi.fn() });
const cost = { moveOut: '2026-12-26', lastNight: '2026-12-25', earliest: '2026-12-26', balance: 163290, depositHeld: 50000, depositReturnDays: 7 };

beforeEach(() => post.mockReset());

test('the oldest unpaid bill leads, and paying it shows the reference and the bank fields', async () => {
	show();
	expect(screen.getByText('2 more months are not billed yet.')).toBeInTheDocument();
	await userEvent.click(screen.getByRole('button', { name: 'Pay this bill' }));
	const panel = within(screen.getByRole('dialog', { name: 'Pay this bill' }));
	expect(panel.getByText('LS-7K2M4A')).toBeInTheDocument();
	expect(panel.getByText('Example')).toBeInTheDocument();
	post.mockResolvedValue(undefined);
	await userEvent.type(panel.getByLabelText('Note for the hotel (optional)'), 'From work');
	await userEvent.click(panel.getByRole('button', { name: 'Tell the hotel you sent it' }));
	expect(post).toHaveBeenCalledWith('/api/manage/tok/bills/b1/sent', { note: 'From work' });
});

test('notice shows its cost first and is sent only after the guest confirms', async () => {
	post.mockResolvedValue(cost);
	show();
	await userEvent.click(screen.getByRole('button', { name: 'Give notice' }));
	expect(await screen.findByText(/You will pay at most \$1,632\.90/)).toBeInTheDocument();
	expect(post).toHaveBeenLastCalledWith('/api/manage/tok/notice', { moveOut: '', preview: true });
	await userEvent.click(screen.getByRole('button', { name: 'Send notice' }));
	expect(post).toHaveBeenCalledTimes(1);
	await fireEvent.click(within(screen.getByRole('dialog', { name: /End the stay on/ })).getByRole('button', { name: 'Send notice' }));
	expect(post).toHaveBeenLastCalledWith('/api/manage/tok/notice', { moveOut: '2026-12-26', preview: false });
});

test('a late bill says how many days late it is', () => {
	show({ bills: [{ ...bill, status: 'late', daysLate: 24 }] });
	expect(screen.getByText('24 days late')).toBeInTheDocument();
});

test('after notice the stay says its last night and offers no second notice', () => {
	show({ notice: { days: 30, moveOut: '2026-12-26' } });
	expect(screen.getByText(/^Notice given\. Your last night is \w{3}, Dec 25/)).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Give notice' })).toBeNull();
});

test("a bill's lines are written in the guest's language", () => {
	const lines = [{ description: 'Cleaning fee', amount: 1 }, { description: 'Late fee waived', amount: -1 }, { description: 'Deluxe, 2026-12-01 to 2026-12-30', amount: 2 }, { description: 'Breakfast buffet', amount: 3 }];
	render(Bills, { token: 'tok', locale: 'vi', t: (k: string, p: Record<string, string | number> = {}) => translate('vi', k, p), data: { ...data, bills: [{ ...bill, lines }] }, onchange: vi.fn() });
	expect(screen.getByText('Phí dọn phòng')).toBeInTheDocument();
	expect(screen.getByText('Miễn phí trả muộn')).toBeInTheDocument();
	expect(screen.getByText('Buffet sáng')).toBeInTheDocument();
	expect(screen.getByText(/^Deluxe, /).textContent).not.toMatch(/2026-12| to /);
});
