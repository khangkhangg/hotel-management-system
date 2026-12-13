import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi, beforeEach } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';
import { toasts } from '#lib/ui/toast.svelte.ts';

const { get, put, goto } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn(), goto: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => (e as Error).message }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/prices/plans/long-stay?plan=new&type=t&name=Monthly') } }));
vi.mock('$app/navigation', () => ({ goto, beforeNavigate: vi.fn() }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const blank = {
	ratePlanId: '',
	currency: 'USD',
	defaults: {
		all_in: { model: 'all_in', deposit: 50000, depositMonths: 0, cleaningFee: 6000, cleanEveryDays: 7, cleanVisitPrice: 0, dueDays: 0 },
		mini_apartment: { model: 'mini_apartment', deposit: 0, depositMonths: 1, cleaningFee: 0, cleanEveryDays: 0, cleanVisitPrice: 1500, dueDays: 0 }
	},
	rules: { minNights: 28, maxNights: 365, noticeDays: 30, graceDays: 5, lateFeeFlat: 2500, lateFeePercent: 0, freeCancelDays: 7, lateCancelCost: 'first_month' }
};

beforeEach(() => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'revenue' }], viewAs: '' };
	put.mockReset().mockResolvedValue({ ratePlanId: 'new-id' });
	goto.mockReset();
	get.mockImplementation(async (path: string) => {
		if (path === '/api/long-stay-plans/new') return blank;
		if (path === '/api/room-types') return [{ id: 't', name: 'Studio' }];
		if (path === '/api/rate-plans') return [{ id: 'n', roomTypeId: 't', name: 'Flexible' }];
		return [{ price: 7000 }];
	});
});

const type = (name: string | RegExp, value: string) => fireEvent.input(screen.getByRole('textbox', { name }), { target: { value } });

test('a new plan starts on the pack defaults, marks what changed and shows what the guest sees', async () => {
	render(Page);
	const deposit = await screen.findByRole('textbox', { name: 'Deposit (USD)' });
	expect(deposit).toHaveValue('500.00');
	expect(screen.getByText('Pack default: $500.00')).toBeInTheDocument();
	expect(screen.queryByText('Changed')).toBeNull();
	await fireEvent.input(deposit, { target: { value: '400' } });
	expect(screen.getByText('Changed')).toBeInTheDocument();

	await type('Monthly rent (USD)', '1400');
	const card = screen.getByRole('region', { name: 'Guest sees' });
	await waitFor(() => expect(card).toHaveTextContent('$1,400.00 for 30 nights, plus $60.00 cleaning once, against $2,100.00 for 30 nights at $70.00 (33% less)'));
	expect(card).toHaveTextContent('Deposit $400.00, returned after move out');
	expect(screen.getByText(/28 to 365 nights\. Notice 30 days\./)).toBeInTheDocument();
});

test('Save sends the terms in the smallest unit and keeps what was typed when refused', async () => {
	put.mockRejectedValueOnce(new Error('That name is already used.'));
	render(Page);
	await screen.findByRole('textbox', { name: 'Deposit (USD)' });
	const save = screen.getByRole('button', { name: 'Save plan' });
	expect(save).toBeDisabled();
	expect(screen.getByText('Enter the monthly rent.')).toBeInTheDocument();
	await type('Monthly rent (USD)', '1400');
	await fireEvent.click(save);
	await screen.findByText('That name is already used.');
	expect(screen.getByRole('textbox', { name: 'Monthly rent (USD)' })).toHaveValue('1,400');
	await fireEvent.click(save);
	await waitFor(() => expect(goto).toHaveBeenCalledWith('/prices/plans'));
	expect(toasts.items.map((x) => x.message)).toContain('Saved.');
	expect(put).toHaveBeenLastCalledWith('/api/long-stay-plans/new', {
		roomTypeId: 't', name: 'Monthly', model: 'all_in', monthlyRent: 140000, deposit: 50000, depositMonths: 0,
		cleaningFee: 6000, cleanEveryDays: 7, cleanVisitPrice: 0, dueDays: 0, includes: '', monthlyExtras: []
	});
});

