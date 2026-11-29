import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));

test('the owner can open the live booking site from this screen', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/site' ? { slug: 'inn' } : []));
	render(Page);
	expect(await screen.findByRole('link', { name: 'See the page as a guest' })).toHaveAttribute('href', '/book/inn');
});
