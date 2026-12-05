import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import StepPrices from './StepPrices.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api: { get, post: vi.fn() } }));

test('a room type with no price yet shows an empty price box, not an error page', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't1', name: 'Deluxe' }] : []));
	render(StepPrices, { goto: vi.fn() });
	expect(await screen.findByLabelText('Deluxe, price per night')).toHaveProperty('value', '');
});

test('a price is shown with thousands marks as it is typed', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't1', name: 'Deluxe' }] : []));
	render(StepPrices, { goto: vi.fn() });
	const box = (await screen.findByLabelText('Deluxe, price per night')) as HTMLInputElement;
	await fireEvent.input(box, { target: { value: '1500000' } });
	expect(box.value).toBe('1,500,000');
});
