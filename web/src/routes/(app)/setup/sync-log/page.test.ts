import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const line = (id: string, message: string, at: string) => ({ id, channel: 'channex', reason: '', direction: 'push', status: 'ok', message, at });

test('rows that repeat the same send one after another show once with a count', async () => {
	get.mockResolvedValue([line('1', 'Sent 180 nights.', '2026-12-09T10:03:00Z'), line('2', 'Sent 180 nights.', '2026-12-09T10:02:00Z'), line('3', 'Sent 180 nights.', '2026-12-09T10:01:00Z'), line('4', 'Sent 60 nights.', '2026-12-09T10:00:00Z')]);
	render(Page);
	expect(await screen.findByText('Sent 180 nights. (3 times)')).toBeInTheDocument();
	expect(screen.getAllByText(/Sent 180 nights/)).toHaveLength(1);
	expect(screen.getByText('Sent 60 nights.')).toBeInTheDocument();
});
