import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { afterEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { toasts } from '#lib/ui/toast.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post, put: vi.fn(), delete: vi.fn() }, errorText: (e: unknown) => String(e) }));

afterEach(() => toasts.clear());
const site = { slug: 'inn', catalog: [], texts: { en: { description: 'A hotel' } }, amenities: [], photos: [], auto: {} };

test('the caption comes first and says so, and an upload shows a toast', async () => {
	get.mockResolvedValue(site);
	post.mockResolvedValue({ id: 'p9' });
	render(Page);
	expect(await screen.findByText('Type the caption first, then choose the photo. You can change it later.')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Add a photo' })).toBeInTheDocument();
	const input = document.querySelector('input[type=file]') as HTMLInputElement;
	await fireEvent.change(input, { target: { files: [new File(['x'], 'a.png', { type: 'image/png' })] } });
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/site/photos', expect.objectContaining({ kind: 'gallery' })));
	await waitFor(() => expect(toasts.items.map((x) => x.message)).toContain('The photo is added.'));
});

test('right-to-left language names are isolated so rows stay aligned', async () => {
	get.mockResolvedValue(site);
	const { container } = render(Page);
	await screen.findByText('Type the caption first, then choose the photo. You can change it later.');
	expect(container.querySelector('li > .lang[dir]')).toBeNull();
	expect(container.querySelector('bdi[dir="rtl"]')).not.toBeNull();
});
