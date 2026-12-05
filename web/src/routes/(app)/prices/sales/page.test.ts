import { render, screen, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn(), put: vi.fn() } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const report = { from: '2026-11-30', to: '2026-12-05', by: 'week', compare: null, total: { revenue: 20000, nights: 1, keep: 20000 }, groups: { own: 1, bookingSites: 1, sellers: 0 }, periods: ['2026-11-30'],
	sources: [{ key: 'own', label: 'Front desk', kind: 'own', revenue: 20000, share: 10000, nights: 1, keep: 20000, keepPerNight: 20000, series: [{ revenue: 20000, share: 10000 }] }] };
const channel = { id: 'c1', name: 'Agoda', kind: 'booking_site', priceRuleKind: 'percent', priceRuleValue: 0, commissionBp: 1500, allotmentPerNight: null, active: true, validFrom: '', validTo: '', quote: { base: 12000, guest: 12000, commission: 1800, kept: 10200 } };

test('empty cells say why instead of a dash, and one period shows no trend', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/sources') ? report : path.startsWith('/api/sales-channels') ? [channel] : path.startsWith('/api/channels/status') ? { state: 'ok', message: '', fix: '' } : []));
	render(Page);
	await waitFor(() => expect(screen.getByText('Week of Nov 30')).toBeInTheDocument());
	expect(screen.queryByText('0%')).toBeNull();
	expect(screen.getAllByText('No sales yet').length).toBeGreaterThan(0);
	expect(screen.getByText('No limit set')).toBeInTheDocument();
	expect(screen.getByText('No dates set')).toBeInTheDocument();
});

test('the period and compare controls carry visible labels', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/sources') ? report : path.startsWith('/api/sales-channels') ? [channel] : path.startsWith('/api/channels/status') ? { state: 'ok', message: '', fix: '' } : []));
	render(Page);
	expect(await screen.findByText('Compare with')).toBeVisible();
	expect(screen.getByText('Period')).toBeVisible();
});
