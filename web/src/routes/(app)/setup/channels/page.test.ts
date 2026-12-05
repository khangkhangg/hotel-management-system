import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put: vi.fn(), post: vi.fn() }, errorText: (e: unknown) => String(e) }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

const rooms = [{ roomId: 'a', number: '101', token: '' }, { roomId: 'b', number: '102', token: '' }];

test('the per-room calendar links sit in a folded list, so many rooms do not push the page down', async () => {
	get.mockImplementation(async (p: string) => {
		if (p === '/api/channel/ical') return [{ roomTypeId: 't', name: 'Deluxe', token: '', rooms }];
		if (p === '/api/channel') return { connection: null, maps: [] };
		return [];
	});
	render(Page);
	const summary = await screen.findByText('Room links (2)');
	expect(summary.closest('details')).not.toHaveAttribute('open');
});
