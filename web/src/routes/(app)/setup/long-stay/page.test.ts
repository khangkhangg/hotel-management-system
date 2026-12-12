import { loadLocale, setLocale } from '#lib/i18n.ts';
import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi, beforeEach } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post, put }, errorText: (e: unknown) => String(e) }));

const values = {
	onlineBooking: false, minNights: 28, maxNights: 365, noticeDays: 30, partPeriodPrice: 'per_30', billDaysBefore: 7,
	freeCancelDays: 7, lateCancelCost: 'first_month', depositReturnDays: 7, depositCovers: 'Unpaid bills and damage', bankHoldDays: 3,
	graceDays: 5, lateFeeFlat: 2500, lateFeePercent: 0, waiveRoles: ['owner'], readingRoles: ['housekeeping', 'manager', 'owner'],
	depositUseRoles: ['front_desk', 'manager', 'owner'], depositDamageRoles: ['manager', 'owner']
};
const texas = {
	id: 'us-texas', country: 'US', region: 'Texas', taxName: 'Hotel occupancy tax', threshold: 30, unit: 'nights', effect: 'exempt',
	agreement: true, refund: false, active: false, activeFrom: null, source: 'Texas Comptroller', note: '', verified: false, seeded: true, changed: false
};
let tax: unknown[] = [];

const as = (role: 'owner' | 'manager') =>
	(session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role }], viewAs: '' });

beforeEach(() => {
	tax = [texas];
	put.mockReset().mockResolvedValue({});
	get.mockImplementation(async (path: string) =>
		path === '/api/long-stay/rules'
			? { pack: 'US', country: 'US', currency: 'USD', values: { ...values, graceDays: 9 }, defaults: values, changed: ['graceDays'] }
			: path === '/api/tariffs'
				? { currency: 'USD', today: '2026-11-23', tariffs: [] }
				: { country: 'US', region: 'Texas', rules: tax }
	);
});

test('a changed rule shows the pack default, and the owner saves one group', async () => {
	as('owner');
	render(Page);
	const row = (await screen.findByText('Grace days')).closest('tr')!;
	expect(within(row).getByText('9 days')).toBeInTheDocument();
	expect(row).toHaveTextContent('Pack default: 5 days');
	expect(within(row).getByText('Changed')).toBeInTheDocument();

	await fireEvent.click(screen.getByRole('button', { name: 'Edit Late and people' }));
	const panel = await screen.findByRole('dialog', { name: 'Late and people' });
	await fireEvent.input(within(panel).getByLabelText('Grace days'), { target: { value: '12' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save late rules' }));
	expect(put).toHaveBeenCalledWith('/api/long-stay/rules', {
		graceDays: 12, lateFeeFlat: 2500, lateFeePercent: 0, waiveRoles: ['owner'], readingRoles: ['housekeeping', 'manager', 'owner']
	});
});

test('a manager cannot change who waives a late fee', async () => {
	as('manager');
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit Late and people' }));
	const panel = await screen.findByRole('dialog', { name: 'Late and people' });
	expect(within(panel).queryByLabelText('Who may waive a late fee')).toBeNull();
	expect(within(panel).getByText('Only the owner can change who may waive a late fee.')).toBeInTheDocument();
});

test('switching a tax rule on names its effect first', async () => {
	as('owner');
	render(Page);
	await fireEvent.click(await screen.findByRole('switch', { name: 'Hotel occupancy tax, Texas' }));
	const dialog = await screen.findByRole('dialog', { name: 'Turn on Hotel occupancy tax?' });
	expect(dialog).toHaveTextContent('Guests staying more than 30 nights stop paying Hotel occupancy tax after night 30.');
	expect(put).not.toHaveBeenCalled();
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Turn on' }));
	expect(put).toHaveBeenCalledWith('/api/long-stay/tax-rules/us-texas', { ...texas, active: true });
});

test('a second rule for the same place and tax offers to turn the other off', async () => {
	as('owner');
	tax = [{ ...texas, active: true, activeFrom: '2026-11-30' }, { ...texas, id: 'mine', threshold: 60, seeded: false }];
	render(Page);
	const switches = await screen.findAllByRole('switch', { name: 'Hotel occupancy tax, Texas' });
	await fireEvent.click(switches[1]);
	const dialog = await screen.findByRole('dialog', { name: 'Texas Hotel occupancy tax is already on.' });
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Turn the other off' }));
	expect(put).toHaveBeenCalledWith('/api/long-stay/tax-rules/us-texas', expect.objectContaining({ active: false }));
});

test('who may use a deposit is set with the cancel and deposit rules', async () => {
	as('owner');
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit Cancel and deposit' }));
	const panel = await screen.findByRole('dialog', { name: 'Cancel and deposit' });
	const damage = within(panel).getByRole('group', { name: 'Who may use a deposit for damage' });
	await fireEvent.click(within(damage).getByLabelText('Front desk'));
	await fireEvent.click(within(panel).getByRole('button', { name: /^Save/ }));
	expect(put).toHaveBeenCalledWith('/api/long-stay/rules', expect.objectContaining({ depositUseRoles: ['front_desk', 'manager', 'owner'], depositDamageRoles: ['front_desk', 'manager', 'owner'] }));
});

test('the owner turns on online booking of long stays', async () => {
	as('owner');
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit Stay' }));
	const panel = await screen.findByRole('dialog', { name: 'Stay' });
	await fireEvent.change(within(panel).getByLabelText('Online booking of long stays'), { target: { value: 'true' } });
	await fireEvent.click(within(panel).getByRole('button', { name: /^Save/ }));
	expect(put).toHaveBeenCalledWith('/api/long-stay/rules', expect.objectContaining({ onlineBooking: true }));
});

test('a rule that still has the pack default does not repeat it under the value', async () => {
	as('owner');
	render(Page);
	const row = (await screen.findByText('Minimum nights')).closest('tr')!;
	expect(row).not.toHaveTextContent('Pack default');
});

test('a rule that matches the pack says so, so the pack column is never empty', async () => {
	as('owner');
	render(Page);
	expect((await screen.findAllByText('Same as the pack')).length).toBeGreaterThan(3);
});

test('the pack words for what a deposit covers follow the screen language and are stored unchanged', async () => {
	await loadLocale('vi');
	setLocale('vi');
	as('owner');
	render(Page);
	expect(await screen.findByText('Hóa đơn chưa trả và hư hỏng')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: /Hủy và tiền cọc/ }));
	const panel = await screen.findByRole('dialog');
	expect(within(panel).getByDisplayValue('Hóa đơn chưa trả và hư hỏng')).toBeInTheDocument();
	await fireEvent.submit(panel.querySelector('form')!);
	expect(put).toHaveBeenCalledWith('/api/long-stay/rules', expect.objectContaining({ depositCovers: 'Unpaid bills and damage' }));
	setLocale('en');
});
