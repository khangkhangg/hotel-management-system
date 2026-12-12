import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';
import { applyLocale, loadLocale, setLocale } from '#lib/i18n.ts';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get } }));

const fig = { revenue: 1000, commission: 0, discounts: 0, kept: 1000, staff: 0, roomCosts: 0, extrasCost: 0, gross: 1000, fixed: 0, profit: 1000, hasStaff: false, occupiedNights: 1, availableNights: 3 };
const month = (m: string) => ({ month: m, revenue: 1000, profit: 1000, estimate: true, hasStaff: false });

test('months that need staff hours say so once, not on every row', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' } as never;
	session.activeProperty = 'p';
	get.mockImplementation(async (url: string) => {
		if (url.includes('/report')) return { from: '2026-12-01', to: '2026-12-06', estimate: true, missing: [], targetBp: 0, current: fig, last: null, costPerRoomSold: 0, profitPerRoomHave: 0 };
		if (url.includes('/setup')) return { staffTargetBp: 0, extrasCostBp: 0, roomCosts: [], payRates: [], fixedCosts: [{ name: 'Rent', monthly: 100 }] };
		return [month('2026-12'), month('2027-01'), month('2027-02')];
	});
	render(Page);
	expect(await screen.findByText('3 months need staff hours to show profit.')).toBeInTheDocument();
	expect(screen.queryAllByText('Needs staff hours')).toHaveLength(0);
});


test('missing costs and last year are explained in the staff language', async () => {
	applyLocale('vi');
	await loadLocale('vi');
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' } as never;
	session.activeProperty = 'p';
	get.mockImplementation(async (url: string) => {
		if (url.includes('/report')) return { from: '2026-12-01', to: '2026-12-06', estimate: true, missing: ['Room cost for Suite', 'Pay rate for Bao', 'Staff hours', 'Fixed costs'], targetBp: 0, current: fig, last: fig, costPerRoomSold: 0, profitPerRoomHave: 0 };
		if (url.includes('/setup')) return { staffTargetBp: 0, extrasCostBp: 0, roomCosts: [], payRates: [], fixedCosts: [{ name: 'Rent', monthly: 100 }] };
		return [];
	});
	render(Page);
	await screen.findByText(/Chưa có giờ làm năm ngoái/);
	const text = document.body.textContent!;
	expect(text).not.toMatch(/Room cost for|Pay rate for|Staff hours|Fixed costs|Chưa có dữ liệu năm ngoái/);
	expect(text).toContain('Suite');
	setLocale('en');
});
