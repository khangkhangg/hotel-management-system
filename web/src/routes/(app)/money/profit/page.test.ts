import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';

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
