import { fireEvent, render, screen } from '@testing-library/svelte';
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

const dayWith = (close: object | null) => ({ day: '2026-11-25', currency: 'USD', total: 30000, expectedCash: 180000, paymentCount: 4, pendingRefunds: 0, byMethod: [], byPerson: [], close, depositsTaken: 0, depositsReturned: 0 });

test('closing says what it locks, and a closed day still says how far the count was off', async () => {
	session.current = { user: { id: 'u', name: 'Mai', email: 'm@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'front_desk' }], viewAs: '' };
	session.activeProperty = 'p';
	get.mockImplementation(async () => dayWith(null));
	const open = render(Page);
	expect(await screen.findByText(/Closing locks 4 payments/)).toBeInTheDocument();
	open.unmount();
	get.mockImplementation(async () => dayWith({ closedAt: '2026-11-25T18:00:00Z', closedBy: 'Lan', expected: 180000, counted: 140000, note: 'Tin short' }));
	render(Page);
	expect(await screen.findByText('Short by $400.00.')).toBeInTheDocument();
});

test('amounts from 10,000 up are short, and the counted cash field keeps what was typed', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/end-of-day?') ? { ...dayWith(null), currency: 'VND', total: 1250000 } : []));
	render(Page);
	expect(await screen.findByText('₫1.25M')).toBeInTheDocument();
	expect(screen.getByText('₫180K')).toBeInTheDocument();
	const counted = screen.getByLabelText('Counted cash', { exact: false });
	await fireEvent.input(counted, { target: { value: '180000' } });
	expect(counted).toHaveValue('180,000');
});
