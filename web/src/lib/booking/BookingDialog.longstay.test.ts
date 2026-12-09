import { render, screen } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import BookingDialog from './BookingDialog.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api: { get, post: vi.fn(), put: vi.fn() } }));

beforeEach(() => {
	get.mockReset().mockImplementation(async (path: string) => {
		if (path === '/api/room-types') return [{ id: 't1', name: 'Studio' }];
		if (path === '/api/rate-plans') return [{ id: 'm', roomTypeId: 't1', name: 'Monthly', monthlyRent: 1800000, minNights: 28 }];
		if (path.startsWith('/api/quote')) return { nights: 45, total: 2700000, currency: 'USD', available: true };
		return [];
	});
});

test('a long-stay plan says it is billed month by month, with the rent, before the booking is made', async () => {
	render(BookingDialog, { open: true, from: '2030-12-05', to: '2031-01-19', onsaved: vi.fn() });
	expect(await screen.findByText(/billed month by month/)).toBeInTheDocument();
	expect(screen.getByText(/\$18,000\.00 a month/)).toBeInTheDocument();
});