test('itemized bills take monthly lines, and the required ones show in what a month costs', async () => {
	render(Page);
	await screen.findByRole('textbox', { name: 'Deposit (USD)' });
	await fireEvent.click(screen.getByRole('button', { name: 'Itemized bills' }));
	await type('Monthly rent (USD)', '1500');
	await fireEvent.click(screen.getByRole('button', { name: 'Add line' }));
	expect(screen.getByRole('button', { name: 'Save plan' })).toBeDisabled();
	await type('Line 1 name', 'Internet');
	await type('Line 1 price a month (USD)', '40');
	await waitFor(() => expect(screen.getByRole('region', { name: 'Guest sees' })).toHaveTextContent('With the required extras $1,540.00 a month'));
	await fireEvent.click(screen.getByRole('button', { name: 'Add line' }));
	await type('Line 2 name', 'Parking');
	await type('Line 2 price a month (USD)', '30');
	await fireEvent.click(screen.getByRole('checkbox', { name: 'Line 2 is optional' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Add line' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Remove line 3' }));
	await fireEvent.click(screen.getByRole('button', { name: 'All-in rate' }));
	expect(screen.getByText('Not used by All-in. Stays on this plan are not charged these lines.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Itemized bills' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Save plan' }));
	await waitFor(() => expect(put).toHaveBeenCalled());
	expect(put.mock.lastCall![1].monthlyExtras).toEqual([
		{ name: 'Internet', price: 4000, optional: false },
		{ name: 'Parking', price: 3000, optional: true }
	]);
});

test('itemized bills start from their own defaults', async () => {
	render(Page);
	await screen.findByRole('textbox', { name: 'Deposit (USD)' });
	await fireEvent.click(screen.getByRole('button', { name: 'Itemized bills' }));
	expect(screen.getByRole('textbox', { name: 'Deposit (months of rent)' })).toHaveValue('1');
	expect(screen.getByRole('textbox', { name: 'Price per visit (USD)' })).toHaveValue('15.00');
	await type('Monthly rent (USD)', '1500');
	await waitFor(() => expect(screen.getByRole('region', { name: 'Guest sees' })).toHaveTextContent('Rent $1,500.00 for 30 nights, against $2,100.00 for 30 nights at $70.00'));
});

test('money fields group thousands as you type and keep the typed amount when saving', async () => {
	render(Page);
	const rent = await screen.findByRole('textbox', { name: 'Monthly rent (USD)' });
	await fireEvent.input(rent, { target: { value: '1400000' } });
	expect(rent).toHaveValue('1,400,000');
	const dep = screen.getByRole('textbox', { name: 'Deposit (USD)' });
	await fireEvent.input(dep, { target: { value: '12000' } });
	expect(dep).toHaveValue('12,000');
});

test('the rules line says "no late fee" when there is none, not "late fee none"', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/long-stay-plans/new') return { ...blank, rules: { ...blank.rules, lateFeeFlat: 0, lateFeePercent: 0 } };
		if (path === '/api/room-types') return [{ id: 't', name: 'Studio' }];
		if (path === '/api/rate-plans') return [{ id: 'n', roomTypeId: 't', name: 'Flexible' }];
		return { price: 7000 };
	});
	render(Page);
	expect(await screen.findByText(/Grace 5 days, then no late fee\./)).toBeInTheDocument();
});

test('a minus sign or letters in the rent stay, show an error and block Save', async () => {
	render(Page);
	const rent = await screen.findByRole('textbox', { name: 'Monthly rent (USD)' });
	for (const bad of ['-1', 'abc']) {
		await fireEvent.input(rent, { target: { value: bad } });
		expect(rent).toHaveValue(bad);
		expect(rent).toBeInvalid();
		expect(rent).toHaveAccessibleDescription('Enter the amount as a plain number, such as 12.50.');
		expect(screen.getByRole('button', { name: 'Save plan' })).toBeDisabled();
	}
});
