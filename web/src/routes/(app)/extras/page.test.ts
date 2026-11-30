import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { role: 'owner', effectiveRole: 'owner', currency: 'USD', today: '2026-11-30' } }));

test('Add extra waits for the sales channels, because the panel has one price field for each', () => {
	get.mockReturnValue(new Promise(() => {}));
	render(Page);
	expect(screen.getByRole('button', { name: 'Add extra' })).toBeDisabled();
});

test('three tabs: packages with dishes sit beside extras, then room offers and seller packages', async () => {
	get.mockImplementation(async (url: string) => {
		if (url === '/api/meals/packages') return [{ id: 'p1', name: 'Lunch set', category: 'lunch', priceModel: 'order', price: 1200, cost: 141, marginPct: 88, active: true, parts: [] }];
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		return [];
	});
	render(Page);
	expect(await screen.findByText('Lunch set')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'New package' })).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Room offers' }));
	expect(screen.getByText('No room offers yet')).toBeInTheDocument();
	expect(screen.queryByText('Lunch set')).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Seller packages' }));
	expect(screen.getByRole('button', { name: 'New seller package' })).toBeInTheDocument();
});
