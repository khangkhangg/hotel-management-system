import { render, screen, fireEvent, within, waitFor } from '@testing-library/svelte';
import { toasts } from '#lib/ui/toast.svelte.ts';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

const site = { slug: 'inn', name: 'Inn', displayName: '', color: '#1F5F4F', logo: '', theme: 'classic', texts: {}, photos: [] };

test('the theme section is first, and a saved colour reloads its preview', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/site/rooms' ? [] : site));
	put.mockResolvedValue({});
	render(Page);
	const first = await screen.findByTitle('Preview of Classic');
	expect(screen.getAllByRole('heading', { level: 2 })[0]).toHaveTextContent('Theme');
	await fireEvent.click(screen.getByRole('button', { name: 'Change colour' }));
	const panel = await screen.findByRole('dialog', { name: 'Change colour' });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Ocean' }));
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	await waitFor(() => expect(toasts.items.map((x) => x.message)).toContain('The colour is saved.'));
	expect(screen.getByTitle('Preview of Classic')).not.toBe(first);
});

test('the colour form opens in a side panel and saving closes it', async () => {
	get.mockResolvedValue(site);
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Change colour' }));
	const panel = await screen.findByRole('dialog', { name: 'Change colour' });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/site/brand', { color: '#1F5F4F' });
	await waitFor(() => expect(toasts.items.map((x) => x.message)).toContain('The colour is saved.'));
	expect(screen.queryByRole('dialog', { name: 'Change colour' })).toBeNull();
});

test('the logo form opens in a side panel', async () => {
	get.mockResolvedValue(site);
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Change logo' }));
	expect(within(await screen.findByRole('dialog', { name: 'Change logo' })).getByText('Choose a logo')).toBeInTheDocument();
});

test('the hotel name and the guest site name are saved together', async () => {
	get.mockResolvedValue({ ...site, name: 'Inn Group', displayName: '' });
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.input(await screen.findByLabelText('Hotel name'), { target: { value: 'Inn Hotels' } });
	await fireEvent.input(screen.getByLabelText('Name on the guest site'), { target: { value: 'The Inn' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save names' }));
	expect(put).toHaveBeenCalledWith('/api/site/name', { name: 'Inn Hotels', displayName: 'The Inn' });
});
