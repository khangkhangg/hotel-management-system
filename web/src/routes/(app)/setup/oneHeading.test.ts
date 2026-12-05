import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Arrival from './arrival/+page.svelte';
import CashFloat from './cash-float/+page.svelte';
import CheckoutRules from './checkout-rules/+page.svelte';
import Kiosk from './kiosk/+page.svelte';

vi.mock('#lib/api.ts', () => ({
	api: { get: vi.fn(async (p: string) => (p === '/api/kiosk/devices' ? [] : p === '/api/kiosk/settings' ? { enabled: false, rules: '', keyText: '', wifiName: '', wifiPassword: '', breakfast: '' } : { amount: 0, currency: 'USD', cutoff: '11:00', fee: 0, wifiName: '', wifiPassword: '', rules: '', keyText: '', breakfast: '' })), put: vi.fn(), post: vi.fn(), del: vi.fn() },
	errorText: (e: unknown) => String(e)
}));

test.each([
	['Arrival information', Arrival],
	['Cash float', CashFloat],
	['Check-out rules', CheckoutRules],
	['Self check-in', Kiosk]
])('%s is a heading once: the card under the page title has its own words', async (name, Page) => {
	render(Page as typeof Arrival);
	await screen.findByRole('heading', { level: 1, name });
	await new Promise((r) => setTimeout(r, 50));
	expect(screen.getAllByRole('heading', { name })).toHaveLength(1);
});
