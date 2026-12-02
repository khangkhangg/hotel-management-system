import { render, screen, fireEvent, within, waitFor } from '@testing-library/svelte';
import { afterEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { toasts } from '#lib/ui/toast.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put, post, delete: vi.fn() }, errorText: (e: unknown) => String(e) }));

afterEach(() => toasts.clear());

test('saving the colour and the logo each show a toast', async () => {
	get.mockResolvedValue({ slug: 'inn', name: 'Inn', displayName: '', color: '#1F5F4F', logo: '', theme: 'classic', texts: {}, photos: [] });
	put.mockResolvedValue({});
	post.mockResolvedValue({ id: 'logo1' });
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Change colour' }));
	await fireEvent.click(within(await screen.findByRole('dialog', { name: 'Change colour' })).getByRole('button', { name: 'Save' }));
	await waitFor(() => expect(toasts.items.map((x) => x.message)).toContain('The colour is saved.'));
	await fireEvent.click(await screen.findByRole('button', { name: 'Change logo' }));
	const input = document.querySelector('input[type=file]') as HTMLInputElement;
	await fireEvent.change(input, { target: { files: [new File(['x'], 'logo.png', { type: 'image/png' })] } });
	await waitFor(() => expect(toasts.items.map((x) => x.message)).toContain('The logo is saved.'));
});
