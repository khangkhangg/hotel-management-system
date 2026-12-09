import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import OwnerToday from './OwnerToday.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get } }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { today: '2026-11-27', currency: 'USD', activeProperty: 'p', effectiveRole: 'owner' } }));

const stay = (from: string, to: string, status: string, balance = 0) => ({ from, to, status, balance, guestName: 'G', reservationId: from + status, roomId: null });
const rooms = [{ id: 'a' }, { id: 'b' }];

test('today so far shows money taken, last night, arrivals done, the month and last year per night', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/team/now') return { groups: [], today: [] };
		if (path.startsWith('/api/calendar?from=2025-11-28')) return { rooms, stays: [stay('2025-11-28', '2025-11-29', 'checked_out')] };
		if (path.startsWith('/api/calendar'))
			return { rooms, stays: [stay('2026-11-26', '2026-11-27', 'checked_out'), stay('2026-11-27', '2026-11-28', 'checked_in', 1500), stay('2026-11-27', '2026-11-28', 'confirmed')] };
		if (path === '/api/end-of-day') return { total: 38400 };
		if (path.startsWith('/api/payments')) return { pendingRefunds: [] };
		if (path === '/api/reports/summary?period=month&compare=year') return { now: { revenue: 86100 }, before: { revenue: 80500 } };
		return [];
	});
	render(OwnerToday, { today: '2026-11-27' });
	expect(await screen.findByText('$384.00')).toBeInTheDocument();
	expect(screen.getByText('$15.00 owed on all open stays')).toBeInTheDocument();
	expect(screen.getByText('100%, last night 1 of 2')).toBeInTheDocument();
	expect(screen.getByText('1 of 2', { selector: 'strong' })).toBeInTheDocument();
	expect(screen.getByText('November so far')).toBeInTheDocument();
	expect(screen.getByText('$861.00')).toBeInTheDocument();
	expect(screen.getByText('+7% on last year')).toBeInTheDocument();
	expect(screen.getByText('Last year 1')).toBeInTheDocument();
});

test('when the refund list does not load, refunds stay in Needs you beside the error', async () => {
	const item = { kind: 'refund', id: 'r1', subject: 'Pham Linh', detail: 'Left early', role: 'owner', waitingMinutes: 3, pastTarget: false, money: 1000, owner: null, suggested: null };
	let items = [item];
	get.mockImplementation(async (path: string) => {
		if (path === '/api/team/now') return { groups: [{ role: 'owner', items }], today: [] };
		if (path.startsWith('/api/payments')) throw new Error('offline');
		if (path.startsWith('/api/calendar')) return { rooms, stays: [] };
		if (path.startsWith('/api/reports')) return null;
		return [];
	});
	const first = render(OwnerToday, { today: '2026-11-27' });
	expect(await screen.findByRole('button', { name: /Open refund/ })).toBeInTheDocument();
	expect(screen.getByRole('alert')).toHaveTextContent(/refunds/i);
	first.unmount();
	items = [];
	render(OwnerToday, { today: '2026-11-27' });
	expect(await screen.findByRole('alert')).toBeInTheDocument();
	expect(screen.queryByText(/Nothing needs you/)).toBeNull();
});

test('a refund waiting for any role is listed with a one click approve, and only once', async () => {
	const item = { kind: 'refund', id: 'r1', subject: 'Pham Linh', detail: 'Left early', role: 'owner', waitingMinutes: 3, pastTarget: false, money: 1000, owner: null, suggested: null };
	get.mockImplementation(async (path: string) => {
		if (path === '/api/team/now') return { groups: [{ role: 'owner', items: [item] }], today: [] };
		if (path.startsWith('/api/payments')) return { pendingRefunds: [{ id: 'r1', code: 'AB12', guestName: 'Pham Linh', amount: 1000, reason: 'Left early', currency: 'USD' }] };
		if (path.startsWith('/api/calendar')) return { rooms, stays: [] };
		if (path.startsWith('/api/reports')) return null;
		return [];
	});
	render(OwnerToday, { today: '2026-11-27' });
	expect(await screen.findByRole('button', { name: /^Approve \$10\.00 ?Pham Linh$/ })).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: /Open refund/ })).toBeNull();
	expect(screen.queryByText(/Nothing needs you/)).toBeNull();
});

test('more stays than rooms tonight reads as overbooked, with the percent held at 100', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/team/now') return { groups: [], today: [] };
		if (path.startsWith('/api/calendar')) return { rooms, stays: ['a', 'b', 'c'].map((n) => ({ ...stay('2026-11-26', '2026-11-28', 'checked_in'), reservationId: n })) };
		if (path === '/api/end-of-day') return { total: 0 };
		if (path.startsWith('/api/payments')) return { pendingRefunds: [] };
		if (path.startsWith('/api/reports/summary')) return { now: { revenue: 0 }, before: { revenue: 0 } };
		return [];
	});
	render(OwnerToday, { today: '2026-11-27' });
	expect(await screen.findByText('3 of 2, overbooked', { selector: 'strong' })).toBeInTheDocument();
	expect(screen.getByText(/^100%./)).toBeInTheDocument();
});
