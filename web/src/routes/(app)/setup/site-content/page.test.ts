import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const del = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, delete: del }, errorText: (e: unknown) => String(e) }));

test('removing a photo asks first and names the effect', async () => {
	get.mockResolvedValue({ slug: 'inn', catalog: [], texts: {}, amenities: [], photos: [{ id: 'p1', caption: 'Lobby' }], auto: {} });
	del.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Remove' }));
	expect(del).not.toHaveBeenCalled();
	const dialog = await screen.findByRole('dialog', { name: 'Remove this photo?' });
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Remove photo' }));
	expect(del).toHaveBeenCalledWith('/api/site/photos/p1');
});

test('keeping the photo leaves it in place', async () => {
	get.mockResolvedValue({ slug: 'inn', catalog: [], texts: {}, amenities: [], photos: [{ id: 'p1', caption: 'Lobby' }], auto: {} });
	del.mockClear();
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Remove' }));
	await fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Keep photo' }));
	expect(del).not.toHaveBeenCalled();
});
