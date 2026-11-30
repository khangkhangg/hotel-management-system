import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));

test('deposits are shown apart from the money taken', async () => {
	session.current = { user: { id: 'u', name: 'Mai', email: 'm@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'front_desk' }], viewAs: '' };
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/end-of-day?')
			? { day: '2026-11-25', currency: 'USD', total: 30000, expectedCash: 180000, paymentCount: 1, pendingRefunds: 0, byMethod: [], byPerson: [], close: null, depositsTaken: 150000, depositsReturned: 0 }
			: []
	);
	render(Page);
	expect(await screen.findByText('Deposits taken')).toBeInTheDocument();
	expect(screen.getByText('$1,500.00')).toBeInTheDocument();
	expect(screen.getByText('Deposits returned')).toBeInTheDocument();
	expect(screen.getByText('Held for guests, not money taken. Cash deposits are part of the expected cash.')).toBeInTheDocument();
});
