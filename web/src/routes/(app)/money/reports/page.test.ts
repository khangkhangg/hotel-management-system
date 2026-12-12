import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';
import { loadLocale, setLocale } from '#lib/i18n.ts';
import { formatDay, weekday } from '#lib/booking/dates.ts';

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


test('a Vietnamese report writes decimals and change dates the Vietnamese way', async () => {
	setLocale('vi');
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'revenue' }], viewAs: '' } as never;
	session.activeProperty = 'p';
	const change = { title: 'Deluxe (Flexible), 2026-12-26', kind: 'price', effect: 936000, href: '/prices/suggestions' };
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/reports/summary') ? { currency: 'VND', period: 'month', from: '2026-12-01', to: '2026-12-12', compareFrom: '2025-12-01', compareTo: '2025-12-12', now: n(27000000, 24), before: { ...n(30000000, 45), occupancy: 50 } }
		: path.startsWith('/api/reports/trend') ? { step: 'month', points: [], lastYear: [] }
		: { currency: 'VND', enough: false, months: [], changes: [change], holidays: [], accuracy: { within: 0, of: 0, error: 0 } });
	render(Page);
	await screen.findByText('22,6%');
	const page = document.body.textContent!;
	expect(page).toContain('-27,4');
	expect(page).not.toContain('2026-12-26');
	expect(page).toContain(`Deluxe (Flexible), ${weekday('2026-12-26')} ${formatDay('2026-12-26')}`);
	setLocale('en');
});

test.each([['vi', ['đã đặt 16%, thấp hơn năm ngoái 88%.', 'đã đặt 2%, bằng năm ngoái.', 'đã đặt 9%, cao hơn năm ngoái 5%.']], ['es', ['al 16%, 88% menos que el año pasado.', 'al 2%, igual que el año pasado.', 'al 9%, 5% más que el año pasado.']]] as const)('the month lines put the words in the %s order', async (code, lines) => {
	await loadLocale(code);
	setLocale(code);
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'revenue' }], viewAs: '' } as never;
	session.activeProperty = 'p';
	for (const [i, [bookedPct, pace]] of [[16, -88], [2, 0.2]].entries()) {
		const month = (m: string, booked: number, p: number) => ({ month: m, forecast: 1, low: 1, high: 1, target: 0, lastYear: 1, booked: 0, bookedPct: booked, pace: p, occupancy: 50 });
		get.mockImplementation(async (path: string) =>
			path.startsWith('/api/reports/summary') ? { currency: 'VND', period: 'month', from: '2026-12-01', to: '2026-12-12', compareFrom: '2025-12-01', compareTo: '2025-12-12', now: n(27000000, 24), before: n(30000000, 45) }
			: path.startsWith('/api/reports/trend') ? { step: 'month', points: [{ ...n(27000000, 24), from: '2026-12-01', days: 30 }], lastYear: [] }
			: { currency: 'VND', enough: true, months: [month('2027-01', bookedPct, pace), month('2027-02', 9, 5)], changes: [], holidays: [], accuracy: { within: 0, of: 0, error: 0 } });
		const view = render(Page);
		await vi.waitFor(() => expect(document.body.textContent).toContain(lines[i]));
		expect(document.body.textContent).toContain(lines[2]);
		view.unmount();
	}
	setLocale('en');
});
