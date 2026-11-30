import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import Page from './+page.svelte';

const { get, put } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, put } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('a refused second save names the other editor, keeps what was typed and then saves over the fresh price', async () => {
	let price = 10000;
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/price-grid')
			? [{ ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', floor: null, ceiling: null, days: [{ date: '2026-12-10', price, sold: 0, total: 4, closed: false, minStay: 1 }] }]
			: []
	);
	put.mockImplementationOnce(async () => {
		price = 14000;
		throw new ApiError(409, 'changed', 'Someone saved this before you did.', undefined, { changedBy: 'Linh' });
	});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Deluxe/ }));
	const field = screen.getByLabelText('Price for this night');
	await fireEvent.input(field, { target: { value: '120' } });
	await fireEvent.submit(document.getElementById('night-form')!);
	await waitFor(() => expect(document.getElementById('night-form')!).toHaveTextContent('Linh changed this just before you. What you typed is kept.'));
	expect(field).toHaveValue('120');
	await fireEvent.submit(document.getElementById('night-form')!);
	await waitFor(() => expect(put).toHaveBeenCalledTimes(2));
	expect(put.mock.calls[0][1].changes[0].expected).toEqual({ price: 10000, closed: false, minStay: 1 });
	expect(put.mock.calls[1][1].changes[0]).toMatchObject({ price: 12000, expected: { price: 14000, closed: false, minStay: 1 } });
});

test('a refused bulk save keeps the typed price', async () => {
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/price-grid')
			? [{ ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', floor: null, ceiling: null, days: [{ date: '2026-12-10', price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }] }]
			: []
	);
	put.mockReset();
	put.mockRejectedValueOnce(new ApiError(409, 'changed', 'x', undefined, { changedBy: 'Linh' }));
	render(Page);
	await screen.findByRole('button', { name: /Deluxe/ });
	await fireEvent.click(screen.getByRole('button', { name: 'Set rates' }));
	const field = screen.getByRole('textbox', { name: 'Deluxe' });
	await fireEvent.input(field, { target: { value: '120' } });
	await fireEvent.submit(document.getElementById('set-form')!);
	await waitFor(() => expect(document.getElementById('set-form')!).toHaveTextContent('Linh changed this just before you. What you typed is kept.'));
	expect(screen.getByRole('textbox', { name: 'Deluxe' })).toHaveValue('120');
	expect(put.mock.calls[0][1].changes[0].expected).toEqual({ price: 10000, closed: false, minStay: 1 });
});
