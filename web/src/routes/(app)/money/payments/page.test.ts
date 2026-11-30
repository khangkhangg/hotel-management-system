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
