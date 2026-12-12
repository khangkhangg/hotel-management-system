import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));

vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} });

const n = (revenue: number, sold: number) => ({ revenue, rooms: revenue, extras: 0, sold, available: 62, occupancy: 22.6, adr: 12000, revpar: 2710 });
const week = { from: '2026-11-28', to: '2026-12-05', occupancy: 72.6, adr: 693429, revpar: 503295, sold: 0, available: 0, revenue: 0 };

test('a one day report says "same day", not "same 1 days"', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' } as never;
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/reports/summary') ? { currency: 'VND', period: 'month', from: '2026-12-05', to: '2026-12-05', compareFrom: '2025-12-05', compareTo: '2025-12-05', now: n(27000000, 24), before: n(30000000, 45) }
		: path.startsWith('/api/reports/trend') ? { points: [], lastYear: [] }
		: path === '/api/forecast' ? { enough: false, months: [], changes: [], holidays: [] }
		: { currency: 'VND', thisWeek: week, lastWeek: week, nights: [], pickup: 0, pickupBefore: 0 });
	render(Page);
	expect(await screen.findByText(/for the same day\./)).toBeInTheDocument();
	expect(screen.queryByText(/1 days/)).toBeNull();
});

vi.mock('$app/navigation', () => ({ goto: vi.fn(), replaceState: vi.fn(), pushState: vi.fn() }));

test('the likely range shows both ends in full', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' } as never;
	session.activeProperty = 'p';
	const month = { month: '2027-01', forecast: 800_000_000, low: 758_000_000, high: 899_199_268, target: 0, lastYear: 0, booked: 0, bookedPct: 0, pace: 0, occupancy: 50 };
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/reports/summary') ? { currency: 'VND', period: 'month', from: '2026-12-05', to: '2026-12-05', now: n(27000000, 24), before: n(30000000, 45) }
		: path.startsWith('/api/reports/trend') ? { step: 'month', points: [{ ...n(27000000, 24), from: '2026-12-01', days: 30 }], lastYear: [] }
		: path === '/api/forecast' ? { currency: 'VND', enough: true, months: [month], accuracy: { within: 0, of: 0, error: 0 }, changes: [], holidays: [] }
		: { currency: 'VND', thisWeek: week, lastWeek: week, nights: [], pickup: 0, pickupBefore: 0 });
	render(Page);
	expect(await screen.findByText(/758,000,000.*899,199,268/)).toBeInTheDocument();
});

test('the occupancy tile says what it counts, because the calendar counts it another way', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' } as never;
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/reports/summary') ? { currency: 'VND', period: 'month', from: '2026-12-05', to: '2026-12-05', compareFrom: '2025-12-05', compareTo: '2025-12-05', now: n(27000000, 24), before: n(30000000, 45) }
		: path.startsWith('/api/reports/trend') ? { points: [], lastYear: [] }
		: path === '/api/forecast' ? { enough: false, months: [], changes: [], holidays: [] }
		: { currency: 'VND', thisWeek: week, lastWeek: week, nights: [], pickup: 0, pickupBefore: 0 });
	render(Page);
	expect((await screen.findAllByTitle(/Nights sold out of nights on sale/)).length).toBeGreaterThan(0);
});

test('a revenue person is not asked for the weekly numbers they may not read', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'revenue' }] } as never;
	session.activeProperty = 'p';
	get.mockReset();
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/reports/summary') ? { currency: 'VND', period: 'month', from: '2026-12-05', to: '2026-12-05', compareFrom: '2025-12-05', compareTo: '2025-12-05', now: n(0, 0), before: n(0, 0) }
		: path.startsWith('/api/reports/trend') ? { points: [], lastYear: [] }
		: path === '/api/forecast' ? { currency: 'VND', enough: false, months: [], changes: [], holidays: [] }
		: { currency: 'VND', thisWeek: week, lastWeek: week, nights: [], pickup: 0, pickupBefore: 0 });
	render(Page);
	await screen.findByRole('heading', { level: 1 });
	expect(get).not.toHaveBeenCalledWith('/api/reports/weekly');
});
