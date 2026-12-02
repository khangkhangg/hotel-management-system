import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { keepStay } from '#lib/guest/stay.ts';
import Page from './+page.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1?done=AB12') } }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get: vi.fn(async () => ({ code: 'AB12', status: 'cancelled', currency: 'USD' })), post: vi.fn() } }));

const info = { name: 'H', currency: 'USD', defaultLocale: 'en', address: '', legal: { name: '', taxCode: '', address: '', phone: '', email: '', vatPercent: 0, vatPeriods: [] }, payments: ['hotel'], roomTypes: [], ratePlans: [], extras: [], checkIn: '', directSaving: 0, sellerName: '', site: { color: '', logo: '', texts: {}, auto: {}, amenities: [], photos: [] }, reviews: { count: 0, average: 0, recent: [] } };

test('an expired hold says the dates are kept', async () => {
	keepStay('AB12', { from: '2026-12-04', to: '2026-12-05', adults: '2', children: '0', rooms: '1' });
	render(Page, { data: { info } });
	expect(await screen.findByText('Your dates are kept: Dec 4, 2026 to Dec 5, 2026. 1 night · Adults 2, children 0')).toBeInTheDocument();
});

test('a device that never saw the search shows no made-up dates', async () => {
	localStorage.clear();
	render(Page, { data: { info } });
	await screen.findByText('We let the room go because no payment arrived.');
	expect(screen.queryByText(/dates are kept/)).toBeNull();
});
