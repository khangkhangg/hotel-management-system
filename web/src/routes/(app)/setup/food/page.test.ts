import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi, beforeEach } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

const rule = (kind: string, approver: string, more = {}) => ({ kind, approver, weekLimit: null, monthLimit: null, weekPortions: null, monthPortions: null, percent: null, ...more });
let budget: Record<string, unknown>;

const as = (role: 'owner' | 'manager') =>
	(session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role }], viewAs: '' });

beforeEach(() => {
	budget = {
		period: 'month', amount: null, answerHours: 24, ownerStandIn: 'd', managerStandIn: '',
		rules: [rule('over_budget', 'owner'), rule('within_budget', 'manager'), rule('large_order', 'manager', { weekPortions: 20, monthPortions: 40 })],
		spent: { from: '2026-11-01', to: '2026-11-30', total: 93000, purchases: 8 },
		people: [{ id: 'l', name: 'Linh', role: 'owner' }, { id: 'd', name: 'Daniel', role: 'manager' }]
	};
	put.mockReset().mockResolvedValue({});
	get.mockReset().mockImplementation(async (path: string) => (path === '/api/meals/budget' ? budget : { values: { kitchenNames: ['Hoa'], kitchenSeesCost: true } }));
});

test('with no budget the screen says purchases are not checked, and the owner saves one', async () => {
	as('owner');
	render(Page);
	expect(await screen.findByText('No budget set, so purchases are not checked against a budget.')).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText('Amount (USD)'), { target: { value: '1000' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save budget' }));
	expect(put).toHaveBeenCalledWith('/api/meals/budget', { period: 'month', amount: 100000, answerHours: 24, ownerStandIn: 'd', managerStandIn: '' });
	expect(put).toHaveBeenCalledWith('/api/meals/settings', { kitchenNames: ['Hoa'], kitchenSeesCost: true });
});

test('the owner changes a rule, and an empty limit is Off', async () => {
	as('owner');
	render(Page);
	const row = (await screen.findByRole('button', { name: 'Large orders of 1 stay' })).closest('tr')!;
	expect(row).toHaveTextContent('20 portions');
	expect(row).toHaveTextContent('Nobody');
	await fireEvent.click(screen.getByRole('button', { name: 'Large orders of 1 stay' }));
	const panel = await screen.findByRole('dialog', { name: 'Large orders of 1 stay' });
	await fireEvent.change(within(panel).getByLabelText('Who approves'), { target: { value: 'owner' } });
	await fireEvent.input(within(panel).getByLabelText('Portions a week'), { target: { value: '' } });
	await fireEvent.input(within(panel).getByLabelText('Amount a month (USD)'), { target: { value: '600' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save rule' }));
	expect(put).toHaveBeenCalledWith('/api/meals/budget', { period: 'month', rules: [rule('large_order', 'owner', { monthPortions: 40, monthLimit: 60000 })] });
});

test('a manager reads the budget and rules but cannot change them', async () => {
	as('manager');
	budget.amount = 100000;
	render(Page);
	expect(await screen.findByText('Spent Nov 1 to Nov 30: $930.00 of $1,000.00. $70.00 left. 8 purchases.')).toBeInTheDocument();
	expect(screen.getByText('Only the owner can change these settings.')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Save budget' })).toBeNull();
	expect(screen.queryByRole('button', { name: 'Large orders of 1 stay' })).toBeNull();
	expect(screen.queryByRole('textbox')).toBeNull();
});
