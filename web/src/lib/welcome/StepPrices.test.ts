import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import StepPrices from './StepPrices.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api: { get, post: vi.fn() } }));

test('a room type with no price yet shows an empty price box, not an error page', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't1', name: 'Deluxe' }] : []));
	render(StepPrices, { goto: vi.fn() });
	expect(await screen.findByLabelText('Deluxe, price per night')).toHaveProperty('value', '');
});
