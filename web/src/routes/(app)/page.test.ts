import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));
const session = vi.hoisted(() => ({ today: '2026-12-09', effectiveRole: 'manager', activeProperty: 'p', currency: 'VND', current: { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [], viewAs: '' } }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/') } }));
vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} });

const room = (id: string) => ({ id, number: id, roomTypeId: 't', status: 'clean' });
const stay = (id: string, roomId: string, status = 'checked_in') => ({ id, reservationId: id, code: id, status, guestName: id, roomId, roomTypeId: 't', roomTypeName: 'T', from: '2026-12-08', to: '2026-12-11', adults: 1, children: 0, total: 0, currency: 'VND', source: 'direct' });

test('a booked stay counts like a checked-in one, and more stays than rooms reads 100 percent and overbooked, never above', async () => {
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/calendar') ? { rooms: [room('1'), room('2')], stays: [stay('a', '1'), stay('b', '2'), stay('c', '1', 'confirmed')], blocks: [], holds: [], stopSells: [], checkoutCutoff: '' }
		: path.startsWith('/api/activity') ? { items: [] }
		: path.startsWith('/api/payments') ? { currency: 'VND', payments: [], totals: {}, pendingRefunds: [] }
		: []);
	render(Page);
	await new Promise((r) => setTimeout(r, 300)); console.log('BODY', document.body.textContent?.replace(/s+/g, ' ').slice(0, 600));
	expect(await screen.findByText('100%')).toBeInTheDocument();
	expect(screen.getByText('3 of 2 rooms held tonight, checked in or booked, overbooked')).toBeInTheDocument();
	expect(screen.queryByText('150%')).toBeNull();
});

test('the leaving list says everyone has left instead of "Nobody leaves" when today\'s leavers are gone', async () => {
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/calendar') ? { rooms: [room('1')], stays: [{ ...stay('a', '1', 'checked_out'), to: '2026-12-09' }], blocks: [], holds: [], stopSells: [], checkoutCutoff: '' }
		: path.startsWith('/api/payments') ? { currency: 'VND', payments: [], totals: {}, pendingRefunds: [] }
		: []);
	render(Page);
	expect(await screen.findByText('All 1 have left.')).toBeInTheDocument();
	expect(screen.queryByText('Nobody leaves today.')).toBeNull();
});
