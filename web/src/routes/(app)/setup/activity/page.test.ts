import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn(), put: vi.fn() } }));

test('the day heading is the day of the row time in the hotel zone, and the count is a sentence', async () => {
	session.properties = [{ id: 'p', name: 'H', currency: 'VND', today: '2026-12-13', timeZone: 'Asia/Ho_Chi_Minh' }];
	session.activeProperty = 'p';
	const entry = { id: '1', at: '2026-12-12T21:28:00Z', actor: { id: null, name: 'Lan', role: 'front_desk' }, viewAs: '', action: 'signout', target: { type: 'user', id: null, label: '' }, before: null, after: null, reason: '', device: '' };
	get.mockImplementation(async (p: string) => (p.startsWith('/api/activity') ? { items: [entry], nextCursor: 'c' } : []));
	render(Page);
	expect((await screen.findByRole('heading', { level: 2, name: /Dec/ })).textContent).toContain('Dec 13');
	expect(screen.getByText('1 entries shown. Load more below for older ones.')).toBeInTheDocument();
});
