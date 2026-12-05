import { render, screen, fireEvent, within, waitFor } from '@testing-library/svelte';
import { afterEach, expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import { connection } from '#lib/shell/connection.svelte.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

afterEach(() => (connection.online = true));

test('with no connection, money actions are off and say why', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'manager' }], viewAs: '' };
	session.activeProperty = 'p';
	const refund = { id: 'r1', reservationId: 's1', code: 'AB12', guestName: 'Ines', amount: 1000, reason: 'Broken', mine: false, currency: 'USD', method: 'cash' };
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/calendar')
			? { stays: [{ id: 's1', reservationId: 's1', code: 'AB12', guestName: 'Ines', balance: 500, currency: 'USD' }] }
			: path === '/api/expected-transfers'
				? []
				: { payments: [], pendingRefunds: [refund], totals: {} }
	);
	connection.online = false;
	render(Page);
	for (const name of ['Take payment', 'Expect a transfer', 'Approve', 'Reject']) {
		expect(await screen.findByRole('button', { name: new RegExp(`^${name}`) })).toBeDisabled();
	}
	expect(screen.getByText('Needs a connection')).toBeInTheDocument();
});

test('the owner opens a waiting refund and approves it in the panel', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' };
	session.activeProperty = 'p';
	const refund = { id: 'r1', reservationId: 's1', code: 'AB12', guestName: 'Ines', amount: 1000, reason: 'Broken', mine: false, currency: 'USD', method: 'cash' };
	get.mockImplementation(async (path: string) => (path.startsWith('/api/payments') ? { payments: [], pendingRefunds: [refund], totals: {} } : path === '/api/expected-transfers' ? [] : { stays: [] }));
	render(Page);
	expect(await screen.findByRole('button', { name: 'Approve $10.00' })).toBeEnabled();
	await fireEvent.click(screen.getByRole('button', { name: 'Ines (AB12)' }));
	const panel = screen.getByRole('dialog', { name: 'Refund for Ines' });
	expect(within(panel).getByText('Broken')).toBeInTheDocument();
	await fireEvent.click(within(panel).getByRole('button', { name: 'Approve $10.00' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/refunds/r1/approve'));
});

test('monthly bills are left out of Still to collect and linked', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'front_desk' }], viewAs: '' };
	session.properties = [{ id: 'p', name: 'P', currency: 'USD', today: '2026-11-25', timeZone: 'UTC', longStay: true }];
	session.activeProperty = 'p';
	const stay = (reservationId: string, balance: number) => ({ id: reservationId, reservationId, code: reservationId, guestName: reservationId, balance, currency: 'USD' });
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/calendar') ? { stays: [stay('night', 500), stay('long', 163290)] }
		: path === '/api/statements' ? { rows: [{ reservationId: 'long', status: 'open', owed: 163290 }] }
		: path === '/api/expected-transfers' ? []
		: { payments: [], pendingRefunds: [], totals: {} }
	);
	render(Page);
	expect(await screen.findByRole('link', { name: 'plus $1,632.90 in monthly bills, see Statements' })).toHaveAttribute('href', '/money/statements');
	expect(screen.getByText('$5.00')).toBeInTheDocument();
});

test('with no payments yet, the totals use the property currency, not dollars', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' };
	session.properties = [{ id: 'p', name: 'P', currency: 'VND', today: '2026-11-25', timeZone: 'UTC' }];
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) => (path.startsWith('/api/payments') ? { payments: [], pendingRefunds: [], totals: {} } : path === '/api/expected-transfers' ? [] : { stays: [] }));
	render(Page);
	await screen.findAllByText('₫0');
	expect(screen.queryByText('$0.00')).toBeNull();
});

test('a partly refunded payment says how much was given back, and a stay is picked from a list', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'front_desk' }], viewAs: '' };
	session.activeProperty = 'p';
	const paid = { id: 'p1', reservationId: 's1', code: 'AB12', guestName: 'Ines', method: 'cash', amount: 24000, refunded: 3000, status: 'partly_refunded', currency: 'USD', createdAt: '2026-12-05T10:00:00Z', takenBy: 'Lan' };
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/calendar') ? { stays: [{ id: 's1', reservationId: 's1', code: 'AB12', guestName: 'Ines', balance: 500, currency: 'USD' }] } : path.startsWith('/api/payments') ? { payments: [paid], pendingRefunds: [], totals: { cash: 24000 } } : path === '/api/expected-transfers' ? [] : { stays: [] });
	render(Page);
	expect(await screen.findByText(/Cash · AB12 · refunded/)).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Take payment' }));
	expect(await screen.findByRole('combobox', { name: 'Stay' })).toBeInTheDocument();
});
