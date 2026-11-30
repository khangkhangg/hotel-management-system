import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

test('the colour form opens in a side panel and saving closes it', async () => {
	get.mockResolvedValue({ slug: 'inn', color: '#1F5F4F', logo: '' });
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Change colour' }));
	const panel = await screen.findByRole('dialog', { name: 'Change colour' });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/site/brand', { color: '#1F5F4F' });
	expect(await screen.findByText('The colour is saved.')).toBeInTheDocument();
	expect(screen.queryByRole('dialog', { name: 'Change colour' })).toBeNull();
});

test('the logo form opens in a side panel', async () => {
	get.mockResolvedValue({ slug: 'inn', color: '#1F5F4F', logo: '' });
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Change logo' }));
	expect(within(await screen.findByRole('dialog', { name: 'Change logo' })).getByText('Choose a logo')).toBeInTheDocument();
});
